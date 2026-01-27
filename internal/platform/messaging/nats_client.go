package messaging

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"

	"github.com/stevenbode/softserve/internal/platform/observability"
)

type NATSPublisher struct {
	js     nats.JetStreamContext
	logger observability.Logger
}

func NewNATSPublisher(nc *nats.Conn, logger observability.Logger) (Publisher, error) {
	js, err := nc.JetStream()
	if err != nil {
		return nil, fmt.Errorf("failed to get JetStream context: %w", err)
	}

	if err := ensureStream(js, logger); err != nil {
		logger.Error("failed to ensure stream exists", err)
	}

	return &NATSPublisher{
		js:     js,
		logger: logger.With(observability.String("component", "nats_publisher")),
	}, nil
}

func ensureStream(js nats.JetStreamContext, logger observability.Logger) error {
	streamName := "catalog-events"

	_, err := js.StreamInfo(streamName)
	if err == nil {
		logger.Info("NATS stream already exists", observability.String("stream", streamName))
		return nil
	}

	logger.Info("creating NATS stream", observability.String("stream", streamName))

	_, err = js.AddStream(&nats.StreamConfig{
		Name:     streamName,
		Subjects: []string{"catalog.events"},
		Storage:  nats.FileStorage,
		MaxAge:   7 * 24 * time.Hour, // 7 Tage
		Discard:  nats.DiscardOld,
		Replicas: 1,
	})

	if err != nil {
		return fmt.Errorf("failed to create stream: %w", err)
	}

	logger.Info("NATS stream created successfully", observability.String("stream", streamName))
	return nil
}

func (p *NATSPublisher) Publish(_ context.Context, subject string, data []byte, opts ...PublishOption) error {
	options := &PublishOptions{}
	for _, opt := range opts {
		opt(options)
	}

	msg := &nats.Msg{
		Subject: subject,
		Data:    data,
		Header:  nats.Header{},
	}

	if options.MessageID != "" {
		msg.Header.Set(nats.MsgIdHdr, options.MessageID)
	}

	for k, v := range options.Headers {
		msg.Header.Set(k, v)
	}

	_, err := p.js.PublishMsg(msg)
	if err != nil {
		p.logger.Error("failed to publish message", err,
			observability.String("subject", subject),
		)
		return fmt.Errorf("failed to publish: %w", err)
	}

	p.logger.Debug("message published",
		observability.String("subject", subject),
		observability.String("message_id", options.MessageID),
	)

	return nil
}

func (p *NATSPublisher) PublishAsync(_ context.Context, subject string, data []byte, opts ...PublishOption) (PubAckFuture, error) {
	options := &PublishOptions{}
	for _, opt := range opts {
		opt(options)
	}

	msg := &nats.Msg{
		Subject: subject,
		Data:    data,
		Header:  nats.Header{},
	}

	if options.MessageID != "" {
		msg.Header.Set(nats.MsgIdHdr, options.MessageID)
	}

	for k, v := range options.Headers {
		msg.Header.Set(k, v)
	}

	pubAckFuture, err := p.js.PublishMsgAsync(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to publish async: %w", err)
	}

	return &natsPubAckFuture{future: pubAckFuture}, nil
}

// Close schließt die Verbindung
func (p *NATSPublisher) Close() error {
	return nil
}

type NATSSubscriber struct {
	js     nats.JetStreamContext
	logger observability.Logger
	subs   map[string]*nats.Subscription
}

func NewNATSSubscriber(nc *nats.Conn, logger observability.Logger) (Subscriber, error) {
	js, err := nc.JetStream()
	if err != nil {
		return nil, fmt.Errorf("failed to get JetStream context: %w", err)
	}

	return &NATSSubscriber{
		js:     js,
		logger: logger.With(observability.String("component", "nats_subscriber")),
		subs:   make(map[string]*nats.Subscription),
	}, nil
}

func (s *NATSSubscriber) Subscribe(ctx context.Context, subject, consumerGroup string, handler MessageHandler) error {
	sub, err := s.js.QueueSubscribe(subject, consumerGroup, func(msg *nats.Msg) {
		wrappedMsg := &Message{
			ID:        msg.Header.Get(nats.MsgIdHdr),
			Subject:   msg.Subject,
			Data:      msg.Data,
			Headers:   convertHeaders(msg.Header),
			Timestamp: time.Now(),
			Ack:       func() error { return msg.Ack() },
			Nack:      func() error { return msg.Nak() },
			Term:      func() error { return msg.Term() },
		}

		if err := handler(ctx, wrappedMsg); err != nil {
			s.logger.Error("handler failed", err,
				observability.String("subject", subject),
				observability.String("message_id", wrappedMsg.ID),
			)
			if err := msg.Nak(); err != nil {
				s.logger.Warn("failed to nack message", observability.Err(err))
			}
		} else {
			if err := msg.Ack(); err != nil {
				s.logger.Warn("failed to ack message", observability.Err(err))
			}
		}
	}, nats.ManualAck())

	if err != nil {
		return fmt.Errorf("failed to subscribe: %w", err)
	}

	s.subs[subject] = sub

	s.logger.Info("subscribed to subject",
		observability.String("subject", subject),
		observability.String("consumer_group", consumerGroup),
	)

	return nil
}

func (s *NATSSubscriber) Unsubscribe(subject string) error {
	if sub, ok := s.subs[subject]; ok {
		if err := sub.Unsubscribe(); err != nil {
			return fmt.Errorf("failed to unsubscribe: %w", err)
		}
		delete(s.subs, subject)
	}
	return nil
}

func (s *NATSSubscriber) Close() error {
	var lastErr error
	for subject := range s.subs {
		if err := s.Unsubscribe(subject); err != nil {
			lastErr = err
		}
	}
	if lastErr != nil {
		return fmt.Errorf("failed to unsubscribe: %w", lastErr)
	}
	return nil
}

// natsPubAckFuture adaptiert nats.PubAckFuture
type natsPubAckFuture struct {
	future nats.PubAckFuture
}

func (f *natsPubAckFuture) Ok() (*PubAck, error) {
	select {
	case ack := <-f.future.Ok():
		if ack == nil {
			return nil, fmt.Errorf("received nil ack")
		}
		return &PubAck{
			Stream:    ack.Stream,
			Sequence:  ack.Sequence,
			Duplicate: ack.Duplicate,
		}, nil
	case err := <-f.future.Err():
		return nil, err
	case <-time.After(5 * time.Second):
		return nil, fmt.Errorf("timeout waiting for pub ack")
	}
}

func (f *natsPubAckFuture) Err() error {
	select {
	case <-f.future.Ok():
		return nil
	case err := <-f.future.Err():
		return err
	case <-time.After(5 * time.Second):
		return fmt.Errorf("timeout waiting for pub ack")
	}
}

func convertHeaders(h nats.Header) map[string]string {
	headers := make(map[string]string)
	for k := range h {
		headers[k] = h.Get(k)
	}
	return headers
}

func ConnectNATS(config Config, logger observability.Logger) (*nats.Conn, error) {
	opts := []nats.Option{
		nats.Name(config.ClientID),
		nats.MaxReconnects(config.MaxReconnects),
		nats.ReconnectWait(config.ReconnectWait),
		nats.Timeout(config.ConnectionTimeout),
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			if err != nil {
				logger.Warn("NATS disconnected", observability.Err(err))
			}
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			logger.Info("NATS reconnected", observability.String("url", nc.ConnectedUrl()))
		}),
	}

	nc, err := nats.Connect(config.URL, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	logger.Info("connected to NATS",
		observability.String("url", config.URL),
		observability.String("client_id", config.ClientID),
	)

	return nc, nil
}
