package snowflake

import (
	"fmt"
	"sync"
	"time"
)

const (
	MachineIdBits = 10
	CounterBits   = 12
)

type Generator struct {
	MachineId     int64
	Counter       int64
	LastTimestamp int64
	mu            sync.Mutex
}

func NewGenerator(machineId int64) *Generator {
	if machineId < 0 || machineId >= (1<<MachineIdBits) {
		panic(fmt.Sprintf("Machine ID must be between 0 and %d, got %d", (1<<MachineIdBits)-1, machineId))
	}

	return &Generator{
		MachineId:     machineId,
		LastTimestamp: time.Now().UnixMilli(),
	}
}

func (s *Generator) GenerateID() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := max(time.Now().UnixMilli(), s.LastTimestamp)

	if now > s.LastTimestamp {
		s.Counter = 0
		s.LastTimestamp = now
	}

	if s.Counter >= (1 << CounterBits) {
		for now <= s.LastTimestamp {
			time.Sleep(time.Microsecond)
			now = time.Now().UnixMilli()
		}
		s.Counter = 0
		s.LastTimestamp = now
	}

	id := (now << (MachineIdBits + CounterBits)) | (s.MachineId << CounterBits) | s.Counter
	s.Counter++

	return id
}
