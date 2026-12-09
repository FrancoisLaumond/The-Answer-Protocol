package protocol

import (
	"encoding/json"
	"strconv"
	"strings"
)

// protocol version announced in the greeting.
const Version = 1

const (
	EventChat     = "CHAT"
	EventPresence = "PRESENCE"
	PresenceEnter = "ENTER"
	PresenceLeave = "LEAVE"
)

func Hello() string {
	return "OK hello proto=" + strconv.Itoa(Version)
}

func OK(payload string) string {
	payload = clean(payload)
	if payload == "" {
		return "OK"
	}
	return "OK " + payload
}

func OKKV(key, value string) string {
	return OK(key + "=" + value)
}

func OKJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return "OK " + string(b), nil
}

func Err(code ErrorCode, msg string) string {
	msg = clean(msg)
	if msg == "" {
		return "ERR " + string(code)
	}
	return "ERR " + string(code) + " " + msg
}

func Event(scope Scope, kind string, parts ...string) string {
	var b strings.Builder
	b.WriteString("EVT ")
	b.WriteString(string(scope))
	b.WriteByte(' ')
	b.WriteString(kind)
	for _, p := range parts {
		if p = clean(p); p != "" {
			b.WriteByte(' ')
			b.WriteString(p)
		}
	}
	return b.String()
}

func clean(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}
