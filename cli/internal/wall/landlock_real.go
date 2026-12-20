//go:build !gangwaytest

package wall

// noLandlock tells whether the program must act as on a host whose kernel
// has no Landlock. It never does: no setting, option or variable of the
// surroundings takes the wall away.
func noLandlock() bool { return false }
