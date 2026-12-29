package m68000

import (
	"fmt"
)

type tst struct {
	singleAddressInstruction

	value uint32
}

func (t *tst) Init(opcode uint16) {
	t.init(opcode)

	t.dataRegisterDirect = func(registers *Registers) stepResult {
		switch t.size {
		case byteSize:
			t.value = uint32(registers.GetDReg8(t.address.reg))
		case wordSize:
			t.value = uint32(registers.GetDReg16(t.address.reg))
		case longSize:
			t.value = uint32(registers.GetDReg32(t.address.reg))
		}
		nzvc_NegZeroClrClr(registers, t.size, t.value)
		return instructionFinished
	}

	t.readValueLongUpper = func(value uint16) {
		t.value = uint32(value) << 16
	}

	t.readValueLongLower = func(value uint16, registers *Registers) instructionState {
		t.value = t.value | uint32(value)
		return setFlags
	}

	t.readValueShort = func(value uint16, registers *Registers) instructionState {
		t.value = uint32(value)
		return setFlags
	}

	t.readValueByte = func(value uint8, registers *Registers) instructionState {
		t.value = uint32(value)
		return setFlags
	}

	t.setFlags = func(registers *Registers) {
		nzvc_NegZeroClrClr(registers, t.size, t.value)
	}
}

func (t *tst) Name() string {
	return fmt.Sprintf(
		"tst.%s   %s",
		t.size.string(),
		t.address.string())
}
