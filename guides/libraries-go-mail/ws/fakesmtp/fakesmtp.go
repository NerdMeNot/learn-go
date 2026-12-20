// Package fakesmtp is a tiny SMTP server for the examples on this page. It is a
// stand-in, not a mail server: it listens on a local port, accepts mail, and keeps
// what it was sent so a program can look at it. It does not offer STARTTLS.
package fakesmtp

import (
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/mail"
	"net/textproto"
	"strings"
	"sync"
)

// Message is one message the server accepted.
type Message struct {
	From   string
	To     []string
	Authed bool
	Raw    string
}

// Header parses the message's headers.
func (m Message) Header() (mail.Header, error) {
	parsed, err := mail.ReadMessage(strings.NewReader(m.Raw))
	if err != nil {
		return nil, err
	}
	return parsed.Header, nil
}

// Parts lists the content type of every part of the message, with the file name
// of the parts that have one.
func (m Message) Parts() []string {
	parsed, err := mail.ReadMessage(strings.NewReader(m.Raw))
	if err != nil {
		return []string{"unreadable: " + err.Error()}
	}
	return walk(parsed.Header.Get("Content-Type"), parsed.Body)
}

func walk(contentType string, body io.Reader) []string {
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return []string{"unreadable content type"}
	}
	if !strings.HasPrefix(mediaType, "multipart/") {
		return []string{mediaType}
	}
	var out []string
	reader := multipart.NewReader(body, params["boundary"])
	for {
		part, err := reader.NextPart()
		if err != nil {
			return out
		}
		inner := walk(part.Header.Get("Content-Type"), part)
		if name := part.FileName(); name != "" && len(inner) > 0 {
			inner[0] += fmt.Sprintf(" (file %q)", name)
		}
		out = append(out, inner...)
	}
}

// Server is the fake SMTP server. Set the fields before Start.
type Server struct {
	// RequireAuth makes the server refuse MAIL FROM until the client has used AUTH.
	RequireAuth bool
	// RejectRcpt is an address the server answers "550 no such mailbox" for.
	RejectRcpt string

	ln   net.Listener
	mu   sync.Mutex
	msgs []Message
}

// New returns a server that is not listening yet.
func New() *Server { return &Server{} }

// Start listens on a free port of 127.0.0.1 and serves in the background.
func (s *Server) Start() error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	s.ln = ln
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(conn)
		}
	}()
	return nil
}

// Close stops listening.
func (s *Server) Close() { s.ln.Close() }

// Port is the port the server listens on.
func (s *Server) Port() int { return s.ln.Addr().(*net.TCPAddr).Port }

// Messages returns the messages accepted so far.
func (s *Server) Messages() []Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Message(nil), s.msgs...)
}

func (s *Server) serve(conn net.Conn) {
	defer conn.Close()
	tp := textproto.NewConn(conn)
	reply := func(format string, args ...any) { tp.PrintfLine(format, args...) }
	reply("220 fakesmtp ready")
	var cur Message
	authed := false
	for {
		line, err := tp.ReadLine()
		if err != nil {
			return
		}
		verb, rest, _ := strings.Cut(line, " ")
		switch strings.ToUpper(verb) {
		case "EHLO", "HELO":
			reply("250-fakesmtp")
			reply("250-8BITMIME")
			reply("250 AUTH PLAIN")
		case "AUTH":
			if _, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(strings.ToUpper(rest), "PLAIN ")); err != nil {
				reply("501 bad AUTH")
				continue
			}
			authed = true
			reply("235 2.7.0 authenticated")
		case "MAIL":
			if s.RequireAuth && !authed {
				reply("530 5.7.0 authentication required")
				continue
			}
			cur = Message{From: address(rest), Authed: authed}
			reply("250 2.1.0 ok")
		case "RCPT":
			if to := address(rest); to == s.RejectRcpt {
				reply("550 5.1.1 no such mailbox: %s", to)
			} else {
				cur.To = append(cur.To, to)
				reply("250 2.1.5 ok")
			}
		case "DATA":
			reply("354 end data with <CR><LF>.<CR><LF>")
			raw, err := tp.ReadDotBytes()
			if err != nil {
				return
			}
			cur.Raw = string(raw)
			s.mu.Lock()
			s.msgs = append(s.msgs, cur)
			s.mu.Unlock()
			reply("250 2.0.0 queued")
		case "RSET":
			cur = Message{}
			reply("250 2.0.0 ok")
		case "NOOP":
			reply("250 2.0.0 ok")
		case "QUIT":
			reply("221 2.0.0 bye")
			return
		default:
			reply("502 5.5.1 command not implemented")
		}
	}
}

// address pulls the address out of "FROM:<a@b> SIZE=10" or "TO:<a@b>".
func address(s string) string {
	start := strings.Index(s, "<")
	end := strings.Index(s, ">")
	if start < 0 || end < start {
		return s
	}
	return s[start+1 : end]
}
