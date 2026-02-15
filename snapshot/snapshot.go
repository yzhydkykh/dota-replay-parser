package snapshot

type Vector3 struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
	Z float32 `json:"z"`
}

type HeroState struct {
	EntityID int     `json:"entity_id"`
	PlayerID int     `json:"player_id"`
	Name     string  `json:"name"`
	Team     string  `json:"team"`
	Level    int     `json:"level"`
	Gold     int     `json:"gold"`
	Health   float32 `json:"health"`
	Mana     float32 `json:"mana"`
	Position Vector3 `json:"position"`
}

type GameSnapshot struct {
	GameTime float32     `json:"game_time"`
	Heroes   []HeroState `json:"heroes"`
}
