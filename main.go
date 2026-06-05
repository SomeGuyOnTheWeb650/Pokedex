package main

import (
	"fmt"
	"bufio"
	"os"
)

var registry map[string]cliCommand
func init() {
	registry = make(map[string]cliCommand)

	registry = map[string]cliCommand{
			"exit": {
		name: "exit",
		description: "Exit the Pokedex",
		callback: commandExit,
	},
			"help": {
		name: "help",
		description: "Displays a help message",
		callback: commandHelp,
	},
			"map": {
		name: "map",
		description: "Displays next 20 locations",
		callback: commandMap,
	},
			"mapb": {
		name: "mapb",
		description: "Displays last 20 locations listed",
		callback: commandMapb,
	},
}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
// SCANNER IS A POINTER
	var mapConfig = config{
		Next: "https://pokeapi.co/api/v2/location-area/",
		Previous: "",
	}
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		// .Scan is making the next input available to other methods in scanner.
		// It is also blocking on input, meaning the loop will no longer update until an input HAPPENS
		data := scanner.Text()
		// data is string
		cleanData := cleanInput(data)
		// cleanData is a slice of strings
		command := cleanData[0]
		if _, ok := registry[command]; !ok {
			fmt.Println("Unknown command")
			continue
		}

		if err := registry[command].callback(&mapConfig); err != nil {
			fmt.Println(err)
		}

		

	}
}

