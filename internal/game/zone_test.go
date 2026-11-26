package game

import "testing"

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
