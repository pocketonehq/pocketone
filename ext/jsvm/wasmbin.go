package jsvm

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"unicode/utf8"
)

// The parts of a WebAssembly module's binary that the JS API needs and wazero doesn't give: every import and export
// with its type, the custom sections, and which functions a reference may be to. A module is rewritten before it is
// compiled: import i is asked for by the name i, whatever the module calls it. wazero validates the result, so this
// only has to read it safely.

type wasmKind byte

const (
	wasmFuncKind wasmKind = iota
	wasmTableKind
	wasmMemoryKind
	wasmGlobalKind
	wasmTagKind
)

func (k wasmKind) String() string {
	if int(k) < 5 {
		return [...]string{"function", "table", "memory", "global", "tag"}[k]
	}
	return "unknown"
}

const (
	wasmI32       = 0x7f
	wasmI64       = 0x7e
	wasmF32       = 0x7d
	wasmF64       = 0x7c
	wasmV128      = 0x7b
	wasmFuncref   = 0x70
	wasmExternref = 0x6f
)

type wasmSig struct{ params, results []byte }

func (s wasmSig) equal(t wasmSig) bool {
	return slices.Equal(s.params, t.params) && slices.Equal(s.results, t.results)
}

func (s wasmSig) has(t byte) bool {
	return slices.Contains(s.params, t) || slices.Contains(s.results, t)
}

// wasmLimits are a memory's (in 64 KB pages) or a table's (in elements).
type wasmLimits struct {
	min, max uint64
	hasMax   bool
}

// wasmExtern is what an import or an export is.
type wasmExtern struct {
	kind    wasmKind
	sig     wasmSig // a function's
	limits  wasmLimits
	typ     byte // a table's elements, or a global's value
	mutable bool
}

type wasmImport struct {
	module, name string
	wasmExtern
}

type wasmExport struct {
	name  string
	kind  wasmKind
	index int
}

// wasmInfo is a module as the JS API sees it. The lists by kind have the imported ones first.
type wasmInfo struct {
	imports  []wasmImport
	exports  []wasmExport
	funcs    []uint32 // type indexes
	types    []wasmSig
	tables   []wasmExtern
	memories []wasmExtern
	globals  []wasmExtern
	custom   []wasmCustom
	refs     []uint32 // the functions a reference may be to

	importedTables, elements, data int // how many: elements and data segments
	// exportOf is a name each exported function has
	exportOf map[int]string
}

type wasmCustom struct {
	name string
	data []byte
}

func (m *wasmInfo) sig(fn int) wasmSig { return m.types[m.funcs[fn]] }

// ---- reading ----

type wasmReader struct {
	b   []byte
	err error
}

var errWasmShort = errors.New("unexpected end")

func (r *wasmReader) fail(err error) {
	if r.err == nil {
		r.err = err
	}
	r.b = nil
}

func (r *wasmReader) byte() byte {
	if len(r.b) == 0 {
		r.fail(errWasmShort)
		return 0
	}
	c := r.b[0]
	r.b = r.b[1:]
	return c
}

func (r *wasmReader) take(n uint64) []byte {
	if n > uint64(len(r.b)) {
		r.fail(errWasmShort)
		return nil
	}
	b := r.b[:n:n]
	r.b = r.b[n:]
	return b
}

func (r *wasmReader) u64() uint64 {
	v, n := binary.Uvarint(r.b)
	if n <= 0 {
		r.fail(errWasmShort)
		return 0
	}
	r.b = r.b[n:]
	return v
}

func (r *wasmReader) u32() uint32 {
	v := r.u64()
	if v > 1<<32-1 {
		r.fail(errors.New("integer too large"))
		return 0
	}
	return uint32(v)
}

// count is a vector's length: each of its elements takes at least a byte.
func (r *wasmReader) count() int {
	n := r.u32()
	if uint64(n) > uint64(len(r.b)) {
		r.fail(errWasmShort)
		return 0
	}
	return int(n)
}

func (r *wasmReader) name() string {
	s := string(r.take(uint64(r.u32())))
	if !utf8.ValidString(s) {
		r.fail(errors.New("a name isn't valid UTF-8"))
	}
	return s
}

func (r *wasmReader) valType() byte {
	t := r.byte()
	if r.err == nil && (t < wasmV128 || t > wasmI32) && t != wasmFuncref && t != wasmExternref {
		r.fail(fmt.Errorf("invalid value type 0x%x", t))
	}
	return t
}

func (r *wasmReader) valTypes() []byte {
	n := r.count()
	b := make([]byte, 0, n)
	for range n {
		b = append(b, r.valType())
	}
	return b
}

func (r *wasmReader) limits() wasmLimits {
	flag := r.byte()
	l := wasmLimits{min: r.u64()}
	switch flag {
	case 0:
	case 1:
		l.max, l.hasMax = r.u64(), true
	case 2, 3:
		r.fail(errors.New("shared memory isn't supported"))
	default:
		r.fail(fmt.Errorf("invalid limits flags 0x%x", flag))
	}
	return l
}

func (r *wasmReader) table() wasmExtern {
	t := r.valType()
	return wasmExtern{kind: wasmTableKind, typ: t, limits: r.limits()}
}

func (r *wasmReader) global() wasmExtern {
	t := r.valType()
	return wasmExtern{kind: wasmGlobalKind, typ: t, mutable: r.byte() == 1}
}

// constExpr reads a constant expression and calls ref for each function it refers to.
func (r *wasmReader) constExpr(ref func(uint32)) {
	for r.err == nil {
		switch op := r.byte(); op {
		case 0x0b:
			return
		case 0x23:
			r.u32()
		case 0x41, 0x42: // signed LEB128: the same bytes as unsigned
			for i := 0; r.byte()&0x80 != 0 && r.err == nil; i++ {
				if i > 9 {
					r.fail(errors.New("integer too long"))
				}
			}
		case 0x43:
			r.take(4)
		case 0x44:
			r.take(8)
		case 0xd0:
			r.valType()
		case 0xd2:
			ref(r.u32())
		case 0xfd:
			if r.u32() != 12 {
				r.fail(errors.New("invalid constant expression"))
			}
			r.take(16)
		case 0x6a, 0x6b, 0x6c, 0x7c, 0x7d, 0x7e:
		default:
			r.fail(fmt.Errorf("invalid opcode 0x%x in a constant expression", op))
		}
	}
}

func (r *wasmReader) element(ref func(uint32)) (n int) {
	flag := r.u32()
	if flag > 7 {
		r.fail(errors.New("invalid element segment"))
		return 0
	}
	if flag&1 == 0 { // active
		if flag&2 != 0 {
			r.u32()
		}
		r.constExpr(ref)
	}
	if flag&3 != 0 {
		r.byte() // the kind or type of its elements
	}
	n = r.count()
	for range n {
		if flag&4 != 0 {
			r.constExpr(ref)
		} else {
			ref(r.u32())
		}
	}
	return n + 1
}

type wasmSection struct {
	id   byte
	body []byte
}

var wasmHeader = []byte("\x00asm\x01\x00\x00\x00")

// wasmOrder is where a section belongs among the others: not everywhere the order of their ids.
var wasmOrder = [...]int{0: 0, 1: 1, 2: 2, 3: 3, 4: 4, 5: 5, 13: 6, 6: 7, 7: 8, 8: 9, 9: 10, 12: 11, 10: 12, 11: 13}

// parseWasm reads a module and returns it rewritten. maxTable is how many elements a table may have before its instance
// exists, when a start function can grow it already.
func parseWasm(code []byte, maxTable uint64) (*wasmInfo, []byte, error) {
	if len(code) < 4 || string(code[:4]) != "\x00asm" {
		return nil, nil, errors.New("expected magic word 00 61 73 6d")
	}
	if len(code) < 8 || string(code[:8]) != string(wasmHeader) {
		return nil, nil, errors.New("expected version 01 00 00 00")
	}
	m := &wasmInfo{exportOf: map[int]string{}}
	var sections []wasmSection
	refs := map[uint32]bool{}
	ref := func(i uint32) {
		if !refs[i] {
			refs[i] = true
			m.refs = append(m.refs, i)
		}
	}
	last := 0
	in := wasmReader{b: code[8:]}
	for len(in.b) > 0 && in.err == nil {
		id := in.byte()
		body := in.take(uint64(in.u32()))
		if in.err != nil {
			break
		}
		r := wasmReader{b: body}
		if id == 0 {
			name := r.name()
			if r.err != nil {
				return nil, nil, fmt.Errorf("custom section: %w", r.err)
			}
			m.custom = append(m.custom, wasmCustom{name, r.b})
			if name == "name" {
				sections = append(sections, wasmSection{id, body})
			}
			continue
		}
		if int(id) >= len(wasmOrder) {
			return nil, nil, fmt.Errorf("unknown section %d", id)
		}
		if wasmOrder[id] <= last {
			return nil, nil, fmt.Errorf("unexpected section %d", id)
		}
		last = wasmOrder[id]
		switch id {
		case 1:
			for range r.count() {
				if form := r.byte(); form != 0x60 && r.err == nil {
					r.fail(fmt.Errorf("type 0x%x isn't supported", form))
				}
				m.types = append(m.types, wasmSig{r.valTypes(), r.valTypes()})
			}
		case 2:
			body = m.readImports(&r)
		case 3:
			for range r.count() {
				m.funcs = append(m.funcs, r.u32())
			}
		case 4:
			n := r.count()
			body = binary.AppendUvarint(nil, uint64(n))
			for range n {
				initial := len(r.b) > 0 && r.b[0] == 0x40
				if initial {
					body = append(body, r.take(2)...)
				}
				t := r.table()
				m.tables = append(m.tables, t)
				if t.limits.min > maxTable {
					r.fail(fmt.Errorf("a table of %d elements doesn't fit in the app's memory", t.limits.min))
				}
				most := maxTable
				if t.limits.hasMax {
					most = min(most, t.limits.max)
				}
				body = append(body, t.typ, 1)
				body = binary.AppendUvarint(binary.AppendUvarint(body, t.limits.min), most)
				if initial {
					expr := r.b
					r.constExpr(ref)
					body = append(body, expr[:len(expr)-len(r.b)]...)
				}
			}
		case 5:
			for range r.count() {
				m.memories = append(m.memories, wasmExtern{kind: wasmMemoryKind, limits: r.limits()})
			}
		case 6:
			for range r.count() {
				m.globals = append(m.globals, r.global())
				r.constExpr(ref)
			}
		case 7:
			for range r.count() {
				e := wasmExport{name: r.name(), kind: wasmKind(r.byte()), index: int(r.u32())}
				m.exports = append(m.exports, e)
			}
		case 9:
			for range r.count() {
				m.elements += r.element(ref)
			}
		case 10:
			if err := r.checkCode(); err != nil {
				return nil, nil, err
			}
			r.b, r.err = nil, nil
		case 11:
			m.data = r.count()
			r.b = nil
		default:
			r.b = nil
		}
		if r.err == nil && len(r.b) > 0 {
			r.err = errors.New("section is longer than its content")
		}
		if r.err != nil {
			return nil, nil, fmt.Errorf("section %d: %w", id, r.err)
		}
		sections = append(sections, wasmSection{id, body})
	}
	if in.err != nil {
		return nil, nil, in.err
	}
	if err := m.check(ref); err != nil {
		return nil, nil, err
	}
	return m, wasmFile(sections), nil
}

// readImports returns the import section with each import's names replaced by its number.
func (m *wasmInfo) readImports(r *wasmReader) []byte {
	n := r.count()
	out := binary.AppendUvarint(nil, uint64(n))
	for i := range n {
		im := wasmImport{module: r.name(), name: r.name()}
		out = wasmStr(wasmStr(out, strconv.Itoa(i)), strconv.Itoa(i))
		desc := r.b
		switch kind := wasmKind(r.byte()); kind {
		case wasmFuncKind:
			t := r.u32()
			if uint64(t) >= uint64(len(m.types)) {
				r.fail(fmt.Errorf("unknown type %d", t))
				return nil
			}
			im.wasmExtern = wasmExtern{kind: kind, sig: m.types[t]}
			m.funcs = append(m.funcs, t)
		case wasmTableKind:
			im.wasmExtern = r.table()
			m.tables = append(m.tables, im.wasmExtern)
			m.importedTables++
		case wasmMemoryKind:
			im.wasmExtern = wasmExtern{kind: kind, limits: r.limits()}
			m.memories = append(m.memories, im.wasmExtern)
		case wasmGlobalKind:
			im.wasmExtern = r.global()
			m.globals = append(m.globals, im.wasmExtern)
		case wasmTagKind:
			r.fail(errors.New("importing an exception tag isn't supported"))
		default:
			r.fail(fmt.Errorf("invalid import kind 0x%x", kind))
		}
		if r.err != nil {
			return nil
		}
		out = append(out, desc[:len(desc)-len(r.b)]...)
		m.imports = append(m.imports, im)
	}
	return out
}

// check makes sure of what the rest of the code indexes by.
func (m *wasmInfo) check(ref func(uint32)) error {
	for _, t := range m.funcs {
		if uint64(t) >= uint64(len(m.types)) {
			return fmt.Errorf("unknown type %d", t)
		}
	}
	for _, e := range m.exports {
		n := map[wasmKind]int{wasmFuncKind: len(m.funcs), wasmTableKind: len(m.tables), wasmMemoryKind: len(m.memories), wasmGlobalKind: len(m.globals), wasmTagKind: 1 << 30}[e.kind]
		if i := uint32(e.index); uint64(i) >= uint64(n) { // an int is too small for it on 32-bit platforms
			return fmt.Errorf("unknown %s %d", e.kind, i)
		}
		if e.kind == wasmFuncKind {
			ref(uint32(e.index))
			m.exportOf[e.index] = e.name
		}
	}
	for _, i := range m.refs {
		if uint64(i) >= uint64(len(m.funcs)) {
			return fmt.Errorf("unknown function %d", i)
		}
	}
	return nil
}

// ---- writing ----

func wasmStr(b []byte, s string) []byte {
	return append(binary.AppendUvarint(b, uint64(len(s))), s...)
}

func wasmVec(items ...[]byte) []byte {
	b := binary.AppendUvarint(nil, uint64(len(items)))
	for _, x := range items {
		b = append(b, x...)
	}
	return b
}

func wasmExportItem(name string, kind wasmKind, index int) []byte {
	return binary.AppendUvarint(append(wasmStr(nil, name), byte(kind)), uint64(index))
}

func wasmImportItem(module, name string, desc []byte) []byte {
	return append(wasmStr(wasmStr(nil, module), name), desc...)
}

func (s wasmSig) bytes() []byte {
	b := append(binary.AppendUvarint([]byte{0x60}, uint64(len(s.params))), s.params...)
	return append(binary.AppendUvarint(b, uint64(len(s.results))), s.results...)
}

func (l wasmLimits) bytes() []byte {
	if l.hasMax {
		return binary.AppendUvarint(binary.AppendUvarint([]byte{1}, l.min), l.max)
	}
	return binary.AppendUvarint([]byte{0}, l.min)
}

func (e wasmExtern) globalType() []byte {
	if e.mutable {
		return []byte{e.typ, 1}
	}
	return []byte{e.typ, 0}
}

// wasmFile puts a module together.
func wasmFile(sections []wasmSection) []byte {
	b := slices.Clone(wasmHeader)
	for _, s := range sections {
		b = append(binary.AppendUvarint(append(b, s.id), uint64(len(s.body))), s.body...)
	}
	return b
}

// wasmConst is the constant expression of t's zero value.
func wasmConst(t byte) []byte {
	switch t {
	case wasmI32:
		return []byte{0x41, 0, 0x0b}
	case wasmI64:
		return []byte{0x42, 0, 0x0b}
	case wasmF32:
		return []byte{0x43, 0, 0, 0, 0, 0x0b}
	case wasmF64:
		return []byte{0x44, 0, 0, 0, 0, 0, 0, 0, 0, 0x0b}
	}
	return []byte{0xd0, t, 0x0b}
}

// wasmCell is the name of what a wasmCellModule has.
const wasmCell = "x"

// wasmCellModule is a module of one memory, table or global, for those JS creates. A global starts out as zero.
func wasmCellModule(e wasmExtern) []byte {
	export := wasmSection{7, wasmVec(wasmExportItem(wasmCell, e.kind, 0))}
	switch e.kind {
	case wasmMemoryKind:
		return wasmFile([]wasmSection{{5, wasmVec(e.limits.bytes())}, export})
	case wasmTableKind:
		return wasmFile([]wasmSection{{4, wasmVec(append([]byte{e.typ}, e.limits.bytes()...))}, export})
	}
	return wasmFile([]wasmSection{{6, wasmVec(append(e.globalType(), wasmConst(e.typ)...))}, export})
}

// wasmGlueItem is an import that WebAssembly provides: export name of module from, or a number (from "").
type wasmGlueItem struct {
	slot       int
	from, name string
	wasmExtern
}

// wasmGlueModule exports the items under the numbers of their slots. Every number is a global that starts out as zero;
// globals gives each its index.
func wasmGlueModule(items []wasmGlueItem) (code []byte, globals map[int]int) {
	var types, imports, numbers, exports [][]byte
	next := map[wasmKind]int{}
	globals = map[int]int{}
	add := func(it wasmGlueItem) {
		exports = append(exports, wasmExportItem(strconv.Itoa(it.slot), it.kind, next[it.kind]))
		next[it.kind]++
	}
	for _, it := range items {
		if it.from == "" {
			continue
		}
		var desc []byte
		switch it.kind {
		case wasmFuncKind:
			desc = binary.AppendUvarint(nil, uint64(len(types)))
			types = append(types, it.sig.bytes())
		case wasmTableKind:
			desc = append([]byte{it.typ}, wasmLimits{}.bytes()...)
		case wasmMemoryKind:
			desc = wasmLimits{}.bytes()
		case wasmGlobalKind:
			desc = it.globalType()
		}
		imports = append(imports, wasmImportItem(it.from, it.name, append([]byte{byte(it.kind)}, desc...)))
		add(it)
	}
	for _, it := range items {
		if it.from == "" {
			globals[it.slot] = next[wasmGlobalKind]
			numbers = append(numbers, append(it.globalType(), wasmConst(it.typ)...))
			add(it)
		}
	}
	return wasmFile([]wasmSection{{1, wasmVec(types...)}, {2, wasmVec(imports...)}, {6, wasmVec(numbers...)}, {7, wasmVec(exports...)}}), globals
}
