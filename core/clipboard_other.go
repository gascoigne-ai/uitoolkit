//go:build !windows

package core

import "errors"

// systemWin32 stands in where there is no Win32 API: pickClipboard uses it
// only on Windows.
func systemWin32() win32API { return noWin32{} }

type noWin32 struct{}

var errNoWin32 = errors.New("the Win32 clipboard exists only on Windows")

func (noWin32) open() error                { return errNoWin32 }
func (noWin32) close()                     {}
func (noWin32) empty() error               { return errNoWin32 }
func (noWin32) text(int) ([]uint16, error) { return nil, errNoWin32 }
func (noWin32) setText([]uint16) error     { return errNoWin32 }
