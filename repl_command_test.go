package main

import (
	"testing"
	"github.com/SomeGuyOnTheWeb650/pokedex_bootdev_project/internal/pokeapi"
)

func TestCommandHelp(t *testing.T) {
	var cfg *config
	var cache *pokeapi.Client
	
	err := commandHelp(cfg, cache, "")
	if err != nil {
		t.Errorf("Command 'help' should not return an error")
	}
}

