package server

import (
	"io"
	"log/slog"
	"sync/atomic"
)

type asyncWriter struct {
	ch      chan []byte
	w       io.Writer
	dropped atomic.Int64
}

func newAsyncWriter(w io.Writer) *asyncWriter {
	a := &asyncWriter{ch: make(chan []byte, 1024), w: w}
	go func() {
		for b := range a.ch {
			a.w.Write(b)
		}
	}()
	return a
}

func (a *asyncWriter) Write(p []byte) (int, error) {
	b := append([]byte(nil), p...) // slog réutilise son buffer : on copie
	select {
	case a.ch <- b:
	default:
		a.dropped.Add(1) // file pleine : on perd le log, jamais le serveur
	}
	return len(p), nil
}

// NewLogger renvoie un logger JSON non bloquant.
func NewLogger(w io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(newAsyncWriter(w), &slog.HandlerOptions{Level: level}))
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
