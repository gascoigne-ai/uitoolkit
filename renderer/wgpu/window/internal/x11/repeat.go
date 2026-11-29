package x11

// repeatWindow is how soon, in milliseconds, the press of a repeat follows its
// release. No hand presses a key again that soon.
const repeatWindow = 20

// repeatsRelease reports whether release and the event after it are what a
// server without detectable autorepeat sends for a repeat of a held key.
func repeatsRelease(release Key, next Event) bool {
	press, ok := next.(Key)
	return ok && press.Down && press.Keycode == release.Keycode && press.Time-release.Time < repeatWindow
}
