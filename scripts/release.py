"""One-shot main check and deployment using the developer's existing Git access."""
import re
import subprocess as sp
import sys

REPO = "dessinyunyun/banking-microservices"
REF = "refs/remotes/origin/main"
RECEIVER = "wsl.exe -d Ubuntu -u banking-runner -- bash /opt/banking/source/infrastructure/server/receive.sh"


def release(action, root, ssh):
    def git(*args):
        return sp.check_output(["git", *args], cwd=root, text=True).strip()

    url = git("remote", "get-url", "origin").removesuffix(".git")
    if url not in (f"git@github.com:{REPO}", f"https://github.com/{REPO}", f"ssh://git@github.com/{REPO}"):
        sys.exit("Expected the banking GitHub repository as origin.")
    server = [*ssh, "-T", "banking-server"]
    previous, mode = sp.check_output([*server, RECEIVER + " status"], text=True).split()
    head = git("ls-remote", "--exit-code", "origin", "refs/heads/main").split()[0]
    if not all(re.fullmatch("[0-9a-f]{40}", sha) for sha in (previous, head)):
        sys.exit("Invalid deployment revision.")
    print(f"Server: {previous[:12]}   GitHub main: {head[:12]}", flush=True)
    if previous == head:
        print("Already up to date. No download, build or restart.")
        return
    if action == "check":
        print(f"Update available: https://github.com/{REPO}/compare/{previous}...{head}")
        print("Run dev.ps1 deploy to apply main.")
        return

    git("fetch", "--no-tags", "--no-write-fetch-head", "origin", f"refs/heads/main:{REF}")
    if git("rev-parse", REF) != head:
        sys.exit("Main changed while fetching. Retry deployment.")
    git("merge-base", "--is-ancestor", previous, head)
    refs = [REF]
    if mode == "delta":
        refs.append("^" + previous)
    print(f"Sending {mode} Git bundle over SSH...", flush=True)
    bundle = sp.check_output(["git", "bundle", "create", "-", *refs], cwd=root)
    sp.run([*server, f"{RECEIVER} deploy {previous} {head}"], input=bundle, check=True)
