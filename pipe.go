package main

type Pipe byte
type PackedPipe byte
type PackedPipes []byte
type PipeDirection uint8

const NULL_PIPE = Pipe(0)

const (
	Right PipeDirection = iota
	Top
	Left
	Bottom
)

func (pd PipeDirection) toMask() byte {
	return 0b1 << pd
}

// Returns true if active, false if inactive
func (p Pipe) getValueFromDirection(pd PipeDirection) bool {
	return p&Pipe(pd.toMask()) > 0
}

// Fetch the pipe at index i, accounting for packing.
// aka the i'th index is the i'th pipe in the packed pipe array.
func (packed_pipes PackedPipes) get(i int) Pipe {
	byte_index := i / 2
	fetch_byte := PackedPipe(packed_pipes[byte_index])
	if i%2 == 0 {
		return fetch_byte.fetchUpper()
	} else {
		return fetch_byte.fetchLower()
	}
}

func (packed_pipes PackedPipes) set(i int, pipe Pipe) {
	byte_index := i / 2
	if i%2 == 0 {
		packed_pipes[byte_index] = byte(pipe<<4) | byte((packed_pipes[byte_index] & 0xF))
	} else {
		packed_pipes[byte_index] = byte(packed_pipes[byte_index]<<4) | byte((pipe & 0xF))
	}
}

func (packed_pipe PackedPipe) fetchUpper() Pipe {
	return Pipe((packed_pipe & 0xF0) >> 4)
}

func (packed_pipe PackedPipe) fetchLower() Pipe {
	return Pipe(packed_pipe & 0x0F)
}
