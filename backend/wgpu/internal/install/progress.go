package install

import "fmt"

const (
	percentStep = 10
	// unsizedStep is how many bytes pass between lines when the server gave no
	// length.
	unsizedStep = 8 << 20
)

// progressWriter counts the bytes of a download and says a line each time a
// tenth of it, or without a length 8 MiB, has passed.
type progressWriter struct {
	say func(format string, arguments ...any)
	// total is the length the server announced, or -1.
	total   int64
	written int64
	// reported is how many steps have been said.
	reported int64
}

// Write implements io.Writer; it never fails.
func (progress *progressWriter) Write(data []byte) (int, error) {
	progress.written += int64(len(data))
	for {
		step := progress.reported + 1
		if progress.total < 0 {
			if progress.written < step*unsizedStep {
				return len(data), nil
			}
			progress.say("%d MiB", step*unsizedStep>>20)
		} else {
			if step > 100/percentStep || progress.written*100 < step*percentStep*progress.total {
				return len(data), nil
			}
			progress.say("%d%% of %s", step*percentStep, megabytes(progress.total))
		}
		progress.reported = step
	}
}

func megabytes(size int64) string { return fmt.Sprintf("%.1f MB", float64(size)/1e6) }
