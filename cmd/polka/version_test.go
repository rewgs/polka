package main

import "testing"

func TestPseudoVersionCommit(t *testing.T) {
	tests := map[string]string{
		"v0.0.0-20261128201044-4752c22e1f3a":       "4752c22e1f3a",
		"v1.2.4-0.20261128201044-4752c22e1f3a":     "4752c22e1f3a",
		"v0.0.0-20261128201044-4752c22e1f3a+dirty": "4752c22e1f3a",
		"v1.2.3":                "",
		"(devel)":               "",
		"v1.2.3-rc1":            "",
		"v0.0.0-x-zzzzzzzzzzzz": "",
	}
	for in, want := range tests {
		if got := pseudoVersionCommit(in); got != want {
			t.Errorf("pseudoVersionCommit(%q) = %q, want %q", in, got, want)
		}
	}
}
