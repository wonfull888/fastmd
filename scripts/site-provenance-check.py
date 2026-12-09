#!/usr/bin/env python3
"""Check that unreviewed source/target edits cannot advance generated provenance."""
from contextlib import redirect_stdout
import importlib.util
import io
import json
import os
from pathlib import Path
import shutil
import tempfile

REPO = Path(__file__).resolve().parent.parent
spec = importlib.util.spec_from_file_location("fastmd_site_build", REPO / "scripts/build-site.py")
builder = importlib.util.module_from_spec(spec)
spec.loader.exec_module(builder)


def main():
    # Fixtures are copies: actual source files, review records and web assets
    # are never mutated by this regression check.
    with tempfile.TemporaryDirectory(prefix="fastmd-site-review-") as folder:
        fixture = Path(folder)
        shutil.copytree(REPO / "site", fixture / "site", copy_function=shutil.copy2)
        builder.SOURCE = fixture / "site"
        builder.OUTPUT = fixture / "web/site"
        builder.DIAGRAM_OUTPUT = fixture / "web/static/diagrams"
        with redirect_stdout(io.StringIO()):
            builder.main()
        manifest_path = builder.SOURCE / "translation-revisions.json"
        output_path = builder.OUTPUT / "pages.json"
        manifest = manifest_path.read_bytes()
        output = output_path.read_bytes()

        def reject(path, changed, message):
            original = path.read_bytes()
            timestamps = path.stat()
            path.write_bytes(changed)
            try:
                try:
                    with redirect_stdout(io.StringIO()):
                        builder.main()
                except ValueError as error:
                    assert message in str(error), str(error)
                else:
                    raise AssertionError("Unreviewed mutation unexpectedly built: " + str(path))
                assert manifest_path.read_bytes() == manifest, "Build advanced the frozen manifest"
                assert output_path.read_bytes() == output, "Rejected build changed generated pages"
            finally:
                path.write_bytes(original)
                os.utime(path, ns=(timestamps.st_atime_ns, timestamps.st_mtime_ns))

        english_path = builder.SOURCE / "content.js"
        english = english_path.read_text()
        changed_english = english.replace("'Turn agent output'", "'Changed English output'", 1)
        assert changed_english != english
        reject(english_path, changed_english.encode(), "English source revision changed")

        target_path = builder.SOURCE / "locales/es.json"
        target = json.loads(target_path.read_text())
        target["content"]["home.primary"] += " sin revisar"
        reject(target_path, (json.dumps(target, ensure_ascii=False, indent=2) + "\n").encode(), "es: localized content or diagram revision changed without review")

        diagram_path = builder.SOURCE / "diagrams/home-es-desktop.svg"
        reject(diagram_path, diagram_path.read_bytes().replace(b">FastMD</text>", b">Changed FastMD</text>", 1), "es: localized content or diagram revision changed without review")

        with redirect_stdout(io.StringIO()):
            builder.main()
        assert output_path.read_bytes() == output, "Restored fixture build was not deterministic"
    print("Provenance checks passed: baseline builds; English-only, target-only and diagram-only edits are rejected without advancing manifest or output.")


if __name__ == "__main__":
    main()
