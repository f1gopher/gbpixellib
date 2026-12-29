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
	Init(opcode uint16)
	Step(registers *Registers, memory memory.Memory[uint32]) stepResult
	State() instructionState
	Name() string
}

type instructionState int

const (
	pending instructionState = iota
	parseOpcode
	readExtraOpcodeWord
	readExtraOpcodeForLong
	readValue
	readValueLast2BytesOfLong
	writeValue
	writeValueLast2BytesOfLong
	setFlags
	parseSrcOpcode
	readSrcExtraOpcodeWord
	readSrcExtraOpcodeForLong
	parseDestOpcode
	readDestExtraOpcodeWord
	readDestExtraOpcodeForLong
)

func (i instructionState) String() string {
	return [...]string{"Pending", "Parse Opcode", "Read Extra Opcode Word", "Read Extra Opcode for Long",
		"Read Value", "Read Value Last 2 Bytes of Long", "Write Value", "WriteValue Last 2 Bytes of Long",
		"Set Flags", "Parse Src Opcode", "Read Src Extra Opcode Word", "Read Src Extra Opcode for Long",
		"Parse Dest Opcode", "Read Dest Extra Opcode Word", "Read Dest Extra Opcode for Long"}[i]
}
