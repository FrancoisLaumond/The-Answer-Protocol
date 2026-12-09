package protocol

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestParseValid(t *testing.T) {
	tests := []struct {
		line string
		want Command
	}{
		{"CONNECT alice", Command{VerbConnect, []string{"alice"}}},
		{"connect alice", Command{VerbConnect, []string{"alice"}}},
		{"LOOK", Command{VerbLook, nil}},
		{"  LOOK  ", Command{VerbLook, nil}},
		{"MOVE North", Command{VerbMove, []string{"north"}}},
		{"CHAT GLOBAL Hello everyone", Command{VerbChat, []string{"GLOBAL", "Hello everyone"}}},
		{"CHAT room keep   my  spaces", Command{VerbChat, []string{"ROOM", "keep   my  spaces"}}},
		{"TAKE Herbs", Command{VerbTake, []string{"Herbs"}}},
		{"TAKE rusty    sword", Command{VerbTake, []string{"rusty sword"}}},
		{"DROP item.herbs", Command{VerbDrop, []string{"item.herbs"}}},
		{"TALK village guard", Command{VerbTalk, []string{"village guard"}}},
		{"QUESTS", Command{VerbQuests, nil}},
		{"QUEST", Command{VerbQuest, nil}},
		{"QUEST accept q1", Command{VerbQuest, []string{"accept q1"}}},
		{"WHO", Command{VerbWho, nil}},
		{"QUIT", Command{VerbQuit, nil}},
	}
	for _, tt := range tests {
		got, err := Parse(tt.line)
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.line, err)
			continue
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Parse(%q) = %+v, want %+v", tt.line, got, tt.want)
		}
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		line string
		code ErrorCode
	}{
		{"", ErrSyntax},
		{"   ", ErrSyntax},
		{"DANCE", ErrUnknownCommand},
		{"LOOK around", ErrBadArgs},
		{"MOVE", ErrBadArgs},
		{"MOVE north east", ErrBadArgs},
		{"CONNECT", ErrBadArgs},
		{"CONNECT bad name", ErrBadArgs},
		{"CONNECT al!ce", ErrBadArgs},
		{"CONNECT " + strings.Repeat("a", MaxNameLen+1), ErrBadArgs},
		{"CHAT", ErrBadArgs},
		{"CHAT GLOBAL", ErrBadArgs},
		{"CHAT WORLD hi", ErrBadArgs},
		{"TAKE", ErrBadArgs},
		{"CHAT GLOBAL \x1b[2Jhacked", ErrSyntax},
		{"LOOK \xff", ErrEncoding},
	}
	for _, tt := range tests {
		_, err := Parse(tt.line)
		var pe *ProtoError
		if !errors.As(err, &pe) {
			t.Errorf("Parse(%q): want ProtoError %s, got %v", tt.line, tt.code, err)
			continue
		}
		if pe.Code != tt.code {
			t.Errorf("Parse(%q): code %s, want %s", tt.line, pe.Code, tt.code)
		}
	}
}

func TestCommandRoundTrip(t *testing.T) {
	for _, line := range []string{"CHAT GLOBAL Hello everyone", "TAKE rusty sword", "LOOK", "MOVE north"} {
		cmd, err := Parse(line)
		if err != nil {
			t.Fatal(err)
		}
		if cmd.String() != line {
			t.Errorf("String() = %q, want %q", cmd.String(), line)
		}
	}
}

func TestReplies(t *testing.T) {
	tests := []struct{ got, want string }{
		{Hello(), "OK hello proto=1"},
		{OK("connected"), "OK connected"},
		{OK(""), "OK"},
		{OKKV("room", "loc.bakery"), "OK room=loc.bakery"},
		{OKKV("taken", "item.herbs"), "OK taken=item.herbs"},
		{Err(ErrNotFound, "no such item"), "ERR NOT_FOUND no such item"},
		{Event(ScopeGlobal, EventChat, "alice", "Hello everyone"), "EVT GLOBAL CHAT alice Hello everyone"},
		{Event(ScopeRoom, EventPresence, PresenceLeave, "alice"), "EVT ROOM PRESENCE LEAVE alice"},
		// Injection attempt: the fake line must be flattened into one line.
		{Event(ScopeGlobal, EventChat, "eve", "hi\nEVT GLOBAL CHAT admin lies"), "EVT GLOBAL CHAT eve hi EVT GLOBAL CHAT admin lies"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("got %q, want %q", tt.got, tt.want)
		}
	}

	line, err := OKJSON(map[string]any{"room": []string{"alice", "bob"}, "server": 5})
	if err != nil {
		t.Fatal(err)
	}
	if line != `OK {"room":["alice","bob"],"server":5}` {
		t.Errorf("OKJSON = %q", line)
	}
}

func TestParseServerLine(t *testing.T) {
	m, err := ParseServerLine("OK hello proto=1")
	if err != nil || m.Kind != KindOK || m.KV()["proto"] != "1" {
		t.Errorf("hello: %+v %v", m, err)
	}

	m, _ = ParseServerLine(`OK { "room": ["alice", "bob"], "server": 5 }`)
	var who struct {
		Room   []string `json:"room"`
		Server int      `json:"server"`
	}
	if !m.IsJSON() || m.DecodeJSON(&who) != nil || who.Server != 5 || len(who.Room) != 2 {
		t.Errorf("WHO json: %+v", who)
	}

	m, _ = ParseServerLine("ERR NOT_FOUND no such item")
	if m.Kind != KindErr || m.Code != ErrNotFound || m.Payload != "no such item" {
		t.Errorf("err: %+v", m)
	}

	m, _ = ParseServerLine("EVT GLOBAL CHAT alice Hello   everyone")
	sender, text := m.SplitChat()
	if m.Kind != KindEvent || m.Scope != ScopeGlobal || m.Event != EventChat ||
		sender != "alice" || text != "Hello   everyone" {
		t.Errorf("chat event: %+v", m)
	}

	m, _ = ParseServerLine("EVT ROOM PRESENCE ENTER alice\r\n")
	if f := m.Fields(); m.Event != EventPresence || len(f) != 2 || f[0] != PresenceEnter || f[1] != "alice" {
		t.Errorf("presence event: %+v", m)
	}

	for _, bad := range []string{"", "HELLO", "ERR", "EVT GLOBAL"} {
		if _, err := ParseServerLine(bad); err == nil {
			t.Errorf("ParseServerLine(%q) should fail", bad)
		}
	}
}

func TestFraming(t *testing.T) {
	var buf bytes.Buffer
	for _, l := range []string{"CONNECT alice", "LOOK"} {
		if err := WriteLine(&buf, l); err != nil {
			t.Fatal(err)
		}
	}
	buf.WriteString("WHO\r\n") // a client using CRLF
	if WriteLine(&buf, "bad\nline") != ErrEmbeddedNewline {
		t.Error("WriteLine accepted an embedded newline")
	}

	r := NewLineReader(&buf)
	for _, want := range []string{"CONNECT alice", "LOOK", "WHO"} {
		got, err := r.ReadLine()
		if err != nil || got != want {
			t.Errorf("ReadLine = %q, %v; want %q", got, err, want)
		}
	}
	if _, err := r.ReadLine(); err != io.EOF {
		t.Errorf("want io.EOF, got %v", err)
	}

	long := NewLineReader(strings.NewReader(strings.Repeat("A", MaxLineBytes+10) + "\n"))
	if _, err := long.ReadLine(); !errors.Is(err, bufio.ErrTooLong) {
		t.Errorf("want ErrTooLong, got %v", err)
	}
}
