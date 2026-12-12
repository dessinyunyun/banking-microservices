"""One-time WSL runner registration from an authorized GitHub CLI session."""
import argparse
from pathlib import Path
import shutil
import subprocess as sp
import sys

parser = argparse.ArgumentParser()
parser.add_argument("--approve-docker-access", action="store_true", required=True)
parser.parse_args()
gh = shutil.which("gh") or str(Path(__file__).resolve().parents[1] / ".tools/gh.exe")
repo = "repos/dessinyunyun/banking-microservices"
if sp.check_output([gh, "api", repo, "--jq", ".private and .permissions.admin"], text=True).strip() != "true":
    sys.exit("A private repository and repository administration permission are required.")
token = sp.check_output([gh, "api", "--method", "POST", repo + "/actions/runners/registration-token",
                         "--jq", ".token"]).strip()
if not token or token == b"null":
    sys.exit("GitHub did not issue a registration token.")
sp.run(["ssh", "-T", "-o", "BatchMode=yes", "banking-server", "wsl.exe -d Ubuntu -u root -- bash "
        "/opt/banking/source/infrastructure/server/install-runner.sh --approve-docker-access"],
       input=token + b"\n", check=True)
