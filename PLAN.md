# magic-local Plan

Local tool to practice Magic: The Gathering (casual 60-card constructed)
against an AI opponent. Focus: reading and understanding card texts,
keeping track of the opponent's board.

## Principles

- Virtual tabletop, no full rules engine. Players (human and AI) enforce rules.
- `internal/game` stays free of HTTP and AI code.
- Hidden information is enforced in the model, not only in the UI.
- Card data and images are cached locally, so the game itself needs no
  network access. Only the AI opponent does: a remote API, or the local
  network when using a self-hosted LLM.

## Milestones

### M0: Game core
- [x] Card types (`CardDef`, `Card`, `CardID`, `PlayerID`)
- [ ] Zones (library, hand, battlefield, graveyard, exile, stack)
- [ ] Player and game state
- [ ] Shuffle, draw, mulligan (with tests)
- [ ] Move cards between zones, tap/untap, counters, life

### M1: Deck import
- [ ] Decklist parser (quantity, name, optional set/number, sideboard)
- [ ] Scryfall client (User-Agent/Accept headers, rate limiting)
- [ ] Local cache for card data and images
- [ ] CLI command `import`

### M2: Goldfishing UI
- [ ] HTTP server and htmx frontend
- [ ] Hand, battlefield, graveyard, exile views
- [ ] Card detail view with oracle text and rulings
- [ ] Action log, turn and phase tracker

### M3: Two-player table
- [ ] Second player, per-player views (hidden information)
- [ ] Opponent board overview

### M4: Claude opponent
- [ ] AI backend interface (Claude API first, local LLM later)
- [ ] Serialize the AI's view of the game state
- [ ] Actions as tools (play, tap, attack, block, pass)
- [ ] Turn loop and reasoning shown in the log
- [ ] API key configuration and cost guard

### M5: Tutor
- [ ] "Explain this card"
- [ ] "What could my opponent do right now?"
- [ ] Rules questions in context of the current board

### Later / optional
- [ ] Phase automation, mana pool, combat damage helper
- [ ] Save and load games
- [ ] Deck management in the UI

## Open questions
- Cache location (e.g. `~/.cache/magic-local` per XDG)
- AI backend and model (Claude vs. local LLM: cost, play strength, tool use support)
