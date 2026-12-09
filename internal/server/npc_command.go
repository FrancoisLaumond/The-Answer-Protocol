package server

import (
	"strings"
)

func (s *Server) cmdTalk(c *Client, args string) {
	query := strings.TrimSpace(args)
	s.mu.Lock()
	defer s.mu.Unlock()
	room := s.rooms[c.room]
	i := s.findNPC(room.NPCs, query)
	if i == -1 {
		c.send("ERR 404 NPC_NOT_FOUND")
		return
	}
	npc := s.npcs[room.NPCs[i]]
	if len(npc.Dialogue) == 0 {
		c.send("OK Nothing to say ...")
		return
	}
	c.send("OK " + npc.Dialogue[npc.talkIdx])
	npc.talkIdx = (npc.talkIdx + 1) % len(npc.Dialogue)
	s.deliverQuests(c, npc.ID)
}

func (s *Server) findNPC(ids []string, query string) int {
	for i, id := range ids {
		npc := s.npcs[id]
		if strings.EqualFold(query, npc.ID) || strings.EqualFold(query, npc.Name) || strings.EqualFold(query, strings.TrimPrefix(id, "npc.")) {
			return i
		}
	}
	return -1
}
