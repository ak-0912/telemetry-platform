package queue

import (
	"context"
	"testing"
)

func TestMockClientPullAndAck(t *testing.T) {
	c := NewMockClient()
	c.queue = [][]byte{[]byte(`{"x":1}`)}

	msgs, err := c.Pull(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 1 {
		t.Fatalf("messages: %d", len(msgs))
	}
	if err := msgs[0].Ack(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := msgs[0].Retry(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
	if err := msgs[0].Reject(context.Background()); err != nil {
		t.Fatal(err)
	}

	again, err := c.Pull(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 0 {
		t.Fatalf("expected empty queue, got %d", len(again))
	}
}
