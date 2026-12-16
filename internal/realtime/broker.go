package realtime

import (
	"encoding/json"
	"sync"
	"time"
)

type NotificationEvent struct {
	ID           int64     `json:"id"`
	TicketCode   string    `json:"ticket_code"`
	Title        string    `json:"title"`
	Category     string    `json:"category"`
	Priority     string    `json:"priority"`
	ReporterName string    `json:"reporter_name"`
	ReporterRole string    `json:"reporter_role"`
	RoomName     string    `json:"room_name"`
	PhotoURL     string    `json:"photo_url"`
	Source       string    `json:"source"` // "public" | "portal"
	CreatedAt    time.Time `json:"created_at"`
}

type Broker struct {
	mu      sync.RWMutex
	clients map[chan []byte]struct{}
	recent  []NotificationEvent
}

func NewBroker() *Broker {
	return &Broker{
		clients: make(map[chan []byte]struct{}),
		recent:  make([]NotificationEvent, 0, 20),
	}
}

func (b *Broker) Subscribe() chan []byte {
	ch := make(chan []byte, 16)
	b.mu.Lock()
	b.clients[ch] = struct{}{}
	b.mu.Unlock()
	return ch
}

func (b *Broker) Unsubscribe(ch chan []byte) {
	b.mu.Lock()
	if _, ok := b.clients[ch]; ok {
		delete(b.clients, ch)
		close(ch)
	}
	b.mu.Unlock()
}

func (b *Broker) Broadcast(ev NotificationEvent) {
	b.mu.Lock()
	b.recent = append([]NotificationEvent{ev}, b.recent...)
	if len(b.recent) > 20 {
		b.recent = b.recent[:20]
	}
	data, err := json.Marshal(ev)
	if err == nil {
		for ch := range b.clients {
			select {
			case ch <- data:
			default:
				// Lewati client lambat agar tidak memblokir broadcast
			}
		}
	}
	b.mu.Unlock()
}

func (b *Broker) Recent() []NotificationEvent {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]NotificationEvent, len(b.recent))
	copy(out, b.recent)
	return out
}
