package shell

import (
	"fmt"
	"os"
	"strings"
)

// restartProgram starts the program again with -renderer set to name, after
// the window is closed, waits for it, and exits with its status. The other
// arguments stay, -wgpu-lib among them; the state of the showcase does not.
// Standard input, output and error are the program's own, so the terminal sees
// one program. It returns only when the new process could not be started.
func restartProgram(name string) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("restart with %s: %w", name, err)
	}
	args := append([]string{executable}, restartArgs(os.Args[1:], name)...)
	process, err := os.StartProcess(executable, args, &os.ProcAttr{
		Env:   os.Environ(),
		Files: []*os.File{os.Stdin, os.Stdout, os.Stderr},
	})
	if err != nil {
		return fmt.Errorf("restart with %s: %w", name, err)
	}
	state, err := process.Wait()
	if err != nil {
		return fmt.Errorf("restart with %s: wait: %w", name, err)
	}
	os.Exit(state.ExitCode())
	return nil
}

// restartArgs are args with the renderer flag, in any of its forms, replaced
// by one that asks for name, last.
func restartArgs(args []string, name string) []string {
	kept := make([]string, 0, len(args)+1)
	for i := 0; i < len(args); i++ {
		flagName := strings.TrimLeft(args[i], "-")
		switch {
		case !strings.HasPrefix(args[i], "-"):
			kept = append(kept, args[i])
		case flagName == "renderer":
			i++ // its value is the next argument
		case strings.HasPrefix(flagName, "renderer="):
		default:
			kept = append(kept, args[i])
		}
	}
	return append(kept, "-renderer="+name)
}
