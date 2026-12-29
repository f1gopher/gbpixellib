package m68000

import (
	"fmt"

	"github.com/f1gopher/gbpixellib/hardware/memory"
)

func writeToMemory(address uint32, registers *Registers, memory memory.Memory[uint32], value uint16, size instSize) executionException {

	addressErr := checkAddressError(size, address, false, false, registers, memory)
	if addressErr != success {
		return addressErr
	}

	address = low24BitsOnly(address)

	switch size {
	case byteSize:
		memory.WriteByte(address, uint8(value))
	case wordSize:
		memory.WriteShort(address, value)
	case longSize:
		panic("68000 cannot write 4 bytes to memory")
	default:
		panic(fmt.Sprintf("Unhandled size %s when writing to memory 0x%08X", size.string(), address))
	}

	return success
}

func readByteFromMemory(address uint32, registers *Registers, memory memory.Memory[uint32]) uint8 {
	// No need to check for address errros because oidd number addresses are fine for byte access
	address = low24BitsOnly(address)
	return memory.ReadByte(address)
}

func readShortFromDataMemory(address uint32, registers *Registers, memory memory.Memory[uint32]) (err executionException, value uint16) {

	addressErr := checkAddressError(wordSize, address, true, false, registers, memory)
	if addressErr != success {
		return addressErr, 0
	}

	address = low24BitsOnly(address)

	value = memory.ReadShort(address)

	return success, value
}

func readShortFromProgramMemory(address uint32, registers *Registers, memory memory.Memory[uint32]) (err executionException, value uint16) {

	addressErr := checkAddressError(wordSize, address, true, true, registers, memory)
	if addressErr != success {
		return addressErr, 0
	}

	address = low24BitsOnly(address)

	value = memory.ReadShort(address)

	return success, value
}

func low24BitsOnly(address uint32) uint32 {
	// The bus only accepts the low 24bits so zero out the high 8
	return address & 0x00FFFFFF
}

func checkAddressError(
	size instSize,
	address uint32,
	isRead bool,
	isProgramMemory bool,
	registers *Registers,
	memory memory.Memory[uint32]) executionException {
	if size == byteSize {
		return success
	}

	// For word and long we can't write to an odd numbered address (bit 0 is 0)
	if address&0b1 == 0b1 {
		// Push error info onto supervisor stack
		status := registers.Get16(SR)
		isSupervisor := registers.getFlag(S)
		registers.setFlag(S, true)
		registers.setFlag(T, false)
		supervisorStack := registers.GetAReg32(7)
		// Update supervisor stack to move down for the data we are about to write
		supervisorStack -= 14
		registers.SetAReg32(7, supervisorStack)

		// Keep the original instruction but set the low 5 bits to status
		var accessStatus = registers.Get16(IRD_Executing)
		accessStatus = accessStatus & 0b1111111111100000

		// Bit 4 - 1 = read and 0 = write
		if isRead {
			accessStatus = accessStatus | 0b0000000000010000
		}

		// Bit 3 - 0 = processing an instruction and 1 = it wasn't processing
		// Already set to 0

		// Bit 2-0 - function code
		// 001 - user data
		// 010 - user program
		// 101 - supervisor data
		// 110 - supervisor program
		// 111 - interrupt acknowledge
		if isProgramMemory {
			if isSupervisor {
				accessStatus = accessStatus | 0b0000000000000110
			} else {
				accessStatus = accessStatus | 0b0000000000000010
			}
		} else {
			if isSupervisor {
				accessStatus = accessStatus | 0b0000000000000101
			} else {
				accessStatus = accessStatus | 0b0000000000000001
			}
		}

		memory.WriteShort(supervisorStack, accessStatus)
		memory.WriteLong(supervisorStack+2, address)
		memory.WriteShort(supervisorStack+6, registers.Get16(IRD_Executing))
		memory.WriteShort(supervisorStack+8, status)
		memory.WriteLong(supervisorStack+10, registers.trailingPC)
		return addressError
	}

	return success
}
