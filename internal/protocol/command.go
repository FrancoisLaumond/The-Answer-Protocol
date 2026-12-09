package protocol

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// first word of a client command
type Verb string

const (
	VerbConnect   Verb = "CONNECT"
	VerbLook      Verb = "LOOK"
	VerbMove      Verb = "MOVE"
	VerbChat      Verb = "CHAT"
	VerbTake      Verb = "TAKE"
	VerbDrop      Verb = "DROP"
	VerbInventory Verb = "INVENTORY"
	VerbTalk      Verb = "TALK"
	VerbAttack    Verb = "ATTACK"
	VerbStatus    Verb = "STATUS"
	VerbQuest     Verb = "QUEST"
	VerbQuests    Verb = "QUESTS"
	VerbWho       Verb = "WHO"
	VerbGroup     Verb = "GROUP"
	VerbQuit      Verb = "QUIT"

	VerbDefend Verb = "DEFEND"
	VerbFlee   Verb = "FLEE"
)

type Scope string

// dhat and evet scopes
const (
	ScopeGlobal Scope = "GLOBAL"
	ScopeRoom   Scope = "ROOM"
	ScopeGroup  Scope = "GROUP"
)

// describes the shape of a verb's arguments
type argRule int

const (
	argNone argRule = iota
	argWord
	argText
	argScopeText
	argOptional
)

// single table to edit when the RFC says otherwise
var verbRules = map[Verb]argRule{
	VerbConnect:   argWord,
	VerbLook:      argNone,
	VerbMove:      argWord,
	VerbChat:      argScopeText,
	VerbTake:      argText,
	VerbDrop:      argText,
	VerbInventory: argNone,
	VerbTalk:      argText,
	VerbAttack:    argText,
	VerbStatus:    argNone,
	VerbQuest:     argOptional,
	VerbQuests:    argNone,
	VerbWho:       argNone,
	VerbGroup:     argOptional,
	VerbQuit:      argNone,
	VerbDefend:    argNone,
	VerbFlee:      argOptional,
}

const MaxNameLen = 16

type Command struct {
	Verb Verb
	Args []string
}

func (c Command) Arg(i int) string {
	if i < 0 || i >= len(c.Args) {
		return ""
	}
	return c.Args[i]
}

func (c Command) String() string {
	if len(c.Args) == 0 {
		return string(c.Verb)
	}
	return string(c.Verb) + " " + strings.Join(c.Args, " ")
}

func Parse(line string) (Command, error) {
	if !utf8.ValidString(line) {
		return Command{}, newErr(ErrEncoding, "line is not valid UTF-8")
	}
	if hasControlChars(line) {
		return Command{}, newErr(ErrSyntax, "control characters are not allowed")
	}
	word, rest := splitFirst(line)
	if word == "" {
		return Command{}, newErr(ErrSyntax, "empty command")
	}

	verb := Verb(strings.ToUpper(word))
	rule, known := verbRules[verb]
	if !known {
		return Command{}, newErr(ErrUnknownCommand, "unknown command "+word)
	}

	cmd := Command{Verb: verb}
	switch rule {
	case argNone:
		if rest != "" {
			return Command{}, newErr(ErrBadArgs, string(verb)+" takes no arguments")
		}
	case argWord:
		if rest == "" || strings.ContainsFunc(rest, unicode.IsSpace) {
			return Command{}, newErr(ErrBadArgs, string(verb)+" takes exactly one word")
		}
		cmd.Args = []string{rest}
	case argText:
		if rest == "" {
			return Command{}, newErr(ErrBadArgs, string(verb)+" needs an argument")
		}
		cmd.Args = []string{collapseSpaces(rest)}
	case argScopeText:
		scopeWord, text := splitFirst(rest)
		scope := Scope(strings.ToUpper(scopeWord))
		if !validScope(scope) {
			return Command{}, newErr(ErrBadArgs, "scope must be GLOBAL, ROOM or GROUP")
		}
		if text == "" {
			return Command{}, newErr(ErrBadArgs, "message is empty")
		}
		cmd.Args = []string{string(scope), text}
	case argOptional:
		if rest != "" {
			cmd.Args = []string{collapseSpaces(rest)}
		}
	}

	if verb == VerbConnect && !validName(cmd.Args[0]) {
		return Command{}, newErr(ErrBadArgs, "name must be 1-16 letters, digits, _ or -")
	}
	if verb == VerbMove {
		cmd.Args[0] = strings.ToLower(cmd.Args[0])
	}
	return cmd, nil
}

func splitFirst(s string) (head, rest string) {
	s = strings.TrimSpace(s)
	i := strings.IndexFunc(s, unicode.IsSpace)
	if i < 0 {
		return s, ""
	}
	return s[:i], strings.TrimSpace(s[i:])
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func validScope(s Scope) bool {
	return s == ScopeGlobal || s == ScopeRoom || s == ScopeGroup
}

func validName(name string) bool {
	if name == "" || utf8.RuneCountInString(name) > MaxNameLen {
		return false
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' {
			return false
		}
	}
	return true
}

func hasControlChars(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsControl(r) && r != '\t'
	})
}
