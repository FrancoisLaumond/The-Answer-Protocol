package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"

	"tap/internal/client"
	"tap/internal/protocol"
)

func describeRoom(r client.Room) string {
	var b strings.Builder
	fmt.Fprintf(&b, "== %s ==\n%s", r.Name(), r.Description())
	list := func(label string, items []string) {
		if len(items) > 0 {
			fmt.Fprintf(&b, "\n%s : %s", label, strings.Join(items, ", "))
		}
	}
	list("Sorties", r.Directions())
	list("Joueurs", r.Players)
	list("Objets", r.Items)
	list("Personnages", r.NPCs)
	return clean(b.String())
}

func describeOK(m protocol.Message) string {
	if m.IsJSON() {
		var out bytes.Buffer
		if json.Indent(&out, []byte(m.Payload), "", "  ") == nil {
			return clean(out.String())
		}
	}
	if room, ok := m.KV()["room"]; ok {
		return "Tu es maintenant dans " + room + "."
	}
	if m.Payload == "" {
		return "ok"
	}
	return clean(m.Payload)
}

func describeEvent(m protocol.Message) string {
	switch m.Event {
	case protocol.EventChat:
		sender, text := m.SplitChat()
		return clean(fmt.Sprintf("[%s] %s : %s", m.Scope, sender, text))
	case protocol.EventPresence:
		f := m.Fields()
		if len(f) == 2 && f[0] == protocol.PresenceEnter {
			return "* " + clean(f[1]) + " arrive."
		}
		if len(f) == 2 && f[0] == protocol.PresenceLeave {
			return "* " + clean(f[1]) + " s'en va."
		}
	}
	return clean(fmt.Sprintf("* [%s %s] %s", m.Scope, m.Event, m.Body))
}

func friendlyError(err error) string {
	if pe, ok := err.(*protocol.ProtoError); ok {
		return pe.Msg
	}
	return err.Error()
}

// drop control chars from other players
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return -1
		}
		return r
	}, s)
}
