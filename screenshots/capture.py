#!/usr/bin/env python3
"""Capture real local terminals with VHS, a clean home and synthetic fixtures.

Run from the repository root: mise run screenshots
Requires Linux, Fontconfig, Chromium, GoogleSansCode Nerd Font Mono, and the
tools pinned in screenshots/mise.toml.
"""

import argparse
import os
import shutil
import signal
import subprocess
import sys
from collections.abc import Mapping, Sequence
from contextlib import suppress
from pathlib import Path
from tempfile import NamedTemporaryFile, TemporaryDirectory

ROOT = Path(__file__).resolve().parents[1]
TOOLS: tuple[str, ...] = ("vhs", "ttyd", "ffmpeg", "bat", "fish", "nvim", "zellij")
THEME_FILES: Mapping[str, str] = {
    "nvim/colors/fmind.lua": "nvim/colors/fmind.lua",
    "fish/themes/fmind.theme": "fish/fmind.theme",
    "bat/themes/fmind.tmTheme": "bat/fmind.tmTheme",
    "zellij/themes/fmind.kdl": "zellij/fmind.kdl",
}
VHS_THEME = "vhs/fmind.tape"
OUTPUTS: tuple[str, ...] = ("zellij.png", "markdown.png")


def run(command: Sequence[str], env: Mapping[str, str], cwd: Path, timeout: int = 90) -> None:
    with subprocess.Popen(
        command,
        env=env,
        cwd=cwd,
        stdin=subprocess.DEVNULL,
        start_new_session=True,
    ) as process:
        try:
            code = process.wait(timeout=timeout)
        finally:
            with suppress(ProcessLookupError):
                os.killpg(process.pid, signal.SIGKILL)
        if code:
            raise RuntimeError(f"{command[0]} failed with exit {code}")


def chromium_revision(path: Path) -> int:
    name = path.parent.parent.name.removeprefix("chromium-")
    return int(name) if name.isdigit() else -1


def atomic_copy(source: Path, target: Path) -> None:
    target.parent.mkdir(parents=True, exist_ok=True)
    mode = target.stat().st_mode & 0o777 if target.exists() else 0o644
    with NamedTemporaryFile(dir=target.parent, prefix=f".{target.name}.", delete=False) as temp:
        temp_path = Path(temp.name)
        try:
            with source.open("rb") as src:
                shutil.copyfileobj(src, temp)
            temp.flush()
            os.fsync(temp.fileno())
            temp_path.chmod(mode)
        except BaseException:
            temp_path.unlink(missing_ok=True)
            raise
    try:
        temp_path.replace(target)
    except BaseException:
        temp_path.unlink(missing_ok=True)
        raise


def resolve_tools() -> dict[str, str]:
    """Resolve pinned screenshot binaries before switching to an isolated HOME."""
    binaries: dict[str, str] = {}
    for tool in TOOLS:
        # `screenshots/mise.toml` tools are already first on PATH via `mise exec`.
        path = shutil.which(tool)
        if path and Path(path).parent.name == "shims":
            resolved = subprocess.run(
                ["mise", "which", tool],
                cwd=ROOT / "screenshots",
                capture_output=True,
                text=True,
                encoding="utf-8",
                stdin=subprocess.DEVNULL,
                timeout=15,
                check=False,
            )
            path = resolved.stdout.strip() if resolved.returncode == 0 else None
        if not path:
            raise RuntimeError(f"Install {tool} before recording (run `mise -C screenshots install`)")
        binaries[tool] = path
    return binaries


def resolve_font() -> Path:
    """Locate the installed GoogleSansCode Nerd Font Mono face."""
    raw = subprocess.check_output(
        ["fc-match", "-f", "%{file}", "GoogleSansCode Nerd Font Mono"],
        text=True,
        encoding="utf-8",
        stdin=subprocess.DEVNULL,
        timeout=15,
    ).strip()
    font = Path(raw)
    if "GoogleSansCode" not in font.name or not font.is_file():
        raise RuntimeError("Install GoogleSansCode Nerd Font Mono before recording")
    return font


def resolve_browser(env_path: str | None = None) -> str:
    """Return an absolute Chromium executable path without dereferencing wrapper symlinks."""
    browser = env_path if env_path is not None else os.environ.get("VHS_CHROME_PATH")
    if not browser:
        browsers = sorted(
            (Path.home() / ".cache/ms-playwright").glob("chromium-*/chrome-linux*/chrome"),
            key=chromium_revision,
        )
        browser = str(browsers[-1]) if browsers else None
    if not browser or not Path(browser).is_file():
        raise RuntimeError("Set VHS_CHROME_PATH to Chromium or install Playwright Chromium before recording")
    # Preserve argv[0] for symlink-dispatched wrappers such as /snap/bin/chromium.
    return str(Path(browser).absolute())


def stage_workspace(work: Path, binaries: Mapping[str, str], font: Path, browser: str) -> dict[str, str]:
    """Populate an isolated HOME, theme files, pinned bin shims, and VHS fixtures."""
    home = work / "home"
    config = home / ".config"
    for dest, source in THEME_FILES.items():
        target = config / dest
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(ROOT / "themes" / source, target)

    fonts = home / ".local/share/fonts"
    fonts.mkdir(parents=True)
    family_prefix = font.stem.split("-", 1)[0]
    faces = sorted({font, *font.parent.glob(f"{family_prefix}*{font.suffix}")})
    copied = [face for face in faces if face.is_file()]
    if not copied:
        raise RuntimeError(f"No font files found next to {font}")
    for face in copied:
        shutil.copyfile(face, fonts / face.name)

    for source in ("editor.lua", "demo.tape"):
        shutil.copyfile(ROOT / "screenshots" / source, work / source)
    for source in (ROOT / "screenshots/samples").glob("sample.*"):
        shutil.copyfile(source, work / source.name)

    (config / "bat/config").write_text('--theme="fmind"\n--paging=never\n', encoding="utf-8")
    (work / "preview.py").write_text(
        "# Numbered preview\ncount = 42\nmessage = 'Ready'\nprint(message)\n",
        encoding="utf-8",
    )
    (work / "config.kdl").write_text(
        'theme "fmind"\npane_frames true\ndefault_shell "fish"\nshow_release_notes false\nshow_startup_tips false\n',
        encoding="utf-8",
    )
    # Suppress Zellij 0.46+'s first-run "Welcome to Zellij!" setup modal in the isolated HOME.
    zellij_data = home / ".local/share/zellij"
    zellij_data.mkdir(parents=True, exist_ok=True)
    (zellij_data / "desktop_integration.json").write_text(
        '{"flags": ["WizardDismissed", "SetupNeverShow"]}\n',
        encoding="utf-8",
    )
    (work / "shell.fish").write_text(
        """fish_config theme choose fmind
function fish_prompt
    set_color green
    printf '> '
    set_color normal
end
clear
set_color blue --bold
printf 'Theme verification\\n\\n'
set_color green
printf '✓ Readable selections\\n✓ Visible pane frames\\n✓ Google-inspired colors\\n'
set_color normal
printf '\\nSynthetic local demonstration\\n'
bat --style=numbers --color=always preview.py
""",
        encoding="utf-8",
    )
    (work / "layout.kdl").write_text(
        """layout {
    default_tab_template {
        pane size=1 borderless=true { plugin location="zellij:tab-bar"; }
        children
        pane size=2 borderless=true { plugin location="zellij:status-bar"; }
    }
    tab name="Code" focus=true {
        pane split_direction="vertical" {
            pane size="65%" focus=true name="Editor" command="nvim" { args "-u" "editor.lua" "-i" "NONE" "-n" "sample.py"; }
            pane name="Shell" command="fish" { args "--no-config" "-C" "source shell.fish"; }
        }
    }
    tab name="Review" { pane command="fish" { args "--no-config"; }; }
}
""",
        encoding="utf-8",
    )
    shutil.copyfile(ROOT / "themes" / VHS_THEME, work / "theme.tape")

    # Symlink each resolved tool into one private bin dir so /usr/bin never shadows pinned tools.
    bin_dir = work / "bin"
    bin_dir.mkdir()
    for tool, path in binaries.items():
        (bin_dir / tool).symlink_to(path)

    runtime_dir = work / "runtime"
    runtime_dir.mkdir(mode=0o700)
    return {
        "HOME": str(home),
        "XDG_CONFIG_HOME": str(config),
        "XDG_CACHE_HOME": str(home / ".cache"),
        "XDG_DATA_HOME": str(home / ".local/share"),
        "XDG_RUNTIME_DIR": str(runtime_dir),
        "ZELLIJ_SOCKET_DIR": str(work / "sockets"),
        "PATH": f"{bin_dir}:/usr/bin:/bin",
        "TERM": "xterm-256color",
        "COLORTERM": "truecolor",
        "LANG": "C.UTF-8",
        "TZ": "UTC",
        "PS1": "$ ",
        "HISTFILE": os.devnull,
        "VHS_CHROME_PATH": browser,
    }


def capture() -> None:
    """Validate fixtures and record both terminal screenshots atomically."""
    binaries = resolve_tools()
    font = resolve_font()
    browser = resolve_browser()
    with TemporaryDirectory(prefix="fmind-screenshots-") as directory:
        work = Path(directory)
        env = stage_workspace(work, binaries, font, browser)
        # Validate the isolated editor configuration before recording.
        run([binaries["nvim"], "--headless", "-u", "NONE", "-i", "NONE", "-l", "editor.lua"], env, work, 15)
        run([binaries["bat"], "cache", "--build"], env, work)
        run([binaries["vhs"], "validate", "demo.tape"], env, work, 15)
        try:
            run([binaries["vhs"], "demo.tape"], env, work)
        finally:
            # The capture has its own socket directory; never touch existing sessions.
            subprocess.run(
                [binaries["zellij"], "kill-session", "fmind-screenshot"],
                env=env,
                cwd=work,
                capture_output=True,
                stdin=subprocess.DEVNULL,
                timeout=10,
                check=False,
            )
        for name in OUTPUTS:
            if not (work / name).is_file():
                raise RuntimeError(f"VHS did not produce {name}")
        # Validate both outputs before atomically replacing either retained screenshot.
        for name in OUTPUTS:
            atomic_copy(work / name, ROOT / "screenshots" / name)
        print("Captured code with search/selection, and Markdown")


def main(argv: Sequence[str] | None = None) -> int:
    parser = argparse.ArgumentParser(
        description="Capture Fmind terminal screenshots with VHS in an isolated environment.",
        allow_abbrev=False,
        suggest_on_error=True,
    )
    parser.parse_args(argv)
    try:
        capture()
    except KeyboardInterrupt:
        return 130
    except (OSError, RuntimeError, subprocess.SubprocessError) as error:
        print(f"Screenshot capture failed: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
