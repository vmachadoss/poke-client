package model

type Pokemon struct {
	ID      int               `json:"id"`
	Name    string            `json:"name"`
	Height  int               `json:"height"`
	Weight  int               `json:"weight"`
	Types   []PokemonTypeSlot `json:"types"`
	Stats   []StatSlot        `json:"stats"`
	Sprites Sprites           `json:"sprites"`
}

type PokemonTypeSlot struct {
	Slot int           `json:"slot"`
	Type NamedResource `json:"type"`
}

type StatSlot struct {
	BaseStat int           `json:"base_stat"`
	Stat     NamedResource `json:"stat"`
}

type NamedResource struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Sprites struct {
	FrontDefault string `json:"front_default"`
}

type PokemonList struct {
	Count   int             `json:"count"`
	Results []NamedResource `json:"results"`
}
