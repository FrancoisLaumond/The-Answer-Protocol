package server

import (
	"sort"
	"strconv"
	"strings"
)

func (s *Server) leaveGroup(c *Client) {
	if c.group == "" {
		return
	}
	id := c.group
	c.group = ""
	s.broadcastGroup(id, nil, "EVT GROUP LEAVE "+c.name)

	var remaining []string
	for _, client := range s.clients {
		if client.group == id {
			remaining = append(remaining, client.name)
		}
	}
	if len(remaining) == 0 {
		delete(s.groups, id)
		return
	}
	if g := s.groups[id]; g != nil && g.Leader == c.name {
		sort.Strings(remaining)
		g.Leader = remaining[0]
	}
}

func (s *Server) cmdGroup(c *Client, args string) {
	sub, rest, _ := strings.Cut(args, " ")
	sub = strings.ToUpper(strings.TrimSpace(sub))
	target := strings.TrimSpace(rest)
	s.mu.Lock()
	defer s.mu.Unlock()
	switch sub {
	case "CREATE":
		if c.group != "" {
			c.send("ERR 402 ALREADY_IN_GROUP")
			return
		}
		s.nextGroup++
		id := "grp." + strconv.Itoa(s.nextGroup)
		s.groups[id] = &Group{ID: id, Leader: c.name, Invited: map[string]bool{}}
		c.group = id
		c.send("OK group=" + id)
		c.log.Info("group", "player", c.name, "action", "create", "group", id)

	case "INVITE":
		if c.group == "" {
			c.send("ERR 401 NOT_IN_GROUP")
			return
		}
		t := s.clients[target]
		if t == nil || t == c {
			c.send("ERR 202 PLAYER_NOT_FOUND")
			return
		}
		if t.group != "" {
			c.send("ERR 402 ALREADY_IN_GROUP")
			return
		}
		g := s.groups[c.group]
		g.Invited[target] = true
		c.send("OK")
		t.send("EVT GROUP INVITE " + g.Leader)
		c.log.Info("group", "player", c.name, "action", "invite", "target", target, "group", c.group)

	case "JOIN":
		if c.group != "" {
			c.send("ERR 402 ALREADY_IN_GROUP")
			return
		}
		leader := s.clients[target]
		if leader == nil || leader.group == "" {
			c.send("ERR 403 NOT_INVITED")
			return
		}
		g := s.groups[leader.group]
		if !g.Invited[c.name] {
			c.send("ERR 403 NOT_INVITED")
			return
		}
		delete(g.Invited, c.name)
		c.group = g.ID
		c.log.Info("group", "player", c.name, "action", "join", "group", g.ID)
		c.send("OK group=" + g.ID)
		s.broadcastGroup(g.ID, c, "EVT GROUP JOIN "+c.name)

	case "LEAVE":
		if c.group == "" {
			c.send("ERR 401 NOT_IN_GROUP")
			return
		}
		c.send("OK")
		c.log.Info("group", "player", c.name, "action", "leave", "group", c.group)
		s.leaveGroup(c)

	default:
		c.send("ERR 100 BAD_ARGS")
	}
}
