package m68000

import "github.com/f1gopher/gbpixellib/hardware/memory"

type srcDestAddressInstruction struct {
	opcode                      uint16
	size                        instSize
	src                         addressModeInfo
	dest                        addressModeInfo
	srcAnotherOpcodeReadNeeded  bool
	destAnotherOpcodeReadNeeded bool
	state                       instructionState

	srcValueRead              func(value uint32)
	srcDataRegisterDirect     func(registers *Registers) instructionState
	srcDestDataRegisterDirect func(registers *Registers) stepResult
	readValueLongUpper        func(value uint16)
	readValueLongLower        func(value uint16, registers *Registers) instructionState
	readValueShort            func(value uint16, registers *Registers) instructionState
	readValueByte             func(value uint8, registers *Registers) instructionState
	destDataRegisterDirect    func(registers *Registers) instructionState
	writeValueLongUpper       func() uint16
	writeValueLongLower       func() (value uint16, state instructionState)
	writeValue                func() (value uint16, state instructionState)
	setFlagsForLowWord        func(registers *Registers)
	setFlags                  func(registers *Registers)
}

func (s *srcDestAddressInstruction) init(opcode uint16) {
	s.opcode = opcode
	s.size = twoBitSize(s.opcode, 6)
	s.state = parseSrcOpcode
}

func (s *srcDestAddressInstruction) State() instructionState {
	return s.state
}

func (s *srcDestAddressInstruction) Step(registers *Registers, memory memory.Memory[uint32]) stepResult {
	switch s.state {
	case parseSrcOpcode:
		s.src, s.srcAnotherOpcodeReadNeeded = readSrcAddressMode3(s.opcode, 0, s.size, memory, registers)

		if s.srcAnotherOpcodeReadNeeded {
			s.state = readSrcExtraOpcodeWord
		} else {
			if s.src.mode == dataRegisterDirect {
				s.state = s.srcDataRegisterDirect(registers)
			} else if s.src.mode == preIndexedImediate || s.src.mode == addressRegisterDirect {
				s.srcValueRead(s.src.data)
				s.state = parseDestOpcode
			} else {
				s.state = readValue
			}
		}

	case readSrcExtraOpcodeWord:
		needsLong := s.src.parseExtraOpcodeData(registers)
		if !needsLong && sourceExtensionCommitsPC(s.src.mode, false) {
			registers.commitPC()
		}
		if needsLong {
			s.state = readSrcExtraOpcodeForLong
		} else if s.src.mode == preIndexedImediate || s.src.mode == addressRegisterDirect {
			s.srcValueRead(s.src.data)
			s.state = parseDestOpcode
		} else {
			s.state = readValue
		}
	case readSrcExtraOpcodeForLong:
		s.src.parseExtraOpcodeForLong(registers)
		if sourceExtensionCommitsPC(s.src.mode, true) {
			registers.commitPC()
		}
		if s.src.mode == preIndexedImediate || s.src.mode == addressRegisterDirect {
			s.srcValueRead(s.src.data)
			s.state = parseDestOpcode
		} else {
			s.state = readValue
		}

	case readValue:
		if s.size == wordSize && s.src.mode == addressRegisterIndirectWithPreDecrement {
			registers.commitPC()
		}

		// Long does the increment after the read
		if s.size == longSize {
			var err executionException
			var value uint16
			if s.src.mode == programCounterIndirectWithDisplacement ||
				s.src.mode == programCounterIndirectWithIndex8bitDisplacement {
				err, value = readShortFromProgramMemory(s.src.finalAddress, registers, memory)
			} else {
				err, value = readShortFromDataMemory(s.src.finalAddress, registers, memory)
			}
			if err == addressError {
				return addressErrorException
			}
			s.readValueLongUpper(value)
		}

		// Post increment must happen before read
		if s.src.mode == addressRegisterIndirectWithPostIncrement {
			regAddress := s.src.finalAddress
			switch s.size {
			case byteSize:
				// If stack pointer register then offset by 2 to keep things aligned
				// 7 is the stack register
				if s.src.reg == 7 {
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
			registers.SetAReg32(s.src.reg, regAddress)
		}

		if s.size == byteSize {
			value := readByteFromMemory(s.src.finalAddress, registers, memory)
			s.state = s.readValueByte(value, registers)
		} else if s.size == wordSize {
			var err executionException
			var value uint16
			if s.src.mode == programCounterIndirectWithDisplacement ||
				s.src.mode == programCounterIndirectWithIndex8bitDisplacement {
				err, value = readShortFromProgramMemory(s.src.finalAddress, registers, memory)
			} else {
				err, value = readShortFromDataMemory(s.src.finalAddress, registers, memory)
			}
			if err == addressError {
				return addressErrorException
			}

			s.state = s.readValueShort(value, registers)
		} else {
			s.state = readValueLast2BytesOfLong
		}

	case readValueLast2BytesOfLong:
		// Now read the low 2 bytes and combine
		var err executionException
		var value uint16
		if s.src.mode == programCounterIndirectWithDisplacement ||
			s.src.mode == programCounterIndirectWithIndex8bitDisplacement {
			err, value = readShortFromProgramMemory(s.src.finalAddress+2, registers, memory)
		} else {
			err, value = readShortFromDataMemory(s.src.finalAddress+2, registers, memory)
		}
		if err == addressError {
			return addressErrorException
		}
		s.state = s.readValueLongLower(value, registers)

	case parseDestOpcode:
		s.dest, s.destAnotherOpcodeReadNeeded = readDestAddressMode3(s.opcode, 6, s.size, memory, registers)

		if s.destAnotherOpcodeReadNeeded {
			s.state = readDestExtraOpcodeWord
		} else {
			if s.src.mode == dataRegisterDirect && s.dest.mode == dataRegisterDirect {
				return s.srcDestDataRegisterDirect(registers)
			}

			s.state = writeValue
		}

	case readDestExtraOpcodeWord:
		needsLong := s.dest.parseExtraOpcodeData(registers)
		if destExtensionCommitsPC(s.dest.mode, s.src.mode, false) {
			registers.commitPC()
		}
		if needsLong {
			s.state = readDestExtraOpcodeForLong
		} else {
			s.state = writeValue
		}

	case readDestExtraOpcodeForLong:
		s.dest.parseExtraOpcodeForLong(registers)
		if destExtensionCommitsPC(s.dest.mode, s.src.mode, true) {
			registers.commitPC()
		}
		s.state = writeValue

	case writeValue:
		if s.size == longSize && s.dest.mode != dataRegisterDirect {
			if s.dest.mode == absoluteWord {
				s.setFlags(registers)
			} else {
				s.setFlagsForLowWord(registers)
			}
		} else {
			s.setFlags(registers)
		}

		if destWriteCommitsPC(s.dest.mode) {
			registers.commitPC()
		}
		if s.dest.mode == addressRegisterIndirectWithPreDecrement && s.size != longSize {
			registers.reloadDecoder()
		}

		if s.dest.mode == dataRegisterDirect {
			s.state = s.destDataRegisterDirect(registers)
			return instructionFinished
		} else {
			// We can only write max 2 bytes in one bus cycle so need to split longs
			if s.size == longSize {
				// Write the upper two bytes first
				value := s.writeValueLongUpper()
				err := writeToMemory(s.dest.finalAddress, registers, memory, value, wordSize)
				if err == addressError {
					return addressErrorException
				}
				s.state = writeValueLast2BytesOfLong
			} else {
				value, state := s.writeValue()
				err := writeToMemory(s.dest.finalAddress, registers, memory, value, s.size)
				if err == addressError {
					return addressErrorException
				}
				s.postIncrementAddressUpdate(registers)
				s.state = state
				return instructionFinished
			}
		}
	case writeValueLast2BytesOfLong:
		s.setFlags(registers)
		// Second half of a long
		value, state := s.writeValueLongLower()
		err := writeToMemory(s.dest.finalAddress+2, registers, memory, value, wordSize)
		if err == addressError {
			return addressErrorException
		}
		s.postIncrementAddressUpdate(registers)
		s.state = state
		return instructionFinished
	}

	return moreCyclesNeeded
}

func sourceIsRegisterOrImmediate(mode addressMode) bool {
	return mode == dataRegisterDirect || mode == addressRegisterDirect || mode == preIndexedImediate
}

func sourceExtensionCommitsPC(mode addressMode, secondWord bool) bool {
	if secondWord {
		return mode == absoluteLong || mode == preIndexedImediate
	}
	return mode == absoluteWord || mode == preIndexedImediate
}

func destExtensionCommitsPC(dest addressMode, src addressMode, secondWord bool) bool {
	switch dest {
	case addressRegisterIndirectWithDisplacement,
		addressRegisterIndirectWithIndexAnd8BitDisplacement,
		absoluteWord:
		return !secondWord
	case absoluteLong:
		if sourceIsRegisterOrImmediate(src) {
			return secondWord
		}
		return !secondWord
	default:
		return false
	}
}

func destWriteCommitsPC(mode addressMode) bool {
	return mode == addressRegisterIndirect ||
		mode == addressRegisterIndirectWithPostIncrement ||
		mode == addressRegisterIndirectWithPreDecrement
}

func (s *srcDestAddressInstruction) postIncrementAddressUpdate(registers *Registers) {
	if s.dest.mode == addressRegisterIndirectWithPostIncrement {
		regAddress := s.dest.finalAddress
		switch s.size {
		case byteSize:
			// If stack pointer register then offset by 2 to keep things aligned
			// 7 is the stack register
			if s.dest.reg == 7 {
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
		registers.SetAReg32(s.dest.reg, regAddress)
	}
}

// func (i *srcDestAddressInstruction) Step(registers *Registers, memory memory.Memory[uint32]) stepResult {
// 	switch i.state {
// 	case parseOpcode:
// 		i.src, i.srcAnotherOpcodeReadNeeded = readSrcAddressMode3(i.opcode, 0, i.size, memory, registers)
// 		i.dest, i.destAnotherOpcodeReadNeeded = readDestAddressMode3(i.opcode, 6, i.size, memory, registers)
//
// 		if i.srcAnotherOpcodeReadNeeded {
// 			i.state = readSrcExtraOpcodeWord
// 		} else if i.destAnotherOpcodeReadNeeded {
// 			if i.src.mode == dataRegisterDirect {
// 				i.srcDataRegisterDirect(registers)
// 			}
//
// 			i.state = readDestExtraOpcodeWord
// 		} else {
// 			if i.src.mode == dataRegisterDirect && i.dest.mode == dataRegisterDirect {
// 				return i.srcDestDataRegisterDirect(registers)
// 			}
// 			if i.src.mode == dataRegisterDirect {
// 				i.state = i.srcDataRegisterDirect(registers)
// 			} else {
// 				i.state = readValue
// 			}
// 		}
// 	case readSrcExtraOpcodeWord:
// 		if i.src.parseExtraOpcodeData(registers) {
// 			i.state = readSrcExtraOpcodeForLong
// 		} else {
// 			if i.destAnotherOpcodeReadNeeded {
// 				i.state = readDestExtraOpcodeWord
// 			} else {
// 				i.state = readValue
// 			}
// 		}
// 	case readSrcExtraOpcodeForLong:
// 		i.src.parseExtraOpcodeForLong(registers)
//
// 		if i.destAnotherOpcodeReadNeeded {
// 			i.state = readDestExtraOpcodeWord
// 		} else {
// 			i.state = readValue
// 		}
//
// 	case readDestExtraOpcodeWord:
// 		if i.dest.parseExtraOpcodeData(registers) {
// 			i.state = readDestExtraOpcodeForLong
// 		} else {
// 			i.state = readValue
// 		}
//
// 	case readDestExtraOpcodeForLong:
// 		i.dest.parseExtraOpcodeForLong(registers)
// 		i.state = readValue
//
// 	case readValue:
// 		// TODO - this makes no sense doing it here
// 		if i.size == wordSize && i.src.mode == addressRegisterIndirectWithPreDecrement {
// 			registers.trailingPC = registers.Get32(PC) - 2
// 		}
// 		if i.src.mode == absoluteWord || i.src.mode == absoluteLong {
// 			registers.trailingPC = registers.Get32(PC) - 4
// 		}
//
// 		// Long does the increment after the read
// 		if i.size == longSize {
// 			err, value := readShortFromMemory(i.src.finalAddress, registers, memory)
// 			if err == addressError {
// 				return addressErrorException
// 			}
// 			i.readValueLongUpper(value)
// 		}
//
// 		// Post increment must happen before read
// 		if i.src.mode == addressRegisterIndirectWithPostIncrement {
// 			regAddress := i.src.finalAddress
// 			switch i.size {
// 			case byteSize:
// 				// If stack pointer register then offset by 2 to keep things aligned
// 				// 7 is the stack register
// 				if i.src.reg == 7 {
// 					regAddress += 2
// 				} else {
// 					regAddress += 1
// 				}
// 			case wordSize:
// 				regAddress += 2
// 			case longSize:
// 				regAddress += 4
// 			}
// 			// Post increment address used
// 			registers.SetAReg32(i.src.reg, regAddress)
// 		}
// 		if i.dest.mode == addressRegisterIndirectWithPostIncrement {
// 			regAddress := i.dest.finalAddress
// 			switch i.size {
// 			case byteSize:
// 				// If stack pointer register then offset by 2 to keep things aligned
// 				// 7 is the stack register
// 				if i.dest.reg == 7 {
// 					regAddress += 2
// 				} else {
// 					regAddress += 1
// 				}
// 			case wordSize:
// 				regAddress += 2
// 			case longSize:
// 				regAddress += 4
// 			}
// 			// Post increment address used
// 			registers.SetAReg32(i.dest.reg, regAddress)
// 		}
//
// 		if i.size == byteSize {
// 			value := readByteFromMemory(i.src.finalAddress, registers, memory)
// 			i.state = i.readValueByte(value, registers)
// 		} else if i.size == wordSize {
// 			err, value := readShortFromMemory(i.src.finalAddress, registers, memory)
// 			if err == addressError {
// 				return addressErrorException
// 			}
//
// 			i.state = i.readValueShort(value, registers)
// 		} else {
// 			i.state = readValueLast2BytesOfLong
// 		}
//
// 	case readValueLast2BytesOfLong:
// 		// Now read the low 2 bytes and combine
// 		err, value := readShortFromMemory(i.src.finalAddress+2, registers, memory)
// 		if err == addressError {
// 			return addressErrorException
// 		}
// 		i.state = i.readValueLongLower(value, registers)
//
// 	case writeValue:
// 		if i.dest.mode == dataRegisterDirect {
// 			i.state = i.destDataRegisterDirect(registers)
// 		} else {
// 			// We can only write max 2 bytes in one bus cycle so need to split longs
// 			if i.size == longSize {
// 				// Write the upper two bytes first
// 				value := i.writeValueLongUpper()
// 				err := writeToMemory(i.dest.finalAddress, registers, memory, value, wordSize)
// 				if err == addressError {
// 					return addressErrorException
// 				}
// 				i.state = writeValueLast2BytesOfLong
// 			} else {
// 				value, state := i.writeValue()
// 				err := writeToMemory(i.dest.finalAddress, registers, memory, value, i.size)
// 				if err == addressError {
// 					return addressErrorException
// 				}
// 				i.state = state
// 			}
// 		}
// 	case writeValueLast2BytesOfLong:
// 		// Second half of a long
// 		value, state := i.writeValueLongLower()
// 		err := writeToMemory(i.dest.finalAddress+2, registers, memory, value, wordSize)
// 		if err == addressError {
// 			return addressErrorException
// 		}
// 		i.state = state
//
// 	case setFlags:
// 		i.setFlags(registers)
// 		return instructionFinished
// 	}
//
// 	return moreCyclesNeeded
// }
