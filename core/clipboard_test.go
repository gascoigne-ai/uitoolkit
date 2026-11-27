package core

import (
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

// Windows has none of the clipboard tools, so copy and paste failed there. It
// gets the Win32 clipboard, whatever tools are installed.
func TestPickClipboardUsesFirstCompleteTool(t *testing.T) {
	have := func(names ...string) func(string) (string, error) {
		return func(name string) (string, error) {
			for _, h := range names {
				if h == name {
					return "/bin/" + name, nil
				}
			}
			return "", errors.New("not found")
		}
	}
	tests := []struct {
		name     string
		goos     string
		lookPath func(string) (string, error)
		want     string // "win32", the first word of the read command, or "" for none
	}{
		{"wayland tools", "linux", have("wl-paste", "wl-copy", "xclip"), "wl-paste"},
		{"half installed pair is skipped", "linux", have("wl-paste", "xclip"), "xclip"},
		{"xsel", "linux", have("xsel"), "xsel"},
		{"none", "linux", have(), ""},
		{"macos", "darwin", have("pbpaste", "pbcopy"), "pbpaste"},
		{"windows without tools", "windows", have(), "win32"},
		{"windows ignores an installed tool", "windows", have("xclip"), "win32"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pickClipboard(tt.goos, &fakeWin32{}, tt.lookPath)
			switch picked := got.(type) {
			case win32Clipboard:
				if tt.want != "win32" {
					t.Fatalf("got %T, want %q", got, tt.want)
				}
			case cmdClipboard:
				if picked.tool.read[0] != tt.want {
					t.Fatalf("got tool %s, want %q", picked.tool.read[0], tt.want)
				}
			case noClipboard:
				if tt.want != "" {
					_, err := got.Read()
					t.Fatalf("got %T: %v; want %q", got, err, tt.want)
				}
			default:
				t.Fatalf("got unexpected %T", got)
			}
		})
	}
}

func TestNoClipboardFailsWithAHint(t *testing.T) {
	if _, err := (noClipboard{}).Read(); err == nil {
		t.Fatal("Read must fail")
	}
	if err := (noClipboard{}).Write("x"); err == nil {
		t.Fatal("Write must fail")
	}
}

// needTools skips a test whose stand-ins for the clipboard tools are not
// installed, as on Windows.
func needTools(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		if _, err := exec.LookPath(name); err != nil {
			t.Skipf("%s unavailable: %v", name, err)
		}
	}
}

// The command clipboard pipes text through the configured programs;
// `tee` and `cat` stand in for the real tools.
func TestCmdClipboardRoundTrip(t *testing.T) {
	needTools(t, "cat", "tee")
	file := filepath.Join(t.TempDir(), "clip")
	c := cmdClipboard{tool: clipboardTool{read: []string{"cat", file}, write: []string{"tee", file}}}

	if err := c.Write("héllo\nworld"); err != nil {
		t.Fatal(err)
	}
	got, err := c.Read()
	if err != nil || got != "héllo\nworld" {
		t.Fatalf("got %q err %v", got, err)
	}
	os.Remove(file)
	if _, err := c.Read(); err == nil {
		t.Fatal("reading a failing command must return an error")
	}
}

// fakeWin32 stands in for the Win32 clipboard. It records the calls in
// order; the first busy attempts to open it fail.
type fakeWin32 struct {
	busy  int
	units []uint16

	emptyErr, textErr, setErr error

	opens, closes int
	calls         []string
	maxUnits      int
	written       []uint16
}

func (f *fakeWin32) open() error {
	f.opens++
	if f.opens <= f.busy {
		return errors.New("access is denied")
	}
	f.calls = append(f.calls, "open")
	return nil
}

func (f *fakeWin32) close() {
	f.closes++
	f.calls = append(f.calls, "close")
}

func (f *fakeWin32) empty() error {
	f.calls = append(f.calls, "empty")
	return f.emptyErr
}

func (f *fakeWin32) text(maxUnits int) ([]uint16, error) {
	f.calls = append(f.calls, "text")
	f.maxUnits = maxUnits
	return f.units, f.textErr
}

func (f *fakeWin32) setText(units []uint16) error {
	f.calls = append(f.calls, "setText")
	f.written = slices.Clone(units)
	return f.setErr
}

func fakeWin32Clipboard(api *fakeWin32) (win32Clipboard, *int) {
	sleeps := new(int)
	return win32Clipboard{api: api, sleep: func(time.Duration) { *sleeps++ }}, sleeps
}

// unitsOf is text as the clipboard holds it, with its terminating NUL.
func unitsOf(text string) []uint16 { return append(utf16.Encode([]rune(text)), 0) }

func repeatUnits(unit uint16, count int) []uint16 { return slices.Repeat([]uint16{unit}, count) }

var decodeCases = []struct {
	name    string
	units   []uint16
	want    string
	tooLong bool
}{
	{name: "empty", units: nil, want: ""},
	{name: "only the terminator", units: []uint16{0}, want: ""},
	{name: "ascii", units: unitsOf("hello"), want: "hello"},
	{name: "surrogate pair", units: []uint16{0xd83d, 0xde00, 0}, want: "\U0001F600"},
	{name: "unpaired high surrogate", units: []uint16{'a', 0xd83d, 'b', 0}, want: "a�b"},
	{name: "unpaired low surrogate", units: []uint16{'a', 0xde00, 'b', 0}, want: "a�b"},
	{name: "cut at the first NUL", units: []uint16{'a', 0, 'b', 0}, want: "a"},
	{name: "no NUL", units: []uint16{'a', 'b'}, want: "ab"},
	{name: "CRLF becomes LF and a lone CR stays", units: unitsOf("a\r\nb\rc\nd\r"), want: "a\nb\rc\nd\r"},
	{name: "a lone CR before CRLF stays", units: unitsOf("a\r\r\nb"), want: "a\r\nb"},
	{name: "exactly the limit", units: append(repeatUnits('a', MaxPasteBytes), 0), want: strings.Repeat("a", MaxPasteBytes)},
	{name: "more units than the limit", units: repeatUnits('a', MaxPasteBytes+1), tooLong: true},
	{name: "more bytes than the limit", units: repeatUnits('€', MaxPasteBytes/3+1), tooLong: true},
}

func TestDecodeClipboardText(t *testing.T) {
	for _, tt := range decodeCases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodeClipboardText(tt.units)
			if tt.tooLong {
				if err == nil || got != "" || !strings.Contains(err.Error(), "1 MiB") {
					t.Fatalf("got %d bytes, err %v; want a refusal naming 1 MiB", len(got), err)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("got %d bytes %.40q, err %v; want %d bytes %.40q", len(got), got, err, len(tt.want), tt.want)
			}
		})
	}
}

func TestEncodeClipboardText(t *testing.T) {
	tests := []struct {
		name, text string
		want       []uint16
	}{
		{"empty", "", []uint16{0}},
		{"LF becomes CRLF", "a\nb\n\nc", unitsOf("a\r\nb\r\n\r\nc")},
		{"leading LF", "\n", unitsOf("\r\n")},
		{"CRLF is not doubled", "a\r\nb", unitsOf("a\r\nb")},
		{"a lone CR stays", "a\rb", unitsOf("a\rb")},
		{"surrogate pair", "\U0001F600", []uint16{0xd83d, 0xde00, 0}},
		{"invalid UTF-8", "a\xffb", []uint16{'a', 0xfffd, 'b', 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := encodeClipboardText(tt.text)
			if err != nil || !slices.Equal(got, tt.want) {
				t.Fatalf("got %v, err %v; want %v", got, err, tt.want)
			}
		})
	}
}

func TestEncodeClipboardTextRefusesNUL(t *testing.T) {
	units, err := encodeClipboardText("a\x00b")
	if err == nil || units != nil || !strings.Contains(err.Error(), "NUL") {
		t.Fatalf("got %v, err %v; want a refusal naming NUL", units, err)
	}
}

func TestEncodedClipboardTextDecodesUnchanged(t *testing.T) {
	const text = "zażółć\ngęślą \U0001F600\n\njaźń\n"
	units, err := encodeClipboardText(text)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := decodeClipboardText(units); err != nil || got != text {
		t.Fatalf("got %q, err %v; want %q", got, err, text)
	}
}

// Another program writes the clipboard, so any units must decode safely.
func FuzzDecodeClipboardText(f *testing.F) {
	for _, tt := range decodeCases {
		if len(tt.units) > 1024 { // long seeds slow the fuzzer down
			continue
		}
		var data []byte
		for _, unit := range tt.units {
			data = binary.LittleEndian.AppendUint16(data, unit)
		}
		f.Add(data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		units := make([]uint16, len(data)/2)
		for i := range units {
			units[i] = binary.LittleEndian.Uint16(data[2*i:])
		}
		got, err := decodeClipboardText(units)
		again, errAgain := decodeClipboardText(units)
		if got != again || (err == nil) != (errAgain == nil) {
			t.Fatalf("not deterministic: %q, %v then %q, %v", got, err, again, errAgain)
		}
		if err != nil {
			if got != "" {
				t.Fatalf("a refusal returned text %q", got)
			}
			return
		}
		if !utf8.ValidString(got) || len(got) > MaxPasteBytes || strings.ContainsRune(got, 0) {
			t.Fatalf("got %d bytes %.80q; want valid UTF-8 without NUL within the limit", len(got), got)
		}
		// Only CR CR LF may leave a CRLF: its first CR is a lone one, which stays.
		text, _, _ := strings.Cut(string(utf16.Decode(units)), "\x00")
		if strings.Contains(got, "\r\n") && !strings.Contains(text, "\r\r\n") {
			t.Fatalf("%q kept a CRLF of %q", got, text)
		}
	})
}

func TestWin32ClipboardRead(t *testing.T) {
	broken := errors.New("broken")
	tests := []struct {
		name       string
		api        fakeWin32
		want       string
		wantErr    []string // parts of the error, none for success
		wantSleeps int
		wantCalls  []string
	}{
		{name: "text", api: fakeWin32{units: unitsOf("a\r\nb")}, want: "a\nb", wantCalls: []string{"open", "text", "close"}},
		{name: "no text format", wantCalls: []string{"open", "text", "close"}},
		{name: "busy then free", api: fakeWin32{busy: 3, units: unitsOf("x")}, want: "x", wantSleeps: 3, wantCalls: []string{"open", "text", "close"}},
		{name: "always busy", api: fakeWin32{busy: openTries}, wantErr: []string{"read clipboard", "in use", "access is denied"}, wantSleeps: openTries - 1},
		{name: "text fails", api: fakeWin32{textErr: broken}, wantErr: []string{"read clipboard", "broken"}, wantCalls: []string{"open", "text", "close"}},
		{name: "over the limit", api: fakeWin32{units: repeatUnits('a', MaxPasteBytes+1)}, wantErr: []string{"1 MiB"}, wantCalls: []string{"open", "text", "close"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := tt.api
			clipboard, sleeps := fakeWin32Clipboard(&api)
			got, err := clipboard.Read()
			checkError(t, err, tt.wantErr)
			if api.busy == openTries && api.opens != openTries {
				t.Fatalf("tried to open %d times, want %d", api.opens, openTries)
			}
			if got != tt.want {
				t.Fatalf("got %.40q, want %q", got, tt.want)
			}
			if *sleeps != tt.wantSleeps || !slices.Equal(api.calls, tt.wantCalls) {
				t.Fatalf("sleeps %d calls %v; want %d %v", *sleeps, api.calls, tt.wantSleeps, tt.wantCalls)
			}
		})
	}
}

func TestWin32ClipboardReadAsksForOneUnitOverTheLimit(t *testing.T) {
	api := &fakeWin32{}
	clipboard, _ := fakeWin32Clipboard(api)
	if _, err := clipboard.Read(); err != nil {
		t.Fatal(err)
	}
	if api.maxUnits != MaxPasteBytes+1 {
		t.Fatalf("asked for %d units, want %d", api.maxUnits, MaxPasteBytes+1)
	}
}

func TestWin32ClipboardWrite(t *testing.T) {
	broken := errors.New("broken")
	written := []string{"open", "empty", "setText", "close"}
	tests := []struct {
		name       string
		api        fakeWin32
		text       string
		wantErr    []string
		wantSleeps int
		wantCalls  []string
	}{
		{name: "text", text: "a\nb", wantCalls: written},
		{name: "empty fails", api: fakeWin32{emptyErr: broken}, text: "a", wantErr: []string{"write clipboard", "broken"}, wantCalls: []string{"open", "empty", "close"}},
		{name: "set fails", api: fakeWin32{setErr: broken}, text: "a", wantErr: []string{"write clipboard", "broken"}, wantCalls: written},
		{name: "NUL leaves the clipboard alone", text: "a\x00b", wantErr: []string{"write clipboard", "NUL"}},
		{name: "busy then free", api: fakeWin32{busy: 3}, text: "a", wantSleeps: 3, wantCalls: written},
		{name: "always busy", api: fakeWin32{busy: openTries}, text: "a", wantErr: []string{"write clipboard", "in use"}, wantSleeps: openTries - 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := tt.api
			clipboard, sleeps := fakeWin32Clipboard(&api)
			checkError(t, clipboard.Write(tt.text), tt.wantErr)
			if *sleeps != tt.wantSleeps || !slices.Equal(api.calls, tt.wantCalls) {
				t.Fatalf("sleeps %d calls %v; want %d %v", *sleeps, api.calls, tt.wantSleeps, tt.wantCalls)
			}
			if tt.wantErr == nil {
				want, err := encodeClipboardText(tt.text)
				if err != nil || !slices.Equal(api.written, want) {
					t.Fatalf("wrote %v, want %v (%v)", api.written, want, err)
				}
			}
		})
	}
}

// checkError fails unless err is nil with no parts, or holds all of them.
func checkError(t *testing.T, err error, parts []string) {
	t.Helper()
	if (err != nil) != (len(parts) > 0) {
		t.Fatalf("err %v, want one with %q", err, parts)
	}
	for _, part := range parts {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("err %v does not name %q", err, part)
		}
	}
}

type fakeClipboard struct {
	text string
	err  error
}

func (f *fakeClipboard) Read() (string, error) { return f.text, f.err }
func (f *fakeClipboard) Write(text string) error {
	if f.err != nil {
		return f.err
	}
	f.text = text
	return nil
}

func TestReportClipboardReportsOutcome(t *testing.T) {
	var message string
	var isErr bool
	inner := &fakeClipboard{}
	clipboard := ReportClipboard(inner, func(text string, failed bool) { message, isErr = text, failed })

	if err := clipboard.Write("żółw"); err != nil || inner.text != "żółw" || message != "Copied 4 characters" || isErr {
		t.Fatalf("write: err %v text %q message %q isErr %v", err, inner.text, message, isErr)
	}
	inner.err = errors.New("no clipboard tool found")
	if _, err := clipboard.Read(); err == nil || message != "no clipboard tool found" || !isErr {
		t.Fatalf("read failure: err %v message %q isErr %v", err, message, isErr)
	}
	if err := clipboard.Write("x"); err == nil || message != "no clipboard tool found" || !isErr {
		t.Fatalf("write failure: err %v message %q isErr %v", err, message, isErr)
	}
}

func TestReportClipboardStaysQuietOnASuccessfulRead(t *testing.T) {
	reported := false
	clipboard := ReportClipboard(&fakeClipboard{text: "pasted"}, func(string, bool) { reported = true })
	if text, err := clipboard.Read(); text != "pasted" || err != nil || reported {
		t.Fatalf("read: %q, %v, reported %v", text, err, reported)
	}
}

// A clipboard of hundreds of MB was read whole into one string and then
// into every undo snapshot. Text over MaxPasteBytes is refused with a
// message that names the limit.
func TestReadRefusesClipboardTextOverTheLimit(t *testing.T) {
	needTools(t, "cat")
	file := filepath.Join(t.TempDir(), "clip")
	if err := os.WriteFile(file, make([]byte, MaxPasteBytes+1), 0o644); err != nil {
		t.Fatal(err)
	}
	c := cmdClipboard{tool: clipboardTool{read: []string{"cat", file}, write: []string{"tee", file}}}
	text, err := c.Read()
	if err == nil || text != "" || !strings.Contains(err.Error(), "1 MiB") {
		t.Fatalf("got %d bytes, err %v; want a refusal naming 1 MiB", len(text), err)
	}
	if err := os.WriteFile(file, make([]byte, MaxPasteBytes), 0o644); err != nil {
		t.Fatal(err)
	}
	if text, err := c.Read(); err != nil || len(text) != MaxPasteBytes {
		t.Fatalf("text of exactly the limit: %d bytes, err %v", len(text), err)
	}
}
