package server

import "time"

const maxCmdPerSec = 50

func (s *Server) trackConnection(ip string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	recent := make([]time.Time, 0, 4)
	for _, t := range s.connLog[ip] {
		if now.Sub(t) < 10*time.Second {
			recent = append(recent, t)
		}
	}
	recent = append(recent, now)
	s.connLog[ip] = recent
	if len(recent) > 10 {
		s.log.Warn("rapid_connections", "ip", ip, "count", len(recent))
	}
}

func (s *Server) rateLimited(c *Client) bool {
	now := time.Now()
	if now.Sub(c.winStart) >= time.Second {
		c.winStart, c.winCount = now, 0
	}
	c.winCount++
	if c.winCount <= maxCmdPerSec {
		return false
	}
	if c.winCount == maxCmdPerSec+1 {
		c.floodHits++
		c.log.Warn("flood_detected", "player", c.name, "hits", c.floodHits)
		c.send("ERR 429 RATE_LIMITED")
		if c.floodHits >= 3 {
			c.send(quitMsg)
		}
	}
	return true
}
