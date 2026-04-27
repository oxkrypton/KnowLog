package agent

import "time"

type Event struct {
	Timestamp time.Time
	Type      string
	Content   string
	Metadata  map[string]string
}

type Reader interface {
	ParseLine(line []byte) (*Event, error)
	Extensions() []string
}
