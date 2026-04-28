package main

import "testing"

func TestGreater(t *testing.T) {
	if greater("World") != "Hello, World!" {
		t.Errorf("greater(\"World\") = %s; want \"Hello, World!\"", greater("World"))
	}
}
