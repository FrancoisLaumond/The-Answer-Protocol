package protocol

import (
	"bufio"
	"errors"
	"io"
	"strings"
)

const MaxLineBytes = 4096

var ErrEmbeddedNewline = errors.New("line contains a newline")

type LineReader struct {
	sc *bufio.Scanner
}

func NewLineReader(r io.Reader) *LineReader {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1024), MaxLineBytes)
	return &LineReader{sc: sc}
}

func (lr *LineReader) ReadLine() (string, error) {
	if !lr.sc.Scan() {
		if err := lr.sc.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return strings.TrimSuffix(lr.sc.Text(), "\r"), nil
}

func WriteLine(w io.Writer, line string) error {
	if strings.ContainsAny(line, "\r\n") {
		return ErrEmbeddedNewline
	}
	_, err := io.WriteString(w, line+"\n")
	return err
}
