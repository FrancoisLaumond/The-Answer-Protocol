package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"tap/internal/protocol"
)

type lookReply struct {
	Room *struct {
		Name        string            `json:"name"`
		Description string            `json:"description"`
		Exits       map[string]string `json:"exits"`
	} `json:"room"`
	Players []string `json:"players"`
	Items   []string `json:"items"`
	NPCs    []string `json:"npcs"`
}

func render(m protocol.Message) string {
	switch m.Kind {
	case protocol.KindErr:
		return sanitize(fmt.Sprintf("! %s (%s)", m.Payload, m.Code))
	case protocol.KindEvent:
		return sanitize(renderEvent(m))
	default:
		return sanitize(renderOK(m))
	}
}

func renderOK(m protocol.Message) string {
	if m.IsJSON() {
		var look lookReply
		if m.DecodeJSON(&look) == nil && look.Room != nil {
			return renderLook(look)
		}
		var out bytes.Buffer
		if json.Indent(&out, []byte(m.Payload), "", "  ") == nil {
			return out.String()
		}
	}
	if room, ok := m.KV()["room"]; ok {
		return "You are now in " + room + "."
	}
	if m.Payload == "" {
		return "ok"
	}
	return m.Payload
}

func renderLook(l lookReply) string {
	var b strings.Builder
	fmt.Fprintf(&b, "== %s ==\n%s\n", l.Room.Name, l.Room.Description)

	dirs := make([]string, 0, len(l.Room.Exits))
	for dir := range l.Room.Exits {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)

	writeList(&b, "Exits", dirs)
	writeList(&b, "Players", l.Players)
	writeList(&b, "Items", l.Items)
	writeList(&b, "NPCs", l.NPCs)
	return strings.TrimSuffix(b.String(), "\n")
}

func writeList(b *strings.Builder, label string, items []string) {
	if len(items) > 0 {
		fmt.Fprintf(b, "%s: %s\n", label, strings.Join(items, ", "))
	}
}

func renderEvent(m protocol.Message) string {
	switch m.Event {
	case protocol.EventChat:
		sender, text := m.SplitChat()
		return fmt.Sprintf("[%s] %s: %s", m.Scope, sender, text)
	case protocol.EventPresence:
		f := m.Fields()
		if len(f) == 2 && f[0] == protocol.PresenceEnter {
			return "* " + f[1] + " arrives."
		}
		if len(f) == 2 && f[0] == protocol.PresenceLeave {
			return "* " + f[1] + " leaves."
		}
	}
	return fmt.Sprintf("* [%s %s] %s", m.Scope, m.Event, m.Body)
}

func sanitize(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return -1 // -1 means "drop this character"
		}
		return r
	}, s)
}
