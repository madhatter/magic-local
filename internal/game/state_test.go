package game

import "testing"

func TestNewGameState(t *testing.T) {
	alice := NewPlayer(1, "Alice")
	bob := NewPlayer(2, "Bob")

	g := NewGameState(alice, bob)

	if len(g.Players) != 2 || g.Players[0] != alice || g.Players[1] != bob {
		t.Errorf("Players = %v, want [alice bob]", g.Players)
	}
	if g.Turn != 1 {
		t.Errorf("Turn = %d, want 1", g.Turn)
	}

	zones := []struct {
		name string
		zone *Zone
		kind ZoneKind
	}{
		{"Battlefield", g.Battlefield, ZoneBattlefield},
		{"Stack", g.Stack, ZoneStack},
		{"Exile", g.Exile, ZoneExile},
	}
	for _, z := range zones {
		if z.zone == nil {
			t.Errorf("%s is nil", z.name)
			continue
		}
		if z.zone.Kind != z.kind {
			t.Errorf("%s.Kind = %d, want %d", z.name, z.zone.Kind, z.kind)
		}
	}
}

func TestGameStateNewCard(t *testing.T) {
	g := NewGameState()
	def := &CardDef{Name: "Lightning Bolt"}

	c1 := g.NewCard(def, 1)
	c2 := g.NewCard(def, 2)

	if c1.ID != 1 || c2.ID != 2 {
		t.Errorf("IDs = %d, %d, want 1, 2", c1.ID, c2.ID)
	}
	if c1.Def != def || c2.Def != def {
		t.Error("cards do not share the same CardDef")
	}
	if c1.Owner != 1 || c1.Controller != 1 {
		t.Errorf("c1 Owner/Controller = %d/%d, want 1/1", c1.Owner, c1.Controller)
	}
	if c2.Owner != 2 || c2.Controller != 2 {
		t.Errorf("c2 Owner/Controller = %d/%d, want 2/2", c2.Owner, c2.Controller)
	}
}
