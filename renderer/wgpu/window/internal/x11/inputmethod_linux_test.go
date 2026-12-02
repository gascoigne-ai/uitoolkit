//go:build linux && (amd64 || arm64)

package x11

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/gascoigne-ai/uitoolkit/renderer/wgpu/window/internal/x11test"
)

// The window used the context of an input method whose server had exited, which
// Xlib had freed: the next key press ended the process with a segmentation
// violation in Xutf8LookupString.
func TestADestroyedInputMethodIsForgotten(t *testing.T) {
	gone := &Conn{im: 7001, ic: 7002}
	other := &Conn{im: 7003, ic: 7004}
	for _, conn := range []*Conn{gone, other} {
		process.inputMethods.Store(conn.im, conn)
		t.Cleanup(func() { process.inputMethods.Delete(conn.im) })
	}

	inputMethodDestroyed(7001)

	if gone.im != 0 || gone.ic != 0 {
		t.Errorf("the window of the input method holds %d and %d, want neither", gone.im, gone.ic)
	}
	if other.im != 7003 || other.ic != 7004 {
		t.Errorf("another window lost its input method: %d and %d", other.im, other.ic)
	}
}

// ximServerVariable names an XIM server to run, such as uim-xim, which takes
// the name uim.
const ximServerVariable = "UITOOLKIT_XIM_SERVER"

// The same against a real server, which make check does not install: it is run
// by hand, alone, with the locale en_US.UTF-8 on the system,
//
//	UITOOLKIT_XIM_SERVER=uim-xim xvfb-run -a go test -count=1 -run InputMethodServer -v .
func TestTypingGoesOnAfterTheInputMethodServerExits(t *testing.T) {
	path := os.Getenv(ximServerVariable)
	if path == "" {
		t.Skip(ximServerVariable + " names no XIM server")
	}
	// Both are read when Xlib is loaded and the window is made.
	t.Setenv("LC_ALL", "en_US.UTF-8")
	t.Setenv("XMODIFIERS", "@im=uim")
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME"} {
		t.Setenv(name, t.TempDir())
	}
	server := exec.Command(path)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	exited := false
	exit := func() {
		if exited {
			return
		}
		exited = true
		if err := server.Process.Kill(); err != nil {
			t.Error(err)
		}
		// The error says it was killed.
		_ = server.Wait()
	}
	t.Cleanup(exit)
	other, err := x11test.Open()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(other.Close)
	var conn *Conn
	// The server takes a while to say it is there.
	for range 50 {
		time.Sleep(100 * time.Millisecond)
		if conn, err = Connect(); err != nil {
			t.Fatal(err)
		}
		if err := conn.Create(Spec{Title: "xim", Width: 100, Height: 100}); err != nil {
			t.Fatal(err)
		}
		if conn.ic != 0 {
			break
		}
		conn.Close()
	}
	if conn.ic == 0 {
		t.Fatal("no input context opened with the server")
	}
	t.Cleanup(conn.Close)
	_, window := conn.Handles()
	conn.Show()
	typed := func() string {
		var text string
		var events []Event
		for range 100 {
			events = conn.Events(events[:0])
			for _, event := range events {
				if key, ok := event.(Key); ok {
					text += key.Text
				}
			}
			time.Sleep(5 * time.Millisecond)
		}
		return text
	}
	press := func() {
		const keyA = 38
		other.Key(keyA, true)
		other.Key(keyA, false)
	}
	typed()
	other.Focus(window)
	typed()
	press()
	if got := typed(); got != "a" {
		t.Fatalf("with the server: typed %q, want a", got)
	}

	exit()
	typed()
	press()
	press()

	if got := typed(); got != "aa" {
		t.Errorf("after the server: typed %q, want aa", got)
	}
}
