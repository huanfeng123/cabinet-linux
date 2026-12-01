"""将云端构建结果写到独立状态分支，部署密钥也能读取验收结果。"""
import json
import os
import subprocess
from pathlib import Path


def git(*args, **kwargs):
    return subprocess.check_output(["git", *args], **kwargs).decode().strip()


status = {
    "sha": os.environ["GITHUB_SHA"],
    "status": os.environ["BUILD_RESULT"],
    "run_url": f"https://github.com/{os.environ['GITHUB_REPOSITORY']}/actions/runs/{os.environ['GITHUB_RUN_ID']}",
    "release": "android-compact-" + os.environ["GITHUB_SHA"][:8],
}
logs = []
for name in ["android-tests.log", "android-build.log"]:
    log = Path(os.environ["RUNNER_TEMP"]) / name
    if log.exists():
        logs.append(log.read_text(errors="replace")[-7000:])
status["logs"] = "\n".join(logs)[-10000:]
path = Path(os.environ["RUNNER_TEMP"]) / "android-status.json"
path.write_text(json.dumps(status, ensure_ascii=False), encoding="utf-8")
git("config", "user.name", "github-actions[bot]")
git("config", "user.email", "41898282+github-actions[bot]@users.noreply.github.com")
ref = "refs/heads/android-build-status"
blob = git("hash-object", "-w", str(path))
tree = git("mktree", input=f"100644 blob {blob}\tstatus.json\n".encode())
parent = []
if git("ls-remote", "origin", ref):
    git("fetch", "origin", ref)
    parent = ["-p", git("rev-parse", "FETCH_HEAD")]
commit = git("commit-tree", tree, *parent, input=b"Record Android cloud build result\n")
git("push", "origin", f"{commit}:{ref}")
print(json.dumps(status, ensure_ascii=False))
