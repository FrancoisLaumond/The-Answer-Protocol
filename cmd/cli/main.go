package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"tap/internal/protocol"
)

const quitTimeout = 3 * time.Second

func main() {
	host := flag.String("host", "localhost", "server address")
	port := flag.Int("port", 4242, "server port")
	flag.Parse()

	addr := net.JoinHostPort(*host, strconv.Itoa(*port))
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot connect:", err)
		os.Exit(1)
	}
	defer conn.Close() // runs when main returns whatever the path

	server := protocol.NewLineReader(conn)
	if err := readGreeting(server, addr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	serverDone := make(chan struct{})
	go readServer(server, serverDone)

	typed := make(chan string)
	go readKeyboard(typed)

	for {
		select {
		case <-serverDone:
			return

		case line, ok := <-typed:
			if !ok { // Ctrl-D: leave politely
				line = string(protocol.VerbQuit)
			}
			quit, err := send(conn, line)
			if err != nil {
				fmt.Println("cannot send:", err)
				return
			}
			if quit {
				waitForClose(serverDone)
				return
			}
		}
	}
}

func readGreeting(server *protocol.LineReader, addr string) error {
	line, err := server.ReadLine()
	if err != nil {
		return fmt.Errorf("no greeting from %s: %w", addr, err)
	}
	msg, err := protocol.ParseServerLine(line)
	if err != nil || msg.Kind != protocol.KindOK {
		return fmt.Errorf("unexpected greeting: %q", line)
	}
	fmt.Printf("Connected to %s (protocol %s). Start with CONNECT <name>.\n",
		addr, msg.KV()["proto"])
	return nil
}

func readServer(server *protocol.LineReader, done chan<- struct{}) {
	defer close(done)
	for {
		line, err := server.ReadLine()
		if err != nil {
			fmt.Println("* Connection closed by the server.")
			return
		}
		msg, err := protocol.ParseServerLine(line)
		if err != nil {
			fmt.Println("? " + sanitize(line)) // not OK/ERR/EVT: show it raw
			continue
		}
		fmt.Println(render(msg))
	}
}

func readKeyboard(out chan<- string) {
	defer close(out)
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		out <- in.Text()
	}
}

func send(conn net.Conn, line string) (quit bool, err error) {
	if strings.TrimSpace(line) == "" {
		return false, nil
	}
	cmd, perr := protocol.Parse(line)
	if perr != nil {
		if pe, ok := perr.(*protocol.ProtoError); ok {
			fmt.Println("! " + pe.Msg)
		} else {
			fmt.Println("! " + perr.Error())
		}
		return false, nil
	}
	if err := protocol.WriteLine(conn, cmd.String()); err != nil {
		return false, err
	}
	return cmd.Verb == protocol.VerbQuit, nil
}

func waitForClose(serverDone <-chan struct{}) {
	select {
	case <-serverDone:
	case <-time.After(quitTimeout):
	}
}
