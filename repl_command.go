package main

import (
	"fmt"
	"os"
	"encoding/json"
	"net/http"
	"io"
)

func commandExit(_ *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return fmt.Errorf("Exit command not properly executed")
}

func commandHelp(_ *config) error {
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

func commandMap(mapConfig *config) error {
	
	res, err := http.Get(mapConfig.Next)
	if err != nil {
		return fmt.Errorf("map command response error: %v", err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("error reading io.Reader: %v", err)
	}
	// data should be []byte
	
	var loc locationArea
	err = json.Unmarshal(data, &loc)
	if err != nil {
		return fmt.Errorf("error handling unmarshal: %v", err)
	}
	mapConfig.Next = loc.NextPage
	mapConfig.Previous = loc.PrevPage
	for _, line := range loc.Locations {
		fmt.Println(line.Name)
	}
	return nil
}

func commandMapb(mapConfig *config) error {
	if mapConfig.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	res, err := http.Get(mapConfig.Previous)
	if err != nil {
		return fmt.Errorf("map command response error: %v", err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("error reading io.Reader: %v", err)
	}
	// data should be []byte
	
	var loc locationArea
	err = json.Unmarshal(data, &loc)
	if err != nil {
		return fmt.Errorf("error handling unmarshal: %v", err)
	}
	mapConfig.Next = loc.NextPage
	mapConfig.Previous = loc.PrevPage
	for _, line := range loc.Locations {
		fmt.Println(line.Name)
	}
	return nil
}