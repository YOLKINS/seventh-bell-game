"""Package a signed macOS app with Unix permissions and no Finder metadata."""
from pathlib import Path
import stat
import sys
import zipfile

app = Path(sys.argv[1])
with zipfile.ZipFile(sys.argv[2], "w") as archive:
    for path in sorted([app, *app.rglob("*")]):
        if path.is_symlink() or path.name.startswith("."):
            raise ValueError(f"Unexpected bundle entry: {path}")
        name = path.relative_to(app.parent).as_posix()
        if path.is_dir():
            entry = zipfile.ZipInfo(name + "/")
            entry.external_attr = ((stat.S_IFDIR | 0o755) << 16) | 0x10
            content = b""
        else:
            entry = zipfile.ZipInfo(name)
            mode = 0o755 if path.parent.name == "MacOS" else 0o644
            entry.external_attr = (stat.S_IFREG | mode) << 16
            content = path.read_bytes()
        entry.create_system = 3
        archive.writestr(entry, content, zipfile.ZIP_DEFLATED, compresslevel=9)
