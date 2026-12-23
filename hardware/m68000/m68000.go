package m68000

import (
	"fmt"

	"github.com/f1gopher/gbpixellib/hardware/memory"
	"github.com/f1gopher/gbpixellib/log"
)

type executionState int

const (
	Idle executionState = iota
	Decode_Cycle1
	Execute_Cycle1
	Execute_Cycle2
)

type M68000 struct {
	log *log.Log

	registers Registers
	memory    memory.Memory[uint32]
	parser    instructionParser

	cycle uint64
	state executionState

	prefetchRequested       bool
	prefetchAddress         uint32
	prefetchCyclesRemaining uint8

	currentInstruction instruction

	needFetch bool
}

func CreateM68000(log *log.Log, memory memory.Memory[uint32]) *M68000 {
	return &M68000{
		log:       log,
		memory:    memory,
		state:     Idle,
		cycle:     0,
		needFetch: true,
	}
}

func (m *M68000) Init() {
	m.state = Idle
	m.cycle = 0
	m.needFetch = true

	m.prefetchRequested = false
	m.prefetchAddress = 0
	m.prefetchCyclesRemaining = 0

	m.currentInstruction = nil

	// Power on initial state
	m.registers.Set16(SR, 0x2700)
	m.registers.Set16(IR_Decoding, 0)
	m.registers.Set16(IRC_Prefetch, 0)
	m.registers.Set16(IRD_Executing, 0)
}

func (m *M68000) Reset() {
	m.memory.Reset()
	m.registers.Reset()

	m.Init()
}

func (m *M68000) requestPrefetch(pc uint32) {
	// If there is already a fetch in progress do nothing
	if m.prefetchRequested {
		return
	}

	// Fetch next instruction from PC address and store in prefetch queue
	m.prefetchRequested = true
	m.prefetchAddress = pc
	m.prefetchCyclesRemaining = 4
}

func (m *M68000) StepInstruction() {

	// Read cycle - fetch value for PC address and store in IR (instruction register)
	// Increment PC
	// IR -> instruction decoder
	// maybe read more bytes for the same instruction so multiple read cycles
	// Step cycle
	// 4 steps/cycles??
	//
	// fetch instruction
	// decode
	// fecth data
	// execute
	//
	// overlap so execute, decode and fetch all happen in the same cycle for different instrucitons
	//
	// databus can trasnfer 2bytes per cycl

	//instruction := m.parser.parse(m.memory.RawBuffer(), int(m.registers.Get16(instructions.PC)))

	//instruction.Step(m.registers, m.memory)

	for {
		// Bus cycle is 4 clocks
		for x := 0; x < 4; x++ {
			m.ExecuteBusCycle()
		}

		if m.currentInstruction == nil {
			break
		}
	}
}

func (m *M68000) ExecuteBusCycle() (breakpoint bool) {
	// IR - the current opcode
	// IRC - the next word after the opcode
	// PC - the address of the next work to prefetch (4 bytes after the opcode and 2 after IRC)

	// If a prefetch has been requested it takes 4 cycles so update
	if m.prefetchRequested {
		m.prefetchCyclesRemaining--

		// If 4 cycles are up then place the value in IRC
		if m.prefetchCyclesRemaining == 1 {
			err, prefetchValue := readShortFromMemory(m.prefetchAddress, &m.registers, m.memory)
			//prefetchValue := m.memory.ReadShort(m.prefetchAddress)

			// TODO - don't duplicate with below
			// TODO - do proper memory reads
			if err == addressError {
				m.currentInstruction = nil

				// TODO - if this address is odd then also throw address error
				vectorHandlerAddress := m.memory.ReadLong(0x00000C)

				m.registers.Set32(PC, vectorHandlerAddress+4)
				// TODO - need to handle this in the memory wrapper?
				m.registers.Set16(IR_Decoding, m.memory.ReadShort(vectorHandlerAddress&0xFFFFFF))
				m.registers.Set16(IRC_Prefetch, m.memory.ReadShort((vectorHandlerAddress+2)&0xFFFFFF))

				// TODO - is this right?
				m.cycle++
				return false
			}

			m.prefetchRequested = false
			m.prefetchAddress = 0
			m.registers.Set16(
				IRC_Prefetch,
				prefetchValue)
		}
	}

	// Start executing the instruction we have
	if m.state == Idle {
		if m.currentInstruction == nil {
			// We have consumed executing so fill that

			irc := m.registers.Get16(IRC_Prefetch)
			ir := m.registers.Get16(IR_Decoding)

			// Move the next instruction out from prefetch queue into executing
			// and clear the prefetch
			m.registers.Set16(IRD_Executing, ir)
			m.registers.Set16(IR_Decoding, 0)
			// Now move the first prefetch value along into decoding and request
			// another instruction
			m.registers.Set16(IR_Decoding, irc)
			m.registers.Set16(IRC_Prefetch, 0)
			m.requestPrefetch(m.registers.Get32(PC))

			// We need this for address error handling
			m.registers.trailingPC = m.registers.Get32(PC) - 2

			// Increment PC by 2 now we have started executing that instruction
			m.registers.IncrementPC(2)

			// TODO - start decoding

			// Clear the flag which will force an idle next time around because we read
			m.registers.clearDecodingRead()
			m.needFetch = false
		} else if m.needFetch {
			// We have consumed decoding so fill than only

			irc := m.registers.Get16(IRC_Prefetch)

			m.registers.Set16(IR_Decoding, 0)
			// Now move the first prefetch value along into decoding and request
			// another instruction
			m.registers.Set16(IR_Decoding, irc)
			m.registers.Set16(IRC_Prefetch, 0)
			m.requestPrefetch(m.registers.Get32(PC))

			m.registers.IncrementPC(2)

			// Clear the flag which will force an idle next time around because we read
			m.registers.clearDecodingRead()
			m.needFetch = false
		}

		m.state = Decode_Cycle1
	} else if m.state == Decode_Cycle1 {
		// This is the second cycle for decoding
		m.state = Execute_Cycle1
	} else if m.state == Execute_Cycle1 {
		m.state = Execute_Cycle2
	} else if m.state == Execute_Cycle2 {

		// Some instruciton take more than one clock so only decode when the previous has finished
		if m.currentInstruction == nil {

			opcode := m.registers.Get16(IRD_Executing)
			m.currentInstruction = m.parser.decode2(opcode)

			// TODO - does this mean we are executing an extra cycle and should handle properly?
			m.currentInstruction.Decode(m.memory, m.registers.Get32(PC))
		}

		stepResult := m.currentInstruction.Step(&m.registers, m.memory)

		// If we read a value from decoding then we need to read another value and move things along
		if m.registers.clearDecodingRead() {
			m.needFetch = true
		}

		// If the current instruction has finished
		if stepResult == instructionFinished {
			m.currentInstruction = nil
		} else if stepResult == addressErrorException {
			m.currentInstruction = nil

			// TODO - if this address is odd then also throw address error
			vectorHandlerAddress := m.memory.ReadLong(0x00000C)

			m.registers.Set32(PC, vectorHandlerAddress+4)
			// TODO - need to handle this in the memory wrapper?
			m.registers.Set16(IR_Decoding, m.memory.ReadShort(vectorHandlerAddress&0xFFFFFF))
			m.registers.Set16(IRC_Prefetch, m.memory.ReadShort((vectorHandlerAddress+2)&0xFFFFFF))
		}

		m.state = Idle
	} else {
		panic(fmt.Sprintf("Unhandled CPU state %v", m.state))
	}

	m.cycle++

	return false
}

func (m *M68000) test_registers() *Registers {
	return &m.registers
}
