package server

import (
	"strings"
	"unicode"
)

func (s *Server) broadcastAll(msg string) {
	for _, c1 := range s.clients {
		c1.send(msg)
	}
}

func (s *Server) broadcastRoom(roomID string, except *Client, msg string) {
	for _, c1 := range s.clients {
		if c1.room == roomID && c1 != except {
			c1.send(msg)
		}
	}
}

func (s *Server) broadcastGroup(groupID string, except *Client, msg string) {
	for _, c1 := range s.clients {
		if c1.group == groupID && c1 != except {
			c1.send(msg)
		}
	}
}

func (s *Server) cmdChat(c *Client, args string) {
	scope, text, _ := strings.Cut(args, " ")
	scope = strings.ToUpper(strings.TrimSpace(scope))
	text = strings.TrimSpace(text)
	if scope == "" || text == "" {
		c.send("ERR 100 BAD_ARGS")
		return
	}
	if strings.ContainsFunc(text, unicode.IsControl) {
		c.send("ERR 100 BAD_CHARS")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch scope {
	case "GLOBAL":
		c.send("OK")
		s.broadcastAll("EVT GLOBAL CHAT " + c.name + " " + text)
	case "ROOM":
		c.send("OK")
		s.broadcastRoom(c.room, nil, "EVT ROOM CHAT "+c.name+" "+text)
	case "GROUP":
		if c.group == "" {
			c.send("ERR 401 NOT_IN_GROUP")
			return
		}
		c.send("OK")
		s.broadcastGroup(c.group, nil, "EVT GROUP CHAT "+c.name+" "+text)
	default:
		c.send("ERR 100 BAD_SCOPE")
	}
}
