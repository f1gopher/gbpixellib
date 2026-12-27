package m68000

import (
	"fmt"

	"github.com/f1gopher/gbpixellib/hardware/memory"
)

type tst struct {
	length int
	size   instSize
	src    addressModeInfo
	opcode uint16
	state  instructionState
	value  uint32
}

func (t *tst) Decode(memory memory.Memory[uint32], pc uint32) bool {
	// TODO - can move this into Step() parseOpcode state and remove the function completely?
	t.size = twoBitSize(t.opcode, 6)
	t.state = parseOpcode
	return true
}

// func CreateTST(value uint16, code []uint8, codeOffset int) *tst {
// 	size := twoBitSize(value, 6)
// 	src, _, instSize := readEffectiveAddressMode(value, 0, size, code, codeOffset, codeOffset)
//
// 	if src.mode == addressRegisterDirect ||
// 		src.mode == programCounterIndirectWithDisplacement ||
// 		src.mode == preIndexedImediate ||
// 		src.mode == programCounterIndirectWithIndex8bitDisplacement {
// 		return nil
// 	}
//
// 	return &tst{
// 		length: 2 + instSize,
// 		size:   size,
// 		src:    src,
// 	}
// }

func (t *tst) Name() string {
	return fmt.Sprintf(
		"tst.%s   %s",
		t.size.string(),
		t.src.string())
}

func (t *tst) Length() int {
	return t.length
}

func (t *tst) State() instructionState {
	return t.state
}

func (t *tst) Step(registers *Registers, memory memory.Memory[uint32]) stepResult {
	switch t.state {
	case parseOpcode:
		anotherReadNeeded := false
		t.src, anotherReadNeeded = readEffectiveAddressMode3(t.opcode, t.size, memory, registers)

		if anotherReadNeeded {
			t.state = readExtraOpcodeWord
		} else {
			if t.src.mode == dataRegisterDirect {
				switch t.size {
				case byteSize:
					t.value = uint32(registers.GetDReg8(t.src.reg))
				case wordSize:
					t.value = uint32(registers.GetDReg16(t.src.reg))
				case longSize:
					t.value = uint32(registers.GetDReg32(t.src.reg))
				}
				nzvc_NegZeroOverflowClr(registers, t.size, t.value)
				return instructionFinished
			}
			t.state = readValue
		}
	case readExtraOpcodeWord:
		if t.src.parseExtraOpcodeData(registers) {
			t.state = readExtraOpcodeForLong
		} else {
			t.state = readValue
		}
	case readExtraOpcodeForLong:
		t.src.parseExtraOpcodeForLong(registers)
		t.state = readValue
	case readValue:
		// TODO - this makes no sense doing it here
		if t.size == wordSize && t.src.mode == addressRegisterIndirectWithPreDecrement {
			registers.trailingPC = registers.Get32(PC) - 2
		}
		if t.src.mode == absoluteWord || t.src.mode == absoluteLong {
			registers.trailingPC = registers.Get32(PC) - 4
		}

		// Long does the increment after the read
		if t.size == longSize {
			// Read the upper 2 bytes this cycle and the rest next
			err, value := readShortFromMemory(t.src.finalAddress, registers, memory)
			if err == addressError {
				return addressErrorException
			}
			t.value = uint32(value) << 16
		}

		// Post increment must happen before read
		if t.src.mode == addressRegisterIndirectWithPostIncrement {
			regAddress := t.src.finalAddress
			switch t.size {
			case byteSize:
				// If stack pointer register then offset by 2 to keep things aligned
				// 7 is the stack register
				if t.src.reg == 7 {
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
			registers.SetAReg32(t.src.reg, regAddress)
		}

		if t.size == byteSize {
			value := readByteFromMemory(t.src.finalAddress, registers, memory)
			t.value = uint32(value)
			t.state = setFlags
		} else if t.size == wordSize {
			err, value := readShortFromMemory(t.src.finalAddress, registers, memory)
			if err == addressError {
				return addressErrorException
			}

			t.value = uint32(value)
			t.state = setFlags
		} else {
			t.state = readValueLast2BytesOfLong
		}

	case readValueLast2BytesOfLong:
		// Now read the low 2 bytes and combine
		err, value := readShortFromMemory(t.src.finalAddress+2, registers, memory)
		if err == addressError {
			return addressErrorException
		}
		t.value = t.value | uint32(value)
		t.state = setFlags

	case setFlags:
		nzvc_NegZeroOverflowClr(registers, t.size, t.value)
		return instructionFinished
	}

	return moreCyclesNeeded
}
