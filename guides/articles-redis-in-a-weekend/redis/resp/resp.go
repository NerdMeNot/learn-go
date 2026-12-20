// Package resp reads and writes RESP, the format Redis and redis-cli talk to each other in.
package resp

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// ReadCommand reads exactly one command, however many pieces it arrives in.
func ReadCommand(r *bufio.Reader) ([]string, error) {
	words, err := readNumber(r, '*') // "*3": three words are coming
	if err != nil {
		return nil, err
	}
	cmd := make([]string, words)
	for i := range cmd {
		size, err := readNumber(r, '$') // "$6": the next word is six bytes long
		if err != nil {
			return nil, err
		}
		buf := make([]byte, size+2) // +2 for the \r\n after it
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		cmd[i] = string(buf[:size])
	}
	return cmd, nil
}

// readNumber reads a line like "*3\r\n" or "$6\r\n" and returns the number in it.
func readNumber(r *bufio.Reader, kind byte) (int, error) {
	line, err := r.ReadString('\n') // waits until the whole line is here
	if err != nil {
		return 0, err
	}
	if line[0] != kind {
		return 0, fmt.Errorf("expected %q, got %q", kind, line)
	}
	n, err := strconv.Atoi(strings.TrimSuffix(line[1:], "\r\n"))
	if err != nil || n < 0 {
		return 0, fmt.Errorf("bad length in %q", line)
	}
	return n, nil
}

// The answers we know how to give.

const (
	OK  = "+OK\r\n"
	Nil = "$-1\r\n"
)

func Simple(s string) string { return "+" + s + "\r\n" }
func Error(s string) string  { return "-" + s + "\r\n" }
func Integer(n int64) string { return ":" + strconv.FormatInt(n, 10) + "\r\n" }
func String(s string) string { return "$" + strconv.Itoa(len(s)) + "\r\n" + s + "\r\n" }

// Command writes a command down the way a client would send it.
func Command(cmd []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(cmd))
	for _, word := range cmd {
		b.WriteString(String(word))
	}
	return b.String()
}
