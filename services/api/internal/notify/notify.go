// Package notify sends email through a Mailer port: SMTP in production, an in-memory fake in tests.
package notify

import (
	"context"
	"sync"
)

// Message is one email with a plain-text and an HTML body.
type Message struct {
	To, Subject, Text, HTML string
}

// Mailer sends one message.
type Mailer interface {
	Send(ctx context.Context, m Message) error
}

// Fake records every message it is asked to send.
type Fake struct {
	mu   sync.Mutex
	sent []Message
}

// NewFake returns an empty Fake.
func NewFake() *Fake { return &Fake{} }

// Send records m.
func (f *Fake) Send(_ context.Context, m Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, m)
	return nil
}

// Sent returns a copy of the recorded messages in order.
func (f *Fake) Sent() []Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Message(nil), f.sent...)
}
