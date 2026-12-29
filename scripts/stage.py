"""Create the two build inputs without changing the editor's project."""
import gzip
from pathlib import Path
import shutil
import sys

stage = Path(sys.argv[1]).resolve()
root = Path(__file__).resolve().parents[1]

def copy(path):
    target = stage / path
    target.parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(root / path, target)

for name in ("go.mod", "go.sum"):
    copy(name)
for folder in ("cmd", "internal"):
    for src in (root / folder).rglob("*.go"):
        if not src.name.endswith("_test.go"):
            copy(src.relative_to(root))
catalogue = Path("internal/story/data.json")
(stage / catalogue.with_suffix(".json.gz")).write_bytes(
    gzip.compress((root / catalogue).read_bytes(), compresslevel=9, mtime=0)
)

# Export only the project, its runtime scripts and assets. Do not copy
# imported caches, local editor settings, test runners or screenshots.
for name in ("project.godot", "export_presets.cfg", "wire.schema.json", "main.tscn"):
    copy(Path("client") / name)
for folder in ("client", "client/audio", "client/world", "client/world/art"):
    for src in (root / folder).iterdir():
        if src.name.endswith(("smoke.gd", "smoke.gd.uid")):
            continue
        if src.suffix in {".gd", ".uid", ".png", ".svg", ".wav", ".import", ".gdshader", ".gdshaderinc"}:
            copy(src.relative_to(root))
preset = stage / "client/export_presets.cfg"
preset.write_text(preset.read_text().replace('*.md"', '*.md,*.gdshader,*.gdshaderinc"'))
(stage / ".tools").mkdir()
(stage / ".tools/templates").symlink_to(root / ".tools/templates", target_is_directory=True)
