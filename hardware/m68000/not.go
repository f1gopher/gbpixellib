package m68000

import (
	"fmt"

	"github.com/f1gopher/gbpixellib/hardware/memory"
)

type not struct {
	instructionStateMachine

	value uint32
}

func (n *not) Decode(memory memory.Memory[uint32], pc uint32) bool {
	n.init()

	n.dataRegisterDirect = func(registers *Registers) stepResult {
		switch n.size {
		case byteSize:
			value := registers.GetDReg8(n.src.reg)
			value = ^value
			n.value = uint32(value)
			registers.SetDReg8(n.src.reg, value)
		case wordSize:
			value := registers.GetDReg16(n.src.reg)
			value = ^value
			n.value = uint32(value)
			registers.SetDReg16(n.src.reg, value)
		case longSize:
			value := registers.GetDReg32(n.src.reg)
			value = ^value
			n.value = value
			registers.SetDReg32(n.src.reg, value)
		}
		nzvc_NegZeroClrClr(registers, n.size, n.value)
		return instructionFinished
	}

	n.readValueLongUpper = func(value uint16) {
		n.value = uint32(^value) << 16
	}

	n.readValueLongLower = func(value uint16) instructionState {
		n.value = n.value | uint32(^value)
		return writeValue
	}

	n.readValueShort = func(value uint16) instructionState {
		n.value = uint32(^value)
		return writeValue
	}

	n.readValueByte = func(value uint8) instructionState {
		n.value = uint32(^value)
		return writeValue
	}

	n.writeValueLongUpper = func() uint16 {
		return uint16(n.value >> 16)
	}

	n.writeValueLongLower = func() (value uint16, state instructionState) {
		return uint16(n.value), setFlags
	}

	n.writeValue = func() (value uint16, state instructionState) {
		return uint16(n.value), setFlags
	}

	n.setFlags = func(registers *Registers) {
		nzvc_NegZeroClrClr(registers, n.size, n.value)
	}

	return true
}

func (n *not) Name() string {
	return fmt.Sprintf(
		"not.%s   %s",
		n.size.string(),
		n.src.string())
}
