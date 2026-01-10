package core

type Pokemon struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Types    []PokemonType `json:"types"`
	ImgUrl   string        `json:"imgUrl"`
	Category string        `json:"category"`
	Weight   string        `json:"weight"`
}
type PokemonType struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}
