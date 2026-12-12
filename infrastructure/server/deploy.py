"""Reconcile a trusted main checkout against the last healthy release."""
from pathlib import Path
import argparse
import fcntl
import json
import os
import subprocess as sp
import sys

ROOT = Path(__file__).resolve().parents[2]
BASE = Path("/opt/banking")
STATE = BASE / "state"
SERVICES = json.loads((ROOT / "infrastructure/server/services.json").read_text())
ORDER = list(SERVICES)


def run(*command, **kwargs):
    return sp.run(command, cwd=ROOT, check=True, **kwargs)


def git(*args):
    return run("git", *args, stdout=sp.PIPE, text=True).stdout.strip()


def affected(paths, prior_services=None):
    result = set()
    for path in paths:
        if path.endswith((".md", ".rst")) or path.startswith(("docs/", ".github/")):
            continue
        for service, cfg in SERVICES.items():
            ui = (ROOT / cfg["path"] / "package.json").is_file()
            own = path.startswith(cfg["path"] + "/")
            contracts = cfg.get("contracts") and path.startswith("contracts/")
            inventory = path == "infrastructure/server/services.json" and (prior_services or {}).get(service) != cfg
            if (own or contracts or inventory or path in (".dockerignore", "infrastructure/server/build.sh")
                    or (not ui and path == "infrastructure/server/go.Dockerfile")
                    or (ui and path in ("infrastructure/server/ui.Dockerfile", "infrastructure/server/nginx.conf"))
                    or (service == "iam" and path.startswith("infrastructure/iam/seed-admin/"))):
                result.add(service)
    return [s for s in ORDER if s in result]


def atomic(path, value):
    temp = path.with_suffix(".new")
    temp.write_text(value)
    temp.replace(path)


def key(name):
    return "IMAGE_" + name.upper().replace("-", "_")


def compose(release, manifest, *args, capture=False):
    result = run("docker", "compose", "-p", "banking-server", "--env-file", str(BASE / "source/.env"),
                 "--env-file", str(manifest), "-f", str(release / "compose.yaml"),
                 "-f", str(release / "compose.server.yaml"), *args,
                 stdout=sp.PIPE if capture else None, text=True)
    return result.stdout


def activate(release, manifest, apps):
    if not apps:
        return
    compose(release, manifest, "up", "-d", "--no-deps", "--no-build", "--wait",
            "--wait-timeout", "150", *apps)
    for service in apps:
        container = compose(release, manifest, "ps", "-q", service, capture=True).strip()
        health = run("docker", "inspect", "-f", "{{.State.Health.Status}}", container,
                     stdout=sp.PIPE, text=True).stdout.strip()
        if health != "healthy":
            raise RuntimeError(service + " failed its readiness check")


def rollback():
    previous = (STATE / "previous-revision").read_text().strip()
    if not previous:
        sys.exit("There is no earlier recorded commit. Inspect the original bootstrap manually.")
    prior = Path((STATE / "previous-path").read_text().strip())
    manifest = STATE / "previous.env"
    activate(prior, manifest, ORDER)
    atomic(STATE / "images.env", manifest.read_text())
    atomic(STATE / "release-path", str(prior))
    atomic(STATE / "revision", previous + "\n")
    print("Restored application release", previous)


def deploy(args):
    head = git("rev-parse", "HEAD")
    previous = (STATE / "revision").read_text().strip() if (STATE / "revision").exists() else ""
    valid = previous and sp.run(["git", "cat-file", "-e", previous + "^{commit}"], cwd=ROOT,
                                stderr=sp.DEVNULL).returncode == 0
    paths = git("diff", "--name-only", "--no-renames", previous, head).splitlines() if valid else []
    catalog = "infrastructure/server/services.json"
    prior_services = json.loads(git("show", previous + ":" + catalog)) if catalog in paths else None
    apps = affected(paths, prior_services) if valid else ORDER.copy()
    for service in ORDER:
        if service not in apps:
            container = sp.run(["docker", "inspect", "-f", "{{.State.Health.Status}}",
                                "banking-server-" + service + "-1"], capture_output=True, text=True)
            if container.stdout.strip() != "healthy":
                apps.append(service)
    print("Previous healthy release:", previous or "none", "Candidate:", head, "Affected:", apps, flush=True)
    if args.plan:
        return
    if args.initial_main:
        if previous or os.getuid() != 0 or git("symbolic-ref", "HEAD") != "refs/heads/main" or os.getenv("GITHUB_ACTIONS"):
            sys.exit("Initial installation requires local main, root and no previous recorded release.")
    elif args.manual:
        if (os.getenv("GITHUB_ACTIONS") or ROOT != Path("/home/banking-runner/banking-main")
                or git("symbolic-ref", "HEAD") != "refs/heads/main"
                or args.manual != [previous, head] or not valid):
            sys.exit("Manual deployment requires the verified main checkout and unchanged server revision.")
        git("merge-base", "--is-ancestor", previous, head)
    elif os.getenv("GITHUB_REF") != "refs/heads/main" or os.getenv("GITHUB_EVENT_NAME") != "workflow_dispatch" or os.getenv("GITHUB_SHA") != head:
        sys.exit("Use dev.ps1 deploy from the development laptop.")
    if not args.initial_main and git("rev-parse", "refs/remotes/origin/main") != head:
        sys.exit("A newer main revision exists. Refusing a stale rollout.")
    if git("status", "--porcelain", "--untracked-files=no"):
        sys.exit("Tracked files differ from the requested revision.")
    if not (STATE / "initialized").exists():
        sys.exit("Run the separate initial database bootstrap first.")
    if previous and not valid and not (STATE / ("baseline-" + head)).exists():
        sys.exit("Last release is not in this history. Review the database baseline before reconciling.")
    schema = [p for p in paths if "/db/migration/" in p or p in (
        "infrastructure/mysql/init.sh", "infrastructure/iam/banking-client.sql", "infrastructure/iam/config.example.yaml")]
    if schema and not (STATE / ("schema-reviewed-" + head)).exists():
        sys.exit("Review compatibility, backup and apply approved migrations before retry: " + ", ".join(schema))
    current = STATE / "images.env"
    old = current.read_text()
    values = dict(line.split("=", 1) for line in old.splitlines() if line)
    prior = Path((STATE / "release-path").read_text().strip()) if (STATE / "release-path").exists() else BASE / "source"
    if head == previous and not apps:
        print("Current deployment is healthy.")
        return
    release = BASE / "releases" / head
    release.mkdir(parents=True, exist_ok=True)
    # Export only committed files. Runtime files never enter the Actions checkout.
    with sp.Popen(["git", "archive", head], cwd=ROOT, stdout=sp.PIPE) as archive:
        run("tar", "xf", "-", "-C", str(release), stdin=archive.stdout)
        if archive.wait():
            raise RuntimeError("Archive failed")
    secrets = release / ".secrets"
    if not secrets.is_symlink():
        secrets.symlink_to(BASE / "source/.secrets", target_is_directory=True)
    candidate = STATE / "candidate.env"
    for service in apps:
        values[key(service)] = head
    atomic(candidate, "".join(f"{k}={v}\n" for k, v in values.items()))
    compose(release, candidate, "config", "--quiet")
    if not valid or any(p.startswith("contracts/") and not p.endswith(".md") for p in paths):
        run("docker", "run", "--rm", "-v", f"{release}/contracts:/workspace:ro", "-w", "/workspace",
            "bufbuild/buf:1.50.0", "lint")
    for name in apps:
        run("bash", str(release / "infrastructure/server/build.sh"), name, head)
    # Compose-only edits reconcile just the services whose effective config changed.
    rollout = list(apps)
    if any(p in ("compose.yaml", "compose.server.yaml") for p in paths):
        def hashes(folder, env):
            return dict(line.split() for line in compose(folder, env, "config", "--no-path-resolution",
                                                         "--hash", "*", capture=True).splitlines())
        before, after = hashes(prior, current), hashes(release, candidate)
        infra = [n for n in ("mysql", "iam-mysql", "redis") if before.get(n) != after.get(n)]
        if infra and not (STATE / ("infra-reviewed-" + head)).exists():
            sys.exit("Infrastructure changes need explicit operator review: " + ", ".join(infra))
        rollout += [n for n in ORDER if n not in rollout and before.get(n) != after.get(n)]
    if rollout:
        try:
            activate(release, candidate, rollout)
        except (sp.CalledProcessError, RuntimeError):
            print("Readiness failed. Restoring previous application images. Database untouched.", flush=True)
            activate(prior, current, [s for s in rollout if key(s) in old])
            raise
    if rollout and previous != head:
        atomic(STATE / "previous.env", old)
        atomic(STATE / "previous-path", str(prior))
        atomic(STATE / "previous-revision", previous)
    atomic(current, candidate.read_text())
    atomic(STATE / "release-path", str(release))
    atomic(STATE / "revision", head + "\n")
    print("Deployment reconciled:", head, flush=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    actions = parser.add_mutually_exclusive_group()
    actions.add_argument("--plan", action="store_true")
    actions.add_argument("--manual", nargs=2, metavar=("PREVIOUS", "MAIN"))
    actions.add_argument("--initial-main", action="store_true")
    actions.add_argument("--rollback", action="store_true")
    options = parser.parse_args()
    with (STATE / "deploy.lock").open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        if options.rollback:
            rollback()
        else:
            deploy(options)
