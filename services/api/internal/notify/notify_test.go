package notify_test

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"fmt"
	"io"
	"math/big"
	"mime"
	"mime/multipart"
	"net"
	"net/mail"
	"strconv"
	"strings"
	"testing"
	"time"

	"eventsnap/api/internal/notify"
)

// captured is what the test SMTP server saw for one message.
type captured struct {
	mailFrom string
	rcptTo   []string
	auth     string   // the AUTH line, empty when the client did not authenticate
	events   []string // STARTTLS and AUTH, in the order the client sent them
	data     string
}

type serverOpts struct {
	auth     bool // advertise AUTH PLAIN
	starttls bool // offer STARTTLS with a self-signed certificate
}

func selfSigned(t *testing.T) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func smtpServer(t *testing.T, advertiseAuth bool) (host string, port int, got <-chan captured) {
	return smtpServerOpts(t, serverOpts{auth: advertiseAuth})
}

// smtpServerOpts speaks just enough SMTP on 127.0.0.1 to capture one message.
func smtpServerOpts(t *testing.T, o serverOpts) (host string, port int, got <-chan captured) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	cert := selfSigned(t)
	out := make(chan captured, 1)
	go func() {
		var conn net.Conn
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
		r := bufio.NewReader(conn)
		w := func(s string) { _, _ = fmt.Fprintf(conn, "%s\r\n", s) }
		var c captured
		w("220 test ESMTP")
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			line = strings.TrimRight(line, "\r\n")
			up := strings.ToUpper(line)
			switch {
			case strings.HasPrefix(up, "EHLO"), strings.HasPrefix(up, "HELO"):
				w("250-test")
				if o.starttls {
					if _, isTLS := conn.(*tls.Conn); !isTLS {
						w("250-STARTTLS")
					}
				}
				if o.auth {
					w("250-AUTH PLAIN")
				}
				w("250 8BITMIME")
			case up == "STARTTLS":
				c.events = append(c.events, "STARTTLS")
				w("220 go ahead")
				tc := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{cert}})
				if err := tc.Handshake(); err != nil {
					return
				}
				conn = tc
				r = bufio.NewReader(conn)
			case strings.HasPrefix(up, "AUTH"):
				c.auth = line
				c.events = append(c.events, "AUTH")
				w("235 ok")
			case strings.HasPrefix(up, "MAIL FROM:"):
				c.mailFrom = line[len("MAIL FROM:"):]
				w("250 ok")
			case strings.HasPrefix(up, "RCPT TO:"):
				c.rcptTo = append(c.rcptTo, line[len("RCPT TO:"):])
				w("250 ok")
			case up == "DATA":
				w("354 go")
				var b strings.Builder
				for {
					l, err := r.ReadString('\n')
					if err != nil {
						return
					}
					if l == ".\r\n" {
						break
					}
					b.WriteString(strings.TrimPrefix(l, "."))
				}
				c.data = b.String()
				w("250 queued")
			case up == "QUIT":
				w("221 bye")
				out <- c
				return
			default:
				w("250 ok")
			}
		}
	}()
	_, p, _ := net.SplitHostPort(ln.Addr().String())
	n, _ := strconv.Atoi(p)
	return "127.0.0.1", n, out
}

func receive(t *testing.T, got <-chan captured) captured {
	t.Helper()
	select {
	case c := <-got:
		return c
	case <-time.After(5 * time.Second):
		t.Fatal("server captured no message")
		return captured{}
	}
}

var msg = notify.Message{
	To:      "host@example.com",
	Subject: "Your photos are ready",
	Text:    "Plain body text",
	HTML:    "<p>HTML body text</p>",
}

func TestSMTPSendsOneMultipartMessage(t *testing.T) {
	host, port, got := smtpServer(t, false)
	s := notify.NewSMTP(notify.SMTPConfig{Host: host, Port: port, From: "EventSnap <no-reply@eventsnap.local>"})
	if err := s.Send(context.Background(), msg); err != nil {
		t.Fatalf("Send: %v", err)
	}
	c := receive(t, got)

	if !strings.Contains(c.mailFrom, "<no-reply@eventsnap.local>") {
		t.Errorf("envelope from = %q", c.mailFrom)
	}
	if len(c.rcptTo) != 1 || !strings.Contains(c.rcptTo[0], "<host@example.com>") {
		t.Errorf("envelope to = %v", c.rcptTo)
	}
	if c.auth != "" {
		t.Errorf("authenticated without credentials: %q", c.auth)
	}

	m, err := mail.ReadMessage(strings.NewReader(c.data))
	if err != nil {
		t.Fatalf("parse message: %v", err)
	}
	from, _ := mail.ParseAddress(m.Header.Get("From"))
	if from == nil || from.Address != "no-reply@eventsnap.local" || from.Name != "EventSnap" {
		t.Errorf("From header = %q", m.Header.Get("From"))
	}
	if to, _ := mail.ParseAddress(m.Header.Get("To")); to == nil || to.Address != "host@example.com" {
		t.Errorf("To header = %q", m.Header.Get("To"))
	}
	if m.Header.Get("Subject") != msg.Subject {
		t.Errorf("Subject = %q", m.Header.Get("Subject"))
	}

	mt, params, err := mime.ParseMediaType(m.Header.Get("Content-Type"))
	if err != nil || mt != "multipart/alternative" {
		t.Fatalf("Content-Type = %q (%v), want multipart/alternative", m.Header.Get("Content-Type"), err)
	}
	mr := multipart.NewReader(m.Body, params["boundary"])
	parts := map[string]string{}
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("part: %v", err)
		}
		pt, _, _ := mime.ParseMediaType(p.Header.Get("Content-Type"))
		b, _ := io.ReadAll(p)
		parts[pt] = string(b)
	}
	if !strings.Contains(parts["text/plain"], "Plain body text") {
		t.Errorf("text/plain part = %q", parts["text/plain"])
	}
	if !strings.Contains(parts["text/html"], "HTML body text") {
		t.Errorf("text/html part = %q", parts["text/html"])
	}
}

func TestSMTPAuthenticatesWhenUserIsSet(t *testing.T) {
	host, port, got := smtpServer(t, true)
	s := notify.NewSMTP(notify.SMTPConfig{
		Host: host, Port: port, From: "EventSnap <me@example.com>",
		User: "me@example.com", Password: "app-password",
	})
	if err := s.Send(context.Background(), msg); err != nil {
		t.Fatalf("Send: %v", err)
	}
	c := receive(t, got)

	fields := strings.Fields(c.auth)
	if len(fields) != 3 || !strings.EqualFold(fields[0], "AUTH") || !strings.EqualFold(fields[1], "PLAIN") {
		t.Fatalf("auth line = %q, want AUTH PLAIN <base64>", c.auth)
	}
	raw, err := base64.StdEncoding.DecodeString(fields[2])
	if err != nil {
		t.Fatalf("auth payload: %v", err)
	}
	parts := strings.Split(string(raw), "\x00")
	if len(parts) != 3 || parts[1] != "me@example.com" || parts[2] != "app-password" {
		t.Errorf("credentials = %q, want user me@example.com and password app-password", parts)
	}
	if !strings.Contains(c.data, "Subject: Your photos are ready") {
		t.Errorf("message not delivered after auth: %q", c.data)
	}
}

func TestFakeRecordsSentMessages(t *testing.T) {
	f := notify.NewFake()
	if len(f.Sent()) != 0 {
		t.Fatalf("new fake has sent messages: %v", f.Sent())
	}
	other := notify.Message{To: "b@example.com", Subject: "Two", Text: "t", HTML: "<p>t</p>"}
	if err := f.Send(context.Background(), msg); err != nil {
		t.Fatal(err)
	}
	if err := f.Send(context.Background(), other); err != nil {
		t.Fatal(err)
	}
	sent := f.Sent()
	if len(sent) != 2 || sent[0] != msg || sent[1] != other {
		t.Errorf("Sent() = %v, want both messages in order", sent)
	}
}

func TestSMTPStartsTLSBeforeAuth(t *testing.T) {
	host, port, got := smtpServerOpts(t, serverOpts{auth: true, starttls: true})
	s := notify.NewSMTP(notify.SMTPConfig{
		Host: host, Port: port, From: "EventSnap <me@example.com>",
		User: "me@example.com", Password: "app-password",
		TLSConfig: &tls.Config{InsecureSkipVerify: true}, // test hook: the server cert is self-signed
	})
	if err := s.Send(context.Background(), msg); err != nil {
		t.Fatalf("Send: %v", err)
	}
	c := receive(t, got)
	if strings.Join(c.events, ",") != "STARTTLS,AUTH" {
		t.Errorf("order = %v, want STARTTLS then AUTH", c.events)
	}
	if !strings.Contains(c.data, "Subject: Your photos are ready") {
		t.Errorf("message not delivered over TLS: %q", c.data)
	}
}

func TestSMTPRefusesOrNeutralisesHeaderInjection(t *testing.T) {
	cases := map[string]struct{ from, to, subject string }{
		"to":              {"EventSnap <no-reply@eventsnap.local>", "host@example.com\r\nBcc: evil@example.com", "Hi"},
		"from":            {"EventSnap <no-reply@eventsnap.local>\r\nX-Injected: yes", "host@example.com", "Hi"},
		"subject":         {"EventSnap <no-reply@eventsnap.local>", "host@example.com", "Hi\r\nBcc: evil@example.com\r\nX-Injected: yes"},
		"subject LF only": {"EventSnap <no-reply@eventsnap.local>", "host@example.com", "Hi\nX-Injected: yes"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			host, port, got := smtpServer(t, false)
			s := notify.NewSMTP(notify.SMTPConfig{Host: host, Port: port, From: tc.from})
			err := s.Send(context.Background(), notify.Message{To: tc.to, Subject: tc.subject, Text: "t", HTML: "<p>t</p>"})
			if err != nil {
				return // refused: nothing injected
			}
			c := receive(t, got)
			for _, l := range strings.Split(c.data, "\r\n") {
				low := strings.ToLower(l)
				if strings.HasPrefix(low, "bcc:") || strings.HasPrefix(low, "x-injected:") {
					t.Errorf("injected header line %q in %q", l, c.data)
				}
			}
			for _, r := range c.rcptTo {
				if strings.Contains(r, "evil@") {
					t.Errorf("injected recipient %q", r)
				}
			}
		})
	}
}

func TestSMTPWritesStandardHeaders(t *testing.T) {
	host, port, got := smtpServer(t, false)
	s := notify.NewSMTP(notify.SMTPConfig{Host: host, Port: port, From: "EventSnap <no-reply@eventsnap.local>"})
	subject := "तपाईंका फोटोहरू तयार छन्"
	if err := s.Send(context.Background(), notify.Message{To: "host@example.com", Subject: subject, Text: "t", HTML: "<p>t</p>"}); err != nil {
		t.Fatalf("Send: %v", err)
	}
	c := receive(t, got)

	if strings.Contains(strings.ReplaceAll(c.data, "\r\n", ""), "\n") {
		t.Error("DATA has a bare LF; want CRLF line endings")
	}
	m, err := mail.ReadMessage(strings.NewReader(c.data))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	for _, h := range []string{"Date", "Message-ID", "MIME-Version"} {
		if m.Header.Get(h) == "" {
			t.Errorf("%s header missing", h)
		}
	}
	if _, err := m.Header.Date(); err != nil {
		t.Errorf("Date not parseable: %v", err)
	}
	raw := m.Header.Get("Subject")
	if !strings.Contains(raw, "=?") {
		t.Errorf("Subject %q is not RFC 2047 encoded", raw)
	}
	dec, err := new(mime.WordDecoder).DecodeHeader(raw)
	if err != nil || dec != subject {
		t.Errorf("decoded subject = %q (%v), want %q", dec, err, subject)
	}
}

func TestSMTPMalformedAddressSendsNothing(t *testing.T) {
	host, port, got := smtpServer(t, false)
	s := notify.NewSMTP(notify.SMTPConfig{Host: host, Port: port, From: "EventSnap <no-reply@eventsnap.local>"})
	err := s.Send(context.Background(), notify.Message{To: "not an address", Subject: "Hi", Text: "t", HTML: "<p>t</p>"})
	if err == nil {
		t.Fatal("Send accepted a malformed To address")
	}
	select {
	case c := <-got:
		t.Errorf("server received a message: %+v", c)
	case <-time.After(200 * time.Millisecond):
	}
}

func TestSMTPGivesUpWhenServerNeverSpeaks(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			t.Cleanup(func() { _ = c.Close() })
		}
	}()
	_, p, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(p)
	s := notify.NewSMTP(notify.SMTPConfig{Host: "127.0.0.1", Port: port, From: "EventSnap <no-reply@eventsnap.local>"})

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = s.Send(ctx, msg)
	if err == nil {
		t.Fatal("Send succeeded against a silent server")
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("Send took %v, want under 1s", d)
	}
}
