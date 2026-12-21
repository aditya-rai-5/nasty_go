package message

import (
	"fmt"
	"time"
)

type Message struct {
	ID        string
	Topic     string
	Payload   []byte
	Timestamp time.Time
}

func NewMessage(id string, topic string, payload []byte) (*Message, error) {
	if id == "" {
		return nil, fmt.Errorf("Message ID cannot be empty")
	}
	if topic == "" {
		return nil, fmt.Errorf("Message Topic cannot be empty")
	}
	return &Message{
		ID:        id,
		Topic:     topic,
		Payload:   payload,
		Timestamp: time.Now(),
	}, nil
}

// func MessageParser(m Message) string {
//
// }
