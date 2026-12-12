import argparse
import base64
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tarfile
from pathlib import Path
from tempfile import TemporaryDirectory
from zipfile import ZIP_DEFLATED, ZipFile


ROOT = Path(__file__).resolve().parents[1]
OUTPUT = ROOT / "output-obf"
GARBLE = "mvdan.cc/garble@v0.17.0"
PNPM = "10.34.3"
TARGETS = (
    "linux/amd64", "linux/arm64",
    "darwin/amd64", "darwin/arm64",
    "windows/amd64", "windows/arm64",
)


def run(command, cwd=ROOT, env=None, capture=False):
    result = subprocess.run(
        command, cwd=cwd, env=env, check=True,
        stdout=subprocess.PIPE if capture else None,
        encoding="utf-8" if capture else None,
    )
    return result.stdout.strip() if capture else None


def build_frontends(work, corepack):
    replacements = {}
    for app in ("admin", "user"):
        source = ROOT / "frontend" / app
        dist = work / "frontend" / app
        env = os.environ.copy()
        env.pop("VITE_FULLSTACK", None)
        if app == "admin":
            env["VITE_FULLSTACK"] = "1"
        actual = run([corepack, "pnpm", "--version"], source, env, capture=True)
        if actual != PNPM:
            raise ValueError(f"{app}: expected pnpm {PNPM}, got {actual}")
        run([corepack, "pnpm", "install", "--frozen-lockfile"], source, env)
        run([corepack, "pnpm", "exec", "vue-tsc", "-b"], source, env)
        run([corepack, "pnpm", "exec", "vite", "build", "--outDir", str(dist),
             "--emptyOutDir"], source, env)
        if not (dist / "index.html").is_file():
            raise ValueError(f"{app}: missing built index.html")
        if app == "admin" and "__DJ_ADMIN_BASE__" not in (dist / "index.html").read_text("utf-8"):
            raise ValueError("admin: fullstack base placeholder was not generated")
        for file in dist.rglob("*"):
            if file.is_file():
                original = ROOT / "internal" / "web" / "dist" / app / file.relative_to(dist)
                replacements[str(original)] = str(file)

    # Hide any preexisting files in the embed tree without changing it on disk.
    for file in (ROOT / "internal" / "web" / "dist").rglob("*"):
        if file.is_file():
            replacements.setdefault(str(file), "")
    overlay = work / "overlay.json"
    overlay.write_text(json.dumps({"Replace": replacements}), encoding="utf-8")
    return overlay


def install_garble(work, go, env):
    info = json.loads(run([go, "env", "-json", "GOVERSION", "GOHOSTOS", "GOHOSTARCH"],
                          env=env, capture=True))
    if not re.fullmatch(r"go1\.26\.\d+", info["GOVERSION"]):
        raise ValueError(f"{GARBLE} requires Go 1.26; found {info['GOVERSION']}")
    env["GOTOOLCHAIN"] = info["GOVERSION"]
    host = dict(env, GOBIN=str(work), GOOS=info["GOHOSTOS"], GOARCH=info["GOHOSTARCH"])
    run([go, "install", GARBLE], env=host)
    return work / ("garble.exe" if info["GOHOSTOS"] == "windows" else "garble")


def build_binary(garble, overlay, work, target, version, module, env):
    system, arch = target.split("/")
    env = dict(env, GOOS=system, GOARCH=arch)
    binary = work / ("mistcraft.exe" if system == "windows" else "mistcraft")
    # Keep package hashes independent of architecture-specific Go action IDs.
    digest = hashlib.sha256(f"{module}\n{version}\n{target}".encode("utf-8")).digest()
    seed = base64.b64encode(digest[:8]).decode("ascii").rstrip("=")
    run([str(garble), f"-seed={seed}", "build", "-mod=readonly", "-tags=release,fullstack", f"-overlay={overlay}",
         f"-ldflags=-s -w -X {module}/internal/version.Version={version}",
         "-o", str(binary), "./cmd/server"], env=env)
    return binary


def archive_binary(binary, destination, target, version):
    system, arch = target.split("/")
    system_name = {"linux": "Linux", "darwin": "macOS", "windows": "Windows"}[system]
    arch_name = "x86_64" if arch == "amd64" else arch
    stem = f"MistCraft_{version}_Obf_{system_name}_{arch_name}"
    files = {binary.name: binary, "config.yml.example": ROOT / "config.yml.example",
             "README.md": ROOT / "README.md"}
    if system == "linux":
        manager = "scripts/dujiao-next-manager.sh"
        files[manager] = ROOT / manager
    if system == "windows":
        archive = destination / f"{stem}.zip"
        with ZipFile(archive, "w", compression=ZIP_DEFLATED) as package:
            for name, source in files.items():
                package.write(source, name)
    else:
        archive = destination / f"{stem}.tar.gz"
        with tarfile.open(archive, "w:gz") as package:
            for name, source in files.items():
                member = package.gettarinfo(str(source), arcname=name)
                member.mode = 0o755 if name == binary.name or name.endswith(".sh") else 0o644
                with source.open("rb") as stream:
                    package.addfile(member, stream)
    return archive


def checksum_line(archive):
    with archive.open("rb") as stream:
        return f"{hashlib.file_digest(stream, 'sha256').hexdigest()}  {archive.name}"


def main():
    parser = argparse.ArgumentParser(description="Build and package Garble-obfuscated MistCraft binaries")
    parser.add_argument("--version", help="Release version (default: internal/version/version.go)")
    parser.add_argument("--target", choices=TARGETS, action="append", help="Repeat to select targets (default: all)")
    args = parser.parse_args()
    version = args.version
    if version is None:
        source = (ROOT / "internal" / "version" / "version.go").read_text(encoding="utf-8")
        match = re.search(r'^var\s+Version\s*=\s*"([^"\n]+)"', source, re.MULTILINE)
        version = match[1] if match else ""
    if not re.fullmatch(r"v(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)(?:-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?", version):
        parser.error("expected a version such as v1.2.3 or v1.2.3-rc.1")

    try:
        for tool in ("go", "git", "node", "corepack"):
            if not shutil.which(tool):
                raise ValueError(f"missing tool on PATH: {tool}")
        go, corepack = shutil.which("go"), shutil.which("corepack")
        env = dict(os.environ, CGO_ENABLED="0", GOFLAGS="", GOWORK="off",
                   GARBLE_EXPERIMENTAL_CONTROLFLOW="0")
        for name in ("GOOS", "GOARCH", "GOAMD64", "GOARM64"):
            env.pop(name, None)
        module = json.loads(run([go, "mod", "edit", "-json"], env=env, capture=True))["Module"]["Path"]
        env["GOGARBLE"] = module
        destination = OUTPUT / version
        if destination.exists():
            raise ValueError(f"output already exists: {destination}")
        OUTPUT.mkdir(exist_ok=True)
        with TemporaryDirectory(prefix=".build-", dir=OUTPUT) as directory:
            work = Path(directory)
            artifacts = work / "artifacts"
            artifacts.mkdir()
            garble = install_garble(work, go, env)
            overlay = build_frontends(work, corepack)
            checksums = []
            for target in dict.fromkeys(args.target or TARGETS):
                print(f"Building {target}", flush=True)
                binary = build_binary(garble, overlay, work, target, version, module, env)
                checksums.append(checksum_line(archive_binary(binary, artifacts, target, version)))
                binary.unlink()
            (artifacts / "checksums.txt").write_text("\n".join(checksums) + "\n", encoding="utf-8", newline="\n")
            artifacts.rename(destination)
        print(destination)
        return 0
    except (OSError, subprocess.CalledProcessError, ValueError) as error:
        print(f"Build failed: {error}", file=sys.stderr)
        return 1
    except KeyboardInterrupt:
        return 130


if __name__ == "__main__":
    raise SystemExit(main())
