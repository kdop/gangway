//go:build gangwaytest

package wall

import "os"

// noLandlock of a build for the acceptance tests. One of them needs a host
// whose kernel has no Landlock. A program built this way must never be put
// on a host.
func noLandlock() bool { return os.Getenv("GANGWAY_TEST_NO_LANDLOCK") == "1" }
