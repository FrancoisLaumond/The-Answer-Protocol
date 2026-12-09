package server

import (
	"fmt"
	"net"
	"strings"
	"time"
)

func newClient(conn net.Conn) *Client {
	return &Client{
		conn:   conn,
		outbox: make(chan string, 64),
		done:   make(chan struct{}),
	}
}

func (c *Client) logOut(msg string) {
	if c.log == nil {
		return
	}
	switch {
	case strings.HasPrefix(msg, "ERR "):
		f := strings.Fields(msg)
		code, name := "", ""
		if len(f) > 1 {
			code = f[1]
		}
		if len(f) > 2 {
			name = f[2]
		}
		if code == "900" {
			c.log.Error("internal_error", "player", c.name, "name", name)
		} else {
			c.log.Warn("error_response", "player", c.name, "code", code, "name", name)
		}
	case strings.HasPrefix(msg, "OK"):
		c.log.Info("response", "player", c.name, "status", "OK")
	case strings.HasPrefix(msg, "EVT "):
		c.log.Debug("event", "player", c.name, "evt", truncate(msg, 100))
	}
}

func (c *Client) send(line string) {
	c.logOut(line)
	select {
	case c.outbox <- line:
	default:
		if c.log != nil {
			c.log.Warn("slow_client_closed", "player", c.name)
		}
		c.close()
	}
}

func (c *Client) writeLoop() {
	for {
		select {
		case line := <-c.outbox:
			if line == quitMsg {
				c.close()
				return
			}
			if _, err := fmt.Fprintf(c.conn, "%s\n", line); err != nil {
				c.close()
				return
			}
		case <-c.done:
			return
		}
	}
}

func (c *Client) close() {
	c.once.Do(func() {
		if c.log != nil {
			c.log.Info("conn_close", "player", c.name, "duration_ms", time.Since(c.opened).Milliseconds())
		}
		close(c.done)
		c.conn.Close()
	})
}
