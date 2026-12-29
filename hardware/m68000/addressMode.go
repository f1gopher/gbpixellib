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

func (a addressMode) string() string {
	return [...]string{"Invalid", "Data Register Direct", "Address Register Direct", "Address Register Indirect",
		"Address Register Indirect With Post Increment", "Address Register Indirect With PreDecrement",
		"Address Register Indirect with Displacement", "Address Register Indirect With Index and 8bit Displacement",
		"Address Register Indirect with Index and Base Displacement", "Memory Indirect Post Indexed",
		"Memory Indirect PreIndexed", "Absolute Word", "Absolute Long",
		"Program Counter Indriect With Displacement", "PreIndexed Imediate",
		"Program Counter Indirect With Index 8bit Displacement"}[a]
}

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
		// PC should be the address of the extension word but we have read that
		a.finalAddress = (registers.Get32(PC) - 4) + uint32(a.displacement)
	} else if a.mode == absoluteWord {
		a.finalAddress = uint32(signExtend16BitTo32Bits(extraData))
	} else if a.mode == absoluteLong {
		a.partialLong = extraData
		return true
	} else if a.mode == programCounterIndirectWithIndex8bitDisplacement {
		a.isIndexAddressRegister = extraData&0b1000000000000000 == 0b1000000000000000
		a.indexRegister = valueFrom3Bits(extraData, 12)
		a.useIndexRegisterLowWord = extraData&0b0000100000000000 == 0b0000000000000000
		// Only want the first 8bits of info
		a.displacement = int32(twosComplementToInt8Bit(uint8(extraData)))

		var indexRegisterValue uint32 = 0
		if a.isIndexAddressRegister {
			indexRegisterValue = registers.GetAReg32(a.indexRegister)
		} else {
			indexRegisterValue = registers.GetDReg32(a.indexRegister)
		}

		// We want the address of the extension word so -4 to get to that
		offset := registers.Get32(PC) - 4

		if a.useIndexRegisterLowWord {
			index := signExtend16BitTo32Bits(uint16(indexRegisterValue))

			offset += uint32(index)
		} else {
			offset += indexRegisterValue
		}

		offset += uint32(a.displacement)

		a.finalAddress = offset

	} else if a.mode == addressRegisterIndirectWithIndexAnd8BitDisplacement {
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

	} else if a.mode == preIndexedImediate {
		switch a.size {
		case byteSize:
			a.data = uint32(uint8(extraData))
		case wordSize:
			a.data = uint32(extraData)
		case longSize:
			a.partialLong = extraData
			return true
		}
	} else {
		panic(fmt.Sprintf("Unhandled address mode %s when trying to read extra opcode byte", a.mode.string()))
	}

	return false
}

func (a *addressModeInfo) parseExtraOpcodeForLong(registers *Registers) {

	extraData := registers.Get16(IR_Decoding)
	if a.mode == absoluteLong {
		a.finalAddress = uint32(a.partialLong)
		a.finalAddress = a.finalAddress << 16
		a.finalAddress = a.finalAddress | uint32(extraData)

	} else if a.mode == preIndexedImediate {

		a.data = uint32(a.partialLong)
		a.data = a.data << 16
		a.data = a.data | uint32(extraData)
	} else {
		panic(fmt.Errorf("Unexpected read for a long for address mode %s", a.mode.string()))
	}
}

func readEffectiveAddressMode3(
	value uint16,
	size instSize,
	memory memory.Memory[uint32],
	registers *Registers) (addrMode addressModeInfo, anotherReadNeeded bool) {
	return readAddressMode3(value, size, memory, registers, 3, 0)
}

func readSrcAddressMode3(
	value uint16,
	modeOffset byte,
	size instSize,
	memory memory.Memory[uint32],
	registers *Registers) (addrMode addressModeInfo, anotherReadNeeded bool) {
	return readAddressMode3(
		value,
		size,
		memory,
		registers,
		modeOffset+3,
		modeOffset)
}

func readDestAddressMode3(
	value uint16,
	modeOffset byte,
	size instSize,
	memory memory.Memory[uint32],
	registers *Registers) (addrMode addressModeInfo, anotherReadNeeded bool) {
	return readAddressMode3(
		value,
		size,
		memory,
		registers,
		modeOffset,
		modeOffset+3)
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
		data = registers.GetAReg32(register)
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
		size:                    size,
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
		panic(fmt.Sprintf("Invalid address mode for reg bits: %03b", reg))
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

	return fmt.Sprintf("unknown address mode: %s", a.mode.string())
}

func displaceAddress(address uint32, displacement int32) uint32 {
	if displacement >= 0 {
		return address + uint32(displacement)
	}
	return address - uint32(-displacement)
}
