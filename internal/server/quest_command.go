package server

import (
	"encoding/json"
	"fmt"
	"slices"
)

func (s *Server) completeQuest(c *Client, q *Quest) {
	c.quests[q.ID].Status = "completed"
	c.hp = min(maxPlayerHP, c.hp+q.RewardHP)
	c.log.Info("quest_completed", "player", c.name, "quest_id", q.ID, "reward_hp", q.RewardHP)
	c.send("EVT QUEST COMPLETED " + q.ID)
}

func (s *Server) deliverQuests(c *Client, npcID string) {
	for _, q := range s.quests {
		st, ok := c.quests[q.ID]
		if !ok || st.Status != "active" || q.Type != "fetch" || q.Giver != npcID {
			continue
		}
		i := slices.Index(c.inventory, q.Target)
		if i == -1 {
			continue
		}
		c.inventory = slices.Delete(c.inventory, i, i+1)
		room := s.rooms[c.room]
		room.Items = append(room.Items, q.Target)
		s.completeQuest(c, q)
	}
}

func (s *Server) questKill(c *Client, npcID string) {
	for _, q := range s.quests {
		st, ok := c.quests[q.ID]
		if !ok || st.Status != "active" || q.Type != "defeat" || q.Target != npcID {
			continue
		}
		st.Progress++
		c.log.Info("quest_progress", "player", c.name, "quest_id", q.ID, "progress", st.Progress, "count", q.Count)
		if st.Progress >= q.Count {
			s.completeQuest(c, q)
		}
	}
}

func (s *Server) availableQuest(c *Client, npcID string) *Quest {
	var best *Quest
	for _, q := range s.quests {
		if q.Giver != npcID {
			continue
		}
		if st, ok := c.quests[q.ID]; ok && st.Status == "completed" {
			continue
		}
		if best == nil || q.ID < best.ID { // choix stable
			best = q
		}
	}
	return best
}

func (s *Server) cmdQuest(c *Client, args string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	room := s.rooms[c.room]
	idx := s.findNPC(room.NPCs, args)
	if idx == -1 {
		c.send("ERR 404 NPC_NOT_FOUND")
		return
	}
	npc := s.npcs[room.NPCs[idx]]

	q := s.availableQuest(c, npc.ID)
	if q == nil {
		c.send("ERR 406 NO_QUEST_AVAILABLE")
		return
	}
	status := "active"
	if _, ok := c.quests[q.ID]; !ok {
		c.quests[q.ID] = &QuestState{Status: "active"}
		c.log.Info("quest_accepted", "player", c.name, "quest_id", q.ID)
		status = "available"
	}
	b, _ := json.Marshal(questResponse{q.ID, q.Description, q.Reward, status})
	c.send("OK " + string(b))
}

func (s *Server) cmdQuests(c *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ids := make([]string, 0, len(c.quests))
	for id := range c.quests {
		ids = append(ids, id)
	}
	slices.Sort(ids)

	list := make([]questEntry, 0, len(ids)) // non-nil : "[]" et pas "null"
	for _, id := range ids {
		st := c.quests[id]
		e := questEntry{QuestID: id, Status: st.Status}
		if st.Status == "active" {
			e.Progress = fmt.Sprintf("%d/%d", st.Progress, s.quests[id].Count)
		}
		list = append(list, e)
	}
	b, _ := json.Marshal(list)
	c.send("OK " + string(b))
}
