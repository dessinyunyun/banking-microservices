"""Create local configuration without replacing existing files or touching databases."""
from pathlib import Path
import os
import secrets
import shutil
import subprocess

ROOT = Path(__file__).resolve().parents[1]


def create(path: Path, content: str, mode: int = 0o600) -> None:
    if path.exists():
        return
    descriptor = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL, mode)
    with os.fdopen(descriptor, "w", encoding="utf-8", newline="\n") as stream:
        stream.write(content)


def main() -> None:
    secret_dir = ROOT / ".secrets"
    secret_dir.mkdir(mode=0o700, exist_ok=True)
    create(secret_dir / "iam-seed-admin-password", secrets.token_urlsafe(24) + "\n", 0o444)
    values = (ROOT / ".env.example").read_text(encoding="utf-8")
    for name in ["MYSQL_ROOT_PASSWORD", "REST_DB_PASSWORD", "GRPC_DB_PASSWORD", "IAM_ROOT_PASSWORD", "IAM_DB_PASSWORD"]:
        values = values.replace("REPLACE_" + name, secrets.token_hex(24))
    known_hosts = (Path.home() / ".ssh" / "known_hosts").as_posix()
    # Double quotes preserve apostrophes in Windows profile names in Compose dotenv files.
    values = values.replace("REPLACE_SSH_KNOWN_HOSTS", '"' + known_hosts + '"')
    create(ROOT / ".env", values)
    config = (ROOT / "infrastructure/iam/config.example.yaml").read_text(encoding="utf-8")
    config = config.replace("REPLACE_ACCESS_SECRET", secrets.token_hex(32))
    config = config.replace("REPLACE_REFRESH_SECRET", secrets.token_hex(32))
    # The private directory protects host access. Read-only files also work for the non-root container user.
    create(secret_dir / "iam.yaml", config, 0o444)
    private_key = secret_dir / "oidc-private.pem"
    if not private_key.exists():
        openssl = shutil.which("openssl")
        if not openssl:
            raise SystemExit("OpenSSL is required to generate the IAM RSA key; install it and rerun setup.")
        temporary = secret_dir / "oidc-private.pem.tmp"
        subprocess.run([openssl, "genrsa", "-out", str(temporary), "2048"], check=True)
        temporary.chmod(0o444)
        temporary.rename(private_key)
    for relative in ["frontend/.env", "services/example-service-a/config/local.yaml", "services/example-service-b/config/local.yaml"]:
        target = ROOT / relative
        source = target.with_name(".env.example" if target.name == ".env" else "example.yaml")
        create(target, source.read_text(encoding="utf-8"))
    if not Path(known_hosts).exists():
        print("Set SSH_KNOWN_HOSTS in .env to a verified GitHub known_hosts file before Docker builds.")
    print("Local configuration is ready. Existing files were preserved. No database or container was changed.")


if __name__ == "__main__":
    main()
