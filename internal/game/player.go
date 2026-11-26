package game

// PlayerID identifies a player within a game.
type PlayerID int

// Player holds a player's private zones and life total.
type Player struct {
	ID        PlayerID
	Name      string
	Life      int
	Library   *Zone
	Hand      *Zone
	Graveyard *Zone
}

// NewPlayer creates a player with empty zones and 20 life.
func NewPlayer(id PlayerID, name string) *Player {
	return &Player{
		ID:        id,
		Name:      name,
		Life:      20,
		Library:   &Zone{Kind: ZoneLibrary},
		Hand:      &Zone{Kind: ZoneHand},
		Graveyard: &Zone{Kind: ZoneGraveyard},
	}
}
