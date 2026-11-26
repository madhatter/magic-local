package game

// CardDef holds static card data, shared by all copies of a card.
type CardDef struct {
	Name       string
	ManaCost   string // e.g. "{2}{G}{G}"
	TypeLine   string // e.g. "Creature — Elf Druid"
	OracleText string
	Power      string // string because of values like "*" or "1+*"
	Toughness  string
	Loyalty    string // starting loyalty of planeswalkers
	Defense    string // starting defense of battles
	ImagePath  string
}

// CardID uniquely identifies a card instance within a game.
type CardID int

// Card is a concrete copy of a card in a game.
type Card struct {
	ID         CardID
	Def        *CardDef
	Owner      PlayerID
	Controller PlayerID
	Tapped     bool
	FaceDown   bool
	Counters   map[string]int // e.g. "+1/+1": 2, "loyalty": 3
}
