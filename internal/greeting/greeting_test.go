package greeting

import "testing"

func TestMessage(t *testing.T) {
	expect := "Hello World"
	result := Message()

	if expect != result {
		t.Errorf("got %q, want %q", result, expect)
	}
}
