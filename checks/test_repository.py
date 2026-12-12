"""Check release metadata, theme files, the theme index and documentation navigation."""

import ast
import functools
import hashlib
import io
import json
import plistlib
import re
import subprocess
import tomllib
import unittest
import xml.etree.ElementTree as ET
from collections.abc import Iterator
from contextlib import redirect_stderr
from html.parser import HTMLParser
from pathlib import Path
from tempfile import TemporaryDirectory
from typing import TypedDict
from unittest import mock
from urllib.parse import unquote, urlsplit

import markdown
import yaml

from checks import design as design_check
from screenshots import capture as screenshot_capture


class PaletteConfig(TypedDict):
    ground: str
    text: str
    gutter: str
    roles: dict[str, str]
    ansi: dict[str, str]


class DesignFrontmatter(TypedDict):
    colors: dict[str, str]


ROOT = Path(__file__).resolve().parents[1]
THEMES = ROOT / "themes"
APPS = sorted(path for path in THEMES.iterdir() if path.is_dir() and not path.name.startswith((".", "__")))
PALETTE: PaletteConfig = yaml.safe_load((ROOT / "checks/palette.yaml").read_text(encoding="utf-8"))
DESIGN: DesignFrontmatter = yaml.safe_load((ROOT / "DESIGN.md").read_text(encoding="utf-8").split("---\n")[1])
COLORS: set[str] = {value.lower() for value in DESIGN["colors"].values()}
ROOT_MARKDOWN_FILES = {"AGENTS.md", "CHANGELOG.md", "DESIGN.md", "README.md"}
RELEASE_MANIFESTS = {"themes/chrome/manifest.json", "themes/vscode/package.json"}
# XML files without an XML declaration; other XML and JSON files are recognized by their content.
XML_SUFFIXES = {".icls"}
BARE_HEX6_FILES = {
    "themes/base16/fmind.yaml",
    "themes/jetbrains/fmind.icls",
    "themes/matplotlib/fmind.mplstyle",
}
# Hex colors as #rrggbb, #rrggbbaa or #aarrggbb. Short forms are skipped: anchors, issue numbers and CSS IDs match them.
HEX = re.compile(r"(?<![\w&#/])#([0-9a-f]{6}|[0-9a-f]{8})(?![\w-])", re.IGNORECASE)
BARE_HEX6 = re.compile(r"(?<![0-9a-fA-F#])([0-9a-fA-F]{6})(?![0-9a-fA-F])")
SHA40 = re.compile(r"[0-9a-f]{40}")
# Truecolor ANSI SGR sequences (38 foreground, 48 background, 58 underline) in semicolon or ISO-8613-6 colon form.
SGR_RGB = re.compile(r"(?<!\d)(?:38|48|58)(?:;2;|:2::?)(\d{1,3})[;:](\d{1,3})[;:](\d{1,3})(?!\d)")
SGR_ANSI = re.compile(r"\\e\[([0-9;:]+)m")
# Standard 16-color and attribute SGR parameters valid in .dircolors, LS_COLORS, GREP_COLORS and JQ_COLORS.
SGR_CODES = {
    0,
    1,
    2,
    3,
    4,
    5,
    7,
    8,
    9,
    *range(22, 30),
    *range(30, 38),
    39,
    *range(40, 48),
    49,
    *range(90, 98),
    *range(100, 108),
}
DIRCOLORS_KEYWORDS = {"COLOR", "COLORTERM", "EIGHTBIT", "OPTIONS", "TERM"}
SGR_ENV = re.compile(r"\b(LS_COLORS|GREP_COLORS|JQ_COLORS)=\$?['\"]([^'\"]+)['\"]")
# Release versions are X.Y.Z; native format and API versions such as 2, "1" or 1.0 are ignored.
SEMVER = re.compile(r"\d+\.\d+\.\d+")


def bad_sgr(seq: str) -> list[str]:
    """Return off-palette RGB triplets or invalid SGR codes (such as bare R;G;B or 38;5;N) in an SGR parameter string."""
    if not seq:
        return []
    parts = seq.split(";")
    invalid: list[str] = []
    index = 0
    while index < len(parts):
        if not parts[index].isdigit():
            return [seq]
        code = int(parts[index])
        if (
            code in (38, 48, 58)
            and index + 4 < len(parts)
            and parts[index + 1] == "2"
            and all(part.isdigit() for part in parts[index + 2 : index + 5])
        ):
            channels = tuple(int(part) for part in parts[index + 2 : index + 5])
            value = f"#{channels[0]:02x}{channels[1]:02x}{channels[2]:02x}"
            if any(channel > 255 for channel in channels) or value not in COLORS:
                invalid.append(f"{channels[0]};{channels[1]};{channels[2]}")
            index += 5
        elif code in SGR_CODES:
            index += 1
        else:
            invalid.append(seq)
            break
    return invalid


@functools.cache
def files(*pathspecs: str) -> tuple[Path, ...]:
    """Return tracked and untracked files, honoring ignored build directories and pending deletions."""
    names = subprocess.check_output(
        ["git", "ls-files", "--cached", "--others", "--exclude-standard", "-z", "--", *pathspecs],
        cwd=ROOT,
        text=True,
        encoding="utf-8",
        stdin=subprocess.DEVNULL,
        timeout=15,
    ).split("\0")
    return tuple(path for name in sorted(set(names) - {""}) if (path := ROOT / name).is_file())


@functools.cache
def theme_texts() -> tuple[tuple[Path, str], ...]:
    """Return (path, text) for every UTF-8 file under themes/, skipping binary assets."""
    texts: list[tuple[Path, str]] = []
    for path in files("themes"):
        try:
            texts.append((path, path.read_text(encoding="utf-8")))
        except UnicodeDecodeError:
            continue
    return tuple(texts)


def is_json(path: Path, text: str) -> bool:
    """Recognize JSON by suffix or, for app-specific suffixes, by a top-level object."""
    suffix = path.suffix.lower()
    # JSONC may legitimately hold comments, and YAML flow mappings also start with a brace.
    if suffix in (".jsonc", ".toml", ".yaml", ".yml"):
        return False
    return suffix == ".json" or (text.lstrip().startswith("{") and text.rstrip().endswith("}"))


def parse(path: Path, text: str) -> object:
    """Parse a structured file by suffix or unambiguous content; return None for other formats."""
    suffix = path.suffix.lower()
    if suffix == ".py":
        return ast.parse(text, filename=str(path))
    if suffix == ".toml":
        return tomllib.loads(text)
    if suffix in (".yaml", ".yml"):
        return yaml.safe_load(text)
    if is_json(path, text):
        return json.loads(text)
    if suffix in XML_SUFFIXES or text.lstrip().startswith("<?xml"):
        data = path.read_bytes()
        element = ET.fromstring(data)
        return plistlib.loads(data) if element.tag == "plist" else element
    return None


def strings(node: object) -> Iterator[str]:
    """Yield every string in a parsed YAML tree."""
    if isinstance(node, str):
        yield node
    elif isinstance(node, dict):
        for value in node.values():
            yield from strings(value)
    elif isinstance(node, list):
        for value in node:
            yield from strings(value)


def contrast(a: str, b: str) -> float:
    def luminance(value: str) -> float:
        channels = [int(value[i : i + 2], 16) / 255 for i in (1, 3, 5)]
        linear = [c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4 for c in channels]
        return sum(c * weight for c, weight in zip(linear, (0.2126, 0.7152, 0.0722), strict=True))

    low, high = sorted((luminance(a), luminance(b)))
    return (high + 0.05) / (low + 0.05)


class Links(HTMLParser):
    def __init__(self) -> None:
        super().__init__()
        self.links: list[str] = []
        self.images: list[str] = []
        self.ids: set[str] = set()

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        attr_map = dict(attrs)
        if elem_id := attr_map.get("id"):
            self.ids.add(elem_id)
        if tag == "a" and (href := attr_map.get("href")) is not None:
            self.links.append(href)
        if tag == "img":
            self.images.append(attr_map.get("src") or "")


@functools.cache
def links(path: Path) -> Links:
    """Return the links, images and anchors of a rendered Markdown file."""
    parser = Links()
    parser.feed(markdown.markdown(path.read_text(encoding="utf-8"), extensions=["fenced_code", "tables", "toc"]))
    parser.close()
    return parser


def fish_color_entries(text: str, *, script: bool) -> dict[str, str]:
    """Parse fish color variable assignments from fmind.theme or fmind.fish."""
    entries: dict[str, str] = {}
    for raw in text.splitlines():
        line = re.sub(r"(?:^|\s)#.*$", "", raw).strip()
        if not line:
            continue
        if script:
            if not line.startswith("set -g "):
                raise AssertionError(f"Unexpected fmind.fish line: {raw!r}")
            line = line.removeprefix("set -g ").strip()
        name, value = line.split(None, 1)
        if name in entries:
            raise AssertionError(f"Duplicate fish color variable: {name}")
        entries[name] = value
    return entries


def resolve_fmind_sha(rel_path: str, ref: str, actions_lock: dict[str, object]) -> str:
    """Resolve a fmind/.github workflow ref to its 40-char SHA directly or via actions.lock."""
    if SHA40.fullmatch(ref):
        return ref
    lock_key = f"fmind/.github@{ref}"
    workflows = actions_lock.get("workflows")
    if not isinstance(workflows, dict):
        raise AssertionError("actions.lock missing workflows map")
    wf_refs = workflows.get(rel_path)
    if not isinstance(wf_refs, list) or lock_key not in wf_refs:
        raise AssertionError(f"{rel_path}: {lock_key} not recorded in actions.lock workflows")
    dependencies = actions_lock.get("dependencies")
    if not isinstance(dependencies, dict):
        raise AssertionError("actions.lock missing dependencies map")
    entry = dependencies.get(lock_key)
    if not isinstance(entry, dict):
        raise AssertionError(f"{rel_path}: {lock_key} missing from actions.lock dependencies")
    commit = entry.get("commit")
    if not isinstance(commit, str) or not commit.startswith("sha1-"):
        raise AssertionError(f"{rel_path}: invalid actions.lock commit for {lock_key}: {commit!r}")
    sha = commit.removeprefix("sha1-")
    if not SHA40.fullmatch(sha):
        raise AssertionError(f"{rel_path}: non-SHA commit for {lock_key}: {sha!r}")
    return sha


def workflow_uses(workflow: dict[str, object]) -> Iterator[tuple[str, object]]:
    """Yield (uses, with_block) pairs from every job and step in a workflow."""
    jobs = workflow.get("jobs")
    if not isinstance(jobs, dict):
        return
    for job in jobs.values():
        if not isinstance(job, dict):
            continue
        if isinstance(uses := job.get("uses"), str):
            yield uses, job.get("with")
        steps = job.get("steps")
        if isinstance(steps, list):
            for step in steps:
                if isinstance(step, dict) and isinstance(step_uses := step.get("uses"), str):
                    yield step_uses, step.get("with")


def workflow_pins(
    rel_path: str,
    workflow: dict[str, object],
    actions_lock: dict[str, object],
) -> tuple[set[str], list[str | None]]:
    """Return resolved fmind/.github SHAs and mise version pins declared by a workflow."""
    shas: set[str] = set()
    versions: list[str | None] = []
    for uses, with_block in workflow_uses(workflow):
        if not uses.startswith("fmind/.github/"):
            continue
        target, sep, ref = uses.partition("@")
        if not sep:
            raise AssertionError(f"{rel_path}: unpinned fmind/.github ref {uses!r}")
        shas.add(resolve_fmind_sha(rel_path, ref, actions_lock))
        version_key = (
            "version"
            if target.endswith("/setup-mise")
            else "mise-version"
            if target.endswith("/mise-security.yml")
            else None
        )
        if version_key is not None:
            raw = with_block.get(version_key) if isinstance(with_block, dict) else None
            versions.append(None if raw is None else str(raw))
    return shas, versions


def file_off_palette_colors(path: Path, text: str) -> tuple[list[str], int, bool]:
    """Return (off_palette_findings, sgr_ansi_hits, has_sgr_env) for one theme file."""
    rel = path.relative_to(ROOT).as_posix()
    bad = [
        f"{rel}: #{value}"
        for value in HEX.findall(text)
        # An 8-digit value is #rrggbbaa or #aarrggbb, so either 6-digit part may hold the color.
        if not {"#" + value[:6].lower(), "#" + value[-6:].lower()} & COLORS
    ]
    if rel in BARE_HEX6_FILES:
        bad.extend(f"{rel}: {value}" for value in BARE_HEX6.findall(text) if f"#{value.lower()}" not in COLORS)
    for red, green, blue in SGR_RGB.findall(text):
        channels = (int(red), int(green), int(blue))
        value = f"#{channels[0]:02x}{channels[1]:02x}{channels[2]:02x}"
        if any(channel > 255 for channel in channels) or value not in COLORS:
            bad.append(f"{rel}: {red};{green};{blue}")
    ansi_hits = SGR_ANSI.findall(text)
    bad.extend(f"{rel}: {item}" for seq in ansi_hits for item in bad_sgr(seq))
    if path.name == ".dircolors":
        for line in text.splitlines():
            if line.strip() and not line.lstrip().startswith("#"):
                key, sgr = line.split(None, 1)
                if key not in DIRCOLORS_KEYWORDS:
                    bad.extend(f"{rel}: {item}" for item in bad_sgr(sgr))
    env_matches = SGR_ENV.findall(text)
    for var, raw in env_matches:
        for entry in raw.split(":"):
            if entry:
                sgr = entry.split("=", 1)[-1] if var != "JQ_COLORS" else entry
                bad.extend(f"{rel}: {item}" for item in bad_sgr(sgr))
    return bad, len(ansi_hits), bool(env_matches)


class DocumentationTests(unittest.TestCase):
    def test_root_markdown_files(self) -> None:
        root_md = {path.name for path in files("*.md") if path.parent == ROOT}
        self.assertEqual(root_md, ROOT_MARKDOWN_FILES)

    def test_release_versions_are_consistent(self) -> None:
        version = tomllib.loads((ROOT / "pyproject.toml").read_text(encoding="utf-8"))["project"]["version"]
        checked: set[str] = set()
        for path, text in theme_texts():
            # Extension and browser theme manifests carry the release version.
            if is_json(path, text) and isinstance(doc := json.loads(text), dict):
                value = doc.get("version")
                if isinstance(value, str) and SEMVER.fullmatch(value):
                    self.assertEqual(value, version, path)
                    checked.add(str(path.relative_to(ROOT)))
        self.assertEqual(checked, RELEASE_MANIFESTS)

    def test_tool_pins_stay_in_sync(self) -> None:
        mise_config = tomllib.loads((ROOT / "mise.toml").read_text(encoding="utf-8"))
        python_version = (ROOT / ".python-version").read_text(encoding="utf-8").strip()
        self.assertEqual(python_version, mise_config["tools"]["python"])

        wf_dir = ROOT / ".github/workflows"
        workflows = sorted((*wf_dir.glob("*.yml"), *wf_dir.glob("*.yaml")))
        self.assertTrue(workflows, "expected at least one GitHub Actions workflow")
        actions_lock = yaml.safe_load((wf_dir / "actions.lock").read_text(encoding="utf-8"))
        self.assertIsInstance(actions_lock, dict)

        fmind_pins: set[str] = set()
        expected_mise = mise_config["min_version"]
        for wf in workflows:
            rel = wf.relative_to(ROOT).as_posix()
            parsed = yaml.safe_load(wf.read_text(encoding="utf-8"))
            self.assertIsInstance(parsed, dict, rel)
            shas, versions = workflow_pins(rel, parsed, actions_lock)
            with self.subTest(workflow=rel):
                self.assertTrue(shas, "workflow must pin at least one fmind/.github ref")
                self.assertTrue(versions, "workflow must pin a mise version")
                self.assertEqual(versions, [expected_mise] * len(versions))
            fmind_pins.update(shas)
        self.assertEqual(len(fmind_pins), 1, "workflows must pin fmind/.github refs to one SHA")

    def test_workflow_pins_reject_drift(self) -> None:
        sha = "2bc17596be75d74d5db49b1453569337dc9dd7bb"
        lock: dict[str, object] = {
            "workflows": {".github/workflows/ci.yml": ["fmind/.github@v2.0.0"]},
            "dependencies": {"fmind/.github@v2.0.0": {"commit": f"sha1-{sha}"}},
        }
        wf_ok: dict[str, object] = {
            "jobs": {
                "ci": {"steps": [{"uses": "fmind/.github/actions/setup-mise@v2.0.0", "with": {"version": "2026.12.3"}}]}
            }
        }
        self.assertEqual(workflow_pins(".github/workflows/ci.yml", wf_ok, lock), ({sha}, ["2026.12.3"]))

        wf_unlocked: dict[str, object] = {
            "jobs": {"ci": {"steps": [{"uses": "fmind/.github/actions/setup-mise@v1.0.0"}]}}
        }
        with self.assertRaises(AssertionError):
            workflow_pins(".github/workflows/ci.yml", wf_unlocked, lock)

        wf_missing_ver: dict[str, object] = {
            "jobs": {"scan": {"uses": f"fmind/.github/.github/workflows/mise-security.yml@{sha}"}}
        }
        self.assertEqual(workflow_pins(".github/workflows/security.yml", wf_missing_ver, lock), ({sha}, [None]))

    def test_all_themes_and_palette_are_documented(self) -> None:
        readme = (ROOT / "README.md").read_text(encoding="utf-8")
        catalog = readme.split("\n## Available themes\n")[1].split("\n## ")[0]
        ports: list[str] = []
        for category in catalog.split("\n### ")[1:]:
            # A category lists its apps alphabetically; `#section` entries share another port's files.
            names = re.findall(r"(?m)^- \[([^\]]+)\]\(themes/[^)]+\)$", category)
            self.assertEqual(names, sorted(names, key=str.casefold), category.splitlines()[0])
            ports += re.findall(r"(?m)^- \[[^\]]+\]\(themes/([^/]+)/\)$", category)
        # Every port is listed exactly once.
        self.assertEqual(sorted(ports), [app.name for app in APPS])
        for app in APPS:
            self.assertTrue((app / "README.md").is_file(), app)
        for color in COLORS:
            self.assertIn(color.lower(), readme.lower())

    def test_design_md_commands_use_the_pinned_version(self) -> None:
        # Consumers run design.md through npx; maintainers run the version mise.toml pins.
        pin = tomllib.loads((ROOT / "mise.toml").read_text(encoding="utf-8"))["tools"]["npm:@google/design.md"]
        versions = {
            version
            for path in files("*.md")
            for version in re.findall(r"@google/design\.md@([\w.-]+)", path.read_text(encoding="utf-8"))
        }
        self.assertEqual(versions, {pin})

    def test_theme_readmes_share_one_layout(self) -> None:
        # AGENTS.md keeps a port only while its README cites the upstream format or loader.
        cited = re.compile(r"(?m)^Format: .*\]\(https://[^)\s]+\)")
        shipped_by_app: dict[str, set[str]] = {}
        for path in files("themes"):
            rel = path.relative_to(THEMES)
            shipped_by_app.setdefault(rel.parts[0], set()).add(str(Path(*rel.parts[1:])))
        for app in APPS:
            readme = (app / "README.md").read_text(encoding="utf-8")
            with self.subTest(app=app.name):
                self.assertTrue(readme.startswith("# Fmind for "))
                self.assertRegex(readme, cited)
                self.assertIn("\n## Installation\n", readme)
                # The `Files:` line links every file of the port.
                listed = re.search(r"(?m)^Files: (.*)$", readme)
                if listed is None:
                    self.fail("Missing `Files:` line")
                linked = set(re.findall(r"\]\(([^)]+)\)", listed.group(1)))
                shipped = shipped_by_app.get(app.name, set()) - {"README.md"}
                self.assertEqual(linked, shipped)

    def test_markdown_local_links_and_anchors(self) -> None:
        # Screenshot samples are rendering fixtures, not navigation.
        for path in files("*.md", ":!screenshots/samples"):
            document = links(path)
            for target in document.links + document.images:
                url = urlsplit(target)
                if url.scheme or url.netloc:
                    continue
                with self.subTest(document=str(path.relative_to(ROOT)), target=target):
                    self.assertTrue(url.path or url.fragment)
                    resolved = (path.parent / unquote(url.path)).resolve() if url.path else path
                    self.assertTrue(resolved.is_relative_to(ROOT))
                    self.assertTrue(resolved.exists())
                    # A directory link opens its README on GitHub, so its anchors come from there.
                    anchors = resolved / "README.md" if resolved.is_dir() else resolved
                    if url.fragment and anchors.suffix == ".md":
                        self.assertIn(unquote(url.fragment), links(anchors).ids)


class SharedTests(unittest.TestCase):
    def test_palette_contrast_and_preview(self) -> None:
        colors = [value.lower() for value in DESIGN["colors"].values()]
        self.assertEqual(len(colors), 20)
        self.assertEqual(len(colors), len(set(colors)))
        preview = (ROOT / "screenshots/palette.svg").read_text(encoding="utf-8").lower()
        for color in COLORS:
            self.assertIn(color, preview)
        listed = {value.lower() for value in strings(PALETTE) if re.fullmatch(r"#[0-9a-fA-F]{6}", value)}
        self.assertLessEqual(listed, COLORS)
        for color in {PALETTE["text"], PALETTE["gutter"], *PALETTE["roles"].values(), *PALETTE["ansi"].values()}:
            with self.subTest(color=color):
                self.assertGreaterEqual(contrast(color, PALETTE["ground"]), 4.5)

    def test_structured_theme_files(self) -> None:
        for path, text in theme_texts():
            with self.subTest(path=str(path.relative_to(ROOT))):
                parse(path, text)

    def test_fish_theme_twins_stay_in_sync(self) -> None:
        theme_map = fish_color_entries((THEMES / "fish/fmind.theme").read_text(encoding="utf-8"), script=False)
        script_map = fish_color_entries((THEMES / "fish/fmind.fish").read_text(encoding="utf-8"), script=True)
        self.assertEqual(script_map, theme_map)
        off_palette = [
            f"{name}: {value}"
            for name, raw in theme_map.items()
            for value in BARE_HEX6.findall(raw)
            if f"#{value.lower()}" not in COLORS
        ]
        self.assertEqual(off_palette, [])

    def test_fish_color_entries_validation(self) -> None:
        sample = "# comment\nfish_color_normal 202124 # inline\nfish_color_search_match --background=#feefc3\n"
        self.assertEqual(
            fish_color_entries(sample, script=False),
            {"fish_color_normal": "202124", "fish_color_search_match": "--background=#feefc3"},
        )
        with self.assertRaises(AssertionError):
            fish_color_entries("fish_color_normal 202124\n", script=True)
        with self.assertRaises(AssertionError):
            fish_color_entries("fish_color_normal 202124\nfish_color_normal 174ea6\n", script=False)

    def test_design_check_paths(self) -> None:
        css_text = (ROOT / "themes/css/fmind.css").read_text(encoding="utf-8")
        tw_text = (ROOT / "themes/tailwind/fmind.css").read_text(encoding="utf-8")

        with (
            mock.patch.object(design_check, "lint_design_md", autospec=True, return_value=[]),
            mock.patch.object(design_check, "run_design_md", autospec=True, side_effect=[css_text, tw_text]),
            redirect_stderr(io.StringIO()) as err,
        ):
            self.assertEqual(design_check.main([]), 0)
        self.assertEqual(err.getvalue(), "")

        with (
            mock.patch.object(
                design_check,
                "lint_design_md",
                autospec=True,
                return_value=[{"severity": "warning", "rule": "contrast", "message": "low"}],
            ),
            mock.patch.object(design_check, "run_design_md", autospec=True, side_effect=[css_text, tw_text]),
            redirect_stderr(io.StringIO()) as err,
        ):
            self.assertEqual(design_check.main([]), 1)
        self.assertIn("DESIGN.md warning [contrast]: low", err.getvalue())

        with (
            mock.patch.object(design_check, "lint_design_md", autospec=True, return_value=[]),
            mock.patch.object(
                design_check,
                "run_design_md",
                autospec=True,
                side_effect=["/* stale css */\n", tw_text],
            ),
            redirect_stderr(io.StringIO()) as err,
        ):
            self.assertEqual(design_check.main([]), 1)
        self.assertIn("themes/css/fmind.css is out of date", err.getvalue())

        with (
            mock.patch.object(design_check, "lint_design_md", autospec=True, return_value=[]),
            mock.patch.object(
                design_check,
                "run_design_md",
                autospec=True,
                side_effect=[css_text, "/* stale tailwind */\n"],
            ),
            redirect_stderr(io.StringIO()) as err,
        ):
            self.assertEqual(design_check.main([]), 1)
        self.assertIn("themes/tailwind/fmind.css is out of date", err.getvalue())

        failed = subprocess.CompletedProcess(args=["design.md", "lint"], returncode=2, stdout="", stderr="boom\n")
        with (
            mock.patch.object(design_check.subprocess, "run", autospec=True, return_value=failed),
            self.assertRaisesRegex(RuntimeError, r"failed \(exit 2\): boom"),
        ):
            design_check.run_design_md("lint")

    def test_design_lint_exit_codes(self) -> None:
        lint_ok = json.dumps({"findings": [{"severity": "info", "rule": "summary", "message": "ok"}]})
        lint_warn = json.dumps({"findings": [{"severity": "warning", "rule": "contrast", "message": "low"}]})
        lint_err = json.dumps({"findings": [{"severity": "error", "rule": "broken-ref", "message": "missing"}]})
        css_text = (ROOT / "themes/css/fmind.css").read_text(encoding="utf-8")
        tw_text = (ROOT / "themes/tailwind/fmind.css").read_text(encoding="utf-8")

        # Exit 0 with info-only findings passes; warnings are surfaced.
        ok_proc = subprocess.CompletedProcess(args=["design.md", "lint"], returncode=0, stdout=lint_ok, stderr="")
        with mock.patch.object(design_check.subprocess, "run", autospec=True, return_value=ok_proc):
            self.assertEqual(design_check.lint_design_md(), [])

        warn_proc = subprocess.CompletedProcess(args=["design.md", "lint"], returncode=0, stdout=lint_warn, stderr="")
        with mock.patch.object(design_check.subprocess, "run", autospec=True, return_value=warn_proc):
            self.assertEqual(len(design_check.lint_design_md()), 1)

        # Exit 1 with valid error findings formats cleanly and still runs export diffs.
        err_proc = subprocess.CompletedProcess(args=["design.md", "lint"], returncode=1, stdout=lint_err, stderr="")
        css_proc = subprocess.CompletedProcess(args=["design.md", "export"], returncode=0, stdout=css_text, stderr="")
        tw_proc = subprocess.CompletedProcess(args=["design.md", "export"], returncode=0, stdout=tw_text, stderr="")
        with (
            mock.patch.object(design_check.subprocess, "run", autospec=True, side_effect=[err_proc, css_proc, tw_proc]),
            redirect_stderr(io.StringIO()) as err,
        ):
            self.assertEqual(design_check.main([]), 1)
        self.assertIn("DESIGN.md error [broken-ref]: missing", err.getvalue())

        # Exit 1 with operational stderr (non-JSON stdout) preserves exit code and stderr.
        stderr_proc = subprocess.CompletedProcess(
            args=["design.md", "lint"], returncode=1, stdout="", stderr="ENOENT: missing\n"
        )
        with (
            mock.patch.object(design_check.subprocess, "run", autospec=True, return_value=stderr_proc),
            self.assertRaisesRegex(RuntimeError, r"failed \(exit 1\): ENOENT: missing"),
        ):
            design_check.lint_design_md()

        # Exit 1 with info-only or null findings fails closed rather than silently passing.
        for stdout in (lint_ok, json.dumps({"findings": None})):
            proc = subprocess.CompletedProcess(args=["design.md", "lint"], returncode=1, stdout=stdout, stderr="err\n")
            with (
                mock.patch.object(design_check.subprocess, "run", autospec=True, return_value=proc),
                self.assertRaisesRegex(RuntimeError, r"failed \(exit 1\): err"),
            ):
                design_check.lint_design_md()

    def test_design_write_paths(self) -> None:

        with TemporaryDirectory(prefix="fmind-design-") as directory:
            tmp = Path(directory)
            css_out = tmp / "css.css"
            tw_out = tmp / "tailwind.css"
            exports = ((("--format", "css-vars"), css_out), (("--format", "css-tailwind"), tw_out))
            with (
                mock.patch.object(design_check, "EXPORTS", exports),
                mock.patch.object(
                    design_check, "run_design_md", autospec=True, side_effect=["/* css */\n", "/* tw */\n"]
                ),
            ):
                self.assertEqual(design_check.main(["--write"]), 0)
            self.assertEqual(css_out.read_text(encoding="utf-8"), "/* css */\n")
            self.assertEqual(tw_out.read_text(encoding="utf-8"), "/* tw */\n")

            with (
                mock.patch.object(design_check, "EXPORTS", exports),
                mock.patch.object(
                    design_check,
                    "run_design_md",
                    autospec=True,
                    side_effect=["/* new css */\n", RuntimeError("export failed")],
                ),
                self.assertRaisesRegex(RuntimeError, "export failed"),
            ):
                design_check.main(["--write"])
            self.assertEqual(css_out.read_text(encoding="utf-8"), "/* css */\n")
            self.assertEqual(tw_out.read_text(encoding="utf-8"), "/* tw */\n")

    def test_theme_colors_are_palette_colors(self) -> None:
        # Decimal RGB, float sRGB and binary plist color encodings are not checked.
        off_palette: list[str] = []
        bare_hex_checked: set[str] = set()
        sgr_env_files: set[str] = set()
        sgr_ansi_hits = 0
        for path, text in theme_texts():
            rel = path.relative_to(ROOT).as_posix()
            if rel in BARE_HEX6_FILES:
                bare_hex_checked.add(rel)
            bad, ansi_hits, has_env = file_off_palette_colors(path, text)
            off_palette.extend(bad)
            sgr_ansi_hits += ansi_hits
            if has_env:
                sgr_env_files.add(rel)
        self.assertEqual(bare_hex_checked, BARE_HEX6_FILES)
        self.assertGreater(sgr_ansi_hits, 0)
        self.assertLessEqual({"themes/grep/fmind.sh", "themes/jq/fmind.sh"}, sgr_env_files)
        self.assertEqual(off_palette, [])

    def test_ports_do_not_share_identical_files(self) -> None:
        # An identical theme file in two ports is a variant: keep one port and add the other app to its README.
        ports: dict[str, set[str]] = {}
        for path in files("themes"):
            if path.name != "LICENSE":
                ports.setdefault(hashlib.sha256(path.read_bytes()).hexdigest(), set()).add(
                    path.relative_to(THEMES).parts[0]
                )
        self.assertEqual([sorted(shared) for shared in ports.values() if len(shared) > 1], [])

    def test_hex_colors_skip_anchors_and_references(self) -> None:
        text = "[Add the theme](#add-the-theme), [Decade](#decade-notes), issue #123, #feed, `#174EA6`, '#80fbbc04'"
        self.assertEqual(HEX.findall(text), ["174EA6", "80fbbc04"])

    def test_sgr_and_ls_colors_validation(self) -> None:
        sample = "ms=01;38;2;32;33;36;48;2;254;239;195:fn=38:2::23:78:166"
        self.assertEqual(SGR_RGB.findall(sample), [("32", "33", "36"), ("254", "239", "195"), ("23", "78", "166")])
        self.assertEqual(
            SGR_ANSI.findall(r"export LESS_TERMCAP_so=$'\e[48;2;210;227;252m\e[38;5;196m'"),
            ["48;2;210;227;252", "38;5;196"],
        )
        self.assertEqual(bad_sgr("01;04;31"), [])
        self.assertEqual(bad_sgr("01;38;2;23;78;166;48;2;254;239;195"), [])
        self.assertEqual(bad_sgr("23;78;166"), ["23;78;166"])
        self.assertEqual(bad_sgr("38;5;196"), ["38;5;196"])
        self.assertEqual(bad_sgr("01;38;2;1;2;3"), ["1;2;3"])
        self.assertEqual(
            file_off_palette_colors(ROOT / "themes/base16/fmind.yaml", 'base00: "123456"\n'),
            (["themes/base16/fmind.yaml: 123456"], 0, False),
        )
        self.assertEqual(
            file_off_palette_colors(ROOT / "themes/man-pages/fmind.sh", "export LESS_TERMCAP_mb=$'\\e[38;5;196m'\n"),
            (["themes/man-pages/fmind.sh: 38;5;196"], 1, False),
        )
        self.assertEqual(
            file_off_palette_colors(ROOT / "themes/grep/fmind.sh", "export GREP_COLORS=$'ms=38;5;196'\n"),
            (["themes/grep/fmind.sh: 38;5;196"], 0, True),
        )

    def test_artwork_manifest(self) -> None:
        artwork = ROOT / "artworks"
        manifest = json.loads((artwork / "manifest.json").read_text(encoding="utf-8"))
        self.assertTrue((artwork / "OFL.txt").is_file())
        expected_inputs = {path.name for path in artwork.iterdir() if path.suffix in {".png", ".ttf"}}
        self.assertTrue(expected_inputs)
        self.assertEqual(set(manifest["inputs"]), expected_inputs)
        for name, digest in manifest["inputs"].items():
            with self.subTest(source=name):
                self.assertEqual(hashlib.sha256((artwork / name).read_bytes()).hexdigest(), digest)
        self.assertTrue(manifest["exports"])
        manifest_assets: set[str] = set()
        for record in manifest["exports"]:
            with self.subTest(export=record["file"]):
                data = (ROOT / record["file"]).read_bytes()
                self.assertEqual(hashlib.sha256(data).hexdigest(), record["sha256"])
                self.assertEqual(len(data), record["bytes"])
                svg_path = ROOT / record["svg"]
                self.assertTrue(svg_path.is_file())
                svg_root = ET.fromstring(svg_path.read_bytes())
                self.assertTrue(svg_root.tag.endswith("svg"))
                manifest_assets.update((record["file"], record["svg"]))
        tracked_assets = {
            str(path.relative_to(ROOT)) for path in files("banners", "wallpapers") if path.name != "README.md"
        }
        self.assertEqual(tracked_assets, manifest_assets)

    def test_screenshot_capture_sources_and_helpers(self) -> None:
        for rel in (*screenshot_capture.THEME_FILES.values(), screenshot_capture.VHS_THEME):
            with self.subTest(theme=rel):
                self.assertTrue((THEMES / rel).is_file())
        self.assertEqual(screenshot_capture.chromium_revision(Path("cache/chromium-1200/chrome-linux/chrome")), 1200)
        self.assertEqual(screenshot_capture.chromium_revision(Path("cache/custom/chrome-linux/chrome")), -1)
        with TemporaryDirectory(prefix="fmind-browser-") as directory:
            tmp = Path(directory)
            real_bin = tmp / "snap"
            real_bin.write_text("#!/bin/sh\n", encoding="utf-8")
            wrapper = tmp / "chromium"
            wrapper.symlink_to(real_bin)
            # Symlink-dispatched wrappers must keep their own path, not resolve to snap.
            self.assertEqual(screenshot_capture.resolve_browser(str(wrapper)), str(wrapper.absolute()))
        with self.assertRaises(SystemExit) as exited, mock.patch("sys.stdout", new=io.StringIO()):
            screenshot_capture.main(["--help"])
        self.assertEqual(exited.exception.code, 0)
