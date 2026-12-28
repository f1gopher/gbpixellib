package m68000

import (
	"fmt"

	"github.com/f1gopher/gbpixellib/hardware/memory"
)

type moveq struct {
	opcode  uint16
	destReg byte

	data int16
}

func (m *moveq) Decode(memory memory.Memory[uint32], pc uint32) bool {
	m.destReg = uint8((m.opcode >> 9) & 0b0000000000000111)
	// TODO - "8 bits sign extended to a long"
	m.data = int16(int8(m.opcode & 0b0000000011111111))
	return false
}

func (m *moveq) Name() string {
	// Some fiddling to match the display for negative numbers
	if m.data < 0 {
		return fmt.Sprintf("moveq   #-$%x, D%d", m.data*-1, m.destReg)
	}

	return fmt.Sprintf("moveq   #$%x, D%d", m.data, m.destReg)
}

func (m *moveq) Length() int {
	return 2
}

func (m *moveq) State() instructionState {
	return parseOpcode
}

func (m *moveq) Step(registers *Registers, memory memory.Memory[uint32]) stepResult {
	result := uint32(m.data)
	registers.SetDReg32(m.destReg, result)

	nzvc_NegZeroClrClr(registers, longSize, result)

	return instructionFinished
}
