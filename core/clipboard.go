package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"
)

// Clipboard reads and writes the system clipboard as text.
type Clipboard interface {
	Read() (string, error)
	Write(text string) error
}

// clipboardTool is a pair of commands that read and write the clipboard.
type clipboardTool struct {
	read, write []string
}

// clipboardTools are tried in order; the first whose programs are both
// installed wins. Ebitengine has no clipboard API, so the toolkit uses
// the platform's own tools or API instead of a dependency. Windows has no
// row: its clipboard is the Win32 API (win32Clipboard).
var clipboardTools = []clipboardTool{
	{read: []string{"wl-paste", "--no-newline"}, write: []string{"wl-copy"}},
	{read: []string{"xclip", "-selection", "clipboard", "-o"}, write: []string{"xclip", "-selection", "clipboard", "-i"}},
	{read: []string{"xsel", "--clipboard", "--output"}, write: []string{"xsel", "--clipboard", "--input"}},
	{read: []string{"pbpaste"}, write: []string{"pbcopy"}},
}

const clipboardTimeout = 2 * time.Second

// MaxPasteBytes is the most text a paste takes (1 MiB). Every edit keeps an
// undo snapshot of the whole text, and a single-line field measures it by
// the glyph, so more would freeze the window.
const MaxPasteBytes = 1 << 20

var errPasteTooLarge = errors.New("the clipboard holds more than the 1 MiB a paste takes")

// SystemClipboard returns the clipboard of the platform's own tools or API:
// the Win32 API on Windows, elsewhere the first installed tool. When there
// is no tool, every call fails with an error that says what to install.
func SystemClipboard() Clipboard {
	return pickClipboard(runtime.GOOS, systemWin32(), exec.LookPath)
}

// pickClipboard chooses by one branch, as one system has a native API. A map
// from GOOS to constructor was rejected for that: its string keys are all
// known at compile time. Revisit, with a typed table, when a second system
// gets a native clipboard.
func pickClipboard(goos string, win win32API, lookPath func(string) (string, error)) Clipboard {
	if goos == "windows" {
		return win32Clipboard{api: win, sleep: time.Sleep}
	}
	for _, t := range clipboardTools {
		if _, err := lookPath(t.read[0]); err != nil {
			continue
		}
		if _, err := lookPath(t.write[0]); err != nil {
			continue
		}
		return cmdClipboard{tool: t}
	}
	return noClipboard{}
}

type cmdClipboard struct{ tool clipboardTool }

func (c cmdClipboard) Read() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), clipboardTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.tool.read[0], c.tool.read[1:]...)
	pipe, err := cmd.StdoutPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		return "", fmt.Errorf("read clipboard with %s: %w", c.tool.read[0], err)
	}
	out, readErr := io.ReadAll(io.LimitReader(pipe, MaxPasteBytes+1))
	if len(out) > MaxPasteBytes { // stop the tool instead of waiting for the rest
		cancel()
		_ = cmd.Wait()
		return "", errPasteTooLarge
	}
	if err := errors.Join(readErr, cmd.Wait()); err != nil {
		return "", fmt.Errorf("read clipboard with %s: %w", c.tool.read[0], err)
	}
	return string(out), nil
}

func (c cmdClipboard) Write(text string) error {
	ctx, cancel := context.WithTimeout(context.Background(), clipboardTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.tool.write[0], c.tool.write[1:]...)
	cmd.Stdin = strings.NewReader(text)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("write clipboard with %s: %w", c.tool.write[0], err)
	}
	return nil
}

type noClipboard struct{}

var errNoClipboard = errors.New("no clipboard tool found (install wl-clipboard or xclip)")

func (noClipboard) Read() (string, error) { return "", errNoClipboard }
func (noClipboard) Write(string) error    { return errNoClipboard }

// ReportClipboard wraps inner so that every outcome is reported: what was
// copied (isErr false), or why the clipboard is not usable, for example
// when no tool is installed (isErr true). A successful read is silent.
func ReportClipboard(inner Clipboard, report func(message string, isErr bool)) Clipboard {
	return reportClipboard{inner: inner, report: report}
}

type reportClipboard struct {
	inner  Clipboard
	report func(message string, isErr bool)
}

func (clipboard reportClipboard) Read() (string, error) {
	text, err := clipboard.inner.Read()
	if err != nil {
		clipboard.report(err.Error(), true)
	}
	return text, err
}

func (clipboard reportClipboard) Write(text string) error {
	if err := clipboard.inner.Write(text); err != nil {
		clipboard.report(err.Error(), true)
		return err
	}
	clipboard.report(fmt.Sprintf("Copied %d characters", utf8.RuneCountInString(text)), false)
	return nil
}
