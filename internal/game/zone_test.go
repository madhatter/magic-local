package game

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// cardIDs returns the IDs of all cards in the zone, in order.
func cardIDs(z *Zone) []CardID {
	var ids []CardID
	for _, c := range z.Cards {
		ids = append(ids, c.ID)
	}
	return ids
}

func TestZoneKindShared(t *testing.T) {
	tests := []struct {
		kind ZoneKind
		want bool
	}{
		{ZoneLibrary, false},
		{ZoneHand, false},
		{ZoneGraveyard, false},
		{ZoneBattlefield, true},
		{ZoneStack, true},
		{ZoneExile, true},
	}

	for _, tt := range tests {
		if got := tt.kind.Shared(); got != tt.want {
			t.Errorf("ZoneKind(%d).Shared() = %v, want %v", tt.kind, got, tt.want)
		}
	}
}

func TestZoneCardsControlledBy(t *testing.T) {
	const (
		alice PlayerID = 1
		bob   PlayerID = 2
	)

	c1 := &Card{ID: 1, Owner: alice, Controller: alice}
	c2 := &Card{ID: 2, Owner: bob, Controller: bob}
	c3 := &Card{ID: 3, Owner: bob, Controller: alice} // stolen creature

	z := &Zone{Kind: ZoneBattlefield, Cards: []*Card{c1, c2, c3}}

	got := z.CardsControlledBy(alice)
	if len(got) != 2 || got[0] != c1 || got[1] != c3 {
		t.Errorf("CardsControlledBy(alice) = %v, want [c1 c3]", got)
	}

	got = z.CardsControlledBy(bob)
	if len(got) != 1 || got[0] != c2 {
		t.Errorf("CardsControlledBy(bob) = %v, want [c2]", got)
	}
}

func TestZoneCardsControlledByEmpty(t *testing.T) {
	z := &Zone{Kind: ZoneBattlefield}

	if got := z.CardsControlledBy(1); len(got) != 0 {
		t.Errorf("CardsControlledBy on empty zone = %v, want empty", got)
	}
}

func TestZoneShuffleDeterministic(t *testing.T) {
	newZone := func() *Zone {
		return &Zone{Kind: ZoneLibrary, Cards: []*Card{
			{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}, {ID: 5},
		}}
	}

	a := newZone()
	b := newZone()

	a.Shuffle(rand.New(rand.NewPCG(1, 2)))
	b.Shuffle(rand.New(rand.NewPCG(1, 2)))

	if !slices.Equal(cardIDs(a), cardIDs(b)) {
		t.Errorf("got different orderings for same seed: %v and %v", cardIDs(a), cardIDs(b))
	}
}

func TestZoneShufflePreservesCards(t *testing.T) {
	z := &Zone{Kind: ZoneLibrary, Cards: []*Card{
		{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}, {ID: 5},
	}}

	z.Shuffle(rand.New(rand.NewPCG(1, 2)))

	ids := cardIDs(z)
	slices.Sort(ids)

	if !slices.Equal(ids, []CardID{1, 2, 3, 4, 5}) {
		t.Errorf("Shuffle did not preserve card IDs, got %v, want [1 2 3 4 5]", ids)
	}
}

func TestZoneShuffleEmpty(t *testing.T) {
	z := &Zone{Kind: ZoneLibrary}

	z.Shuffle(rand.New(rand.NewPCG(1, 2)))

	if len(z.Cards) != 0 {
		t.Errorf("Shuffle on empty zone did not preserve card count, got %d, want 0", len(z.Cards))
	}
}

func TestZoneShuffleChangesOrder(t *testing.T) {
	newZone := func() *Zone {
		z := &Zone{Kind: ZoneLibrary}
		for i := 1; i <= 60; i++ {
			z.Cards = append(z.Cards, &Card{ID: CardID(i)})
		}
		return z
	}

	originalZone := newZone()
	shuffledZone := newZone()

	shuffledZone.Shuffle(rand.New(rand.NewPCG(1, 2)))

	if slices.Equal(cardIDs(originalZone), cardIDs(shuffledZone)) {
		t.Errorf("Shuffle did not change the order of cards, got %v, want different from %v", cardIDs(shuffledZone), cardIDs(originalZone))
	}
}
