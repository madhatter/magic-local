package game

// GameState holds the complete state of a game.
type GameState struct {
	Players      []*Player
	Battlefield  *Zone
	Stack        *Zone
	Exile        *Zone
	ActivePlayer PlayerID
	Turn         int

	nextCardID CardID
}

// NewGameState creates a game with the given players and empty shared zones.
func NewGameState(players ...*Player) *GameState {
	return &GameState{
		Players:     players,
		Battlefield: &Zone{Kind: ZoneBattlefield},
		Stack:       &Zone{Kind: ZoneStack},
		Exile:       &Zone{Kind: ZoneExile},
		Turn:        1,
	}
}

// NewCard creates a card instance with a unique ID, owned and controlled by p.
func (g *GameState) NewCard(def *CardDef, p PlayerID) *Card {
	g.nextCardID++
	return &Card{
		ID:         g.nextCardID,
		Def:        def,
		Owner:      p,
		Controller: p,
	}
}
