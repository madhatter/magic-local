package game

// ZoneKind identifies a type of zone.
type ZoneKind int

const (
	ZoneLibrary ZoneKind = iota
	ZoneHand
	ZoneGraveyard
	ZoneBattlefield
	ZoneStack
	ZoneExile
)

// Shared reports whether the zone is shared by all players.
func (k ZoneKind) Shared() bool {
	return k == ZoneBattlefield || k == ZoneStack || k == ZoneExile
}

// Zone is an ordered collection of cards. Index 0 is the top.
type Zone struct {
	Kind  ZoneKind
	Cards []*Card
}

// CardsControlledBy returns all cards in the zone controlled by the given player.
func (z *Zone) CardsControlledBy(p PlayerID) []*Card {
	var result []*Card
	for _, c := range z.Cards {
		if c.Controller == p {
			result = append(result, c)
		}
	}
	return result
}
