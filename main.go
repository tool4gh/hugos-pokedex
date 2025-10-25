package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func([]string) error
	config      config
}

type config struct {
	Next     string
	Previous string
}

func initCommands() map[string]cliCommand {
	var commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
			config:      config{},
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
			config:      config{},
		},
		"map": {
			name:        "map",
			description: "Gets 20 locations in the pokemon realm",
			callback:    commandMap,
			config:      config{},
		},
		"mapb": {
			name:        "mapb",
			description: "Gets previous 20 locations in the pokemon realm",
			callback:    commandMapPrev,
			config:      config{},
		},
		"explore": {
			name:        "explore",
			description: "Explore a specific location area",
			callback:    commandExplore,
			config:      config{},
		},
		"catch": {
			name:        "catch",
			description: "Catch a pokemon in a specific location area",
			callback:    commandCatch,
			config:      config{},
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect your pokedex",
			callback:    commandInspect,
			config:      config{},
		},
		"pokedex": {
			name:        "pokedex",
			description: "Prints all caught pokemon",
			callback:    printPokedex,
			config:      config{},
		},
	}
	return commands
}

var next string
var previous string
var pokedex map[string]Pokemon

func main() {
	commands := initCommands()
	scanner := bufio.NewScanner(os.Stdin)
	pokedex = make(map[string]Pokemon)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := scanner.Text()
		words := cleanInput(userInput)

		if sd, ok := commands[words[0]]; ok {
			err := sd.callback(words[1:])
			if err != nil {
				fmt.Println("Error executing command:", err)
			}
		}

		userInput = ""
	}
}

func cleanInput(text string) []string {

	textSlice := strings.Fields(text)

	return textSlice
}

func commandExit(args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)

	return nil
}

func commandExplore(args []string) error {

	if len(args) == 0 {
		fmt.Println("Please provide a location area to explore.")
		return nil
	}

	res := getPokemonDetailsFromLocation(args[0])

	for _, items := range res.PokemonEncounters {
		fmt.Println(items.Pokemon.Name)
	}
	return nil
}

func commandMap(args []string) error {
	var res Result
	if len(next) > 0 {
		res = getNextLocationAreas(next)
	} else {

		res = getFirstLocationAreas()
	}
	next = res.Next
	previous = res.Prev

	for _, loc := range res.Items {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandHelp(args []string) error {
	commands := initCommands()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for _, cmd := range commands {
		fmt.Printf("%v: %v\n", cmd.name, cmd.description)
	}

	return nil
}

func commandMapPrev(args []string) error {
	var res Result
	if len(previous) > 0 {
		res = getNextLocationAreas(previous)
	} else {
		fmt.Println("you're on the first page")
	}

	next = res.Next
	previous = res.Prev

	for _, loc := range res.Items {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandCatch(args []string) error {
	res := getPokemonDetails(args[0])
	caught := rand.Intn(res.Experience)
	fmt.Printf("Throwing a Pokeball at %s...\n", res.Name)
	if caught < (res.Experience / 2) {
		fmt.Printf("Oh no! The %s escaped!\n", res.Name)
		return nil
	}
	fmt.Printf("You caught a %s! It has %d base experience points.\n", res.Name, res.Experience)

	pokedex[res.Name] = res

	for _, dex := range pokedex {
		fmt.Printf("Pokedex Entry: %s with %d base experience points.\n", dex.Name, dex.Experience)
	}
	return nil
}

func commandInspect(args []string) error {
	pokemon, exists := pokedex[args[0]]
	if !exists {
		fmt.Printf("you have not caught %s\n", args[0])
		return nil
	}
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Weight: %v\n", pokemon.Weight)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Println("Stats:")
	for _, s := range pokemon.Stats {
		fmt.Printf(" -%s: %v\n", s.Stat.Name, s.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf(" - %s\n", t.Type.Name)
	}

	return nil
}

func printPokedex(args []string) error {
	if len(pokedex) == 0 {
		fmt.Println("your pokedex is empty")
		return nil
	}
	fmt.Println("Your Pokedex contains the following Pokemon:")
	for _, dex := range pokedex {
		fmt.Printf(" - %s\n", dex.Name)
	}
	return nil
}
