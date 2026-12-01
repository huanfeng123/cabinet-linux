"""云端验收真实 APK，避免包名、模型、签名与发布说明不一致。"""
import json
import os
import re
import subprocess
import zipfile
from pathlib import Path

apk = Path("dist-android/cabinet-linux-arm64.apk")
versions = sorted((Path(os.environ["ANDROID_HOME"]) / "build-tools").glob("*"))
tools = versions[-1]
badging = subprocess.check_output([tools / "aapt", "dump", "badging", apk], text=True)
assert "package: name='com.cabinet.linux'" in badging, "包名不是可并存的 Linux 客户端"
assert "application-debuggable" not in badging, "正式版不能启用 debuggable"
assert "application-label:'内阁 Linux'" in badging, "应用名称错误"
with zipfile.ZipFile(apk) as archive:
    for name in ("assets/models/4_v6-0301.onnx", "assets/models/nano_v3-0319.onnx", "assets/yolov5n_xq_fp16.tflite"):
        assert archive.getinfo(name).file_size > 1000000, f"缺少完整识别模型: {name}"
cert = subprocess.check_output([tools / "apksigner", "verify", "--print-certs", apk], text=True)
assert "Android Debug" not in cert, "正式版禁止 debug 签名"
digest = re.search(r"certificate SHA-256 digest: ([0-9a-fA-F]+)", cert)
expected = Path("deploy/android-signing-sha256.txt").read_text().strip().lower()
assert digest and digest.group(1).lower() == expected, "固定发布签名指纹不匹配"
Path("dist-android/signing-certificate.txt").write_text(cert)
print(json.dumps({"package": "com.cabinet.linux", "debuggable": False, "models": "verified"}))
print(cert)
