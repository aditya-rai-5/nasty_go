package message

import (
	"testing"
)

func TestNewMessage(t *testing.T) {
	msg, Err := NewMessage(
		"202",
		"Hello",
		[]byte("hello world"),
	)

	if Err != nil {
		t.Errorf("something wrong happened")
	}
	if msg.ID != "202" {
		t.Errorf("Unexpected ID %s", msg.ID)
	}

	if msg.Topic != "Hello" {
		t.Errorf("Unexpected Topic %s", msg.Topic)
	}
	if string(msg.Payload) != "hello world" {
		t.Errorf("enexpected payload %s", msg.Payload)
	}
	if msg.Timestamp.IsZero() {
		t.Errorf("Expected Timestamp to be inititalized")
	}
}
