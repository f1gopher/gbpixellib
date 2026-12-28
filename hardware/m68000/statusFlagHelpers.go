package m68000

import "fmt"

func nzvc_NegZeroClrClr(registers *Registers, size instSize, value uint32) {
	nz_NegZero(registers, size, value)
	// Clear both
	registers.setFlag(V, false)
	registers.setFlag(C, false)
}

func nzvc_SigBitZeroClrClr(registers *Registers, size instSize, value uint32) {
	// TODO - check N logic is correct - set if most significant bit is set NOT negative
	nz_NegZero(registers, size, value)
	// Clear both
	registers.setFlag(V, false)
	registers.setFlag(C, false)
}

func xnzvc_CarryNegZeroOverCarry(registers *Registers, size instSize, value uint32, carry bool) {
	registers.setFlag(X, carry)
	nz_NegZero(registers, size, value)
	v_overflow(registers, size, value)
	registers.setFlag(C, carry)
}

func xnzvc_CarryNegZeroOverZero(registers *Registers, size instSize, value uint32) {
	nz_NegZero(registers, size, value)
	v_overflow(registers, size, value)
	registers.setFlag(C, !registers.getFlag(Z))
	registers.setFlag(X, registers.getFlag(C))
}

func nzvc_NegZeroOverflowClr(registers *Registers, size instSize, value uint32) {
	nz_NegZero(registers, size, value)
	v_overflow(registers, size, value)
	registers.setFlag(C, false)
}

func nzvc_NegZeroOverflowBorrow(registers *Registers, size instSize, value uint32) {
	nz_NegZero(registers, size, value)
	v_overflow(registers, size, value)
	// TODO - use borrow
	registers.setFlag(C, false)
}

func nzvc_NegNonZeroOverflowBorrow(registers *Registers, size instSize, value uint32) {
	nz_NegNoneZero(registers, size, value)
	// TODO - use overflow
	v_overflow(registers, size, value)
	// TODO - use borrow
	registers.setFlag(C, false)
}

func nz_NegZero(registers *Registers, size instSize, value uint32) {
	// N - Set if negative, check sign bit
	// Z - Set if zero
	switch size {
	case byteSize:
		registers.setFlag(N, value&0b00000000000000000000000010000000 == 0b00000000000000000000000010000000)
		registers.setFlag(Z, value&0x000000FF == 0)
	case wordSize:
		registers.setFlag(N, value&0b00000000000000001000000000000000 == 0b00000000000000001000000000000000)
		registers.setFlag(Z, value&0x0000FFFF == 0)
	case longSize:
		registers.setFlag(N, value&0b10000000000000000000000000000000 == 0b10000000000000000000000000000000)
		registers.setFlag(Z, value == 0)
	default:
		panic(fmt.Errorf("Unhandled size setting status flag %d &08b", size))
	}
}

func nz_NegNoneZero(registers *Registers, size instSize, value uint32) {
	// N - Set if negative, check sign bit
	// Z - Clear if none zero otherwise unchanged
	switch size {
	case byteSize:
		registers.setFlag(N, value&0b00000000000000000000000010000000 == 0b00000000000000000000000010000000)
		if (value & 0x000000FF) != 0 {
			registers.setFlag(Z, false)
		}
	case wordSize:
		registers.setFlag(N, value&0b00000000000000001000000000000000 == 0b00000000000000001000000000000000)
		if value&0x0000FFFF == 0 {
			registers.setFlag(Z, false)
		}
	case longSize:
		registers.setFlag(N, value&0b10000000000000000000000000000000 == 0b10000000000000000000000000000000)
		if value != 0 {
			registers.setFlag(Z, false)
		}
	default:
		panic(fmt.Errorf("Unhandled size setting status flag %d &08b", size))
	}
}

func v_overflow(registers *Registers, size instSize, value uint32) {
	switch size {
	case byteSize:
		registers.setFlag(V, value == 0x00000080)
	case wordSize:
		registers.setFlag(V, value == 0x00008000)
	case longSize:
		registers.setFlag(V, value == 0x80000000)
	}
}
