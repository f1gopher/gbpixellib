package m68000

import (
	"fmt"
)

type not struct {
	singleAddressInstruction

	value uint32
}

func (n *not) Init(opcode uint16) {
	n.init(opcode)

	n.dataRegisterDirect = func(registers *Registers) stepResult {
		switch n.size {
		case byteSize:
			value := registers.GetDReg8(n.address.reg)
			value = ^value
			n.value = uint32(value)
			registers.SetDReg8(n.address.reg, value)
		case wordSize:
			value := registers.GetDReg16(n.address.reg)
			value = ^value
			n.value = uint32(value)
			registers.SetDReg16(n.address.reg, value)
		case longSize:
			n.value = registers.GetDReg32(n.address.reg)
			n.value = ^n.value
			registers.SetDReg32(n.address.reg, n.value)
		}
		nzvc_NegZeroClrClr(registers, n.size, n.value)
		return instructionFinished
	}

	n.readValueLongUpper = func(value uint16) {
		n.value = uint32(^value) << 16
	}

	n.readValueLongLower = func(value uint16, registers *Registers) instructionState {
		n.value = n.value | uint32(^value)
		return writeValue
	}

	n.readValueShort = func(value uint16, registers *Registers) instructionState {
		n.value = uint32(^value)
		return writeValue
	}

	n.readValueByte = func(value uint8, registers *Registers) instructionState {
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
}

func (n *not) Name() string {
	return fmt.Sprintf(
		"not.%s   %s",
		n.size.string(),
		n.address.string())
}
