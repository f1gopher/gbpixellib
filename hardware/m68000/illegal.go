package m68000

import "github.com/f1gopher/gbpixellib/hardware/memory"

type illegal struct{}

func CreateILLEGAL() *illegal {
	return &illegal{}
}

func (i *illegal) Decode(memory memory.Memory[uint32], pc uint32) bool {
	return false
}

func (i *illegal) Name() string {
	return ""
}

func (i *illegal) Length() int {
	return 2
}

func (i *illegal) State() instructionState {
	return parseOpcode
}

func (i *illegal) Step(registers *Registers, memory memory.Memory[uint32]) stepResult {
	return instructionFinished
}
