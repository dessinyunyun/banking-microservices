"""Provision a dedicated remote development schema and limited compatible access."""
from pathlib import Path
import secrets
import subprocess
import json
import sys

root = Path("/opt/banking")
state = root / "state" / "developer.json"
if not state.exists():
    credentials = {name: secrets.token_hex(24) for name in ("a", "b", "iam")}
    with state.open("x", encoding="ascii") as out:
        state.chmod(0o600)
        json.dump(credentials, out)
credentials = json.loads(state.read_text())
for name, database in [("a", "example_rest_db"), ("b", "example_grpc_db"), ("iam", "iam")]:
    service = "iam-mysql" if name == "iam" else "mysql"
    user = "native_" + name
    password = credentials[name]
    sql = f"""
CREATE DATABASE IF NOT EXISTS {database}_dev CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS '{user}'@'%' IDENTIFIED BY '{password}';
GRANT ALL PRIVILEGES ON {database}_dev.* TO '{user}'@'%';
"""
    if name != "iam":
        sql += f"GRANT SELECT, INSERT ON {database}.* TO '{user}'@'%';"
    result = subprocess.run(["docker", "compose", "-p", "banking-server", "-f", "compose.yaml",
        "-f", "compose.server.yaml", "exec", "-T", service, "sh", "-c",
        'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql -uroot'], input=sql, text=True,
        cwd=root / "source", capture_output=True)
    if result.returncode:
        sys.exit("Provisioning failed for " + name + ". Check database readiness.")
print("Native DB accounts provisioned. No main IAM grants.")
