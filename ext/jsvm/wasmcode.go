package jsvm

import "fmt"

// wasmMaxBlocks is how many blocks, loops and ifs a function may have: wazero's compiler takes time by their square,
// some seconds for this many, and can't be stopped inside a function. SQLite's largest function has under a thousand.
const wasmMaxBlocks = 10_000

// checkCode reads the code section and refuses a function that would take too long to compile. What it can't read it
// leaves to wazero's validation.
func (r *wasmReader) checkCode() error {
	for i := range r.count() {
		f := wasmReader{b: r.take(uint64(r.u32()))}
		if n := f.blocks(); n > wasmMaxBlocks {
			return fmt.Errorf("function %d of the code section has more than %d blocks", i, wasmMaxBlocks)
		}
	}
	return nil
}

// blocks counts a function body's blocks, loops and ifs, and stops soon after wasmMaxBlocks.
func (r *wasmReader) blocks() (n int) {
	for range r.count() { // locals
		r.leb()
		r.byte()
	}
	for r.err == nil && len(r.b) > 0 && n <= wasmMaxBlocks {
		switch op := r.byte(); {
		case op == 0x02 || op == 0x03 || op == 0x04:
			n++
			r.leb() // its type
		case op == 0x0c, op == 0x0d, op == 0x10, op == 0x12, op >= 0x20 && op <= 0x26, op == 0x3f, op == 0x40,
			op == 0x41, op == 0x42, op == 0xd0, op == 0xd2:
			r.leb()
		case op == 0x0e: // br_table
			for range r.count() + 1 {
				r.leb()
			}
		case op == 0x11, op == 0x13:
			r.leb()
			r.leb()
		case op == 0x1c: // select with types
			for range r.count() {
				r.byte()
			}
		case op >= 0x28 && op <= 0x3e:
			r.memarg()
		case op == 0x43:
			r.take(4)
		case op == 0x44:
			r.take(8)
		case op == 0xfc:
			switch op := r.u32(); {
			case op == 8, op == 10, op == 12, op == 14:
				r.leb()
				r.leb()
			case op == 9, op == 11, op == 13, op >= 15 && op <= 17:
				r.leb()
			}
		case op == 0xfd:
			switch op := r.u32(); {
			case op <= 11, op == 92, op == 93:
				r.memarg()
			case op == 12, op == 13:
				r.take(16)
			case op >= 21 && op <= 34:
				r.byte()
			case op >= 84 && op <= 91:
				r.memarg()
				r.byte()
			}
		}
	}
	return n
}

// leb skips a number.
func (r *wasmReader) leb() {
	for r.byte()&0x80 != 0 {
	}
}

func (r *wasmReader) memarg() {
	r.leb()
	r.leb()
}
