package client

import (
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"tap/internal/protocol"
)

const DialTimeout = 5 * time.Second

type Update struct {
	Msg protocol.Message

	For protocol.Verb

	Raw string
}

func (u Update) IsReplyTo(v protocol.Verb) bool {
	return u.Raw == "" && u.For == v && u.Msg.Kind == protocol.KindOK
}

type Client struct {
	conn  net.Conn
	lines *protocol.LineReader
	proto string

	updates chan Update
	done    chan struct{}

	mu sync.Mutex
	// sent but not answered yet
	pending []protocol.Verb

	closeOnce sync.Once
}

func Dial(addr string) (*Client, error) {
	conn, err := net.DialTimeout("tcp", addr, DialTimeout)
	if err != nil {
		return nil, fmt.Errorf("cannot connect to %s: %w", addr, err)
	}
	c := &Client{
		conn:    conn,
		lines:   protocol.NewLineReader(conn),
		updates: make(chan Update, 64),
		done:    make(chan struct{}),
	}

	// greeting must come fast
	conn.SetReadDeadline(time.Now().Add(DialTimeout))
	line, err := c.lines.ReadLine()
	conn.SetReadDeadline(time.Time{})
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("no greeting from %s: %w", addr, err)
	}
	msg, err := protocol.ParseServerLine(line)
	if err != nil || msg.Kind != protocol.KindOK {
		conn.Close()
		return nil, fmt.Errorf("unexpected greeting: %q", line)
	}
	c.proto = msg.KV()["proto"]

	go c.readLoop()
	return c, nil
}

func (c *Client) Proto() string { return c.proto }

func (c *Client) Updates() <-chan Update { return c.updates }

func (c *Client) Done() <-chan struct{} { return c.done }

func (c *Client) Send(line string) (protocol.Command, error) {
	if strings.TrimSpace(line) == "" {
		return protocol.Command{}, nil
	}
	cmd, err := protocol.Parse(line)
	if err != nil {
		return protocol.Command{}, err
	}
	return cmd, c.SendCommand(cmd)
}

func (c *Client) SendCommand(cmd protocol.Command) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	select {
	case <-c.done:
		return ErrClosed
	default:
	}
	if err := protocol.WriteLine(c.conn, cmd.String()); err != nil {
		return err
	}
	c.pending = append(c.pending, cmd.Verb)
	return nil
}

func (c *Client) Close() error {
	c.SendCommand(protocol.Command{Verb: protocol.VerbQuit})
	select {
	case <-c.done:
	case <-time.After(2 * time.Second):
	}
	return c.shutdown()
}

func (c *Client) shutdown() error {
	var err error
	c.closeOnce.Do(func() { err = c.conn.Close() })
	return err
}

var ErrClosed = errors.New("connection closed")

func (c *Client) readLoop() {
	defer func() {
		c.shutdown()
		close(c.done)
		close(c.updates)
	}()
	for {
		line, err := c.lines.ReadLine()
		if err != nil {
			return
		}
		msg, err := protocol.ParseServerLine(line)
		if err != nil {
			c.updates <- Update{Raw: line}
			continue
		}
		u := Update{Msg: msg}
		// events are not answers to anything
		if msg.Kind != protocol.KindEvent {
			u.For = c.popPending()
		}
		c.updates <- u
	}
}

// server answers in order, so first reply = oldest command
func (c *Client) popPending() protocol.Verb {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.pending) == 0 {
		return ""
	}
	v := c.pending[0]
	c.pending = c.pending[1:]
	return v
}
