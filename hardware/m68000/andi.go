package m68000

import (
	"fmt"

	"github.com/f1gopher/gbpixellib/hardware/memory"
)

type andi struct {
	length int
	size   instSize
	src    addressModeInfo
	data   uint32
}

func CreateANDI(value uint16, code []uint8, codeOffset int) *andi {
	size := twoBitSize(value, 6)
	src, _, instSize := readEffectiveAddressMode(value, 0, size, code, codeOffset+size.bytesUsed(), codeOffset)

	if size == zeroSize ||
		src.mode == addressRegisterDirect ||
		src.mode == programCounterIndirectWithDisplacement ||
		src.mode == preIndexedImediate ||
		src.mode == programCounterIndirectWithIndex8bitDisplacement ||
		src.mode == invalidAddressMode {
		return nil
	}

	return &andi{
		length: 2 + instSize + size.bytesUsed(),
		size:   size,
		src:    src,
		data:   readData(code, codeOffset, size),
	}
}

func (a *andi) Name() string {
	return fmt.Sprintf(
		"andi.%s  #$%x, %s",
		a.size.string(),
		a.data,
		a.src.string(),
	)
}

func (a *andi) Length() int {
	return a.length
}

func (a *andi) Step(registers *Registers, memory memory.Memory[uint32]) stepResult {
	// TODO - user result
	nzvc_SigBitZeroClrClr(registers, a.size, 0)
	return instructionFinished
}
