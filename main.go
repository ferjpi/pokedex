package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/ferjpi/pokedex_go/internal/pokecache"
)

type config struct {
	Next     string
	Previous string
	cache    *pokecache.Cache
	args     []string
	pokedex  map[string]pokeApiPokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type pokeApiResourceList struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type pokeApiLocationArea struct {
	ID                int    `json:"id"`
	Name              string `json:"name"`
	GameIndex         int    `json:"game_index"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			Url  string `json:"url"`
		}
	} `json:"pokemon_encounters"`
}

type pokeApiPokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	IsDefault      bool   `json:"is_default"`
	Order          int    `json:"order"`
	Weight         int    `json:"weight"`
	Abilities      []struct {
		IsHidden bool `json:"is_hidden"`
		Slot     int  `json:"slot"`
		Ability  struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		}
	} `json:"abilities"`
	Forms []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	}
	GameIndices []struct {
		GameIndex int `json:"game_index"`
		Version   struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		}
	} `json:"game_indices"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		}
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
}

func main() {
	pokedex := make(map[string]pokeApiPokemon)
	scanner := bufio.NewScanner(os.Stdin)
	cfg := &config{}
	cache := pokecache.NewCache(time.Minute * 5)
	cfg.cache = cache
	cfg.args = []string{}
	cfg.pokedex = pokedex

	commands := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Show this help",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Show a paginated list of 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Show the previous 20 locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "show all the pokemons in a location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "display information about a pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "display pokedex",
			callback:    commandPokedex,
		},
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		words := cleanInput(input)
		if len(words) == 0 {
			continue
		}

		commandName := words[0]

		cmd, ok := commands[commandName]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		if len(words) > 1 {
			cfg.args = words[1:]
		}

		err := cmd.callback(cfg)
		if err != nil {
			fmt.Println(err)
		}

	}
}

func cleanInput(text string) []string {
	words := strings.Fields(text)
	for i, word := range words {
		words[i] = strings.ToLower(word)
	}
	return words
}

func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage: ")
	fmt.Println("")
	fmt.Println("help: Displays a help message")
	fmt.Println("exit: Exit the Pokedex")
	fmt.Println("map: Displays next 20 locations")
	fmt.Println("mapb: Displays previous 20 locations")

	return nil
}

func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)

	return nil
}

func commandMap(cfg *config) error {
	url := "https://pokeapi.co/api/v2/location-area?limit=20&offset=0"
	if cfg.Next != "" {
		url = cfg.Next
	}

	if data, ok := cfg.cache.Get(url); ok {
		var locationAreaList pokeApiResourceList
		json.Unmarshal(data, &locationAreaList)
		cfg.Next = locationAreaList.Next
		cfg.Previous = locationAreaList.Previous
		for _, area := range locationAreaList.Results {
			fmt.Println(area.Name)
		}
		return nil
	}

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	cfg.cache.Add(url, body)

	var locationAreaList pokeApiResourceList
	err = json.Unmarshal(body, &locationAreaList)
	if err != nil {
		return err
	}

	cfg.Next = locationAreaList.Next
	cfg.Previous = locationAreaList.Previous

	for _, area := range locationAreaList.Results {
		fmt.Println(area.Name)
	}

	return nil
}

func commandMapb(cfg *config) error {
	if cfg.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	res, err := http.Get(cfg.Previous)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	var locationAreaList pokeApiResourceList
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&locationAreaList)
	if err != nil {
		return err
	}

	cfg.Next = locationAreaList.Next
	cfg.Previous = locationAreaList.Previous

	for _, area := range locationAreaList.Results {
		fmt.Println(area.Name)
	}

	return nil
}

func commandExplore(cfg *config) error {
	args := cfg.args
	if len(args) == 0 {
		return errors.New("missing location")
	}

	location := args[0]
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", location)

	res, err := http.Get(url)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s\n", location)
	defer res.Body.Close()

	var locationArea pokeApiLocationArea
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&locationArea)
	if err != nil {
		return err
	}

	for _, pokemon := range locationArea.PokemonEncounters {
		fmt.Println(pokemon.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *config) error {
	if len(cfg.args) == 0 {
		return fmt.Errorf("missing pokemon")
	}

	pokemonName := cfg.args[0]
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", pokemonName)

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	var pokemon pokeApiPokemon
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&pokemon)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	catchChance := float64(50) / float64(pokemon.BaseExperience+50)
	roll := rand.Float64()

	if roll < catchChance {
		fmt.Printf("%s was caught!\n", pokemonName)
		cfg.pokedex[pokemonName] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}

	return nil
}

func commandInspect(cfg *config) error {
	if len(cfg.args) == 0 {
		return fmt.Errorf("missing pokemon")
	}

	pokemonName := cfg.args[0]
	pokemon, ok := cfg.pokedex[pokemonName]
	if !ok {
		return fmt.Errorf("you have not caught that pokemon")
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}

	return nil
}

func commandPokedex(cfg *config) error {
	pokedex := cfg.pokedex

	if len(pokedex) == 0 {
		return fmt.Errorf("You have no pokemon in your Pokedex")
	}

	fmt.Println("Your Pokedex:")

	for pokemonName := range pokedex {
		fmt.Printf(" - %s\n", pokemonName)
	}

	return nil
}
