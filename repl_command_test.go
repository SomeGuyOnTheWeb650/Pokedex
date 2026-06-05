package main

import (
	"testing"
)

func TestCommandHelp(t *testing.T) {
	err := commandHelp()
	if err != nil {
		t.Errorf("Command 'help' should not return an error")
	}
}

