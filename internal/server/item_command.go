package server

import (
	"encoding/json"
	"slices"
	"strings"
)

func (s *Server) findItem(ids []string, query string) int {
	for i, id := range ids {
		item := s.items[id]
		if strings.EqualFold(query, item.ID) || strings.EqualFold(query, item.Name) || strings.EqualFold(query, strings.TrimPrefix(id, "item.")) {
			return i
		}
	}
	return -1
}

func (s *Server) cmdTake(c *Client, args string) {
	query := strings.TrimSpace(args)
	s.mu.Lock()
	defer s.mu.Unlock()
	room := s.rooms[c.room]
	i := s.findItem(room.Items, query)
	if i == -1 {
		c.send("ERR 404 ITEM_NOT_FOUND")
		return
	}
	id := room.Items[i]
	if !s.items[id].Obtainable {
		c.send("ERR 100 ITEM_NOT_OBTAINABLE")
		return
	}
	room.Items = slices.Delete(room.Items, i, i+1)
	c.inventory = append(c.inventory, id)
	c.log.Info("take", "player", c.name, "item", id, "room", c.room)
	c.send("OK taken=" + id)
}

func (s *Server) cmdDrop(c *Client, args string) {
	query := strings.TrimSpace(args)
	s.mu.Lock()
	defer s.mu.Unlock()
	room := s.rooms[c.room]
	i := s.findItem(c.inventory, query)
	if i == -1 {
		c.send("ERR 404 ITEM_NOT_IN_INVENTORY")
		return
	}
	id := c.inventory[i]
	c.inventory = slices.Delete(c.inventory, i, i+1)
	room.Items = append(room.Items, id)
	c.log.Info("drop", "player", c.name, "item", id, "room", c.room)
	c.send("OK dropped=" + id)
}

func (s *Server) cmdInventory(c *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := make([]string, 0, len(c.inventory))
	res = append(res, c.inventory...)
	data, err := json.Marshal(res)
	if err != nil {
		c.send("ERR 900 INTERNAL_ERROR")
		return
	}
	c.send("OK " + string(data))
}
