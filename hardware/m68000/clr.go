package m68000

import (
	"fmt"

	"github.com/f1gopher/gbpixellib/hardware/memory"
)

type clr struct {
	opcode          uint16
	length          int
	size            instSize
	dest            addressModeInfo
	cyclesRemaining int
}

func (c *clr) Decode(memory memory.Memory[uint32], pc uint32) bool {
	c.size = twoBitSize(c.opcode, 6)
	c.dest, c.cyclesRemaining = readEffectiveAddressMode2(c.opcode, 0, c.size, memory, pc)
	return c.cyclesRemaining > 0
}

func (c *clr) Name() string {
	return fmt.Sprintf(
		"clr.%s   %s",
		c.size.string(),
		c.dest.string())
}

func (c *clr) Length() int {
	return c.length
}

func (c *clr) Step(registers *Registers, memory memory.Memory[uint32]) stepResult {
	c.cyclesRemaining--

	if c.cyclesRemaining > 0 {
		return moreCyclesNeeded
	}

	err := c.dest.setValueWithSize(registers, memory, 0, c.size)
	if err == addressError {

		return addressErrorException
	}

	registers.setFlag(N, false)
	registers.setFlag(Z, true)
	registers.setFlag(V, false)
	registers.setFlag(C, false)
	return instructionFinished
}
