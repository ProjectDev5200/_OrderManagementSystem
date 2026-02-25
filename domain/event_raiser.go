package domain

type Event interface {
	EventType() string
}

type EventRaiser struct {
	events []Event
}

func (e *EventRaiser) Raise(event Event) {
	e.events = append(e.events, event)
}

func (e *EventRaiser) Events() []Event {
	return e.events
}

func (e *EventRaiser) Clear() {
	e.events = nil
}
