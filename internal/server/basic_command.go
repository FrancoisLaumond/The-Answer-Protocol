package server

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

func (s *Server) cmdConnect(c *Client, args string) {
	name := strings.TrimSpace(args)
	if name == "" {
		c.send("ERR 100 EMPTY_NAME")
		return
	}
	if strings.ContainsAny(name, " \t") || strings.ContainsFunc(name, unicode.IsControl) {
		c.send("ERR 100 BAD_NAME")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.name != "" {
		c.send("ERR 100 ALREADY_CONNECTED")
		return
	}
	if _, ok := s.clients[name]; ok {
		c.send("ERR 201 NAME_IN_USE")
		return
	}
	c.name = name
	c.hp = maxPlayerHP
	c.combatWith = ""
	c.defending = false
	c.room = s.start
	s.clients[name] = c
	c.quests = make(map[string]*QuestState)
	c.send("OK connected")
	c.log.Info("player_connected", "player", c.name)
	s.broadcastAll("EVT STATS players=" + strconv.Itoa(len(s.clients)))
}

func (s *Server) cmdQuit(c *Client) {
	c.send("OK bye")
	c.send(quitMsg)
}

func (s *Server) removeClient(c *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.name != "" {
		c.log.Info("player_left", "player", c.name)
		delete(s.clients, c.name)
		s.leaveGroup(c)
		s.broadcastRoom(c.room, nil, "EVT ROOM PRESENCE LEAVE "+c.name)
		s.broadcastAll("EVT STATS players=" + strconv.Itoa(len(s.clients)))
	}
}

func (s *Server) cmdLook(c *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	players := make([]string, 0)
	room := s.rooms[c.room]
	roomItems := make([]string, 0, len(room.Items))
	roomItems = append(roomItems, room.Items...)
	roomNPCs := make([]string, 0, len(room.NPCs))
	roomNPCs = append(roomNPCs, room.NPCs...)
	for _, c1 := range s.clients {
		if c1.room == c.room {
			players = append(players, c1.name)
		}
	}
	sort.Strings(players)
	formatRes := lookResponse{
		Room:    s.rooms[c.room],
		Players: players,
		Items:   roomItems,
		NPCs:    roomNPCs,
	}
	res, err := json.Marshal(formatRes)
	if err != nil {
		c.send("ERR 900 INTERNAL_ERROR")
		return
	}
	c.send("OK " + string(res))
}

func (s *Server) cmdMove(c *Client, args string) {
	if c.combatWith != "" {
		c.send("ERR 409 IN_COMBAT")
		return
	}
	direction := strings.ToLower(strings.TrimSpace(args))
	s.mu.Lock()
	defer s.mu.Unlock()
	dest, ok := s.rooms[c.room].Exits[direction]
	if !ok {
		c.send("ERR 301 NO_EXIT")
		return
	}
	if _, exists := s.rooms[dest]; !exists {
		c.send("ERR 900 INTERNAL_ERROR")
		return
	}
	oldRoom := c.room
	s.broadcastRoom(c.room, c, "EVT ROOM PRESENCE LEAVE "+c.name)
	c.room = dest
	c.log.Info("move", "player", c.name, "from", oldRoom, "to", c.room)
	s.broadcastRoom(c.room, c, "EVT ROOM PRESENCE ENTER "+c.name)
	c.send("OK room=" + c.room)
}

func (s *Server) cmdWho(c *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.clients)
	c.send("OK players=" + strconv.Itoa(n))
}
