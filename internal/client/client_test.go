package client

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"

	"tap/internal/protocol"
)

// tiny fake server so tests dont need the real one
func fakeServer(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		conn.Write([]byte("OK hello proto=1\n"))
		in := bufio.NewScanner(conn)
		for in.Scan() {
			switch strings.Fields(in.Text())[0] {
			case "CONNECT":
				conn.Write([]byte("EVT ROOM PRESENCE ENTER bob\nOK room=loc.square\n"))
			case "LOOK":
				conn.Write([]byte(`OK {"room":{"name":"Square","description":"A big square.","exits":{"west":"a","east":"b"}},"players":["alice"]}` + "\n"))
			case "MOVE":
				conn.Write([]byte("ERR 301 no exit\n"))
			case "QUIT":
				conn.Write([]byte("OK bye\n"))
				return
			}
		}
	}()
	return ln.Addr().String()
}

func next(t *testing.T, c *Client) Update {
	t.Helper()
	select {
	case u := <-c.Updates():
		return u
	case <-time.After(2 * time.Second):
		t.Fatal("no update")
		return Update{}
	}
}

func TestClient(t *testing.T) {
	c, err := Dial(fakeServer(t))
	if err != nil {
		t.Fatal(err)
	}
	if c.Proto() != "1" {
		t.Errorf("proto = %q", c.Proto())
	}

	if _, err := c.Send("JUMP"); err == nil {
		t.Error("JUMP should be refused locally")
	}

	c.Send("connect alice")
	if u := next(t, c); u.Msg.Kind != protocol.KindEvent || u.For != "" {
		t.Errorf("event got For=%q", u.For)
	}
	if u := next(t, c); !u.IsReplyTo(protocol.VerbConnect) {
		t.Errorf("want CONNECT reply, got %+v", u)
	}

	c.Send("LOOK")
	c.Send("MOVE up")
	u := next(t, c)
	room, ok := DecodeRoom(u.Msg)
	if !u.IsReplyTo(protocol.VerbLook) || !ok || room.Name() != "Square" {
		t.Fatalf("bad LOOK: %+v", u)
	}
	if d := room.Directions(); strings.Join(d, ",") != "east,west" {
		t.Errorf("directions = %v", d)
	}
	if u := next(t, c); u.For != protocol.VerbMove || u.Msg.Kind != protocol.KindErr {
		t.Errorf("want MOVE error, got %+v", u)
	}

	c.Close()
	select {
	case <-c.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("not closed")
	}
}
