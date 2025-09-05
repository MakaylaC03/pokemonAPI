package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/PokemonAPI/pokemon"
)

func main() {
	fmt.Println("Welcome to PokeAPI")

	response, err := http.Get("http://pokeapi.co/api/v2/pokemon/ditto/")

	if err != nil {
		fmt.Print(err.Error())
		os.Exit(1)
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		log.Fatal(err)
	}

	var info pokemon.Pokemon
	json.Unmarshal(responseData, &info)

	fmt.Println(info.Name)
	fmt.Println(info.ID)
	fmt.Println(info.Order)
	fmt.Println(info.LocationAreaEncounters)
	fmt.Println(info.Weight)

}
