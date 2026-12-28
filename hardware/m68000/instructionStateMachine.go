package m68000

import "github.com/f1gopher/gbpixellib/hardware/memory"

type instructionStateMachine struct {
	opcode uint16
	length int
	size   instSize
	src    addressModeInfo
	state  instructionState

	dataRegisterDirect  func(registers *Registers) stepResult
	readValueLongUpper  func(value uint16)
	readValueLongLower  func(value uint16, registers *Registers) instructionState
	readValueShort      func(value uint16, registers *Registers) instructionState
	readValueByte       func(value uint8, registers *Registers) instructionState
	writeValueLongUpper func() uint16
	writeValueLongLower func() (value uint16, state instructionState)
	writeValue          func() (value uint16, state instructionState)
	setFlags            func(registers *Registers)
}

func (i *instructionStateMachine) init(opcode uint16) {
	i.opcode = opcode
	i.size = twoBitSize(i.opcode, 6)
	i.state = parseOpcode
}

func (i *instructionStateMachine) Length() int {
	return i.length
}

func (i *instructionStateMachine) State() instructionState {
	return i.state
}

func (i *instructionStateMachine) Step(registers *Registers, memory memory.Memory[uint32]) stepResult {
	switch i.state {
	case parseOpcode:
		anotherReadNeeded := false
		i.src, anotherReadNeeded = readEffectiveAddressMode3(i.opcode, i.size, memory, registers)

		if anotherReadNeeded {
			i.state = readExtraOpcodeWord
		} else {
			if i.src.mode == dataRegisterDirect {
				return i.dataRegisterDirect(registers)
			}
			i.state = readValue
		}
	case readExtraOpcodeWord:
		if i.src.parseExtraOpcodeData(registers) {
			i.state = readExtraOpcodeForLong
		} else {
			i.state = readValue
		}
	case readExtraOpcodeForLong:
		i.src.parseExtraOpcodeForLong(registers)
		i.state = readValue
	case readValue:
		// TODO - this makes no sense doing it here
		if i.size == wordSize && i.src.mode == addressRegisterIndirectWithPreDecrement {
			registers.trailingPC = registers.Get32(PC) - 2
		}
		if i.src.mode == absoluteWord || i.src.mode == absoluteLong {
			registers.trailingPC = registers.Get32(PC) - 4
		}

		// Long does the increment after the read
		if i.size == longSize {
			err, value := readShortFromMemory(i.src.finalAddress, registers, memory)
			if err == addressError {
				return addressErrorException
			}
			i.readValueLongUpper(value)
		}

		// Post increment must happen before read
		if i.src.mode == addressRegisterIndirectWithPostIncrement {
			regAddress := i.src.finalAddress
			switch i.size {
			case byteSize:
				// If stack pointer register then offset by 2 to keep things aligned
				// 7 is the stack register
				if i.src.reg == 7 {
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
			registers.SetAReg32(i.src.reg, regAddress)
		}

		if i.size == byteSize {
			value := readByteFromMemory(i.src.finalAddress, registers, memory)
			i.state = i.readValueByte(value, registers)
		} else if i.size == wordSize {
			err, value := readShortFromMemory(i.src.finalAddress, registers, memory)
			if err == addressError {
				return addressErrorException
			}

			i.state = i.readValueShort(value, registers)
		} else {
			i.state = readValueLast2BytesOfLong
		}

	case readValueLast2BytesOfLong:
		// Now read the low 2 bytes and combine
		err, value := readShortFromMemory(i.src.finalAddress+2, registers, memory)
		if err == addressError {
			return addressErrorException
		}
		i.state = i.readValueLongLower(value, registers)

	case writeValue:
		// We can only write max 2 bytes in one bus cycle so need to split longs
		if i.size == longSize {
			// Write the upper two bytes first
			value := i.writeValueLongUpper()
			err := writeToMemory(i.src.finalAddress, registers, memory, value, wordSize)
			if err == addressError {
				return addressErrorException
			}
			i.state = writeValueLast2BytesOfLong
		} else {
			value, state := i.writeValue()
			err := writeToMemory(i.src.finalAddress, registers, memory, value, i.size)
			if err == addressError {
				return addressErrorException
			}
			i.state = state
		}
	case writeValueLast2BytesOfLong:
		// Second half of a long
		value, state := i.writeValueLongLower()
		err := writeToMemory(i.src.finalAddress+2, registers, memory, value, wordSize)
		if err == addressError {
			return addressErrorException
		}
		i.state = state
	case setFlags:
		i.setFlags(registers)
		return instructionFinished
	}

	return moreCyclesNeeded
}
