"""Supply only pinned private module artifacts to the SSH server's offline proxy."""
import io
import os
from pathlib import Path
import re
import subprocess
import tarfile

root = Path(__file__).resolve().parents[1]
cache = Path(subprocess.check_output(["go", "env", "GOMODCACHE"], text=True).strip())
module = "github.com/dessinyunyun/go-common"
os.environ.setdefault("GOPRIVATE", "github.com/dessinyunyun/*")
versions = set()
for folder in [root / "api-gateway", root / "infrastructure/iam/be-iam", *(root / "services").iterdir()]:
    manifest = folder / "go.mod"
    if not manifest.exists():
        continue
    match = re.search(r"(?m)^\s*" + re.escape(module) + r" (v[\w.+-]+)", manifest.read_text())
    if not match:
        continue
    version = match.group(1)
    if version not in versions:
        subprocess.run(["go", "mod", "download", module + "@" + version], cwd=folder, check=True)
        versions.add(version)

payload = io.BytesIO()
with tarfile.open(fileobj=payload, mode="w:gz") as archive:
    for version in versions:
        for ext in ("info", "mod", "zip"):
            rel = f"{module}/@v/{version}.{ext}"
            path = cache / "cache/download" / rel
            entry = tarfile.TarInfo(rel)
            entry.size = path.stat().st_size
            entry.mode = 0o644
            with path.open("rb") as stream:
                archive.addfile(entry, stream)
subprocess.run(["ssh", "-o", "BatchMode=yes", "banking-server",
                "wsl.exe -d Ubuntu -u root -- tar xzf - -C /opt/banking/proxy"],
               input=payload.getvalue(), check=True)
print("Synced pinned go-common module files. No Git credentials transferred.")
