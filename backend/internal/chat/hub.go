package chat

import "context"

type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan *SocketEvent
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan *SocketEvent, 64),
	}
}

func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			for client := range h.clients {
				close(client.send)
				delete(h.clients, client)
			}
			return
		case client := <-h.register:
			h.clients[client] = true
		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
		case event := <-h.broadcast:
			if event.Target != nil {
				if _, ok := h.clients[event.Target]; ok {
					h.sendToClient(event.Target, event)
				}
				continue
			}
			for client := range h.clients {
				if client.courseID == event.CourseID {
					h.sendToClient(client, event)
				}
			}
		}
	}
}

func (h *Hub) sendToClient(client *Client, event *SocketEvent) {
	select {
	case client.send <- event:
	default:
		close(client.send)
		delete(h.clients, client)
	}
}
