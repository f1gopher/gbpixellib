package m68000

import (
	"fmt"

	"github.com/f1gopher/gbpixellib/hardware/memory"
)

type tst struct {
	length int
	size   instSize
	src    addressModeInfo
	opcode uint16
	state  instructionState
	value  uint32
}

func (t *tst) Decode(memory memory.Memory[uint32], pc uint32) bool {
	// TODO - can move this into Step() parseOpcode state and remove the function completely?
	t.size = twoBitSize(t.opcode, 6)
	t.state = parseOpcode
	return true
}

// func CreateTST(value uint16, code []uint8, codeOffset int) *tst {
// 	size := twoBitSize(value, 6)
// 	src, _, instSize := readEffectiveAddressMode(value, 0, size, code, codeOffset, codeOffset)
//
// 	if src.mode == addressRegisterDirect ||
// 		src.mode == programCounterIndirectWithDisplacement ||
// 		src.mode == preIndexedImediate ||
// 		src.mode == programCounterIndirectWithIndex8bitDisplacement {
// 		return nil
// 	}
//
// 	return &tst{
// 		length: 2 + instSize,
// 		size:   size,
// 		src:    src,
// 	}
// }

func (t *tst) Name() string {
	return fmt.Sprintf(
		"tst.%s   %s",
		t.size.string(),
		t.src.string())
}

func (t *tst) Length() int {
	return t.length
}

func (t *tst) Step(registers *Registers, memory memory.Memory[uint32]) stepResult {
	switch t.state {
	case parseOpcode:
		anotherReadNeeded := false
		t.src, anotherReadNeeded = readEffectiveAddressMode3(t.opcode, t.size, memory, registers)

		if anotherReadNeeded {
			t.state = readExtraOpcodeWord
		} else {
			t.state = readValue
		}

	case readValue:

	case setFlags:
		nzvc_NegZeroOverflowClr(registers, t.size, t.value)
		return instructionFinished
	}

	return moreCyclesNeeded
}
