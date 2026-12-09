package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"time"
)

func loadWorld(path string) (*worldFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load world %s: %w", path, err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var wf worldFile
	if err := dec.Decode(&wf); err != nil {
		return nil, fmt.Errorf("load world %s: %w", path, err)
	}
	return &wf, nil
}

func validateWorld(wf *worldFile) error {
	rooms := map[string]bool{}
	items := map[string]bool{}
	npcs := map[string]bool{}
	quests := map[string]bool{}

	for _, r := range wf.Rooms {
		if rooms[r.ID] {
			return fmt.Errorf("duplicate room id %s", r.ID)
		}
		rooms[r.ID] = true
	}

	for _, i := range wf.Items {
		if items[i.ID] {
			return fmt.Errorf("duplicate item id %s", i.ID)
		}
		items[i.ID] = true
	}

	for _, n := range wf.NPCs {
		if npcs[n.ID] {
			return fmt.Errorf("duplicate NPC id %s", n.ID)
		}
		npcs[n.ID] = true
	}

	for _, q := range wf.Quests {
		if quests[q.ID] {
			return fmt.Errorf("duplicate NPC id %s", q.ID)
		}
		quests[q.ID] = true
	}

	itemRoom := map[string]string{}
	for _, r := range wf.Rooms {
		for dir, dest := range r.Exits {
			if !rooms[dest] {
				return fmt.Errorf("room %s: exit %s -> unknown room %s", r.ID, dir, dest)
			}
		}
		for _, id := range r.Items {
			if !items[id] {
				return fmt.Errorf("room %s: unknown item %s", r.ID, id)
			}
			if other, seen := itemRoom[id]; seen {
				return fmt.Errorf("item %s placed in rooms %s and %s", id, other, r.ID)
			}
			itemRoom[id] = r.ID
		}
		for _, n := range r.NPCs {
			if !npcs[n] {
				return fmt.Errorf("room %s: unknown NPC %s", r.ID, n)
			}
		}
	}
	for _, q := range wf.Quests {
		if !npcs[q.Giver] {
			return fmt.Errorf("quest %s: unknown giver %s", q.ID, q.Giver)
		}
		switch q.Type {
		case "fetch":
			if !items[q.Target] {
				return fmt.Errorf("quest %s: unknown item target %s", q.ID, q.Target)
			}
		case "defeat":
			if !npcs[q.Target] {
				return fmt.Errorf("quest %s: unknown npc target %s", q.ID, q.Target)
			}
		default:
			return fmt.Errorf("quest %s: invalid type %q", q.ID, q.Type)
		}
		if q.Count < 1 {
			return fmt.Errorf("quest %s: count must be >= 1", q.ID)
		}
	}
	if len(wf.Quests) < 2 {
		return fmt.Errorf("world needs at least 2 quests, got %d", len(wf.Quests))
	}
	if !rooms[wf.Start] {
		return fmt.Errorf("no start avoid on the config")
	}
	if len(wf.Rooms) < 8 {
		return fmt.Errorf("world needs at least 8 rooms, got %d", len(wf.Rooms))
	}
	return nil
}

func buildWorld(wf *worldFile) (map[string]*Room, map[string]*Item, map[string]*NPC, map[string]*Quest) {
	rooms := make(map[string]*Room, len(wf.Rooms))
	for _, r := range wf.Rooms {
		rooms[r.ID] = &Room{
			ID:          r.ID,
			Name:        r.Name,
			Description: r.Description,
			Exits:       maps.Clone(r.Exits),
			Items:       append([]string(nil), r.Items...),
			NPCs:        append([]string(nil), r.NPCs...),
		}
	}
	items := make(map[string]*Item, len(wf.Items))
	for _, i := range wf.Items {
		items[i.ID] = &Item{
			ID:          i.ID,
			Name:        i.Name,
			Description: i.Description,
			Obtainable:  i.Obtainable,
		}
	}
	npcs := make(map[string]*NPC, len(wf.NPCs))
	for _, n := range wf.NPCs {
		npcs[n.ID] = &NPC{
			ID:       n.ID,
			Name:     n.Name,
			Dialogue: n.Dialogue,
			HP:       n.HP,
			curHP:    n.HP,
			Hostile:  n.Hostile,
		}
	}
	quests := make(map[string]*Quest, len(wf.Quests))
	for _, q := range wf.Quests {
		quests[q.ID] = q
	}
	return rooms, items, npcs, quests
}

func NewFromFile(path string, logger *slog.Logger) (*Server, error) {
	wf, err := loadWorld(path)
	if err != nil {
		return nil, err
	}
	if err := validateWorld(wf); err != nil {
		return nil, fmt.Errorf("invalid world %s: %w", path, err)
	}
	rooms, items, npcs, quests := buildWorld(wf)
	return &Server{
		clients: make(map[string]*Client),
		rooms:   rooms,
		items:   items,
		npcs:    npcs,
		start:   wf.Start,
		quests:  quests,
		groups:  make(map[string]*Group),
		log:     logger,
		connLog: make(map[string][]time.Time),
	}, nil
}
