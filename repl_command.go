package main

import (
	"fmt"
	"os"
)

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return fmt.Errorf("Exit command not properly executed")
}

func commandHelp() error {
	if len(registry) == 0 {
		return fmt.Errorf("Registry not initialized")	
	}
	
	fmt.Println("Welcome to the Pokedex!")
	fmt.Print("Usage:\n\n")
	for _, elem := range registry {
		fmt.Println(elem.name, ": ", elem.description)
	}
	return nil
}