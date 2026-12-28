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

func xnzvc_CarryNegZeroOverflowCarry(registers *Registers, size instSize, value uint32, overflow bool, carry bool) {
	registers.setFlag(X, carry)
	nz_NegZero(registers, size, value)
	registers.setFlag(V, overflow)
	registers.setFlag(C, carry)
}

func xnzvc_CarryNegZeroOverflowZero(registers *Registers, size instSize, value uint32, overflow bool) {
	nz_NegZero(registers, size, value)
	registers.setFlag(V, overflow)
	registers.setFlag(C, !registers.getFlag(Z))
	registers.setFlag(X, registers.getFlag(C))
}

func nzvc_NegZeroOverflowClr(registers *Registers, size instSize, value uint32, overflow bool) {
	nz_NegZero(registers, size, value)
	registers.setFlag(V, overflow)
	registers.setFlag(C, false)
}

func nzvc_NegZeroOverflowBorrow(registers *Registers, size instSize, value uint32, overflow bool, borrow bool) {
	nz_NegZero(registers, size, value)
	registers.setFlag(V, overflow)
	registers.setFlag(C, borrow)
}

func nzvc_NegNonZeroOverflowBorrow(registers *Registers, size instSize, value uint32, overflow bool, borrow bool) {
	nz_NegNoneZero(registers, size, value)
	registers.setFlag(V, overflow)
	registers.setFlag(C, borrow)
}

func xnzvc_CarryNegNonZeroOverflowBorrow(registers *Registers, size instSize, value uint32, overflow bool, borrow bool) {
	nz_NegNoneZero(registers, size, value)
	registers.setFlag(V, overflow)
	registers.setFlag(C, borrow)
	registers.setFlag(X, registers.getFlag(C))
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
		if value&0x0000FFFF != 0 {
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
