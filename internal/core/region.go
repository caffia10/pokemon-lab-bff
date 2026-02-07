package core

type RegionSummary struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	StarterPkmIds []string `json:"starterIds"`
	PokemonIds    []string `json:"pokemons"`
	Gen           string   `json:"gen"`
	EvilTeam      string   `json:"evilTeam"`
	Professor     string   `json:"professor"`
	Locations     []string `json:"locations"`
}

type Region struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Pokemons  []Pokemon  `json:"pokemons"`
	Gen       string     `json:"gen"`
	EvilTeam  string     `json:"evilTeam"`
	Professor string     `json:"professor"`
	Locations []Location `json:"locations"`
}
