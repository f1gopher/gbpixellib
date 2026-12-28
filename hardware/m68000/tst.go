package m68000

import (
	"fmt"

	"github.com/f1gopher/gbpixellib/hardware/memory"
)

type tst struct {
	instructionStateMachine

	value uint32
}

func (t *tst) Decode(memory memory.Memory[uint32], pc uint32) bool {
	t.init()

	t.dataRegisterDirect = func(registers *Registers) stepResult {
		switch t.size {
		case byteSize:
			t.value = uint32(registers.GetDReg8(t.src.reg))
		case wordSize:
			t.value = uint32(registers.GetDReg16(t.src.reg))
		case longSize:
			t.value = uint32(registers.GetDReg32(t.src.reg))
		}
		nzvc_NegZeroOverflowClr(registers, t.size, t.value)
		return instructionFinished
	}

	t.readValueLongUpper = func(value uint16) {
		t.value = uint32(value) << 16
	}

	t.readValueLongLower = func(value uint16) instructionState {
		t.value = t.value | uint32(value)
		return setFlags
	}

	t.readValueShort = func(value uint16) instructionState {
		t.value = uint32(value)
		return setFlags
	}

	t.readValueByte = func(value uint8) instructionState {
		t.value = uint32(value)
		return setFlags
	}

	t.setFlags = func(registers *Registers) {
		nzvc_NegZeroClrClr(registers, t.size, t.value)
	}

	return true
}

func (t *tst) Name() string {
	return fmt.Sprintf(
		"tst.%s   %s",
		t.size.string(),
		t.src.string())
}
