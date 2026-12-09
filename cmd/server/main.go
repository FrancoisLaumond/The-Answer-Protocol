package main

import (
	"flag"
	"io"
	"log"
	"log/slog"
	"os"

	"tap/internal/server"
)

func main() {
	world := flag.String("world", "data/world.json", "path to the world file")
	logPath := flag.String("log", "", "log file (default: stdout)")
	flag.Parse()

	var out io.Writer = os.Stdout
	if *logPath != "" {
		f, err := os.OpenFile(*logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		out = f
	}

	s, err := server.NewFromFile(*world, server.NewLogger(out, slog.LevelInfo))
	if err != nil {
		log.Fatal(err)
	}
	if err := s.Listen(":4242"); err != nil {
		log.Fatal(err)
	}
}
