package main

import (
	"bytes"
	"testing"
)

func TestGreet(t *testing.T) {
	buffer := bytes.Buffer{}
	Greet(&buffer, "Chris")

	got := buffer.String()
	want := "Hello, Chris"

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
//buffer implement writer interface because has method 
// write(p []byte) (n int, err error)
// here we are writing our buffer to check the output from greet function which has its
// complicated and need to drill down to the implementation 
// 