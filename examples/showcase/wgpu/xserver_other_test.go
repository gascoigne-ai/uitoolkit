//go:build !linux

package main

// holdServer does nothing: only an X server resets between tests.
func holdServer() (release func()) { return func() {} }
