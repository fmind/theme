package themeops

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	screenshotTimeout      = 90 * time.Second
	screenshotCheckTimeout = 15 * time.Second
	zellijKillTimeout      = 10 * time.Second
)

var (
	screenshotTools = []string{"vhs", "ttyd", "ffmpeg", "bat", "fish", "nvim", "zellij"}

	// ThemeFiles maps config-relative destination paths to source paths under themes/.
	ThemeFiles = map[string]string{
		"nvim/colors/fmind.lua":    "nvim/colors/fmind.lua",
		"fish/themes/fmind.theme":  "fish/fmind.theme",
		"bat/themes/fmind.tmTheme": "bat/fmind.tmTheme",
		"zellij/themes/fmind.kdl":  "zellij/fmind.kdl",
	}

	// VHSTheme is the themes/-relative path to the VHS theme tape.
	VHSTheme = "vhs/fmind.tape"

	screenshotOutputs = []string{"zellij.png", "markdown.png"}
)

// ChromiumRevision parses a Playwright chromium-<rev> directory name, returning -1 if unrecognized.
func ChromiumRevision(path string) int {
	name := filepath.Base(filepath.Dir(filepath.Dir(path)))
	num, ok := strings.CutPrefix(name, "chromium-")
	if !ok {
		return -1
	}
	rev, err := strconv.Atoi(num)
	if err != nil {
		return -1
	}
	return rev
}

// ResolveBrowser returns an absolute Chromium executable path without dereferencing wrapper symlinks.
func ResolveBrowser(envPath string) (string, error) {
	browser := envPath
	if browser == "" {
		browser = os.Getenv("VHS_CHROME_PATH")
	}
	if browser == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		matches, err := filepath.Glob(filepath.Join(home, ".cache/ms-playwright/chromium-*/chrome-linux*/chrome"))
		if err != nil {
			return "", err
		}
		if len(matches) > 0 {
			slices.SortFunc(matches, func(a, b string) int {
				return ChromiumRevision(a) - ChromiumRevision(b)
			})
			browser = matches[len(matches)-1]
		}
	}
	if browser == "" || !isRegularFile(browser) {
		return "", errors.New("set VHS_CHROME_PATH to Chromium or install Playwright Chromium before recording")
	}
	// Preserve symlinked wrapper names such as /snap/bin/chromium.
	return filepath.Abs(browser)
}

func runInProcessGroup(ctx context.Context, env []string, cwd string, args []string, timeout time.Duration) error {
	tctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(tctx, args[0], args[1:]...) //nolint:gosec // G204: callers pass pinned screenshot binaries.
	cmd.Env = env
	cmd.Dir = cwd
	cmd.Stdin = nil
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	runErr := cmd.Run()
	if cmd.Process != nil {
		// Ensure stray children in the session group are cleaned up even on normal exit.
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	if runErr != nil {
		return fmt.Errorf("%s failed: %w", filepath.Base(args[0]), runErr)
	}
	return nil
}

func resolveScreenshotTools(ctx context.Context, root string) (map[string]string, error) {
	binaries := make(map[string]string, len(screenshotTools))
	screenshotsDir := filepath.Join(root, "screenshots")
	for _, tool := range screenshotTools {
		path, err := exec.LookPath(tool)
		if err != nil {
			path = ""
		}
		if path != "" && filepath.Base(filepath.Dir(path)) == "shims" {
			args := []string{"mise", "which", tool}
			res, werr := runDesignOS(ctx, screenshotsDir, args, screenshotCheckTimeout)
			if werr != nil {
				return nil, fmt.Errorf("mise which %s failed: %w", tool, werr)
			}
			if res.ExitCode != 0 {
				detail := diagnosticLine(res.Stderr)
				return nil, fmt.Errorf("install %s before recording (run `mise -C screenshots install`): %s", tool, detail)
			}
			path = strings.TrimSpace(res.Stdout)
		}
		if path == "" {
			return nil, fmt.Errorf("install %s before recording (run `mise -C screenshots install`)", tool)
		}
		absPath, err := filepath.Abs(path)
		if err != nil {
			return nil, fmt.Errorf("resolve absolute path for %s: %w", tool, err)
		}
		binaries[tool] = absPath
	}
	return binaries, nil
}

func resolveScreenshotFont(ctx context.Context) (string, error) {
	res, err := runDesignOS(ctx, "", []string{"fc-match", "-f", "%{file}", "GoogleSansCode Nerd Font Mono"}, screenshotCheckTimeout)
	if err != nil {
		return "", fmt.Errorf("fc-match failed: %w", err)
	}
	if res.ExitCode != 0 {
		return "", formatCmdFailure("fc-match", []string{"GoogleSansCode Nerd Font Mono"}, res.ExitCode, res.Stderr, res.Stdout)
	}
	fontPath := strings.TrimSpace(res.Stdout)
	if !strings.Contains(filepath.Base(fontPath), "GoogleSansCode") || !isRegularFile(fontPath) {
		return "", errors.New("install GoogleSansCode Nerd Font Mono before recording")
	}
	return fontPath, nil
}

func stageFontsAndFixtures(root, work, home, fontPath string) error {
	fontsDir := filepath.Join(home, ".local/share/fonts")
	if err := os.MkdirAll(fontsDir, 0o750); err != nil {
		return err
	}
	ext := filepath.Ext(fontPath)
	stem := strings.TrimSuffix(filepath.Base(fontPath), ext)
	prefix, _, _ := strings.Cut(stem, "-")
	siblings, err := filepath.Glob(filepath.Join(filepath.Dir(fontPath), prefix+"*"+ext))
	if err != nil {
		return err
	}
	faces := map[string]struct{}{fontPath: {}}
	for _, s := range siblings {
		if isRegularFile(s) {
			faces[s] = struct{}{}
		}
	}
	for _, face := range slices.Sorted(maps.Keys(faces)) {
		if err := AtomicCopyFile(face, filepath.Join(fontsDir, filepath.Base(face))); err != nil {
			return err
		}
	}
	for _, name := range []string{"editor.lua", "demo.tape"} {
		if err := AtomicCopyFile(filepath.Join(root, "screenshots", name), filepath.Join(work, name)); err != nil {
			return err
		}
	}
	samples, err := filepath.Glob(filepath.Join(root, "screenshots/samples/sample.*"))
	if err != nil {
		return err
	}
	for _, sample := range samples {
		if err := AtomicCopyFile(sample, filepath.Join(work, filepath.Base(sample))); err != nil {
			return err
		}
	}
	return AtomicCopyFile(filepath.Join(root, "themes", filepath.FromSlash(VHSTheme)), filepath.Join(work, "theme.tape"))
}

func stageScreenshotWorkspace(root, work string, binaries map[string]string, fontPath, browser string) ([]string, error) {
	home := filepath.Join(work, "home")
	config := filepath.Join(home, ".config")
	for dest, src := range ThemeFiles {
		target := filepath.Join(config, filepath.FromSlash(dest))
		if err := AtomicCopyFile(filepath.Join(root, "themes", filepath.FromSlash(src)), target); err != nil {
			return nil, err
		}
	}
	if err := stageFontsAndFixtures(root, work, home, fontPath); err != nil {
		return nil, err
	}

	filesToWrite := map[string]string{
		filepath.Join(config, "bat/config"): "--theme=\"fmind\"\n--paging=never\n",
		filepath.Join(work, "preview.py"):   "# Numbered preview\ncount = 42\nmessage = 'Ready'\nprint(message)\n",
		filepath.Join(work, "config.kdl"):   "theme \"fmind\"\npane_frames true\ndefault_shell \"fish\"\nshow_release_notes false\nshow_startup_tips false\n",
		// Suppress Zellij 0.46+'s first-run setup modal in the isolated HOME.
		filepath.Join(home, ".local/share/zellij/desktop_integration.json"): "{\"flags\": [\"WizardDismissed\", \"SetupNeverShow\"]}\n",
		filepath.Join(work, "shell.fish"): `fish_config theme choose fmind
function fish_prompt
    set_color green
    printf '> '
    set_color normal
end
clear
set_color blue --bold
printf 'Theme verification\n\n'
set_color green
printf '✓ Readable selections\n✓ Visible pane frames\n✓ Google-inspired colors\n'
set_color normal
printf '\nSynthetic local demonstration\n'
bat --style=numbers --color=always preview.py
`,
		filepath.Join(work, "layout.kdl"): `layout {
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
`,
	}
	for dst, body := range filesToWrite {
		if err := AtomicWriteFile(dst, []byte(body), 0o644); err != nil {
			return nil, err
		}
	}

	binDir := filepath.Join(work, "bin")
	if err := os.MkdirAll(binDir, 0o750); err != nil {
		return nil, err
	}
	for tool, target := range binaries {
		if err := os.Symlink(target, filepath.Join(binDir, tool)); err != nil {
			return nil, err
		}
	}
	runtimeDir := filepath.Join(work, "runtime")
	if err := os.MkdirAll(runtimeDir, 0o700); err != nil {
		return nil, err
	}
	return []string{
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + config,
		"XDG_CACHE_HOME=" + filepath.Join(home, ".cache"),
		"XDG_DATA_HOME=" + filepath.Join(home, ".local/share"),
		"XDG_RUNTIME_DIR=" + runtimeDir,
		"ZELLIJ_SOCKET_DIR=" + filepath.Join(work, "sockets"),
		"PATH=" + binDir + ":/usr/bin:/bin",
		"TERM=xterm-256color",
		"COLORTERM=truecolor",
		"LANG=C.UTF-8",
		"TZ=UTC",
		"PS1=$ ",
		"HISTFILE=" + os.DevNull,
		"VHS_CHROME_PATH=" + browser,
	}, nil
}

// CaptureScreenshots validates fixtures and records both terminal screenshots atomically in an isolated environment.
func CaptureScreenshots(ctx context.Context, root string, stdout io.Writer) error {
	binaries, err := resolveScreenshotTools(ctx, root)
	if err != nil {
		return err
	}
	fontPath, err := resolveScreenshotFont(ctx)
	if err != nil {
		return err
	}
	browser, err := ResolveBrowser("")
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "fmind-screenshots-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(work) }()

	env, err := stageScreenshotWorkspace(root, work, binaries, fontPath, browser)
	if err != nil {
		return err
	}
	if err := runInProcessGroup(ctx, env, work, []string{binaries["nvim"], "--headless", "-u", "NONE", "-i", "NONE", "-l", "editor.lua"}, screenshotCheckTimeout); err != nil {
		return err
	}
	if err := runInProcessGroup(ctx, env, work, []string{binaries["bat"], "cache", "--build"}, screenshotTimeout); err != nil {
		return err
	}
	if err := runInProcessGroup(ctx, env, work, []string{binaries["vhs"], "validate", "demo.tape"}, screenshotCheckTimeout); err != nil {
		return err
	}
	defer func() {
		// Cleanup must never mask a primary VHS recording failure.
		kctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), zellijKillTimeout)
		defer cancel()
		cmd := exec.CommandContext(kctx, binaries["zellij"], "kill-session", "fmind-screenshot") //nolint:gosec // G204: pinned zellij path.
		cmd.Env = env
		cmd.Dir = work
		cmd.Stdin = nil
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		_ = cmd.Run()
	}()
	if err := runInProcessGroup(ctx, env, work, []string{binaries["vhs"], "demo.tape"}, screenshotTimeout); err != nil {
		return err
	}
	for _, name := range screenshotOutputs {
		if !isRegularFile(filepath.Join(work, name)) {
			return fmt.Errorf("VHS did not produce %s", name)
		}
	}
	for _, name := range screenshotOutputs {
		if err := AtomicCopyFile(filepath.Join(work, name), filepath.Join(root, "screenshots", name)); err != nil {
			return err
		}
	}
	_, _ = fmt.Fprintln(stdout, "Captured code with search/selection, and Markdown")
	return nil
}
