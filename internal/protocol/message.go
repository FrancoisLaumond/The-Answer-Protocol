package protocol

import (
	"encoding/json"
	"errors"
	"strings"
)

type Kind int

const (
	KindOK Kind = iota
	KindErr
	KindEvent
)

type Message struct {
	Kind    Kind
	Raw     string
	Payload string
	Code    ErrorCode

	Scope Scope
	Event string
	Body  string
}

var ErrNotServerLine = errors.New("not an OK/ERR/EVT line")

func ParseServerLine(line string) (Message, error) {
	line = strings.TrimRight(line, "\r\n")
	m := Message{Raw: line}
	head, rest := splitFirst(line)

	switch head {
	case "OK":
		m.Kind = KindOK
		m.Payload = rest
	case "ERR":
		m.Kind = KindErr
		code, msg := splitFirst(rest)
		if code == "" {
			return m, ErrNotServerLine
		}
		m.Code = ErrorCode(code)
		m.Payload = msg
	case "EVT":
		m.Kind = KindEvent
		scope, afterScope := splitFirst(rest)
		kind, body := splitFirst(afterScope)
		if scope == "" || kind == "" {
			return m, ErrNotServerLine
		}
		m.Scope = Scope(scope)
		m.Event = kind
		m.Body = body
	default:
		return m, ErrNotServerLine
	}
	return m, nil
}

func (m Message) IsJSON() bool {
	p := strings.TrimSpace(m.Payload)
	return strings.HasPrefix(p, "{") || strings.HasPrefix(p, "[")
}

func (m Message) DecodeJSON(v any) error {
	return json.Unmarshal([]byte(m.Payload), v)
}

func (m Message) KV() map[string]string {
	out := map[string]string{}
	for _, tok := range strings.Fields(m.Payload) {
		if k, v, ok := strings.Cut(tok, "="); ok && k != "" {
			out[k] = v
		}
	}
	return out
}

func (m Message) Fields() []string {
	return strings.Fields(m.Body)
}

func (m Message) SplitChat() (sender, text string) {
	return splitFirst(m.Body)
}
