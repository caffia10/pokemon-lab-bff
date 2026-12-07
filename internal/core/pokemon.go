package core

type Pokemon struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Types     []string `json:"types"`
	ImgUrl    string   `json:"imgUrl"`
	Category  string   `json:"category"`
	Weight    string   `json:"weight"`
	IsStarter bool     `json:"isStarter"`
	// Species this one evolves into, as pokedex ids. The UI resolves them against the list.
	EvolutionIds []string `json:"evolutionIds"`
}

type PokemonFilter struct {
	Names      []string `json:"names,omitempty"`
	Types      []string `json:"types,omitempty"`
	Ids        []string `json:"ids,omitempty"`
	Categories []string `json:"categories,omitempty"`
}
