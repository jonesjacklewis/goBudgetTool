package utils

import "testing"

func TestGetMessageString(t *testing.T) {
	expect := "Hello World"
	result := GetMessageString()

	if expect != result {
		t.Errorf("Expected %s, got %s\n", expect, result)
	}
}
