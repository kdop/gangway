//go:build gangwaytest

package start

import "os"

// leftOpen of a build for the acceptance tests. Some of them list the
// ports the cli-tool holds, which the system shows only for a program
// that is open. A program built this way must never be put on a host.
func leftOpen() bool { return os.Getenv("GANGWAY_TEST_LEFT_OPEN") == "1" }
