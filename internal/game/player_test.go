package game

import "testing"

func TestNewPlayer(t *testing.T) {
	p := NewPlayer(1, "Alice")

	if p.ID != 1 || p.Name != "Alice" {
		t.Errorf("NewPlayer() = {ID: %d, Name: %q}, want {ID: 1, Name: \"Alice\"}", p.ID, p.Name)
	}
	if p.Life != 20 {
		t.Errorf("Life = %d, want 20", p.Life)
	}

	zones := []struct {
		name string
		zone *Zone
		kind ZoneKind
	}{
		{"Library", p.Library, ZoneLibrary},
		{"Hand", p.Hand, ZoneHand},
		{"Graveyard", p.Graveyard, ZoneGraveyard},
	}
	for _, z := range zones {
		if z.zone == nil {
			t.Errorf("%s is nil", z.name)
			continue
		}
		if z.zone.Kind != z.kind {
			t.Errorf("%s.Kind = %d, want %d", z.name, z.zone.Kind, z.kind)
		}
		if len(z.zone.Cards) != 0 {
			t.Errorf("%s has %d cards, want 0", z.name, len(z.zone.Cards))
		}
	}
}
