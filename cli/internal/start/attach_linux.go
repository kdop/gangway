package start

import (
	"fmt"

	"golang.org/x/sys/unix"
)

// closeToOtherPrograms makes the kernel refuse every other program of the
// same user that tries to attach to this one as a debugger, or to write
// into its memory. A command the cli-tool starts is not closed with it:
// the kernel lifts the mark when a new program is loaded.
func closeToOtherPrograms() error {
	if err := unix.Prctl(unix.PR_SET_DUMPABLE, 0, 0, 0, 0); err != nil {
		return fmt.Errorf("cannot close gangway to a debugger: %w. A command could then take over the gate, so it does not start", err)
	}
	return nil
}

// closedToOtherPrograms tells whether the mark is set.
func closedToOtherPrograms() (bool, error) {
	v, err := unix.PrctlRetInt(unix.PR_GET_DUMPABLE, 0, 0, 0, 0)
	return v == 0, err
}
