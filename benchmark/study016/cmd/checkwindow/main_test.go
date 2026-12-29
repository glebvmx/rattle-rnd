// SPDX-License-Identifier: Apache-2.0
package main

import "testing"

func TestAllocationTrap(t *testing.T) {
	output := "Breakpoint 1, runner::run ()\n::resize ::allocate; ::reallocate; ::grow; ::allocate_slowly; ::relocate;\nrunner::main ()\nBreakpoint 1, runner::run ()\nrunner::main ()\n[Inferior 1 exited normally]\n"
	if !valid([]byte(output), 6) || valid([]byte(output), 0) || valid([]byte(output+"Breakpoint 4, alloc::resize\n"), 6) {
		t.Fatal("wrong stop classification")
	}
}
