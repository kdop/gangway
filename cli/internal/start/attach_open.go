//go:build !gangwaytest

package start

// leftOpen tells whether the program stays open to the other programs of
// the user. It never does: no setting, option or variable of the
// surroundings opens it, because a command approved by mistake could set
// any of those for the next start.
func leftOpen() bool { return false }
