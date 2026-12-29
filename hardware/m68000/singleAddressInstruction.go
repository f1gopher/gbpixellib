package m68000

import "github.com/f1gopher/gbpixellib/hardware/memory"

type singleAddressInstruction struct {
	opcode  uint16
	size    instSize
	address addressModeInfo
	state   instructionState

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

func (i *singleAddressInstruction) init(opcode uint16) {
	i.opcode = opcode
	i.size = twoBitSize(i.opcode, 6)
	i.state = parseOpcode
}

func (i *singleAddressInstruction) State() instructionState {
	return i.state
}

func (i *singleAddressInstruction) Step(registers *Registers, memory memory.Memory[uint32]) stepResult {
	switch i.state {
	case parseOpcode:
		anotherReadNeeded := false
		i.address, anotherReadNeeded = readEffectiveAddressMode3(i.opcode, i.size, memory, registers)

		if anotherReadNeeded {
			i.state = readExtraOpcodeWord
		} else {
			if i.address.mode == dataRegisterDirect {
				return i.dataRegisterDirect(registers)
			}
			i.state = readValue
		}
	case readExtraOpcodeWord:
		needsLong := i.address.parseExtraOpcodeData(registers)
		if i.address.mode == absoluteWord {
			registers.commitPC()
		}
		if needsLong {
			i.state = readExtraOpcodeForLong
		} else {
			i.state = readValue
		}
	case readExtraOpcodeForLong:
		i.address.parseExtraOpcodeForLong(registers)
		if i.address.mode == absoluteLong {
			registers.commitPC()
		}
		i.state = readValue
	case readValue:
		if i.size == wordSize && i.address.mode == addressRegisterIndirectWithPreDecrement {
			registers.commitPC()
		}

		// Long does the increment after the read
		if i.size == longSize {
			err, value := readShortFromDataMemory(i.address.finalAddress, registers, memory)
			if err == addressError {
				return addressErrorException
			}
			i.readValueLongUpper(value)
		}

		// Post increment must happen before read
		if i.address.mode == addressRegisterIndirectWithPostIncrement {
			regAddress := i.address.finalAddress
			switch i.size {
			case byteSize:
				// If stack pointer register then offset by 2 to keep things aligned
				// 7 is the stack register
				if i.address.reg == 7 {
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
			registers.SetAReg32(i.address.reg, regAddress)
		}

		if i.size == byteSize {
			value := readByteFromMemory(i.address.finalAddress, registers, memory)
			i.state = i.readValueByte(value, registers)
		} else if i.size == wordSize {
			err, value := readShortFromDataMemory(i.address.finalAddress, registers, memory)
			if err == addressError {
				return addressErrorException
			}

			i.state = i.readValueShort(value, registers)
		} else {
			i.state = readValueLast2BytesOfLong
		}

	case readValueLast2BytesOfLong:
		// Now read the low 2 bytes and combine
		err, value := readShortFromDataMemory(i.address.finalAddress+2, registers, memory)
		if err == addressError {
			return addressErrorException
		}
		i.state = i.readValueLongLower(value, registers)

	case writeValue:
		// We can only write max 2 bytes in one bus cycle so need to split longs
		if i.size == longSize {
			// Write the upper two bytes first
			value := i.writeValueLongUpper()
			err := writeToMemory(i.address.finalAddress, registers, memory, value, wordSize)
			if err == addressError {
				return addressErrorException
			}
			i.state = writeValueLast2BytesOfLong
		} else {
			value, state := i.writeValue()
			err := writeToMemory(i.address.finalAddress, registers, memory, value, i.size)
			if err == addressError {
				return addressErrorException
			}
			i.state = state
		}
	case writeValueLast2BytesOfLong:
		// Second half of a long
		value, state := i.writeValueLongLower()
		err := writeToMemory(i.address.finalAddress+2, registers, memory, value, wordSize)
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
