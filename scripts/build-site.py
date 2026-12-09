#!/usr/bin/env python3
"""Compile translated string templates and SVGs into embedded SSR assets."""
from datetime import datetime, timezone
import hashlib
from html.parser import HTMLParser
import json
from pathlib import Path
import re
import shutil
import subprocess
import xml.etree.ElementTree as ET

REPO = Path(__file__).resolve().parent.parent
SOURCE = REPO / "site"
OUTPUT = REPO / "web/site"
DIAGRAM_OUTPUT = REPO / "web/static/diagrams"


def digest(value):
    encoded = json.dumps(value, sort_keys=True, ensure_ascii=False, separators=(",", ":")).encode()
    return hashlib.sha256(encoded).hexdigest()


class Metadata(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.h1_depth = 0
        self.p_depth = 0
        self.h1_count = 0
        self.heading = []
        self.description = []
        self.all_links = []
        self.copy_buttons = []
        self.images = []

    def handle_starttag(self, tag, attrs):
        attributes = dict(attrs)
        if tag == "h1":
            self.h1_count += 1
            self.h1_depth += 1
        elif self.h1_depth:
            self.h1_depth += 1
        if tag == "p" and not self.description and set(attributes.get("class", "").split()) & {"page-description", "lead", "description"}:
            self.p_depth = 1
        elif self.p_depth:
            self.p_depth += 1
        if tag == "a":
            self.all_links.append(attributes)
        if "data-copy" in attributes:
            self.copy_buttons.append(attributes)
        if tag == "img":
            self.images.append(attributes)

    def handle_endtag(self, tag):
        if self.h1_depth:
            self.h1_depth -= 1
            if tag == "span":
                self.heading.append(" ")
        if self.p_depth:
            self.p_depth -= 1

    def handle_data(self, data):
        if self.h1_depth:
            self.heading.append(data)
        if self.p_depth:
            self.description.append(data)


def flatten_content(value, prefix=""):
    result = {}
    if isinstance(value, str):
        result[prefix] = value
    elif isinstance(value, list):
        for index, child in enumerate(value):
            result.update(flatten_content(child, f"{prefix}.{index}"))
    else:
        for key, child in value.items():
            result.update(flatten_content(child, f"{prefix}.{key}" if prefix else key))
    return result


def validate_translations(data):
    original = data["source"]["content"]
    for locale, translation in data["translations"].items():
        for key, source_text in original.items():
            translated = translation["content"][key]
            if key.endswith((".example", ".method")) and translated != source_text:
                raise ValueError(f"Translated a routing ID: {locale}/{key}")
            # Illustrative commands must survive translation byte-for-byte.
            code = re.findall(r"```[^\n]*\n(.*?)```", source_text, re.S)
            translated_code = re.findall(r"```[^\n]*\n(.*?)```", translated, re.S)
            if code != translated_code:
                raise ValueError(f"Changed fenced code: {locale}/{key}")
            if "1 MiB" in source_text and "1 MiB" not in translated:
                raise ValueError(f"Changed content limit: {locale}/{key}")
            for date in re.findall(r"\b20\d{2}-\d{2}-\d{2}\b", source_text):
                if date not in translated:
                    raise ValueError(f"Changed source date: {locale}/{key}")
            for url in re.findall(r"https?://[A-Za-z0-9_./:#?=%&+-]+", source_text):
                if url not in translated:
                    raise ValueError(f"Changed URL: {locale}/{key}")


def reviewed_revisions(data):
    """Read review provenance; builds must never advance this approval file."""
    manifest_path = SOURCE / "translation-revisions.json"
    try:
        manifest = json.loads(manifest_path.read_text())
    except FileNotFoundError as error:
        raise ValueError("Missing site/translation-revisions.json. Freeze the reviewed source and each target revision explicitly before building.") from error
    source_revision = digest({"content": data["english"], "ui": data["ui"]["en"]})
    if manifest.get("sourceLocale") != "en" or manifest.get("sourceRevision") != source_revision:
        raise ValueError("English source revision changed. Review translations against this source, then explicitly update site/translation-revisions.json; the build will not relabel old translations.")
    view_revision = hashlib.sha256((SOURCE / "views.js").read_bytes()).hexdigest()
    if manifest.get("viewRevision") != view_revision:
        raise ValueError("Shared page views changed. Review their localized content and explicitly update viewRevision in site/translation-revisions.json.")
    locale_codes = [locale["code"] for locale in data["locales"]]
    reviewed = manifest.get("perLocale", {})
    if set(reviewed) != set(locale_codes):
        raise ValueError("Review manifest does not cover exactly the configured locales.")
    result = {}
    for locale in locale_codes:
        approved = reviewed[locale]
        content = data["english"] if locale == "en" else data["translations"][locale]
        content_revision = digest(content)
        diagram_revision = digest({path.name: hashlib.sha256(path.read_bytes()).hexdigest() for path in sorted((SOURCE / "diagrams").glob(f"*-{locale}-*.svg"))})
        if approved.get("translatedFromRevision") != source_revision:
            raise ValueError(f"{locale}: reviewed translation belongs to a different English source revision. Complete review before explicitly updating the manifest.")
        if approved.get("contentRevision") != content_revision or approved.get("diagramRevision") != diagram_revision:
            raise ValueError(f"{locale}: localized content or diagram revision changed without review. Review this target and explicitly update site/translation-revisions.json.")
        source_path = SOURCE / "content.js" if locale == "en" else SOURCE / "locales" / f"{locale}.json"
        result[locale] = {
            "translatedFromRevision": approved["translatedFromRevision"],
            "contentRevision": approved["contentRevision"],
            "diagramRevision": approved["diagramRevision"],
            "lastmod": datetime.fromtimestamp(source_path.stat().st_mtime, timezone.utc).isoformat(timespec="seconds"),
        }
    return {"sourceLocale": manifest["sourceLocale"], "sourceRevision": manifest["sourceRevision"], "viewRevision": manifest["viewRevision"], "perLocale": result}


def main():
    raw = subprocess.check_output(["node", str(REPO / "scripts/site-render.mjs"), str(SOURCE)], text=True)
    data = json.loads(raw)
    validate_translations(data)
    # Validate approval before writing/copying any generated production asset.
    revision = reviewed_revisions(data)
    OUTPUT.mkdir(parents=True, exist_ok=True)
    DIAGRAM_OUTPUT.mkdir(parents=True, exist_ok=True)
    locale_codes = [locale["code"] for locale in data["locales"]]
    seen = set()
    for page in data["pages"]:
        identity = (page["key"], page["locale"])
        if identity in seen:
            raise ValueError(f"Duplicate page: {identity}")
        seen.add(identity)
        parser = Metadata()
        parser.feed(page["body"])
        if parser.h1_count != 1:
            raise ValueError(f"Expected one H1: {identity}")
        if not page.get("title"):
            page["title"] = " ".join("".join(parser.heading).split())
        if not page.get("description"):
            page["description"] = " ".join("".join(parser.description).split())
        if not page["title"] or not page["description"]:
            raise ValueError(f"Missing localized metadata: {identity}")
        for button in parser.copy_buttons:
            if not button.get("data-copy-text"):
                raise ValueError(f"Missing copy payload: {identity}")
        for image in parser.images:
            if not image.get("alt") or not image.get("width") or not image.get("height"):
                raise ValueError(f"Missing image semantics: {identity}")
            path = REPO / "web" / image["src"].lstrip("/")
            # Asset files are copied in the next step; verify their source here.
            if image["src"].startswith("/static/diagrams/") and not (SOURCE / "diagrams" / path.name).exists():
                raise ValueError(f"Missing diagram: {image['src']}")
        if any('data-route="' + path + '"' in page["body"] for path in ("/authorize", "/device", "/complete", "/cancelled")):
            raise ValueError(f"Prototype auth link in live content: {identity}")
        if "This prototype demonstrates pages" in page["body"]:
            raise ValueError(f"Prototype disclaimer in production docs: {identity}")
        page["contentRevision"] = digest({key: page[key] for key in ("title", "description", "body")})
    if len(data["pages"]) != 210 or len(seen) != 210:
        raise ValueError("Expected 21 identities in ten languages")

    diagrams = []
    for locale in locale_codes:
        for key in ("home", "connect", "mcp", "cli", "api", "report", "status", "handoff"):
            for layout in ("desktop", "mobile"):
                filename = f"{key}-{locale}-{layout}.svg"
                original = SOURCE / "diagrams" / filename
                tree = ET.fromstring(original.read_text())
                if tree.find("{http://www.w3.org/2000/svg}title") is None or tree.find("{http://www.w3.org/2000/svg}desc") is None:
                    raise ValueError(f"Missing accessible SVG description: {filename}")
                shutil.copy2(original, DIAGRAM_OUTPUT / filename)
                diagrams.append(filename)
    bundle = {
        "locales": data["locales"], "ui": data["ui"], "pages": data["pages"],
        "revision": revision,
    }
    (OUTPUT / "pages.json").write_text(json.dumps(bundle, ensure_ascii=False, indent=2) + "\n")
    print(f"Built {len(data['pages'])} localized SSR fragments, {len(diagrams)} SVGs; 10 complete UI dictionaries.")


if __name__ == "__main__":
    main()
