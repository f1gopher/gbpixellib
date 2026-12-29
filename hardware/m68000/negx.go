package m68000

import (
	"fmt"
)

type negx struct {
	singleAddressInstruction

	value    uint32
	xFlag    bool
	overflow bool
	borrow   bool
}

func (n *negx) Init(opcode uint16) {
	n.init(opcode)

	n.dataRegisterDirect = func(registers *Registers) stepResult {
		n.xFlag = registers.getFlag(X)

		switch n.size {
		case byteSize:
			value := registers.GetDReg8(n.address.reg)
			value = n.negx8Bit(value)
			n.value = uint32(value)
			registers.SetDReg8(n.address.reg, value)

		case wordSize:
			value := registers.GetDReg16(n.address.reg)
			value = n.negx16Bit(value)
			n.value = uint32(value)
			registers.SetDReg16(n.address.reg, value)

		case longSize:
			n.value = registers.GetDReg32(n.address.reg)
			n.value = n.negx32Bit(n.value)
			registers.SetDReg32(n.address.reg, n.value)
		}

		xnzvc_CarryNegNonZeroOverflowBorrow(registers, n.size, n.value, n.overflow, n.borrow)
		return instructionFinished
	}

	n.readValueLongUpper = func(value uint16) {
		n.value = uint32(value) << 16
	}

	n.readValueLongLower = func(value uint16, registers *Registers) instructionState {
		n.xFlag = registers.getFlag(X)
		n.value = n.value | uint32(value)
		n.value = n.negx32Bit(n.value)
		return writeValue
	}

	n.readValueShort = func(value uint16, registers *Registers) instructionState {
		n.xFlag = registers.getFlag(X)
		n.value = uint32(n.negx16Bit(value))
		return writeValue
	}

	n.readValueByte = func(value uint8, registers *Registers) instructionState {
		n.xFlag = registers.getFlag(X)
		n.value = uint32(n.negx8Bit(value))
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
		xnzvc_CarryNegNonZeroOverflowBorrow(registers, n.size, n.value, n.overflow, n.borrow)
	}
}

func (n *negx) Name() string {
	return fmt.Sprintf(
		"negx.%s  %s",
		n.size.string(),
		n.address.string())
}

func (n *negx) negx8Bit(value uint8) uint8 {
	var x uint8 = 0
	if n.xFlag {
		x = 1
	}
	n.borrow = value != 0 || x != 0
	n.overflow = value == 0x80 && x == 0
	return 0 - value - x
}

func (n *negx) negx16Bit(value uint16) uint16 {
	var x uint16 = 0
	if n.xFlag {
		x = 1
	}
	n.borrow = value != 0 || x != 0
	n.overflow = value == 0x8000 && x == 0
	return 0 - value - x
}

func (n *negx) negx32Bit(value uint32) uint32 {
	var x uint32 = 0
	if n.xFlag {
		x = 1
	}
	n.borrow = value != 0 || x != 0
	n.overflow = value == 0x80000000 && x == 0
	return 0 - value - x
}
