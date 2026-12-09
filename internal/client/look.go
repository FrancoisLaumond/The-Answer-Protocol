package client

import (
	"sort"

	"tap/internal/protocol"
)

type Room struct {
	Room *struct {
		ID          string            `json:"id"`
		Name        string            `json:"name"`
		Description string            `json:"description"`
		Exits       map[string]string `json:"exits"`
	} `json:"room"`
	Players []string `json:"players"`
	Items   []string `json:"items"`
	NPCs    []string `json:"npcs"`
}

func DecodeRoom(m protocol.Message) (r Room, ok bool) {
	if m.Kind != protocol.KindOK || !m.IsJSON() {
		return Room{}, false
	}
	if m.DecodeJSON(&r) != nil || r.Room == nil {
		return Room{}, false
	}
	return r, true
}

func (r Room) Name() string {
	if r.Room == nil {
		return ""
	}
	return r.Room.Name
}

func (r Room) Description() string {
	if r.Room == nil {
		return ""
	}
	return r.Room.Description
}

// sorted, maps have no order
func (r Room) Directions() []string {
	if r.Room == nil {
		return nil
	}
	dirs := make([]string, 0, len(r.Room.Exits))
	for d := range r.Room.Exits {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	return dirs
}
