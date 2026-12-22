package main

import "fmt"

type ValidationError struct {
	Field string
}

func (e *ValidationError) Error() string {
	return "invalid field: " + e.Field
}

type Event struct {
	ID      int64
	Payload string
}

func (e *Event) Describe() string {
	return fmt.Sprintf("event:%d", e.ID)
}

type Describer interface {
	Describe() string
}

func validateEvent(ev Event) error {
	var err *ValidationError
	if ev.ID <= 0 {
		err = &ValidationError{Field: "id"}
	}
	return err
}

func recordMetric(name string, value any) {
	_ = name
	_ = value
}

func processBatch(events []Event) {
	for i := range events {
		if err := validateEvent(events[i]); err != nil {
			fmt.Println("validation failed:", err)
			continue
		}
		recordMetric("event_id", events[i].ID)
		recordMetric("event_size", len(events[i].Payload))
		recordMetric("event_struct", events[i])
	}
}

func logDescriber(d Describer) {
	fmt.Println(d.Describe())
}

func main() {
	events := []Event{
		{ID: 1, Payload: "ok"},
		{ID: 2, Payload: "world"},
	}
	processBatch(events)

	ev := Event{ID: 42, Payload: "test"}
	logDescriber(ev)
}
