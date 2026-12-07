package main

import (
	"context"
	"sync"
)

type TaskManager struct {
	mu    sync.Mutex
	tasks map[string]context.CancelFunc
}

type LightID string

type Manager struct {
	lights map[LightID]*Controller
}

type Controller struct {
	commands  chan Command
	Sequences []Sequence
}

type PlaySequence struct {
	Sequence Sequence
}

type Pause struct{}
type Resume struct{}
type Stop struct{}

type CommandType int

const (
	CmdPlaySequence CommandType = iota
	CmdPlayEffect
	CmdPause
	CmdResume
	CmdStop
)

type Command struct {
	Type CommandType
}

type Sequence struct {
	Name  string `json:"name"`
	Steps []Step `json:"steps"`
}

type Step struct {
	Action     string `json:"action"`
	Color      string `json:"color,omitempty"`
	DurationMS int    `json:"duration_ms,omitempty"`
}
