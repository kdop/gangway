#!/bin/bash
# Runs the Go tests of the folder it is started in, and prints one line as
# each test ends, with its place in the count: " 33/200 PASS TestName (0.02s)".
#
# Every other line of `go test` passes through, so the line with the coverage
# of a package stays as it is. The count is of whole tests, not of the cases
# inside one.
set -euo pipefail

total="$(go test -list '^Test' ./... | grep -c '^Test' || true)"
echo "$total tests"

go test -count=1 -cover -v ./... | awk -v total="$total" '
	# With -v each package also says PASS and its coverage on lines of their
	# own. The "ok" line of the package holds both.
	/^=== / || /^PASS$/ || /^coverage: / { next }
	/^--- (PASS|FAIL|SKIP): / {
		done++
		result = substr($2, 1, length($2) - 1)
		printf "%*d/%d %s %s %s\n", length(total), done, total, result, $3, $4
		fflush()
		next
	}
	{ print; fflush() }
'
