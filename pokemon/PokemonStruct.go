package pokemon

type Pokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Order          int    `json:"order"`
	Weight         int    `json:"weight"`
	//abilities                PokemonAbility
	//forms                    PokemonForm
	LocationAreaEncounters string `json:"location_area_encounters"`
	//moves                    PokemonMove
	//sprites                  PokemonSprites
	//species                  PokemonSpecies
	//stats                    PokemonStat
	//types					 PokemonType
}

/*type PokemonAbility struct {
}

type PokemonForm struct {
}

type PokemonMove struct {
}

type PokemonSprites struct {
}

type PokemonSpecies struct {
}

type PokemonStat struct {
}

type PokemonType struct {
}*/
