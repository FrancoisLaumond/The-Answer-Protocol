package server

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"time"
)

func rollPlayerDamage() (dmg int, crit bool) {
	dmg = 5 + rand.IntN(11)
	if rand.IntN(10) == 0 {
		dmg *= 2
		crit = true
	}
	return dmg, crit
}

func rollNPCDamage() int {
	return 3 + rand.IntN(8)
}

func (s *Server) cmdAttack(c *Client, args string) {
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
	if !npc.Hostile {
		c.send("ERR 405 NPC_NOT_HOSTILE")
		return
	}
	if c.combatWith != "" && c.combatWith != npc.ID {
		c.send("ERR 409 IN_COMBAT")
		return
	}
	c.combatWith = npc.ID

	// --- la manche ---
	dealt := 0
	playerStrikes := func() {
		dmg, _ := rollPlayerDamage()
		npc.curHP -= dmg
		dealt = dmg
	}
	npcStrikes := func() {
		dmg := rollNPCDamage()
		if c.defending {
			dmg /= 2
		}
		c.hp -= dmg
	}
	if rand.IntN(20) >= rand.IntN(20) {
		playerStrikes()
		if npc.curHP > 0 {
			npcStrikes()
		}
	} else {
		npcStrikes()
		if c.hp > 0 {
			playerStrikes()
		}
	}
	c.defending = false
	npc.curHP = max(npc.curHP, 0)
	c.hp = max(c.hp, 0)

	// --- l'issue ---
	roomID := c.room
	playerHP, targetHP := c.hp, npc.curHP
	status := "combat"
	switch {
	case npc.curHP == 0:
		status = "victory"
		for _, cl := range s.clients {
			if cl.combatWith == npc.ID {
				cl.combatWith = ""
			}
		}
		room.NPCs = slices.Delete(room.NPCs, i, i+1)
		s.scheduleNPCRespawn(npc, roomID)
	case c.hp == 0:
		status = "defeated"
	}
	c.log.Info("combat_round", "player", c.name, "npc", npc.ID, "damage", dealt,
		"player_hp", playerHP, "npc_hp", targetHP, "status", status)
	data, err := json.Marshal(attackResponse{
		AttackerHP: playerHP,
		TargetHP:   targetHP,
		Damage:     dealt,
		Status:     status,
	})
	if err != nil {
		c.send("ERR 900 INTERNAL_ERROR")
		return
	}
	c.send("OK " + string(data))
	s.broadcastRoom(roomID, c, "EVT ROOM COMBAT "+c.name+" "+npc.ID+" "+
		strconv.Itoa(dealt)+" "+strconv.Itoa(targetHP))
	if status == "victory" {
		s.log.Info("npc_killed", "player", c.name, "npc", npc.ID)
		s.questKill(c, npc.ID)
	}
	if status == "defeated" {
		s.log.Info("player_defeated", "player", c.name, "npc", npc.ID)
		s.respawnPlayer(c)
	}
}

func (s *Server) respawnPlayer(c *Client) {
	c.combatWith = ""
	c.defending = false
	c.hp = respawnHP
	if c.room != s.start {
		s.broadcastRoom(c.room, c, "EVT ROOM PRESENCE LEAVE "+c.name)
		c.room = s.start
		s.broadcastRoom(c.room, c, "EVT ROOM PRESENCE ENTER "+c.name)
	}
	s.log.Info("player_respawn", "player", c.name, "hp", c.hp)
}

func (s *Server) scheduleNPCRespawn(npc *NPC, roomID string) {
	time.AfterFunc(30*time.Second, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		npc.curHP = npc.HP
		s.log.Info("npc_respawn", "npc", npc.ID, "room", roomID)
		if room := s.rooms[roomID]; room != nil {
			room.NPCs = append(room.NPCs, npc.ID)
		}
	})
}

func (s *Server) cmdDefend(c *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.combatWith == "" {
		c.send("ERR 410 NOT_IN_COMBAT")
		return
	}
	c.defending = true
	c.send(`OK {"status":"defending"}`)
}

func (s *Server) cmdFlee(c *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.combatWith == "" {
		c.send("ERR 410 NOT_IN_COMBAT")
		return
	}
	if rand.IntN(2) == 0 {
		c.combatWith = ""
		c.defending = false
		c.log.Info("flee", "player", c.name, "npc", c.combatWith)
		c.send(`OK {"status":"fled"}`)
		return
	}
	npc := s.npcs[c.combatWith]
	dmg := rollNPCDamage()
	if c.defending {
		dmg /= 2
	}
	c.defending = false
	c.hp = max(c.hp-dmg, 0)
	status := "combat"
	if c.hp == 0 {
		status = "defeated"
	}
	data, err := json.Marshal(attackResponse{
		AttackerHP: c.hp,
		TargetHP:   npc.curHP,
		Damage:     0,
		Status:     status,
	})
	if err != nil {
		c.send("ERR 900 INTERNAL_ERROR")
		return
	}
	c.send("OK " + string(data))
	if status == "defeated" {
		s.respawnPlayer(c)
	}
}

func (s *Server) cmdStatus(c *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	status := "healthy"
	switch {
	case c.combatWith != "":
		status = "combat"
	case c.hp < 50:
		status = "wounded"
	}
	data, err := json.Marshal(statusResponse{HP: c.hp, MaxHP: maxPlayerHP, Status: status})
	if err != nil {
		c.send("ERR 900 INTERNAL_ERROR")
		return
	}
	c.send("OK " + string(data))
}
