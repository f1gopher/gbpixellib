package m68000

import (
	"fmt"

	"github.com/f1gopher/gbpixellib/hardware/memory"
)

type clr struct {
	instructionStateMachine
}

func (c *clr) Decode(memory memory.Memory[uint32], pc uint32) bool {
	c.init()

	c.dataRegisterDirect = func(registers *Registers) stepResult {
		switch c.size {
		case byteSize:
			registers.SetDReg8(c.src.reg, 0)
		case wordSize:
			registers.SetDReg16(c.src.reg, 0)
		case longSize:
			registers.SetDReg32(c.src.reg, 0)
		}
		setCLRFlags(registers)
		return instructionFinished
	}

	c.readValueLongUpper = func(value uint16) {}

	c.readValueLongLower = func(value uint16) instructionState {
		return writeValue
	}

	c.readValueShort = func(value uint16) instructionState {
		return writeValue
	}

	c.readValueByte = func(value uint8) instructionState {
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
	return true
}

func (c *clr) Name() string {
	return fmt.Sprintf(
		"clr.%s   %s",
		c.size.string(),
		c.src.string())
}

func setCLRFlags(registers *Registers) {
	registers.setFlag(N, false)
	registers.setFlag(Z, true)
	registers.setFlag(V, false)
	registers.setFlag(C, false)
}
