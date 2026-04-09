package internal

import "testing"

func TestValidStatuses(t *testing.T) {
	good := []string{"todo", "in_progress", "done"}
	for _, s := range good {
		if !validStatuses[s] {
			t.Errorf("%q should be valid", s)
		}
	}

	bad := []string{"", "cancelled", "pending", "DONE"}
	for _, s := range bad {
		if validStatuses[s] {
			t.Errorf("%q should NOT be valid", s)
		}
	}
}
