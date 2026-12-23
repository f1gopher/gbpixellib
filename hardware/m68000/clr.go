package m68000

import (
	"fmt"

	"github.com/f1gopher/gbpixellib/hardware/memory"
)

type clr struct {
	opcode     uint16
	length     int
	size       instSize
	dest       addressModeInfo
	cycleCount int
	state      instructionState
}

type instructionState int

const (
	pending instructionState = iota
	parseOpcode
	readExtraOpcodeWord
	readExtraOpcodeForLong
	readValue
	writeValue
	setFlags
)

func (c *clr) Decode(memory memory.Memory[uint32], pc uint32) bool {
	c.size = twoBitSize(c.opcode, 6)
	c.state = parseOpcode
	// c.dest, c.cyclesRemaining = readEffectiveAddressMode2(c.opcode, 0, c.size, memory, pc)
	// return c.cyclesRemaining > 0
	return true
}

func (c *clr) Name() string {
	return fmt.Sprintf(
		"clr.%s   %s",
		c.size.string(),
		c.dest.string())
}

func (c *clr) Length() int {
	return c.length
}

func (c *clr) Step(registers *Registers, memory memory.Memory[uint32]) stepResult {
	c.cycleCount++

	switch c.state {
	case parseOpcode:
		anotherReadNeeded := false
		c.dest, anotherReadNeeded = readAddressMode3(c.opcode, c.size, memory, registers, 3, 0)

		if anotherReadNeeded {
			c.state = readExtraOpcodeWord
		} else {
			if c.dest.mode == dataRegisterDirect {
				switch c.size {
				case byteSize:
					registers.SetDReg8(c.dest.reg, 0)
				case wordSize:
					registers.SetDReg16(c.dest.reg, 0)
				case longSize:
					registers.SetDReg32(c.dest.reg, 0)
				}
				registers.setFlag(N, false)
				registers.setFlag(Z, true)
				registers.setFlag(V, false)
				registers.setFlag(C, false)
				return instructionFinished
			}
			c.state = readValue
		}
	case readExtraOpcodeWord:
		if c.dest.parseExtraOpcodeData(registers) {
			c.state = readExtraOpcodeForLong
		} else {
			c.state = readValue
		}
	case readExtraOpcodeForLong:
		c.dest.parseExtraOpcodeForLong(registers)
		c.state = readValue
	case readValue:
		// TODO - this makes no sense doing it here
		if c.size == wordSize && c.dest.mode == addressRegisterIndirectWithPreDecrement {
			registers.trailingPC = registers.Get32(PC) - 2
		}
		if c.dest.mode == absoluteWord || c.dest.mode == absoluteLong {
			registers.trailingPC = registers.Get32(PC) - 4
		}

		// Long does the increment after the read
		if c.size == longSize {
			err, _ := readShortFromMemory(c.dest.finalAddress, registers, memory)
			if err == addressError {
				return addressErrorException
			}
		}

		// Post increment must happen before read
		if c.dest.mode == addressRegisterIndirectWithPostIncrement {
			regAddress := c.dest.finalAddress
			switch c.size {
			case byteSize:
				// If stack pointer register then offset by 2 to keep things aligned
				// 7 is the stack register
				if c.dest.reg == 7 {
					regAddress += 2
				} else {
					regAddress += 1
				}
			case wordSize:
				regAddress += 2
			case longSize:
				regAddress += 4
			}
			// Post increment address used
			registers.SetAReg32(c.dest.reg, regAddress)
		}

		// Word does the increment before the read
		// For byte we can never have an invalid read error so no need to actually read
		if c.size == wordSize {
			err, _ := readShortFromMemory(c.dest.finalAddress, registers, memory)
			if err == addressError {
				return addressErrorException
			}
		}

		c.state = writeValue
	case writeValue:
		err := writeToMemory(c.dest.finalAddress, registers, memory, 0, c.size)
		if err == addressError {
			return addressErrorException
		}
		c.state = setFlags
	case setFlags:
		registers.setFlag(N, false)
		registers.setFlag(Z, true)
		registers.setFlag(V, false)
		registers.setFlag(C, false)
		return instructionFinished
	}

	return moreCyclesNeeded

	// c.cyclesRemaining--
	//
	// // CLR reads the address value first and then writes 0 to it
	//
	//	if c.cyclesRemaining > 1 {
	//		return moreCyclesNeeded
	//	}
	//
	//	if c.cyclesRemaining == 1 {
	//		err := c.dest.readValueWithSize(registers, memory, c.size)
	//		if err == addressError {
	//			return addressErrorException
	//		}
	//
	//		return moreCyclesNeeded
	//	}
	//
	// err := c.dest.setValueWithSize(registers, memory, 0, c.size)
	// if err == addressError {
	//
	//		return addressErrorException
	//	}
	//
	// registers.setFlag(N, false)
	// registers.setFlag(Z, true)
	// registers.setFlag(V, false)
	// registers.setFlag(C, false)
	// return instructionFinished
}
