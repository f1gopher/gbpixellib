package m68000

import (
	"fmt"
	"math"

	"github.com/f1gopher/gbpixellib/hardware/memory"
)

type addressMode int

const (
	invalidAddressMode addressMode = iota
	dataRegisterDirect
	addressRegisterDirect
	addressRegisterIndirect
	addressRegisterIndirectWithPostIncrement
	addressRegisterIndirectWithPreDecrement
	addressRegisterIndirectWithDisplacement
	addressRegisterIndirectWithIndexAnd8BitDisplacement
	addressRegisterIndirectWithIndexAndBaseDisplacement
	memoryIndirectPostIndexed
	memoryIndirectPreIndexed
	absoluteWord
	absoluteLong
	programCounterIndirectWithDisplacement
	preIndexedImediate
	programCounterIndirectWithIndex8bitDisplacement
)

type executionException int

const (
	// No error
	success executionException = iota
	// Read/write word or long to an odd value address
	addressError
)

type addressModeInfo struct {
	size                    instSize
	mode                    addressMode
	reg                     byte
	data                    uint32
	displacement            int32
	isIndexAddressRegister  bool
	indexRegister           byte
	useIndexRegisterLowWord bool
	pc                      int32
	invalid                 string

	finalAddress uint32
	partialLong  uint16
}

func (a *addressModeInfo) parseExtraOpcodeData(registers *Registers) bool {

	extraData := registers.Get16(IR_Decoding)

	if a.mode == addressRegisterIndirectWithDisplacement {
		a.displacement = int32(signExtend16BitTo32Bits(extraData)) //uint16(readData2(memory, codeOffset, wordSize))))
		regAddress := registers.GetAReg32(a.reg)
		a.finalAddress = displaceAddress(regAddress, a.displacement)
	} else if a.mode == programCounterIndirectWithDisplacement {
		a.displacement = int32(signExtend16BitTo32Bits(extraData)) //uint16(readData2(memory, codeOffset, wordSize))))
	} else if a.mode == preIndexedImediate {
		//data = readData2(memory, codeOffset, size)
	} else if a.mode == dataRegisterDirect || a.mode == addressRegisterDirect {
		// Do nothing, bytesUsed is correct already
	} else if a.mode == absoluteWord {
		//data = readData2(memory, codeOffset, wordSize)
		a.finalAddress = uint32(signExtend16BitTo32Bits(extraData))
	} else if a.mode == absoluteLong {
		//data = readData2(memory, codeOffset, longSize)
		//a.finalAddress = uint32(extraData)
		a.partialLong = extraData
		return true
	} else if a.mode == programCounterIndirectWithIndex8bitDisplacement {
		//extraData := uint16(readData2(memory, codeOffset, wordSize))
		// Only want the first 8bits of info
		a.displacement = int32(twosComplementToInt8Bit(byte(extraData)))
		a.data = uint32(valueFrom3Bits(extraData, 12))
	} else if a.mode == addressRegisterIndirectWithIndexAnd8BitDisplacement {
		//extraData := uint16(readData2(memory, codeOffset, wordSize))

		a.isIndexAddressRegister = extraData&0b1000000000000000 == 0b1000000000000000
		a.indexRegister = valueFrom3Bits(extraData, 12)
		a.useIndexRegisterLowWord = extraData&0b0000100000000000 == 0b0000000000000000
		// Only want the first 8bits of info
		a.displacement = int32(twosComplementToInt8Bit(uint8(extraData)))

		dataRegAddress := registers.GetAReg32(a.reg)

		var indexRegisterValue uint32 = 0
		if a.isIndexAddressRegister {
			indexRegisterValue = registers.GetAReg32(a.indexRegister)
		} else {
			indexRegisterValue = registers.GetDReg32(a.indexRegister)
		}

		offset := dataRegAddress

		if a.useIndexRegisterLowWord {
			index := signExtend16BitTo32Bits(uint16(indexRegisterValue))

			offset += uint32(index)
		} else {
			offset += indexRegisterValue
		}

		offset += uint32(a.displacement)

		a.finalAddress = offset
	}

	return false
}

func (a *addressModeInfo) parseExtraOpcodeForLong(registers *Registers) {

	extraData := registers.Get16(IR_Decoding)
	if a.mode == absoluteLong {
		a.finalAddress = uint32(a.partialLong)
		a.finalAddress = a.finalAddress << 16
		a.finalAddress = a.finalAddress | uint32(extraData)
	} else {
		panic(fmt.Errorf("Unexpected read for a long for address mode %d", a.mode))
	}
}

func readAddressMode3(
	value uint16,
	size instSize,
	memory memory.Memory[uint32],
	registers *Registers,
	modeOffset byte,
	registerOffset byte,
) (addrMode addressModeInfo, anotherReadNeeded bool) {

	modeBits := valueFrom3Bits(value, modeOffset)
	register := valueFrom3Bits(value, registerOffset)
	invalid := ""
	paramSize := zeroSize
	anotherReadNeeded = false

	mode := addressingMode(modeBits, register)
	var displacement int32 = 0
	var data uint32 = 0
	var isIndexAddressRegister bool = false
	var indexRegister byte = 0
	var useIndexRegisterLowWord bool = false
	var finalAddress uint32 = 0

	if mode == addressRegisterIndirectWithDisplacement ||
		mode == programCounterIndirectWithDisplacement ||
		mode == preIndexedImediate ||
		mode == absoluteWord ||
		mode == absoluteLong ||
		mode == programCounterIndirectWithIndex8bitDisplacement ||
		mode == addressRegisterIndirectWithIndexAnd8BitDisplacement {

		// We need to read more data to know what to do
		anotherReadNeeded = true
	} else if mode == addressRegisterDirect {
		// We have all the info we need to calculate the final address
		finalAddress = registers.GetAReg32(register)
	} else if mode == addressRegisterIndirect {
		// We have all the info we need to calculate the final address
		finalAddress = registers.GetAReg32(register)
	} else if mode == addressRegisterIndirectWithPreDecrement {

		offset := registers.GetAReg32(register)
		switch size {
		case byteSize:
			// If stack pointer register then offset by 2 to keep things aligned
			// 7 is the stack register
			if register == 7 {
				offset -= 2
			} else {
				offset -= 1
			}
		case wordSize:
			offset -= 2
		case longSize:
			offset -= 4
		}
		// Update with decremented value
		registers.SetAReg32(register, offset)

		finalAddress = offset
	} else if mode == addressRegisterIndirectWithPostIncrement {
		// We have all the info we need to calculate the final address
		finalAddress = registers.GetAReg32(register)

	}

	return addressModeInfo{
		size:                    paramSize,
		mode:                    mode,
		reg:                     register,
		data:                    data,
		displacement:            displacement,
		isIndexAddressRegister:  isIndexAddressRegister,
		indexRegister:           indexRegister,
		useIndexRegisterLowWord: useIndexRegisterLowWord,
		pc:                      0, //int32(programCounter),
		invalid:                 invalid,
		finalAddress:            finalAddress,
	}, anotherReadNeeded
}

func readEffectiveAddressMode2(
	value uint16,
	modeOffset byte,
	size instSize,
	memory memory.Memory[uint32],
	programCounter uint32,
) (addrMode addressModeInfo, bytesUsed int) {
	return readAddressMode2(
		value,
		size,
		memory,
		programCounter,
		modeOffset+3,
		modeOffset)
}

func readAddressMode2(
	value uint16,
	size instSize,
	memory memory.Memory[uint32],
	programCounter uint32,
	modeOffset byte,
	registerOffset byte,
) (addrMode addressModeInfo, clockCyclesUsed int) {
	// TODO - do we need to shift by offset for when the mode isn't bit 0?
	// if value&0b0000000000111111 == 0b000000000011110 {
	// 	return addressModeInfo{
	// 		size:         zeroSize,
	// 		mode:         preIndexedImediate,
	// 		reg:          0,
	// 		data:         0,
	// 		displacement: 0,
	// 		pc:           0,
	// 	}, codeOffset, 0
	// }

	modeBits := valueFrom3Bits(value, modeOffset)
	register := valueFrom3Bits(value, registerOffset)
	clockCyclesUsed = 1
	invalid := ""
	paramSize := zeroSize
	// TODO _ check this
	// Because of prefetch etc. the current instructions is always 4 behind PC
	codeOffset := programCounter - 4

	mode := addressingMode(modeBits, register)
	var displacement int32 = 0
	var data uint32 = 0
	var isIndexAddressRegister bool = false
	var indexRegister byte = 0
	var useIndexRegisterLowWord bool = false

	if mode == addressRegisterIndirectWithDisplacement ||
		mode == programCounterIndirectWithDisplacement {
		displacement = int32(signExtend16BitTo32Bits(uint16(readData2(memory, codeOffset, wordSize))))
		clockCyclesUsed = 2
		if size.bytesUsed() == 4 {
			clockCyclesUsed = 4
		}
	} else if mode == preIndexedImediate {
		data = readData2(memory, codeOffset, size)
		clockCyclesUsed += size.bytesUsed()
	} else if mode == dataRegisterDirect || mode == addressRegisterDirect {
		// Do nothing, bytesUsed is correct already
		clockCyclesUsed = 1
	} else if mode == absoluteWord {
		data = readData2(memory, codeOffset, wordSize)
		clockCyclesUsed = 2
	} else if mode == absoluteLong {
		data = readData2(memory, codeOffset, longSize)
		clockCyclesUsed = 3
	} else if mode == programCounterIndirectWithIndex8bitDisplacement {
		extraData := uint16(readData2(memory, codeOffset, wordSize))
		// Only want the first 8bits of info
		displacement = int32(twosComplementToInt8Bit(byte(extraData)))
		data = uint32(valueFrom3Bits(extraData, 12))
		clockCyclesUsed += 2
	} else if mode == addressRegisterIndirectWithIndexAnd8BitDisplacement {
		extraData := uint16(readData2(memory, codeOffset, wordSize))

		isIndexAddressRegister = extraData&0b1000000000000000 == 0b1000000000000000
		indexRegister = valueFrom3Bits(extraData, 12)
		useIndexRegisterLowWord = extraData&0b0000100000000000 == 0b0000000000000000
		// Only want the first 8bits of info
		displacement = int32(twosComplementToInt8Bit(uint8(extraData)))

		clockCyclesUsed = 2

		// 		if ((extraData >> 8) & 0b0000000000000111) != 0 {
		//
		// 			if modeOffset > registerOffset {
		// 				invalid = fmt.Sprintf("INVALID %x", value&0x3f)
		// 			} else {
		// 				// Need to swap mode and register bits around so they match the expected output
		// 				t := ((value >> uint16(registerOffset)) & 0b111) | ((value >> (uint16(modeOffset) - 3)) & 0b111000)
		// 				invalid = fmt.Sprintf("INVALID %x", t&0x3f)
		// 			}
		// 		}
		//
		// 		// Only want the first 8bits of info
		// 		displacement = int32(twosComplementToInt8Bit(uint8(extraData)))
		//
		// 		data = uint32(valueFrom3Bits(extraData, 12))
		// 		clockCyclesUsed = 2
		// 		paramSize = wordSize
		// 		if extraData&0b0000100000000000 == 0b0000100000000000 {
		// 			paramSize = longSize
		// 		}
		//
		// 		// TODO - bit 10 of extraData might be used to chose Address ot Data register (1 for data)
	}

	return addressModeInfo{
		size:                    paramSize,
		mode:                    mode,
		reg:                     register,
		data:                    data,
		displacement:            displacement,
		isIndexAddressRegister:  isIndexAddressRegister,
		indexRegister:           indexRegister,
		useIndexRegisterLowWord: useIndexRegisterLowWord,
		pc:                      int32(programCounter),
		invalid:                 invalid,
	}, clockCyclesUsed
}
func readEffectiveAddressMode(
	value uint16,
	modeOffset byte,
	size instSize,
	code []uint8,
	codeOffset int,
	programCounter int,
) (addrMode addressModeInfo, newOffset int, bytesUsed int) {
	return readAddressMode(
		value,
		size,
		code,
		codeOffset,
		programCounter,
		modeOffset+3,
		modeOffset)
}

func readSrcAddressMode(
	value uint16,
	modeOffset byte,
	size instSize,
	code []uint8,
	codeOffset int,
	programCounter int,
) (addrMode addressModeInfo, newOffset int, bytesUsed int) {
	return readAddressMode(
		value,
		size,
		code,
		codeOffset,
		programCounter,
		modeOffset+3,
		modeOffset)
}

func readDestAddressMode(
	value uint16,
	modeOffset byte,
	size instSize,
	code []uint8,
	codeOffset int,
	programCounter int,
) (addrMode addressModeInfo, newOffset int, bytesUsed int) {
	return readAddressMode(
		value,
		size,
		code,
		codeOffset,
		programCounter,
		modeOffset,
		modeOffset+3)
}

func readAddressMode(
	value uint16,
	size instSize,
	code []uint8,
	codeOffset int,
	programCounter int,
	modeOffset byte,
	registerOffset byte,
) (addrMode addressModeInfo, newOffset int, bytesUsed int) {
	// TODO - do we need to shift by offset for when the mode isn't bit 0?
	// if value&0b0000000000111111 == 0b000000000011110 {
	// 	return addressModeInfo{
	// 		size:         zeroSize,
	// 		mode:         preIndexedImediate,
	// 		reg:          0,
	// 		data:         0,
	// 		displacement: 0,
	// 		pc:           0,
	// 	}, codeOffset, 0
	// }

	modeBits := valueFrom3Bits(value, modeOffset)
	register := valueFrom3Bits(value, registerOffset)
	bytesUsed = 0
	invalid := ""
	paramSize := zeroSize

	mode := addressingMode(modeBits, register)
	var displacement int32 = 0
	var data uint32 = 0

	if mode == addressRegisterIndirectWithDisplacement ||
		mode == programCounterIndirectWithDisplacement {
		displacement = int32(signExtend16BitTo32Bits(uint16(readData(code, codeOffset, wordSize))))
		bytesUsed = 2
	} else if mode == preIndexedImediate {
		data = readData(code, codeOffset, size)
		bytesUsed = size.bytesUsed()
	} else if mode == dataRegisterDirect || mode == addressRegisterDirect {
		bytesUsed = 0
	} else if mode == absoluteWord {
		data = readData(code, codeOffset, wordSize)
		bytesUsed = 2
	} else if mode == absoluteLong {
		data = readData(code, codeOffset, longSize)
		bytesUsed = 4
	} else if mode == programCounterIndirectWithIndex8bitDisplacement {
		extraData := uint16(readData(code, codeOffset, wordSize))
		// Only want the first 8bits of info
		displacement = int32(twosComplementToInt8Bit(byte(extraData)))
		data = uint32(valueFrom3Bits(extraData, 12))
		bytesUsed = 2
	} else if mode == addressRegisterIndirectWithIndexAnd8BitDisplacement {
		extraData := uint16(readData(code, codeOffset, wordSize))

		if ((extraData >> 8) & 0b0000000000000111) != 0 {

			if modeOffset > registerOffset {
				invalid = fmt.Sprintf("INVALID %x", value&0x3f)
			} else {
				// Need to swap mode and register bits around so they match the expected output
				t := ((value >> uint16(registerOffset)) & 0b111) | ((value >> (uint16(modeOffset) - 3)) & 0b111000)
				invalid = fmt.Sprintf("INVALID %x", t&0x3f)
			}
		}

		// Only want the first 8bits of info
		displacement = int32(twosComplementToInt8Bit(uint8(extraData)))

		data = uint32(valueFrom3Bits(extraData, 12))
		bytesUsed = 2
		paramSize = wordSize
		if extraData&0b0000100000000000 == 0b0000100000000000 {
			paramSize = longSize
		}

		// TODO - bit 10 of extraData might be used to chose Address ot Data register (1 for data)
	}

	return addressModeInfo{
		size:         paramSize,
		mode:         mode,
		reg:          register,
		data:         data,
		displacement: displacement,
		pc:           int32(programCounter),
		invalid:      invalid,
	}, codeOffset + bytesUsed, bytesUsed
}

func addressingMode(modeBits byte, reg byte) addressMode {
	switch modeBits & 0b00000111 {
	case 0b00000000:
		return dataRegisterDirect
	case 0b00000001:
		return addressRegisterDirect
	case 0b00000010:
		return addressRegisterIndirect
	case 0b00000011:
		return addressRegisterIndirectWithPostIncrement
	case 0b00000100:
		return addressRegisterIndirectWithPreDecrement
	case 0b00000101:
		return addressRegisterIndirectWithDisplacement
	case 0b00000110:
		return addressRegisterIndirectWithIndexAnd8BitDisplacement
		// return addressRegisterIndirectWithIndexAndBaseDisplacement
		// return memoryIndirectPostIndexed
		// return memoryIndirectPreIndexed
	case 0b00000111:
		switch reg {
		case 0b00000000:
			return absoluteWord
		case 0b00000001:
			return absoluteLong
		case 0b00000010:
			return programCounterIndirectWithDisplacement
		case 0b00000100:
			return preIndexedImediate
		case 0b00000011:
			return programCounterIndirectWithIndex8bitDisplacement
		}
		// return programCounterIndirectWithDisplacement
		// panic(fmt.Sprintf("reg: %03b", reg))
		return invalidAddressMode
	}

	panic(fmt.Sprintf("Unknown address mode: %016b", modeBits))
}

func (a *addressModeInfo) string() string {
	switch a.mode {
	case dataRegisterDirect:
		return fmt.Sprintf("D%d", a.reg)
	case addressRegisterDirect:
		return fmt.Sprintf("A%d", a.reg)
	case addressRegisterIndirect:
		return fmt.Sprintf("(A%d)", a.reg)
	case addressRegisterIndirectWithPostIncrement:
		return fmt.Sprintf("(A%d)+", a.reg)
	case absoluteWord:
		return fmt.Sprintf("$%x.w", a.data)
	case absoluteLong:
		return fmt.Sprintf("$%x.l", a.data)
	case preIndexedImediate:
		return fmt.Sprintf("#$%x", a.data)
	case addressRegisterIndirectWithDisplacement:
		if a.displacement < 0 {
			return fmt.Sprintf("(-$%x,A%d)", int(math.Abs(float64(a.displacement))), a.reg)
		}
		return fmt.Sprintf("($%x,A%d)", a.displacement, a.reg)
	case programCounterIndirectWithDisplacement:
		if a.displacement < 0 {
			return fmt.Sprintf("(-$%x,PC) ; ($%x)", -a.displacement, a.pc+a.displacement)
		}
		return fmt.Sprintf("($%x,PC) ; ($%x)", a.displacement, a.pc+a.displacement)
	case addressRegisterIndirectWithIndexAnd8BitDisplacement:
		if a.invalid != "" {
			return a.invalid
		}

		if a.displacement == 0 {
			return fmt.Sprintf("(A%d,D%d.%s)", a.reg, a.data, a.size.string())
		}

		if a.displacement < 0 {
			return fmt.Sprintf("(-$%x,A%d,D%d.%s)", -a.displacement, a.reg, a.data, a.size.string())
		}
		return fmt.Sprintf("($%x,A%d,D%d.%s)", a.displacement, a.reg, a.data, a.size.string())
	case addressRegisterIndirectWithPreDecrement:
		return fmt.Sprintf("-(A%d)", a.reg)
	case programCounterIndirectWithIndex8bitDisplacement:
		if a.displacement == 0 {
			return fmt.Sprintf("(PC,D%d.w)", a.data)
		}
		if a.displacement < 0 {
			return fmt.Sprintf("(-$%x,PC,D%d.w)", -a.displacement, a.data)
		}

		return fmt.Sprintf("($%x,PC,D%d.w)", a.displacement, a.data)
	}

	// panic(fmt.Sprintf("Unknown address mode %d", a.mode))
	return "unknown address mode"
}

func (a *addressModeInfo) setValueWithSize(registers *Registers, memory memory.Memory[uint32], value uint32, size instSize) executionException {
	switch a.mode {
	case addressRegisterIndirect:
		address := registers.GetAReg32(a.reg)

		// true for read because we read before a write
		addressErr := checkAddressError(size, address, true, registers, memory)
		if addressErr != success {
			return addressErr
		}

		// We ignore the top 8 bits of the address
		address = address & 0x00FFFFFF
		switch size {
		case byteSize:
			memory.WriteByte(address, uint8(value))
		case wordSize:
			memory.WriteShort(address, uint16(value))
		case longSize:
			memory.WriteLong(address, value)
		}

	case dataRegisterDirect:
		switch size {
		case byteSize:
			registers.SetDReg8(a.reg, uint8(value))
		case wordSize:
			registers.SetDReg16(a.reg, uint16(value))
		case longSize:
			registers.SetDReg32(a.reg, value)
		default:
			panic(fmt.Sprintf("Unhandled size %s when setting a value %s", size.string(), a.string()))
		}
	case addressRegisterIndirectWithDisplacement:
		regAddress := registers.GetAReg32(a.reg)
		offset := displaceAddress(regAddress, a.displacement)

		// true for read because we read before a write
		addressErr := checkAddressError(size, offset, true, registers, memory)
		if addressErr != success {
			return addressErr
		}

		offset = offset & 0xFFFFFF

		switch size {
		case byteSize:
			memory.WriteByte(offset, uint8(value))
		case wordSize:
			memory.WriteShort(offset, uint16(value))
		case longSize:
			memory.WriteLong(offset, value)
		default:
			panic(fmt.Sprintf("Unhandled size %s when setting a value %s", size.string(), a.string()))
		}

	case addressRegisterIndirectWithPostIncrement:
		regAddress := registers.GetAReg32(a.reg)
		offset := regAddress

		switch size {
		case byteSize:
			// If stack pointer register then offset by 2 to keep things aligned
			// 7 is the stack register
			if a.reg == 7 {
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
		registers.SetAReg32(a.reg, regAddress)

		// true for read because we read before a write
		addressErr := checkAddressError(size, offset, true, registers, memory)
		if addressErr != success {
			return addressErr
		}

		offset = offset & 0xFFFFFF

		switch size {
		case byteSize:
			memory.WriteByte(offset, uint8(value))
		case wordSize:
			memory.WriteShort(offset, uint16(value))
		case longSize:
			memory.WriteLong(offset, value)
		default:
			panic(fmt.Sprintf("Unhandled size %s when setting a value %s", size.string(), a.string()))
		}

	case addressRegisterIndirectWithPreDecrement:
		offset := registers.GetAReg32(a.reg)
		switch size {
		case byteSize:
			// If stack pointer register then offset by 2 to keep things aligned
			// 7 is the stack register
			if a.reg == 7 {
				offset -= 2
			} else {
				offset -= 1
			}
		case wordSize:
			offset -= 2
		case longSize:
			offset -= 4
		}
		// Update with decremented value
		registers.SetAReg32(a.reg, offset)

		// true for read because we read before a write
		addressErr := checkAddressError(size, offset, true, registers, memory)
		if addressErr != success {
			return addressErr
		}

		switch size {
		case byteSize:
			memory.WriteByte(offset&0xFFFFFF, uint8(value))
		case wordSize:
			memory.WriteShort(offset&0xFFFFFF, uint16(value))
		case longSize:
			memory.WriteLong(offset&0xFFFFFF, value)
		default:
			panic(fmt.Sprintf("Unhandled size %s when setting a value %s", size.string(), a.string()))
		}

	case addressRegisterIndirectWithIndexAnd8BitDisplacement:
		dataRegAddress := registers.GetAReg32(a.reg)

		var indexRegisterValue uint32 = 0
		if a.isIndexAddressRegister {
			indexRegisterValue = registers.GetAReg32(a.indexRegister)
		} else {
			indexRegisterValue = registers.GetDReg32(a.indexRegister)
		}

		offset := dataRegAddress

		if a.useIndexRegisterLowWord {
			index := signExtend16BitTo32Bits(uint16(indexRegisterValue))

			offset += uint32(index)
		} else {
			offset += indexRegisterValue
		}

		offset += uint32(a.displacement)

		// true for read because we read before a write
		addressErr := checkAddressError(size, offset, true, registers, memory)
		if addressErr != success {
			return addressErr
		}

		// TODO - need to do this for all address values everywhere?
		offset = offset & 0xFFFFFF

		switch size {
		case byteSize:
			memory.WriteByte(offset, uint8(value))
		case wordSize:
			memory.WriteShort(offset, uint16(value))
		case longSize:
			memory.WriteLong(offset, value)
		default:
			panic(fmt.Sprintf("Unhandled size %s when setting a value %s", size.string(), a.string()))
		}

	case absoluteWord:
		offset := uint32(signExtend16BitTo32Bits(uint16(a.data)))

		// true for read because we read before a write
		addressErr := checkAddressError(size, offset, true, registers, memory)
		if addressErr != success {
			return addressErr
		}

		offset = offset & 0xFFFFFF

		switch size {
		case byteSize:
			memory.WriteByte(offset, uint8(value))
		case wordSize:
			memory.WriteShort(offset, uint16(value))
		case longSize:
			memory.WriteLong(offset, value)
		default:
			panic(fmt.Sprintf("Unhandled size %s when setting a value %s", size.string(), a.string()))
		}

	case absoluteLong:
		offset := a.data

		// true for read because we read before a write
		addressErr := checkAddressError(size, offset, true, registers, memory)
		if addressErr != success {
			return addressErr
		}

		offset = offset & 0xFFFFFF

		switch size {
		case byteSize:
			memory.WriteByte(offset, uint8(value))
		case wordSize:
			memory.WriteShort(offset, uint16(value))
		case longSize:
			memory.WriteLong(offset, value)
		default:
			panic(fmt.Sprintf("Unhandled size %s when setting a value %s", size.string(), a.string()))
		}

	default:
		panic(fmt.Sprintf("Unhandled address mode when setting a value %s %d", a.string(), a.mode))
	}

	return success
}

func (a *addressModeInfo) readValueWithSize(registers *Registers, memory memory.Memory[uint32], size instSize) executionException {
	switch a.mode {
	// 	case addressRegisterIndirect:
	// 		address := registers.GetAReg32(a.reg)
	// 		// We ignore the top 8 bits of the address
	// 		address = address & 0x00FFFFFF
	// 		switch size {
	// 		case byteSize:
	// 			memory.ReadByte(address)
	// 		case wordSize:
	// 			memory.ReadShort(address)
	// 		case longSize:
	// 			memory.ReadLong(address)
	// 		}
	//
	// 	case dataRegisterDirect:
	// 		switch size {
	// 		case byteSize:
	// 			registers.SetDReg8(a.reg, uint8(value))
	// 		case wordSize:
	// 			registers.SetDReg16(a.reg, uint16(value))
	// 		case longSize:
	// 			registers.SetDReg32(a.reg, value)
	// 		default:
	// 			panic(fmt.Sprintf("Unhandled size %s when setting a value %s", size.string(), a.string()))
	// 		}
	// 	case addressRegisterIndirectWithDisplacement:
	// 		regAddress := registers.GetAReg32(a.reg)
	// 		offset := displaceAddress(regAddress, a.displacement)
	//
	// 		// true for read because we read before a write
	// 		addressErr := checkAddressError(size, offset, true, registers, memory)
	// 		if addressErr != success {
	// 			return addressErr
	// 		}
	//
	// 		offset = offset & 0xFFFFFF
	//
	// 		switch size {
	// 		case byteSize:
	// 			memory.WriteByte(offset, uint8(value))
	// 		case wordSize:
	// 			memory.WriteShort(offset, uint16(value))
	// 		case longSize:
	// 			memory.WriteLong(offset, value)
	// 		default:
	// 			panic(fmt.Sprintf("Unhandled size %s when setting a value %s", size.string(), a.string()))
	// 		}
	//
	// 	case addressRegisterIndirectWithPostIncrement:
	// 		regAddress := registers.GetAReg32(a.reg)
	// 		offset := regAddress
	//
	// 		// true for read because we read before a write
	// 		addressErr := checkAddressError(size, offset, true, registers, memory)
	// 		if addressErr != success {
	// 			return addressErr
	// 		}
	//
	// 		offset = offset & 0xFFFFFF
	//
	// 		switch size {
	// 		case byteSize:
	// 			memory.WriteByte(offset, uint8(value))
	// 			// If stack pointer register then offset by 2 to keep things aligned
	// 			// 7 is the stack register
	// 			if a.reg == 7 {
	// 				regAddress += 2
	// 			} else {
	// 				regAddress += 1
	// 			}
	// 		case wordSize:
	// 			memory.WriteShort(offset, uint16(value))
	// 			regAddress += 2
	// 		case longSize:
	// 			memory.WriteLong(offset, value)
	// 			regAddress += 4
	// 		default:
	// 			panic(fmt.Sprintf("Unhandled size %s when setting a value %s", size.string(), a.string()))
	// 		}
	//
	// 		// Post increment address used
	// 		registers.SetAReg32(a.reg, regAddress)
	//
	// 	case addressRegisterIndirectWithPreDecrement:
	// 		offset := registers.GetAReg32(a.reg)
	// 		switch size {
	// 		case byteSize:
	// 			// If stack pointer register then offset by 2 to keep things aligned
	// 			// 7 is the stack register
	// 			if a.reg == 7 {
	// 				offset -= 2
	// 			} else {
	// 				offset -= 1
	// 			}
	// 		case wordSize:
	// 			offset -= 2
	// 		case longSize:
	// 			offset -= 4
	// 		}
	//
	// 		// true for read because we read before a write
	// 		addressErr := checkAddressError(size, offset, true, registers, memory)
	// 		if addressErr != success {
	// 			return addressErr
	// 		}
	//
	// 		switch size {
	// 		case byteSize:
	// 			memory.WriteByte(offset&0xFFFFFF, uint8(value))
	// 		case wordSize:
	// 			memory.WriteShort(offset&0xFFFFFF, uint16(value))
	// 		case longSize:
	// 			memory.WriteLong(offset&0xFFFFFF, value)
	// 		default:
	// 			panic(fmt.Sprintf("Unhandled size %s when setting a value %s", size.string(), a.string()))
	// 		}
	//
	// 		// Update with decremented value
	// 		registers.SetAReg32(a.reg, offset)

	case addressRegisterIndirectWithIndexAnd8BitDisplacement:
		dataRegAddress := registers.GetAReg32(a.reg)

		var indexRegisterValue uint32 = 0
		if a.isIndexAddressRegister {
			indexRegisterValue = registers.GetAReg32(a.indexRegister)
		} else {
			indexRegisterValue = registers.GetDReg32(a.indexRegister)
		}

		offset := dataRegAddress

		if a.useIndexRegisterLowWord {
			index := signExtend16BitTo32Bits(uint16(indexRegisterValue))

			offset += uint32(index)
		} else {
			offset += indexRegisterValue
		}

		offset += uint32(a.displacement)

		// true for read because we read before a write
		addressErr := checkAddressError(size, offset, true, registers, memory)
		if addressErr != success {
			return addressErr
		}

		// TODO - need to do this for all address values everywhere?
		offset = offset & 0xFFFFFF

		switch size {
		case byteSize:
			memory.ReadByte(offset)
		case wordSize:
			memory.ReadShort(offset)
		case longSize:
			memory.ReadLong(offset)
		default:
			panic(fmt.Sprintf("Unhandled size %s when setting a value %s", size.string(), a.string()))
		}

		// 	case absoluteWord:
		// 		offset := uint32(signExtend16BitTo32Bits(uint16(a.data)))
		//
		// 		// true for read because we read before a write
		// 		addressErr := checkAddressError(size, offset, true, registers, memory)
		// 		if addressErr != success {
		// 			return addressErr
		// 		}
		//
		// 		offset = offset & 0xFFFFFF
		//
		// 		switch size {
		// 		case byteSize:
		// 			memory.WriteByte(offset, uint8(value))
		// 		case wordSize:
		// 			memory.WriteShort(offset, uint16(value))
		// 		case longSize:
		// 			memory.WriteLong(offset, value)
		// 		default:
		// 			panic(fmt.Sprintf("Unhandled size %s when setting a value %s", size.string(), a.string()))
		// 		}
		//
		// 	case absoluteLong:
		// 		offset := a.data
		//
		// 		// true for read because we read before a write
		// 		addressErr := checkAddressError(size, offset, true, registers, memory)
		// 		if addressErr != success {
		// 			return addressErr
		// 		}
		//
		// 		offset = offset & 0xFFFFFF
		//
		// 		switch size {
		// 		case byteSize:
		// 			memory.WriteByte(offset, uint8(value))
		// 		case wordSize:
		// 			memory.WriteShort(offset, uint16(value))
		// 		case longSize:
		// 			memory.WriteLong(offset, value)
		// 		default:
		// 			panic(fmt.Sprintf("Unhandled size %s when setting a value %s", size.string(), a.string()))
		// 		}

	default:
		panic(fmt.Sprintf("Unhandled address mode when setting a value %s %d", a.string(), a.mode))
	}

	return success
}

func (a *addressModeInfo) setValue(registers *Registers, memory memory.Memory[uint32], value uint32) {
	a.setValueWithSize(registers, memory, value, a.size)
}

func displaceAddress(address uint32, displacement int32) uint32 {
	if displacement >= 0 {
		return address + uint32(displacement)
	}
	return address - uint32(-displacement)
}
