package m68000

import (
	"fmt"
)

type neg struct {
	singleAddressInstruction

	value    uint32
	overflow bool
}

func (n *neg) Init(opcode uint16) {
	n.init(opcode)

	n.dataRegisterDirect = func(registers *Registers) stepResult {
		switch n.size {
		case byteSize:
			value := registers.GetDReg8(n.address.reg)
			value = 0 - value
			n.value = uint32(value)
			n.overflow8Bit(value)
			registers.SetDReg8(n.address.reg, value)

		case wordSize:
			value := registers.GetDReg16(n.address.reg)
			value = 0 - value
			n.value = uint32(value)
			n.overflow16Bit(value)
			registers.SetDReg16(n.address.reg, value)

		case longSize:
			n.value = registers.GetDReg32(n.address.reg)
			n.value = 0 - n.value
			n.overflow32Bit(n.value)
			registers.SetDReg32(n.address.reg, n.value)
		}

		xnzvc_CarryNegZeroOverflowZero(registers, n.size, n.value, n.overflow)
		return instructionFinished
	}

	n.readValueLongUpper = func(value uint16) {
		n.value = uint32(value) << 16
	}

	n.readValueLongLower = func(value uint16, registers *Registers) instructionState {
		n.value = n.value | uint32(value)
		n.value = 0 - n.value
		n.overflow32Bit(n.value)
		return writeValue
	}

	n.readValueShort = func(value uint16, registers *Registers) instructionState {
		n.value = uint32(0 - value)
		n.overflow16Bit(value)
		return writeValue
	}

	n.readValueByte = func(value uint8, registers *Registers) instructionState {
		n.value = uint32(0 - value)
		n.overflow8Bit(value)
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
		xnzvc_CarryNegZeroOverflowZero(registers, n.size, n.value, n.overflow)
	}
}

func (n *neg) Name() string {
	return fmt.Sprintf("neg.%s   %s", n.size.string(), n.address.string())
}

func (n *neg) overflow8Bit(value uint8) {
	n.overflow = value == 0x80
}

func (n *neg) overflow16Bit(value uint16) {
	n.overflow = value == 0x8088
}

func (n *neg) overflow32Bit(value uint32) {
	n.overflow = value == 0x80000000
}
