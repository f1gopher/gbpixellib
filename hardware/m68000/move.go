package m68000

import (
	"fmt"
)

type move struct {
	srcDestAddressInstruction

	value uint32
}

func (m *move) Init(opcode uint16) {
	m.init(opcode)

	// MOVE size is different so overwrite the default
	m.size = moveSize(m.opcode, 12)

	m.srcValueRead = func(value uint32) {
		m.value = value
	}

	m.srcDataRegisterDirect = func(registers *Registers) instructionState {
		switch m.size {
		case byteSize:
			m.value = uint32(registers.GetDReg8(m.src.reg))
		case wordSize:
			m.value = uint32(registers.GetDReg16(m.src.reg))
		case longSize:
			m.value = registers.GetDReg32(m.src.reg)
		}
		return parseDestOpcode
	}

	m.srcDestDataRegisterDirect = func(registers *Registers) stepResult {
		switch m.size {
		case byteSize:
			value := registers.GetDReg8(m.src.reg)
			m.value = uint32(value)
			registers.SetDReg8(m.dest.reg, value)

		case wordSize:
			value := registers.GetDReg16(m.src.reg)
			m.value = uint32(value)
			registers.SetDReg16(m.dest.reg, value)

		case longSize:
			m.value = registers.GetDReg32(m.src.reg)
			registers.SetDReg32(m.dest.reg, m.value)
		}

		nzvc_NegZeroClrClr(registers, m.size, m.value)
		return instructionFinished
	}

	m.readValueLongUpper = func(value uint16) {
		m.value = uint32(value) << 16
	}

	m.readValueLongLower = func(value uint16, registers *Registers) instructionState {
		m.value = m.value | uint32(value)
		return parseDestOpcode
	}

	m.readValueShort = func(value uint16, registers *Registers) instructionState {
		m.value = uint32(value)
		return parseDestOpcode
	}

	m.readValueByte = func(value uint8, registers *Registers) instructionState {
		m.value = uint32(value)
		return parseDestOpcode
	}

	m.writeValueLongUpper = func() uint16 {
		return uint16(m.value >> 16)
	}

	m.writeValueLongLower = func() (value uint16, state instructionState) {
		return uint16(m.value), setFlags
	}

	m.writeValue = func() (value uint16, state instructionState) {
		return uint16(m.value), setFlags
	}

	m.destDataRegisterDirect = func(registers *Registers) instructionState {
		switch m.size {
		case byteSize:
			registers.SetDReg8(m.dest.reg, uint8(m.value))

		case wordSize:
			registers.SetDReg16(m.dest.reg, uint16(m.value))

		case longSize:
			registers.SetDReg32(m.dest.reg, m.value)
		}
		return setFlags
	}

	m.setFlagsForLowWord = func(registers *Registers) {
		nzvc_NegZeroClrClr(registers, m.size, m.value&0xFFFF)
	}

	m.setFlags = func(registers *Registers) {
		nzvc_NegZeroClrClr(registers, m.size, m.value)
	}
}

// func CreateMOVE(value uint16, code []uint8, codeOffset int) *move {
// 	size := moveSize(value, 12)
// 	src, _, srcInstSize := readSrcAddressMode(value, 0, size, code, codeOffset, codeOffset)
// 	dest, _, destInstSize := readDestAddressMode(value, 6, size, code, codeOffset+srcInstSize, codeOffset)
//
// 	if dest.mode == addressRegisterDirect ||
// 		dest.mode == programCounterIndirectWithDisplacement ||
// 		dest.mode == preIndexedImediate ||
// 		dest.mode == programCounterIndirectWithIndex8bitDisplacement ||
// 		dest.mode == invalidAddressMode ||
// 		size == zeroSize ||
// 		src.mode == invalidAddressMode {
// 		return nil
// 	}
// 	if size == byteSize && src.mode == addressRegisterDirect {
// 		return nil
// 	}
//
// 	return &move{
// 		length: 2 + srcInstSize + destInstSize,
// 		src:    src,
// 		dest:   dest,
// 		size:   size,
// 	}
// }

func (m *move) Name() string {
	return fmt.Sprintf(
		"move.%s  %s, %s",
		m.size.string(),
		m.src.string(),
		m.dest.string())
}
