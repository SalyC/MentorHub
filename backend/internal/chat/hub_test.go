package chat

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestHubBroadcastsToBothClientsInTheSameCourse(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	hub := NewHub()
	go hub.Run(ctx)

	courseID := uuid.New()
	first := &Client{courseID: courseID, send: make(chan *SocketEvent, 1)}
	second := &Client{courseID: courseID, send: make(chan *SocketEvent, 1)}
	otherCourse := &Client{courseID: uuid.New(), send: make(chan *SocketEvent, 1)}

	hub.register <- first
	hub.register <- second
	hub.register <- otherCourse

	message := &Message{ID: uuid.New(), CourseID: courseID, Content: "hello"}
	hub.broadcast <- &SocketEvent{Type: "message", Message: message, CourseID: courseID}

	for _, client := range []*Client{first, second} {
		select {
		case event := <-client.send:
			if event.Message == nil || event.Message.ID != message.ID {
				t.Fatalf("received event = %#v, want message %s", event, message.ID)
			}
		case <-time.After(time.Second):
			t.Fatal("client did not receive the broadcast")
		}
	}

	select {
	case event := <-otherCourse.send:
		t.Fatalf("client in another course received event: %#v", event)
	default:
	}
}
