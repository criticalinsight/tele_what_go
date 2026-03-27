package bridge

import (
	"fmt"
	"time"
)

// Event represents a system event (log, stat, fwd_item, etc).
type Event struct {
	Type      string      `json:"type"`
	Timestamp string      `json:"timestamp"`
	Payload   interface{} `json:"payload"`
}

// EventBus handles the distribution of system events to observers (UI, Logs).
type EventBus struct {
	events chan Event
}

func NewEventBus(bufferSize int) *EventBus {
	return &EventBus{
		events: make(chan Event, bufferSize),
	}
}

func (eb *EventBus) Emit(typ string, payload interface{}) {
	select {
	case eb.events <- Event{
		Type:      typ,
		Timestamp: time.Now().Format("15:04:05"),
		Payload:   payload,
	}:
	default:
		// Drop event if buffer is full to prevent logic blockage
	}
}

func (eb *EventBus) Events() <-chan Event {
	return eb.events
}

func (eb *EventBus) Log(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	eb.Emit("log", msg)
}
