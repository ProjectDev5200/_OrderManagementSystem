package domain

// Event represents a domain event.
type Event interface {
	EventType() string
}

// EventRaiser collects domain events.
type EventRaiser struct {
	events []Event
}

// Raise adds an event to the collection.
func (e *EventRaiser) Raise(event Event) {
	e.events = append(e.events, event)
}

// Events returns all raised events.
func (e *EventRaiser) Events() []Event {
	return e.events
}

// Clear removes all events.
func (e *EventRaiser) Clear() {
	e.events = nil
}
