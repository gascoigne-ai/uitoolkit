package core

import (
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode/utf16"
)

// The Win32 clipboard. It builds on every platform, so its logic is tested
// anywhere; only the calls into Windows are in clipboard_windows.go.

const (
	// openTries and openWait bound the wait for a clipboard that another
	// program holds open to about 200 ms.
	openTries = 20
	openWait  = 10 * time.Millisecond
)

var (
	errClipboardBusy = errors.New("the clipboard is in use by another program")
	errClipboardNUL  = errors.New("the text holds a NUL character, which ends clipboard text on Windows")
)

// win32API is the part of the Win32 clipboard that win32Clipboard drives.
type win32API interface {
	// open makes one attempt to open the clipboard.
	open() error
	close()
	empty() error
	// text copies at most maxUnits UTF-16 units of the clipboard's text, the
	// terminating NUL included. It is nil when the clipboard holds no text.
	text(maxUnits int) ([]uint16, error)
	// setText hands units, which end in NUL, to the clipboard.
	setText(units []uint16) error
}

// win32Clipboard is the Clipboard over the Win32 API. The clipboard is open
// only within one Read or Write.
type win32Clipboard struct {
	api   win32API
	sleep func(time.Duration)
}

// Read returns the clipboard's text, "" when it holds something else.
func (c win32Clipboard) Read() (string, error) {
	var units []uint16
	err := c.whileOpen(func() (err error) {
		units, err = c.api.text(MaxPasteBytes + 1) // one over shows text over the limit
		return err
	})
	if err != nil {
		return "", fmt.Errorf("read clipboard: %w", err)
	}
	return decodeClipboardText(units)
}

// Write replaces what the clipboard holds with text. Text it refuses leaves
// the clipboard as it was.
func (c win32Clipboard) Write(text string) error {
	units, err := encodeClipboardText(text)
	if err == nil {
		err = c.whileOpen(func() error {
			if err := c.api.empty(); err != nil {
				return err
			}
			return c.api.setText(units)
		})
	}
	if err != nil {
		return fmt.Errorf("write clipboard: %w", err)
	}
	return nil
}

// whileOpen runs use with the clipboard open. Windows ties an open clipboard
// to a thread, so the goroutine stays on one until it is closed.
func (c win32Clipboard) whileOpen(use func() error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := c.open(); err != nil {
		return err
	}
	defer c.api.close()
	return use()
}

// open retries while another program holds the clipboard.
func (c win32Clipboard) open() error {
	err := c.api.open()
	for try := 1; err != nil && try < openTries; try++ {
		c.sleep(openWait)
		err = c.api.open()
	}
	if err != nil {
		return fmt.Errorf("%w (%w)", errClipboardBusy, err)
	}
	return nil
}

// decodeClipboardText turns CF_UNICODETEXT units, which another program
// wrote, into text of at most MaxPasteBytes: it ends at the first NUL, an
// unpaired surrogate becomes U+FFFD and CRLF becomes LF. A CR that is not
// part of a CRLF stays. The limit holds for the units too, before anything
// that large is allocated, so it counts the CRs of CRLF there.
func decodeClipboardText(units []uint16) (string, error) {
	if end := slices.Index(units, 0); end >= 0 {
		units = units[:end]
	}
	if len(units) > MaxPasteBytes { // a unit is at least one byte of UTF-8
		return "", errPasteTooLarge
	}
	text := strings.ReplaceAll(string(utf16.Decode(units)), "\r\n", "\n")
	if len(text) > MaxPasteBytes {
		return "", errPasteTooLarge
	}
	return text, nil
}

// encodeClipboardText turns text into NUL-terminated CF_UNICODETEXT units.
// Lines end in CRLF, as Windows programs expect, and invalid UTF-8 becomes
// U+FFFD. Text with a NUL is an error: the clipboard would cut it there.
func encodeClipboardText(text string) ([]uint16, error) {
	if strings.ContainsRune(text, 0) {
		return nil, errClipboardNUL
	}
	// Through LF first, so that a CRLF is not doubled.
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n")
	return append(utf16.Encode([]rune(text)), 0), nil
}
