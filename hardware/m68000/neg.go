package m68000

import (
	"fmt"
)

type neg struct {
	instructionStateMachine

	value uint32
}

func (n *neg) Init(opcode uint16) {
	n.init(opcode)

	n.dataRegisterDirect = func(registers *Registers) stepResult {
		switch n.size {
		case byteSize:
			value := registers.GetDReg8(n.src.reg)
			value = 0 - value
			n.value = uint32(value)
			registers.SetDReg8(n.src.reg, value)

		case wordSize:
			value := registers.GetDReg16(n.src.reg)
			value = 0 - value
			n.value = uint32(value)
			registers.SetDReg16(n.src.reg, value)

		case longSize:
			n.value = registers.GetDReg32(n.src.reg)
			n.value = 0 - n.value
			registers.SetDReg32(n.src.reg, n.value)
		}

		xnzvc_CarryNegZeroOverZero(registers, n.size, n.value)
		return instructionFinished
	}

	n.readValueLongUpper = func(value uint16) {
		n.value = uint32(value) << 16
	}

	n.readValueLongLower = func(value uint16) instructionState {
		n.value = n.value | uint32(value)
		n.value = 0 - n.value
		return writeValue
	}

	n.readValueShort = func(value uint16) instructionState {
		n.value = uint32(0 - value)
		return writeValue
	}

	n.readValueByte = func(value uint8) instructionState {
		n.value = uint32(0 - value)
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
		xnzvc_CarryNegZeroOverZero(registers, n.size, n.value)
	}
}

func (n *neg) Name() string {
	return fmt.Sprintf("neg.%s   %s", n.size.string(), n.src.string())
}
