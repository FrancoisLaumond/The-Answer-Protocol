package server

import (
	"bufio"
	"errors"
	"net"
	"strings"
	"time"
)

const quitMsg = "\x00quit"

func (s *Server) Listen(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer ln.Close()
	s.log.Info("server_start", "addr", addr, "rooms", len(s.rooms), "npcs", len(s.npcs), "quests", len(s.quests))
	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			s.log.Error("accept_failed", "err", err)
			continue
		}
		ip, _, _ := net.SplitHostPort(conn.RemoteAddr().String())
		s.trackConnection(ip)
		go s.handleConn(conn)
	}
}

func (s *Server) dispatch(c *Client, line string) {
	command, args, _ := strings.Cut(line, " ")
	command = strings.ToUpper(command)
	c.log.Info("command", "player", c.name, "cmd", command, "args", truncate(strings.TrimSpace(args), 100))
	if c.name == "" && command != "CONNECT" && command != "QUIT" {
		c.send("ERR 101 NOT_CONNECTED")
		return
	}
	switch command {
	case "WHO":
		s.cmdWho(c)
	case "QUIT":
		s.cmdQuit(c)
	case "LOOK":
		s.cmdLook(c)
	case "FLEE":
		s.cmdFlee(c)
	case "DEFEND":
		s.cmdDefend(c)
	case "STATUS":
		s.cmdStatus(c)
	case "INVENTORY":
		s.cmdInventory(c)
	case "MOVE":
		s.cmdMove(c, args)
	case "CHAT":
		s.cmdChat(c, args)
	case "TAKE":
		s.cmdTake(c, args)
	case "DROP":
		s.cmdDrop(c, args)
	case "TALK":
		s.cmdTalk(c, args)
	case "GROUP":
		s.cmdGroup(c, args)
	case "ATTACK":
		s.cmdAttack(c, args)
	case "CONNECT":
		s.cmdConnect(c, args)
	case "QUEST":
		s.cmdQuest(c, args)
	case "QUESTS":
		s.cmdQuests(c)
	default:
		c.send("ERR 100 UNKNOWN_COMMAND")
	}
}

func (s *Server) handleConn(conn net.Conn) {
	c := newClient(conn)
	ip, _, _ := net.SplitHostPort(conn.RemoteAddr().String())
	c.ip, c.opened = ip, time.Now()
	c.log = s.log.With("ip", ip)
	c.log.Info("conn_open")
	go c.writeLoop()
	c.send("OK hello proto=1")

	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 0, 1024), 1024)
	for scanner.Scan() {
		if s.rateLimited(c) {
			continue
		}
		line := strings.TrimRight(scanner.Text(), "\r")
		s.dispatch(c, line)
	}
	if err := scanner.Err(); err != nil && !errors.Is(err, net.ErrClosed) {
		c.log.Warn("read_error", "player", c.name, "err", err.Error())
	}
	s.removeClient(c)
	c.close()
}
