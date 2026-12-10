#!/usr/bin/env python3
"""Fail closed unless the aitestmag contract, regressions and browser checks pass."""
import argparse
from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
FACTORS = {
    "URL 地址规范", "语言与地区代码", "栏目与标签", "Sitemap", "Canonical", "hreflang",
    "x-default", "robots、noindex 与状态码", "标题、描述、H1 与关键词", "正文与本地化",
    "内链与语言切换", "分页、标签与参数页", "结构化数据", "图片与媒体", "移动适配与性能",
    "lastmod 与翻译更新", "RSS 与 OG 分享信息", "商业外链与付费测评",
}


def runtime_revision():
    files = [ROOT / "assets.go", ROOT / "cmd/server/main.go", ROOT / "web/site/pages.json"]
    for folder, pattern in [("internal/site", "*"), ("internal/app", "*.go"), ("web/static", "site.*")]:
        files.extend(p for p in (ROOT / folder).glob(pattern) if p.is_file() and not p.name.endswith("_test.go"))
    values = {str(p.relative_to(ROOT)): hashlib.sha256(p.read_bytes()).hexdigest() for p in sorted(set(files))}
    return hashlib.sha256(json.dumps(values, sort_keys=True).encode()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rules", type=Path, default=Path("/Users/lanren/APP/aitestmag/seo.md"))
    parser.add_argument("--browser-report", type=Path, default=ROOT / "output/multilingual-browser.json")
    parser.add_argument("--report", type=Path, default=ROOT / "output/multilingual-seo-acceptance.json")
    args = parser.parse_args()
    results = []
    report = {"decision": "NO-GO", "checkedAt": datetime.now(timezone.utc).isoformat(), "sourceRevision": runtime_revision(), "checks": results}
    try:
        rules = args.rules.read_text()
        factors = {line.split("|")[1].strip() for line in rules.splitlines() if line.startswith("| ")}
        factors.discard("SEO 因素")
        factors.discard("---")
        if factors != FACTORS:
            raise ValueError("The reference factors changed or are incomplete; update the acceptance contract before accepting.")
        instructions = args.rules.parent / "AGENTS.md"
        if "seo.md" not in instructions.read_text():
            raise ValueError("The aitestmag development instructions no longer point to this SEO reference.")
        report["reference"] = {"path": str(args.rules), "sha256": hashlib.sha256(rules.encode()).hexdigest(), "instructionsSHA256": hashlib.sha256(instructions.read_bytes()).hexdigest(), "factors": sorted(factors)}
        results.append({"check": "current aitestmag reference", "passed": True})

        browser = json.loads(args.browser_report.read_text())
        required = {"path_language_switch", "reading_mode_roundtrip", "reload_keeps_language", "unsaved_input_preserved", "keyboard_language_menu", "original_source_unchanged", "no_console_errors", "document_has_no_language_switch", "dashboard_opens_root_document"}
        if browser.get("sourceRevision") != report["sourceRevision"] or any(browser.get("checks", {}).get(key) is not True for key in required):
            raise ValueError("Browser evidence is missing, failing or belongs to an older runtime; rebuild and rerun browser acceptance.")
        rows = browser.get("responsive", [])
        widths = [375, 768, 1023, 1024, 1279, 1280, 1440]
        locales = ["en", "es", "pt", "de", "fr", "ja", "ko", "zh-tw", "it", "id"]
        expected = {(locale, width, "home") for locale in locales for width in widths}
        expected.update((None, width, view) for width in widths for view in ["document", "markdown"])
        actual = {(row["locale"], row["width"], row["page"]) for row in rows}
        if actual != expected or any(row["overflow"] or not row["aligned"] for row in rows):
            raise ValueError("Incomplete or failing responsive coverage: require ten localized homepages and two language-independent reading modes at seven widths.")
        results.append({"check": "browser acceptance for current runtime", "passed": True, "responsiveCases": len(rows)})

        env = dict(os.environ)
        env.setdefault("GOCACHE", "/private/tmp/fastmd-go-build")
        env.setdefault("GOMODCACHE", "/private/tmp/fastmd-go-mod")
        commands = [
            ("complete Go race regression and SEO contracts", ["go", "test", "-race", "-json", "./...", "-count=1"]),
            ("Go vet", ["go", "vet", "./..."]),
            ("frozen translation provenance", [sys.executable, "scripts/site-provenance-check.py"]),
            ("browser JavaScript syntax", ["node", "--check", "web/static/site.js"]),
            ("patch whitespace", ["git", "diff", "--check"]),
        ]
        args.report.parent.mkdir(parents=True, exist_ok=True)
        for index, (name, command) in enumerate(commands):
            process = subprocess.run(command, cwd=ROOT, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=240)
            log = args.report.parent / ("seo-check-%d.log" % index)
            log.write_text(process.stdout)
            result = {"check": name, "passed": process.returncode == 0, "log": str(log)}
            if index == 0:
                events = [json.loads(line) for line in process.stdout.splitlines() if line.startswith("{")]
                result["passingTestsAndScenarios"] = sum(event.get("Action") == "pass" and bool(event.get("Test")) for event in events)
            results.append(result)
            print(json.dumps(result, ensure_ascii=False), flush=True)
            if process.returncode:
                raise ValueError(name + " failed; fix it and rerun acceptance.\n" + process.stdout[-2500:])
        report["scope"] = {"canonicalPages": 210, "sitemapGenerated": False, "userDocumentViews": 2, "languages": 10, "notApplicable": ["RSS feeds are not implemented", "No paid review or sponsored-link offering", "No indexable tag or pagination pages", "Sitemap and automatic address redirects are disabled by explicit user instruction"], "boundary": "Local responsive/resource and interaction checks; this is not a production field Core Web Vitals measurement."}
        report["decision"] = "GO"
    except (OSError, ValueError, KeyError, subprocess.TimeoutExpired) as error:
        report["failure"] = str(error)
        print(str(error), file=sys.stderr)
    finally:
        args.report.parent.mkdir(parents=True, exist_ok=True)
        args.report.write_text(json.dumps(report, ensure_ascii=False, indent=2) + "\n")
    print(json.dumps({"decision": report["decision"], "report": str(args.report)}, ensure_ascii=False))
    return 0 if report["decision"] == "GO" else 1


if __name__ == "__main__":
    raise SystemExit(main())
