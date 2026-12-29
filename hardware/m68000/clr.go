package m68000

import (
	"fmt"
)

type clr struct {
	singleAddressInstruction
}

func (c *clr) Init(opcode uint16) {
	c.init(opcode)

	c.dataRegisterDirect = func(registers *Registers) stepResult {
		switch c.size {
		case byteSize:
			registers.SetDReg8(c.address.reg, 0)
		case wordSize:
			registers.SetDReg16(c.address.reg, 0)
		case longSize:
			registers.SetDReg32(c.address.reg, 0)
		}
		setCLRFlags(registers)
		return instructionFinished
	}

	c.readValueLongUpper = func(value uint16) {}

	c.readValueLongLower = func(value uint16, registers *Registers) instructionState {
		return writeValue
	}

	c.readValueShort = func(value uint16, registers *Registers) instructionState {
		return writeValue
	}

	c.readValueByte = func(value uint8, registers *Registers) instructionState {
		return writeValue
	}

	c.writeValueLongUpper = func() uint16 {
		return 0
	}

	c.writeValueLongLower = func() (value uint16, state instructionState) {
		return 0, setFlags
	}

	c.writeValue = func() (value uint16, state instructionState) {
		return 0, setFlags
	}

	c.setFlags = setCLRFlags
}

func (c *clr) Name() string {
	return fmt.Sprintf(
		"clr.%s   %s",
		c.size.string(),
		c.address.string())
}

func setCLRFlags(registers *Registers) {
	registers.setFlag(N, false)
	registers.setFlag(Z, true)
	registers.setFlag(V, false)
	registers.setFlag(C, false)
}
