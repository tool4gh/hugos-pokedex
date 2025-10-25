package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"example.com/tool4gh/pokedex/internal"
)

var apiCache *internal.Cache

func init() {
	const cacheInterval = 10 * time.Second
	apiCache = internal.NewCache(cacheInterval)
}

func getNextLocationAreas(url string) Result {
	// check if we have anything in the cache
	val, ok := apiCache.Get(url)

	if ok {
		var cachedResult Result
		err := json.Unmarshal([]byte(val), &cachedResult)
		if err != nil {
			fmt.Println("Error unmarshalling cached JSON:", err)
		}
		fmt.Println("From the cache!!")
		return cachedResult
	}

	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Error fetching location areas:", err)
	}

	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		fmt.Println("Error reading response body:", err)
	}

	apiCache.Add(url, body)

	var result Result
	err = json.Unmarshal([]byte(body), &result)
	if err != nil {
		fmt.Println("Error unmarshalling JSON:", err)
	}
	return result

}
func getFirstLocationAreas() Result {
	// check if we have anything in the cache
	initialUrl := "https://pokeapi.co/api/v2/location-area"

	val, ok := apiCache.Get(initialUrl)
	if ok {
		var cachedResult Result
		err := json.Unmarshal([]byte(val), &cachedResult)
		if err != nil {
			fmt.Println("Error unmarshalling cached JSON:", err)
		}
		fmt.Println("From the cache!!")
		return cachedResult
	}

	resp, err := http.Get(initialUrl)
	if err != nil {
		fmt.Println("Error fetching location areas:", err)
	}

	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		fmt.Println("Error reading response body:", err)
	}
	apiCache.Add(initialUrl, body)
	var result Result
	err = json.Unmarshal([]byte(body), &result)
	if err != nil {
		fmt.Println("Error unmarshalling JSON:", err)
	}
	return result

}

func getPokemonDetailsFromLocation(area string) AreaResult {
	baseUrl := "https://pokeapi.co/api/v2/location-area/"
	val, ok := apiCache.Get(fmt.Sprintf("%s, %s", baseUrl, area))
	if ok {
		var res AreaResult
		err := json.Unmarshal([]byte(val), &res)
		if err != nil {
			fmt.Println("Error unmarshalling cached JSON:", err)
		}
		return res
	}
	resp, err := http.Get(fmt.Sprintf("%s%s", baseUrl, area))
	if err != nil {
		fmt.Println("error fetching data from Api")
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		fmt.Println("error reading body from ioReader")
	}
	apiCache.Add(fmt.Sprintf("%s, %s", baseUrl, area), body)
	var res AreaResult
	err = json.Unmarshal([]byte(body), &res)
	if err != nil {
		fmt.Println("Error unmarshalling cached JSON:", err)
	}

	return res

}

func getPokemonDetails(name string) Pokemon {
	baseUrl := "https://pokeapi.co/api/v2/pokemon/" + name
	resp, err := http.Get(baseUrl)
	if err != nil {
		fmt.Println("couldn't fetch information about ", name)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("could not read io")
	}
	var pokemon Pokemon
	err = json.Unmarshal(body, &pokemon)
	if err != nil {
		fmt.Println("could not unmarshal json")
	}
	return pokemon
}

type LocationArea struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Result struct {
	Count int            `json:"count"`
	Next  string         `json:"next"`
	Prev  string         `json:"previous"`
	Items []LocationArea `json:"results"`
}

type AreaResult struct {
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}
type Pokemon struct {
	Name       string  `json:"name"`
	URL        string  `json:"url"`
	Experience int     `json:"base_experience"`
	Weight     int     `json:"weight"`
	Height     int     `json:"height"`
	Stats      []Stats `json:"stats"`
	Types      []Types `json:"types"`
}

type PokemonEncounter struct {
	Pokemon Pokemon `json:"pokemon"`
}

type Stats struct {
	BaseStat int  `json:"base_stat"`
	Effort   int  `json:"effort"`
	Stat     Stat `json:"stat"`
}

type Stat struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Types struct {
	Slot int  `json:"slot"`
	Type Stat `json:"type"`
}
type Type struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
