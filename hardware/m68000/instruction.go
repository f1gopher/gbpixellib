package m68000

import (
	"github.com/f1gopher/gbpixellib/hardware/memory"
)

type stepResult int

const (
	instructionFinished stepResult = iota
	moreCyclesNeeded
	addressErrorException
)

type instruction interface {
	Name() string
	Length() int
	Decode(memory memory.Memory[uint32], pc uint32) bool
	Step(registers *Registers, memory memory.Memory[uint32]) stepResult
}

type instructionState int

const (
	pending instructionState = iota
	parseOpcode
	readExtraOpcodeWord
	readExtraOpcodeForLong
	readValue
	writeValue
	writeValueLast2BytesOfLong
	setFlags
)
