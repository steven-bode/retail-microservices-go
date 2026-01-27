package messaging

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Publisher interface {
	// Publish publiziert eine Message an ein Subject
	Publish(ctx context.Context, subject string, data []byte, opts ...PublishOption) error

	// PublishAsync publiziert eine Message asynchron
	PublishAsync(ctx context.Context, subject string, data []byte, opts ...PublishOption) (PubAckFuture, error)

	// Close schließt die Verbindung
	Close() error
}

// Subscriber definiert die Schnittstelle für Message Consumption
type Subscriber interface {
	// Subscribe abonniert ein Subject mit einem Handler
	Subscribe(ctx context.Context, subject, consumerGroup string, handler MessageHandler) error

	// Unsubscribe beendet ein Subscription
	Unsubscribe(subscription string) error

	// Close schließt die Verbindung
	Close() error
}

// MessageHandler verarbeitet eingehende Messages
type MessageHandler func(ctx context.Context, msg *Message) error

type Message struct {
	ID        string
	Subject   string
	Data      []byte
	Headers   map[string]string
	Timestamp time.Time

	// Ack bestätigt die Message
	Ack func() error

	// Nack lehnt die Message ab (wird redelivered)
	Nack func() error

	// Term beendet die Verarbeitung (wird nicht redelivered)
	Term func() error
}

// PublishOption konfiguriert das Publishing
type PublishOption func(*PublishOptions)

// PublishOptions enthält Publishing-Optionen
type PublishOptions struct {
	MessageID string
	Headers   map[string]string
	ExpectAck bool
	AckWait   time.Duration
}

func WithMessageID(id uuid.UUID) PublishOption {
	return func(o *PublishOptions) {
		o.MessageID = id.String()
	}
}

func WithHeaders(headers map[string]string) PublishOption {
	return func(o *PublishOptions) {
		o.Headers = headers
	}
}

func WithExpectAck(wait time.Duration) PublishOption {
	return func(o *PublishOptions) {
		o.ExpectAck = true
		o.AckWait = wait
	}
}

type PubAckFuture interface {
	Ok() (*PubAck, error)
	Err() error
}

// PubAck ist das Acknowledgement einer gepublishten Message
type PubAck struct {
	Stream    string
	Sequence  uint64
	Duplicate bool
}

type Config struct {
	URL               string
	ClusterID         string
	ClientID          string
	MaxReconnects     int
	ReconnectWait     time.Duration
	ConnectionTimeout time.Duration
}
