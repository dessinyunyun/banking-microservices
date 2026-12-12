"""Native development session over one authenticated SSH tunnel."""
import argparse
import ipaddress
import json
import os
from pathlib import Path
import re
import shutil
import socket
import subprocess as sp
import sys
import time

ROOT = Path(__file__).resolve().parents[1]
DEV = ROOT / ".dev"
SERVICES = json.loads((ROOT / "infrastructure/server/services.json").read_text())
SSH = ["ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=10", "-o", "ServerAliveInterval=12",
       "-o", "ServerAliveCountMax=3"]
WSL = "wsl.exe -d Ubuntu -u root -- "
SERVER = "/opt/banking/source"
NPM = "npm.cmd" if os.name == "nt" else "npm"


def remote(command, capture=False):
    result = sp.run([*SSH, "banking-server", WSL + command], check=True,
                    stdout=sp.PIPE if capture else None)
    return result.stdout


def read_server(command):
    # Retry only read-only SSH queries. Never replay migrations or service changes.
    for delay in (2, 4, 8, 0):
        try:
            return remote(command, capture=True)
        except sp.CalledProcessError as error:
            if error.returncode != 255 or not delay:
                raise
            print(f"SSH unavailable. Retrying banking-server in {delay}s.", flush=True)
            time.sleep(delay)


def setup():
    DEV.mkdir(mode=0o700, exist_ok=True)
    if os.name == "nt":
        account = sp.check_output(["whoami"], text=True).strip()
        sp.run(["icacls", str(DEV), "/inheritance:r", "/grant:r", account + ":(OI)(CI)F"],
               check=True, stdout=sp.DEVNULL)
    data = read_server("cat /opt/banking/state/developer.json")
    if not all(re.fullmatch("[0-9a-f]{48}", v) for v in json.loads(data).values()):
        sys.exit("Invalid native account response")
    (DEV / "accounts.json").write_bytes(data)
    (DEV / "accounts.json").chmod(0o600)
    print("Native account profile ready. Install UI dependencies with dev.ps1 install <UI>.")


def start_tunnel(local):
    address = read_server("ip -4 -o addr show dev eth0").decode()
    match = re.search(r"inet ([0-9.]+)/", address)
    if not match:
        sys.exit("WSL has no IPv4 address. Run dev.ps1 recover and retry.")
    ip = ipaddress.IPv4Address(match.group(1))
    if not ip.is_private:
        sys.exit("Expected private WSL IPv4")
    forwards = {port: port for port in (13306, 13307, 16379, 16380, 19092)}
    for name, cfg in SERVICES.items():
        if "grpc" in cfg:
            forwards[cfg["wsl"]] = cfg["wsl"]
            forwards[cfg["wslGrpc"]] = cfg["wslGrpc"]
        elif name not in local:
            forwards[cfg["http"]] = cfg["wsl"]
    args = [*SSH, "-N", "-T", "-o", "ExitOnForwardFailure=yes"]
    for port, target in forwards.items():
        args.extend(["-L", f"127.0.0.1:{port}:{ip}:{target}"])
    proc = sp.Popen([*args, "banking-server"])
    for _ in range(100):
        if proc.poll() is not None:
            sys.exit("SSH failed. Check the alias, firewall and port conflicts.")
        try:
            with socket.create_connection(("127.0.0.1", 13306), 1) as db:
                if db.recv(5)[-1:] == b"\x0a":
                    print("Tunnel ready. Press Ctrl+C to close this session.", flush=True)
                    return proc
        except OSError:
            pass
        time.sleep(0.15)
    proc.terminate()
    sys.exit("Business MySQL did not respond through the tunnel")


def configuration(name, local, shared):
    cfg = SERVICES[name]
    env = os.environ.copy()
    env.setdefault("GOPRIVATE", "github.com/dessinyunyun/*")
    env.update(GOWORK="off", APP_IAM_LOOPBACK="true", APP_RESOURCE_SERVER_ISSUER="http://iam.localhost:8081",
               APP_RESOURCE_SERVER_AUDIENCE="banking-api", APP_PORT=f"127.0.0.1:{cfg['http']}")
    if name in ("frontend", "iam-frontend"):
        env["VITE_API_URL"] = (env.get("BANKING_API_URL", "http://localhost:8080/api/v1") if name == "frontend"
                               else env.get("IAM_API_URL", "http://iam.localhost:8081/api/v1"))
        if name == "frontend":
            for line in (ROOT / "frontend/.env.example").read_text().splitlines():
                if line.startswith("VITE_OIDC_"):
                    key, value = line.split("=", 1)
                    env[key] = value
        return env, []
    if name == "api-gateway":
        for target, peer in SERVICES.items():
            if "upstream" not in peer:
                continue
            http, grpc = ("http", "grpc") if target in local else ("wsl", "wslGrpc")
            env["APP_" + peer["upstream"] + "_HTTP_URL"] = f"http://127.0.0.1:{peer[http]}"
            env["APP_" + peer["upstream"] + "_GRPC_ADDRESS"] = f"127.0.0.1:{peer[grpc]}"
        return env, ["config/example.yaml"]
    account = cfg.get("account", "iam")
    password = json.loads((DEV / "accounts.json").read_bytes())[account]
    db = cfg.get("db", "iam") + ("" if shared and name != "iam" else "_dev")
    port = 13307 if name == "iam" else 13306
    env["APP_DSN"] = f"native_{account}:{password}@tcp(127.0.0.1:{port})/{db}?parseTime=true"
    if name == "iam":
        env.update(APP_REDIS_ADDRESS="127.0.0.1:16380",
                   APP_OIDC_SIGNING_KEY_FILE=str(DEV / "oidc-private.pem"),
                   APP_OIDC_SIGNING_KEY_ID="banking-native-1", APP_OIDC_ISSUER="http://iam.localhost:8081",
                   APP_OIDC_IAM_LOGIN_URL="http://iam.localhost:5173/signin",
                   IAM_SEED_PASSWORD_FILE=str(DEV / "iam-admin-password"))
        return env, [str(DEV / "iam.yaml")]
    env.update(APP_HTTP_ENABLED="true", APP_GRPC_ENABLED="true",
               APP_HTTP_ADDRESS=f"127.0.0.1:{cfg['http']}", APP_GRPC_ADDRESS=f"127.0.0.1:{cfg['grpc']}")
    return env, ["config/example.yaml"]


def prepare_iam():
    import secrets
    key = DEV / "oidc-private.pem"
    if not key.exists():
        openssl = shutil.which("openssl") or r"C:\Program Files\Git\usr\bin\openssl.exe"
        sp.run([openssl, "genrsa", "-out", str(key), "2048"], check=True)
        key.chmod(0o600)
    config = (ROOT / "infrastructure/iam/config.example.yaml").read_text()
    for marker in ["REPLACE_ACCESS_SECRET", "REPLACE_REFRESH_SECRET"]:
        config = config.replace(marker, secrets.token_hex(32))
    for filename, value in [("iam.yaml", config), ("iam-admin-password", secrets.token_urlsafe(24))]:
        if not (DEV / filename).exists():
            (DEV / filename).write_text(value)
            (DEV / filename).chmod(0o600)
    remote("bash /opt/banking/source/infrastructure/server/manage.sh dev-redis")


def migrate(name):
    folder = ROOT / SERVICES[name]["path"]
    env, config = configuration(name, [], False)
    sp.run(["go", "run", "./cmd/admin", "migrate", *config, "up"], cwd=folder, env=env, check=True)
    if name == "iam":
        sp.run(["go", "run", "./cmd/admin", "seed", *config, str(folder.parent / "banking-client.sql")],
               cwd=folder, env=env, check=True)
        sp.run(["go", "run", "../seed-admin/main.go"], cwd=folder, env=env, check=True)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("action", choices=["check", "deploy", "setup", "install", "start", "migrate-dev", "status", "logs",
                                          "restart", "kafka-on", "kafka-off", "recover"])
    parser.add_argument("services", nargs="*")
    parser.add_argument("--shared", action="store_true", help="Use main business data (SELECT and INSERT)")
    args = parser.parse_args()
    local = set(args.services)
    if args.action in ("check", "deploy"):
        if local or args.shared:
            parser.error("check and deploy take no service names or flags")
        from release import release
        return release(args.action, ROOT, SSH)
    if args.action == "setup":
        return setup()
    if args.action == "recover":
        sp.run([*SSH, "banking-server", r"powershell.exe -NoProfile -ExecutionPolicy Bypass -File C:\banking-server\startup.ps1"], check=True)
        return
    if args.action in ["status", "logs", "restart", "kafka-on", "kafka-off"]:
        if not local <= set(SERVICES) | {"mysql", "iam-mysql", "redis", "redis-dev", "kafka"}:
            parser.error("Unknown server service")
        if args.action in ("logs", "restart") and len(local) != 1:
            parser.error("Specify one service")
        return remote("bash " + SERVER + "/infrastructure/server/manage.sh " + args.action + " " + " ".join(local))
    if not local <= set(SERVICES):
        parser.error("Unknown service. Available: " + ", ".join(SERVICES))
    if args.action == "install":
        if not local or not local <= {"frontend", "iam-frontend"}:
            parser.error("Specify frontend and/or iam-frontend")
        for name in sorted(local):
            sp.run([NPM, "ci", "--no-audit", "--no-fund"], cwd=ROOT / SERVICES[name]["path"], check=True)
        return
    if args.action == "migrate-dev" and (args.shared or not local or
            any(name != "iam" and "db" not in SERVICES[name] for name in local)):
        parser.error("Only isolated service databases can be migrated")
    if args.shared and (args.action != "start" or "iam" in local or not any("db" in SERVICES[n] for n in local)):
        parser.error("--shared requires a native business service using server IAM")
    if args.action == "start" and "iam" in local:
        # Local IAM has its own signing key. Remote services trust the server key.
        local.update(name for name, cfg in SERVICES.items() if cfg.get("contracts"))
    if not (DEV / "accounts.json").is_file():
        sys.exit("Run dev.ps1 setup first.")
    if "iam" in local:
        prepare_iam()
    if any("db" in SERVICES[n] for n in local) and args.action == "start":
        local.add("api-gateway")
    children = []
    tunnel = start_tunnel(local)
    try:
        for name in SERVICES:
            if name not in local:
                continue
            if args.action == "migrate-dev":
                migrate(name)
                continue
            cfg = SERVICES[name]
            folder = ROOT / cfg["path"]
            env, config = configuration(name, local, args.shared)
            if config:
                exe = DEV / (name + (".exe" if os.name == "nt" else ""))
                sp.run(["go", "build", "-mod=readonly", "-o", str(exe), "./cmd"], env=env, cwd=folder, check=True)
                cmd = [str(exe), "-config", *config]
            else:
                cmd = [NPM, "run", "dev", "--", "--host", "127.0.0.1", "--port", str(cfg["http"]), "--strictPort"]
            print(f"Starting {name} on {cfg['http']}", flush=True)
            children.append(sp.Popen(cmd, cwd=folder, env=env))
        if args.action == "migrate-dev":
            return
        print("Open http://iam.localhost:5174/items or http://iam.localhost:5173/signin", flush=True)
        while True:
            time.sleep(1)
            if tunnel.poll() is not None:
                print("Reconnecting SSH. If the client IP changed, check the server firewall rule.", flush=True)
                tunnel = start_tunnel(local)
            for child in children:
                if child.poll() is not None:
                    sys.exit("A native process stopped. See its output above.")
    finally:
        for child in reversed(children):
            if child.poll() is None:
                try:
                    child.wait(timeout=10)
                except sp.TimeoutExpired:
                    if os.name == "nt":
                        sp.run(["taskkill", "/PID", str(child.pid), "/T", "/F"], stdout=sp.DEVNULL)
                    else:
                        child.terminate()
        if tunnel.poll() is None:
            tunnel.terminate()


if __name__ == "__main__":
    try:
        main()
    except KeyboardInterrupt:
        pass
    except sp.CalledProcessError as error:
        sys.exit(f"Command failed with exit code {error.returncode}.")
