package m68000

import (
	"fmt"

	"github.com/f1gopher/gbpixellib/hardware/memory"
)

type not struct {
	opcode uint16
	length int
	size   instSize
	src    addressModeInfo
	state  instructionState
	value  uint32
}

func (n *not) Decode(memory memory.Memory[uint32], pc uint32) bool {
	n.size = twoBitSize(n.opcode, 6)
	n.state = parseOpcode
	return true
}

func (n *not) Name() string {
	return fmt.Sprintf(
		"not.%s   %s",
		n.size.string(),
		n.src.string())
}

func (n *not) Length() int {
	return n.length
}

func (n *not) State() instructionState {
	return n.state
}

func (n *not) Step(registers *Registers, memory memory.Memory[uint32]) stepResult {
	switch n.state {
	case parseOpcode:
		anotherReadNeeded := false
		n.src, anotherReadNeeded = readEffectiveAddressMode3(n.opcode, n.size, memory, registers)

		if anotherReadNeeded {
			n.state = readExtraOpcodeWord
		} else {
			if n.src.mode == dataRegisterDirect {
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
			n.state = readValue
		}
	case readExtraOpcodeWord:
		if n.src.parseExtraOpcodeData(registers) {
			n.state = readExtraOpcodeForLong
		} else {
			n.state = readValue
		}
	case readExtraOpcodeForLong:
		n.src.parseExtraOpcodeForLong(registers)
		n.state = readValue
	case readValue:
		// TODO - this makes no sense doing it here
		if n.size == wordSize && n.src.mode == addressRegisterIndirectWithPreDecrement {
			registers.trailingPC = registers.Get32(PC) - 2
		}
		if n.src.mode == absoluteWord || n.src.mode == absoluteLong {
			registers.trailingPC = registers.Get32(PC) - 4
		}

		// Long does the increment after the read
		if n.size == longSize {
			err, value := readShortFromMemory(n.src.finalAddress, registers, memory)
			if err == addressError {
				return addressErrorException
			}
			n.value = uint32(^value) << 16
		}

		// Post increment must happen before read
		if n.src.mode == addressRegisterIndirectWithPostIncrement {
			regAddress := n.src.finalAddress
			switch n.size {
			case byteSize:
				// If stack pointer register then offset by 2 to keep things aligned
				// 7 is the stack register
				if n.src.reg == 7 {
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
			registers.SetAReg32(n.src.reg, regAddress)
		}

		if n.size == byteSize {
			value := readByteFromMemory(n.src.finalAddress, registers, memory)
			n.value = uint32(^value)
			n.state = writeValue
		} else if n.size == wordSize {
			err, value := readShortFromMemory(n.src.finalAddress, registers, memory)
			if err == addressError {
				return addressErrorException
			}

			n.value = uint32(^value)
			n.state = writeValue
		} else {
			n.state = readValueLast2BytesOfLong
		}

	case readValueLast2BytesOfLong:
		// Now read the low 2 bytes and combine
		err, value := readShortFromMemory(n.src.finalAddress+2, registers, memory)
		if err == addressError {
			return addressErrorException
		}
		n.value = n.value | uint32(^value)
		n.state = writeValue

	case writeValue:
		// We can only write max 2 bytes in one bus cycle so need to split longs
		if n.size == longSize {
			// Write the upper two bytes first
			err := writeToMemory(n.src.finalAddress, registers, memory, n.value>>16, wordSize)
			if err == addressError {
				return addressErrorException
			}
			n.state = writeValueLast2BytesOfLong
		} else {
			err := writeToMemory(n.src.finalAddress, registers, memory, n.value, n.size)
			if err == addressError {
				return addressErrorException
			}
			n.state = setFlags
		}
	case writeValueLast2BytesOfLong:
		// Second half of a long
		err := writeToMemory(n.src.finalAddress+2, registers, memory, n.value, wordSize)
		if err == addressError {
			return addressErrorException
		}
		n.state = setFlags
	case setFlags:
		nzvc_NegZeroClrClr(registers, n.size, n.value)
		return instructionFinished
	}

	return moreCyclesNeeded
}
