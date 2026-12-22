package model

import (
	"reflect"
	"testing"
)

func TestBitArray_GetSize(t *testing.T) {
	b := NewEmptyBitArray()
	if b.GetSize() != 0 || b.GetSizeInBytes() != 0 {
		t.Fatalf("Empty BitArray size is not 0")
	}

	b = NewBitArray(1)
	if b.GetSize() != 1 {
		t.Fatalf("BitArray(1) size is %v, expect 1", b.GetSize())
	}
	if b.GetSizeInBytes() != 1 {
		t.Fatalf("BitArray(1) size in bytes is %v, expect 1", b.GetSizeInBytes())
	}

	b = NewBitArray(8)
	if b.GetSize() != 8 {
		t.Fatalf("BitArray(8) size is %v, expect 8", b.GetSize())
	}
	if b.GetSizeInBytes() != 1 {
		t.Fatalf("BitArray(8) size in bytes is %v, expect 1", b.GetSizeInBytes())
	}

	b = NewBitArray(9)
	if b.GetSize() != 9 {
		t.Fatalf("BitArray(9) size is %v, expect 9", b.GetSize())
	}
	if b.GetSizeInBytes() != 2 {
		t.Fatalf("BitArray(9) size in bytes is %v, expect 2", b.GetSizeInBytes())
	}
}

func TestBitArray_EnsureCapacity(t *testing.T) {
	b := NewBitArray(31)
	b.ensureCapacity(30)
	if b.size != 31 {
		t.Fatalf("Size is changed to %v, expect 31", b.GetSize())
	}

	b.bits[0] = 10
	b.ensureCapacity(33)
	if len(b.bits) != 2 {
		t.Fatalf("bits is not expanded")
	}
	if b.bits[0] != 10 {
		t.Fatalf("bits is not copied")
	}
}

func TestBitArray_GetSetFlip(t *testing.T) {
	b := NewBitArray(5)

	b.Set(3)
	if r := b.Get(3); r != true {
		t.Fatalf("b[3] = %v, expect true", r)
	}

	b.Set(3)
	if r := b.Get(3); r != true {
		t.Fatalf("b[3] = %v, expect true", r)
	}

	b.Flip(3)
	if r := b.Get(3); r != false {
		t.Fatalf("b[3] = %v, expect false", r)
	}

	b.Flip(3)
	if r := b.Get(3); r != true {
		t.Fatalf("b[3] = %v, expect true", r)
	}
}

func TestBitArray_GetNextSet(t *testing.T) {
	b := NewBitArray(65)
	b.Set(10)
	b.Set(33)

	if r := b.GetNextSet(70); r != 65 {
		t.Fatalf("Next set from 70 is %v, expect 65", r)
	}
	if r := b.GetNextSet(3); r != 10 {
		t.Fatalf("Next set from 3 is %v, expect 10", r)
	}
	if r := b.GetNextSet(10); r != 10 {
		t.Fatalf("Next set from 10 is %v, expect 10", r)
	}
	if r := b.GetNextSet(11); r != 33 {
		t.Fatalf("Next set from 11 is %v, expect 33", r)
	}
	if r := b.GetNextSet(34); r != 65 {
		t.Fatalf("Next set from 53 is %v, expect 65", r)
	}

	b.bits[2] = 0x100
	if r := b.GetNextSet(34); r != 65 {
		t.Fatalf("Next set from 53 is %v, expect 65", r)
	}
}

func TestBitArray_GetNextUnset(t *testing.T) {
	b := NewBitArray(65)
	b.bits[0] = 0xffffffff
	b.bits[1] = 0xffffffff
	b.bits[2] = 0xffffffff
	b.Flip(10)
	b.Flip(33)

	if r := b.GetNextUnset(70); r != 65 {
		t.Fatalf("Next unset from 70 is %v, expect 65", r)
	}
	if r := b.GetNextUnset(0); r != 10 {
		t.Fatalf("Next unset from 0 is %v, expect 10", r)
	}
	if r := b.GetNextUnset(10); r != 10 {
		t.Fatalf("Next unset from 10 is %v, expect 10", r)
	}
	if r := b.GetNextUnset(11); r != 33 {
		t.Fatalf("Next set from 11 is %v, expect 33", r)
	}
	if r := b.GetNextUnset(34); r != 65 {
		t.Fatalf("Next set from 53 is %v, expect 65", r)
	}

	b.bits[2] = 0x7ff
	if r := b.GetNextUnset(34); r != 65 {
		t.Fatalf("Next set from 53 is %v, expect 65", r)
	}
}

func TestBitArray_SetBulk(t *testing.T) {
	b := NewBitArray(64)
	b.SetBulk(0, 0xff00ff00)
	if b.bits[0] != 0xff00ff00 {
		t.Fatalf("bits[0] = %#x, expect 0xff00ff00", b.bits[0])
	}

	b.SetBulk(32, 0x070707)
	if b.bits[1] != 0x070707 {
		t.Fatalf("bits[1] = %#x, expect 0x070707", b.bits[1])
	}
}

func TestBitArray_SetRange(t *testing.T) {
	b := NewBitArray(50)

	if e := b.SetRange(20, 10); e == nil {
		t.Fatalf("SetRange(20, 10) must be error")
	}
	if e := b.SetRange(-1, 10); e == nil {
		t.Fatalf("SetRange(-1, 10) must be error")
	}
	if e := b.SetRange(10, 60); e == nil {
		t.Fatalf("SetRange(10, 60) must be error")
	}
	if e := b.SetRange(10, 10); e != nil {
		t.Fatalf("SetRange(10, 10) must not be error, %v", e)
	}

	e := b.SetRange(10, 40)
	if e != nil {
		t.Fatalf("SetRange(10, 40) must not be error, %v", e)
	}
	if r := b.GetNextSet(0); r != 10 {
		t.Fatalf("Next set is %v, expect 10", r)
	}
	if r := b.GetNextUnset(10); r != 40 {
		t.Fatalf("Next unset is %v, expect 40", r)
	}
}

func TestBitArray_Clear(t *testing.T) {
	b := NewBitArray(64)
	b.SetRange(10, 40)

	b.Clear()
	if b.bits[0] != 0 || b.bits[1] != 0 {
		t.Fatalf("Not cleared, [0]=%x, [1]=%x", b.bits[0], b.bits[1])
	}
}

func testIsRange(t testing.TB, b *BitArray, start, end int, value, expect bool) {
	t.Helper()
	if v, e := b.IsRange(start, end, value); v != expect || e != nil {
		t.Fatalf("IsRange(%v, %v, %v) must %v (%v, %v)", start, end, value, expect, v, e)
	}
}

func TestBitArray_IsRange(t *testing.T) {
	b := NewBitArray(128)

	if _, e := b.IsRange(100, 10, true); e == nil {
		t.Fatalf("IsRange(100, 10) must be error")
	}
	if _, e := b.IsRange(-1, 10, true); e == nil {
		t.Fatalf("IsRange(-1, 10) must be error")
	}
	if _, e := b.IsRange(10, 200, true); e == nil {
		t.Fatalf("IsRange(10, 200) must be error")
	}

	testIsRange(t, b, 10, 10, true, true)

	testIsRange(t, b, 0, 128, false, true)

	b.SetRange(10, 100)

	testIsRange(t, b, 0, 10, true, false)
	testIsRange(t, b, 0, 10, false, true)
	testIsRange(t, b, 0, 11, false, false)
	testIsRange(t, b, 9, 100, true, false)
	testIsRange(t, b, 10, 100, true, true)
	testIsRange(t, b, 10, 100, false, false)
	testIsRange(t, b, 10, 101, true, false)
	testIsRange(t, b, 99, 128, false, false)
	testIsRange(t, b, 100, 128, false, true)
}

func testBit(t testing.TB, b *BitArray, pos int, expect bool) {
	t.Helper()
	if v := b.Get(pos); v != expect {
		t.Fatalf("[%v] = %v, expect %v", pos, v, expect)
	}
}

func TestBitArray_AppendBit(t *testing.T) {
	b := NewBitArray(31)

	b.AppendBit(true)
	if s := b.GetSize(); s != 32 {
		t.Fatalf("size is %v, expect 32", s)
	}
	testBit(t, b, 31, true)

	b.AppendBit(false)
	if s := b.GetSize(); s != 33 {
		t.Fatalf("size is %v, expect 33", s)
	}
	testBit(t, b, 32, false)
}

func TestBitArray_AppendBits(t *testing.T) {
	b := NewBitArray(30)

	if e := b.AppendBits(0, -1); e == nil {
		t.Fatalf("AppendBits(0, -1) must be error, %v", e)
	}
	if e := b.AppendBits(0, 33); e == nil {
		t.Fatalf("AppendBits(0, 33) must be error, %v", e)
	}

	e := b.AppendBits(0x1e, 6)
	if e != nil {
		t.Fatalf("AppendBits failed, %v", e)
	}
	if b.GetSize() != 36 {
		t.Fatalf("size is not expanded, size = %v", b.GetSize())
	}
	testBit(t, b, 30, false)
	testBit(t, b, 31, true)
	testBit(t, b, 32, true)
	testBit(t, b, 33, true)
	testBit(t, b, 34, true)
	testBit(t, b, 35, false)
}

func TestBitArray_AppendBitArray(t *testing.T) {
	b := NewBitArray(30)
	c := NewEmptyBitArray()
	c.AppendBits(0x1e, 6)

	b.AppendBitArray(c)
	if b.GetSize() != 36 {
		t.Fatalf("size is not expanded, size = %v", b.GetSize())
	}
	testBit(t, b, 30, false)
	testBit(t, b, 31, true)
	testBit(t, b, 32, true)
	testBit(t, b, 33, true)
	testBit(t, b, 34, true)
	testBit(t, b, 35, false)
}

func TestBitArray_Xor(t *testing.T) {
	b := NewBitArray(30)
	b.AppendBits(0x1e, 6)

	b1 := NewBitArray(40)
	if b.Xor(b1) == nil {
		t.Fatalf("b xor b1 must be error")
	}

	b2 := NewBitArray(30)
	b2.AppendBits(0x3f, 6)
	if e := b.Xor(b2); e != nil {
		t.Fatalf("b xor b2 must not be error, %v", e)
	}
	testBit(t, b, 29, false)
	testBit(t, b, 30, true)
	testBit(t, b, 31, false)
	testBit(t, b, 32, false)
	testBit(t, b, 33, false)
	testBit(t, b, 34, false)
	testBit(t, b, 35, true)
}

func TestBitArray_ToByte(t *testing.T) {

	b := NewBitArray(32 * 6)
	b.SetRange(4, 13)
	b.SetRange(23, 28)

	array := make([]byte, 5)

	b.ToBytes(4, array, 1, 4)

	if array[0] != 0x00 {
		t.Fatalf("array[0] = %#02x, expect 0x00", array[0])
	}
	if array[1] != 0xff {
		t.Fatalf("array[1] = %#02x, expect 0xff", array[1])
	}
	if array[2] != 0x80 {
		t.Fatalf("array[2] = %#02x, expect 0x80", array[2])
	}
	if array[3] != 0x1f {
		t.Fatalf("array[3] = %#02x, expect 0x1f", array[3])
	}
	if array[4] != 0x00 {
		t.Fatalf("array[4] = %#02x, expect 0x00", array[4])
	}
}

func TestBitArray_GetBitArray(t *testing.T) {
	b := NewEmptyBitArray()
	b.AppendBits(0x1e, 6)

	array := b.GetBitArray()
	if !reflect.DeepEqual(array, b.bits) {
		t.Fatalf("GetBitArray() not equals BitArray.bits")
	}
}

func TestBitArray_Reverse(t *testing.T) {
	b := NewBitArray(80)
	expect := make([]bool, 80)

	for i := 0; i < 80; i++ {
		if i%3 == 0 || i%7 == 0 {
			b.Set(i)
			expect[80-i-1] = true
		}
	}

	b.Reverse()
	for i := 0; i < 80; i++ {
		if b.Get(i) != expect[i] {
			t.Fatalf("[%v] is %v, expect %v", i, b.Get(i), expect[i])
		}
	}
}

func TestBitArray_String(t *testing.T) {
	b := NewBitArray(24)
	expect := " XX....X. XXX..X.. ..XX...."
	b.Set(0)
	b.Set(1)
	b.Set(6)
	b.Set(8)
	b.Set(9)
	b.Set(10)
	b.Set(13)
	b.Set(18)
	b.Set(19)

	if s := b.String(); s != expect {
		t.Fatalf("String is \"%s\", expect \"%s\"", s, expect)
	}
}

func TestNewSquareBitMatrix(t *testing.T) {
	b, e := NewSquareBitMatrix(3)

	if e != nil {
		t.Fatalf("NewSquareBitMatrix returns error: %v", e)
	}
	if b.width != 3 || b.height != 3 {
		t.Fatalf("width/height = (%d,%d), expect (3,3)", b.width, b.height)
	}
}

func TestNewBitMatrix(t *testing.T) {
	if _, e := NewBitMatrix(0, 3); e == nil {
		t.Fatalf("NewBitMatrix(0, 3) must be error")
	}
	if _, e := NewBitMatrix(3, -1); e == nil {
		t.Fatalf("NewBitMatrix(3, -1) must be error")
	}

	b, e := NewBitMatrix(33, 3)
	if e != nil {
		t.Fatalf("NewBitMatrix returns error: %v", e)
	}
	if b.width != 33 || b.height != 3 {
		t.Fatalf("width/height = (%d,%d), expect (33,3)", b.width, b.height)
	}
	if b.rowSize < b.width/32 {
		t.Fatalf("b.rowSize too small, rowSize=%v (width=%v)", b.rowSize, b.width)
	}
	if len(b.bits) < b.rowSize*b.height {
		t.Fatalf("b.bits too small, len(b.bits)=%v", len(b.bits))
	}
}

func testBitMatrixGet(t testing.TB, b *BitMatrix, x, y int, expect bool) {
	t.Helper()
	if r := b.Get(x, y); r != expect {
		t.Fatalf("[%v,%v] = %v, expect %v", x, y, r, expect)
	}
}

func TestParseBoolMapToBitMatrix(t *testing.T) {
	if _, e := ParseBoolMapToBitMatrix([][]bool{}); e == nil {
		t.Fatalf("Parse from empty image must be error")
	}

	image := [][]bool{
		{true, true, false},
		{false, true, false},
	}
	b, e := ParseBoolMapToBitMatrix(image)

	if e != nil {
		t.Fatalf("ParseBoolMapToBitMatrix returns error, %v", e)
	}
	if b.width != 3 || b.height != 2 {
		t.Fatalf("BitMatrix size is (%v,%v), expect (3,2)", b.width, b.height)
	}
	testBitMatrixGet(t, b, 2, 0, false)
	testBitMatrixGet(t, b, 1, 1, true)
}

func TestParseStringToBitMatrix(t *testing.T) {
	if _, e := ParseStringToBitMatrix("", "", ""); e == nil {
		t.Fatalf("Parse from empty string must be error")
	}
	if _, e := ParseStringToBitMatrix("\n\n", "X", "."); e == nil {
		t.Fatalf("Parse from no width string must be error")
	}
	if _, e := ParseStringToBitMatrix("XXX\n..\n", "X", "."); e == nil {
		t.Fatalf("Parse from different width string must be error")
	}
	if _, e := ParseStringToBitMatrix("XY\nZZ\n", "X", "."); e == nil {
		t.Fatalf("Parse from string containing unknown chars must be error")
	}
	if _, e := ParseStringToBitMatrix("XX\n.", "X", "."); e == nil {
		t.Fatalf("Parse from incomplete string must be error")
	}

	var b *BitMatrix
	var e error
	b, e = ParseStringToBitMatrix("XX...", "XX", "...")
	if e != nil {
		t.Fatalf("ParseStringToBitMatrix returns error: %v", e)
	}
	if b.width != 2 || b.height != 1 {
		t.Fatalf("BitMatrix size = (%v,%v), expect (2,1)", b.width, b.height)
	}

	b, e = ParseStringToBitMatrix("XX.\n.X.\n", "X", ".")
	if e != nil {
		t.Fatalf("ParseStringToBitMatrix returns error: %v", e)
	}
	if b.width != 3 || b.height != 2 {
		t.Fatalf("BitMatrix size = (%v,%v), expect (3,2)", b.width, b.height)
	}
	if b.Get(1, 1) != true {
		t.Fatalf("[1,1] is not true")
	}
	if b.Get(2, 1) != false {
		t.Fatalf("[0, 2] is not false")
	}
}

func TestBitMatrix_GetSetFlip(t *testing.T) {
	b, _ := NewBitMatrix(7, 7)

	testBitMatrixGet(t, b, 1, 1, false)
	b.Set(1, 1)
	testBitMatrixGet(t, b, 1, 1, true)
	testBitMatrixGet(t, b, 1, 0, false)

	b.Unset(1, 1)
	testBitMatrixGet(t, b, 1, 1, false)

	b.Flip(6, 6)
	testBitMatrixGet(t, b, 6, 6, true)
	b.Flip(6, 6)
	testBitMatrixGet(t, b, 6, 6, false)

	testBitMatrixGet(t, b, -1, 0, false)
	testBitMatrixGet(t, b, 0, -1, false)
	testBitMatrixGet(t, b, 7, 0, false)
	testBitMatrixGet(t, b, 0, 7, false)
}

func TestBitMatrix_FlipAll(t *testing.T) {
	b, _ := ParseStringToBitMatrix("XX.X\n..XX\nX.X.", "X", ".")
	w, _ := ParseStringToBitMatrix("XX.X\n..XX\nX.X.", ".", "X")
	b.FlipAll()

	if b.width != w.width || b.height != w.height {
		t.Fatalf("size mismatch: %vx%v, %vx%v", b.width, b.height, w.width, w.height)
	}
	for y := 0; y < b.height; y++ {
		for x := 0; x < b.width; x++ {
			bb := b.Get(x, y)
			wb := w.Get(x, y)
			if bb != wb {
				t.Fatalf("[%v,%v] = %v, expect %v", x, y, bb, wb)
			}
		}
	}
}

func TestBitMatrix_Xor(t *testing.T) {
	var b, m *BitMatrix

	b, _ = NewBitMatrix(1, 1)
	m, _ = NewBitMatrix(2, 1)
	if e := b.Xor(m); e == nil {
		t.Fatalf("dimension missmatch xor must be error")
	}
	m, _ = NewBitMatrix(1, 2)
	if e := b.Xor(m); e == nil {
		t.Fatalf("dimension missmatch xor must be error")
	}
	m = &BitMatrix{1, 1, 2, nil}
	if e := b.Xor(m); e == nil {
		t.Fatalf("rowSize missmatch xor must be error")
	}

	b, _ = ParseStringToBitMatrix("XX.\n..X", "X", ".")
	m, _ = ParseStringToBitMatrix("X.X\n.XX", "X", ".")

	e := b.Xor(m)
	if e != nil {
		t.Fatalf("Xor returns error: %v", e)
	}
	testBitMatrixGet(t, b, 0, 0, false)
	testBitMatrixGet(t, b, 1, 0, true)
	testBitMatrixGet(t, b, 2, 0, true)
	testBitMatrixGet(t, b, 0, 1, false)
	testBitMatrixGet(t, b, 1, 1, true)
	testBitMatrixGet(t, b, 2, 1, false)
}

func TestBitMatrix_Clear(t *testing.T) {
	b, _ := ParseStringToBitMatrix("X.XX..\nXX..XX\n..XX.X", "X", ".")

	b.Clear()
	for i := 0; i < len(b.bits); i++ {
		if b.bits[i] != 0 {
			t.Fatalf("bits[%v] is not cleared", i)
		}
	}
}

func TestBitMatrix_SetRegion(t *testing.T) {
	b, _ := NewBitMatrix(40, 40)

	if e := b.SetRegion(-1, 10, 15, 20); e == nil {
		t.Fatalf("SetRegion must be error")
	}
	if e := b.SetRegion(15, -1, 15, 20); e == nil {
		t.Fatalf("SetRegion must be error")
	}
	if e := b.SetRegion(15, 10, 0, 20); e == nil {
		t.Fatalf("SetRegion must be error")
	}
	if e := b.SetRegion(15, 10, 15, 0); e == nil {
		t.Fatalf("SetRegion must be error")
	}
	if e := b.SetRegion(15, 10, 26, 20); e == nil {
		t.Fatalf("SetRegion must be error")
	}
	if e := b.SetRegion(15, 10, 15, 31); e == nil {
		t.Fatalf("SetRegion must be error")
	}

	e := b.SetRegion(15, 10, 15, 20)
	if e != nil {
		t.Fatalf("SetRegion returns error, %v", e)
	}
	testBitMatrixGet(t, b, 14, 10, false)
	testBitMatrixGet(t, b, 15, 9, false)
	testBitMatrixGet(t, b, 15, 10, true)
	testBitMatrixGet(t, b, 14, 29, false)
	testBitMatrixGet(t, b, 15, 30, false)
	testBitMatrixGet(t, b, 15, 29, true)
	testBitMatrixGet(t, b, 29, 9, false)
	testBitMatrixGet(t, b, 30, 10, false)
	testBitMatrixGet(t, b, 29, 10, true)
	testBitMatrixGet(t, b, 29, 30, false)
	testBitMatrixGet(t, b, 30, 29, false)
	testBitMatrixGet(t, b, 29, 29, true)
	testBitMatrixGet(t, b, 20, 29, true)

	e = b.SetRegion(20, 20, 20, 20)
	if e != nil {
		t.Fatalf("SetRegion returns error, %v", e)
	}
	testBitMatrixGet(t, b, 20, 39, true)
	testBitMatrixGet(t, b, 39, 20, true)
	testBitMatrixGet(t, b, 39, 39, true)
}

func TestBitMatrix_GetRow(t *testing.T) {
	b, _ := ParseStringToBitMatrix("X.X.\nX..X\n.XX.", "X", ".")

	ba := b.GetRow(0, nil)

	testBit(t, ba, 0, true)
	testBit(t, ba, 1, false)
	testBit(t, ba, 2, true)
	testBit(t, ba, 3, false)

	ba = b.GetRow(1, NewBitArray(2))
	testBit(t, ba, 0, true)
	testBit(t, ba, 1, false)
	testBit(t, ba, 2, false)
	testBit(t, ba, 3, true)

	ba = b.GetRow(2, ba)
	testBit(t, ba, 0, false)
	testBit(t, ba, 1, true)
	testBit(t, ba, 2, true)
	testBit(t, ba, 3, false)
}

func TestBitMatrix_SetRow(t *testing.T) {
	b, _ := ParseStringToBitMatrix("X.X.XX.\n..XX..X", "X", ".")
	a := NewBitArray(b.width)
	a.SetRange(1, 4)

	b.SetRow(1, a)

	testBitMatrixGet(t, b, 0, 0, true)
	testBitMatrixGet(t, b, 1, 0, false)
	testBitMatrixGet(t, b, 2, 0, true)
	testBitMatrixGet(t, b, 3, 0, false)
	testBitMatrixGet(t, b, 0, 1, false)
	testBitMatrixGet(t, b, 1, 1, true)
	testBitMatrixGet(t, b, 2, 1, true)
	testBitMatrixGet(t, b, 3, 1, true)
	testBitMatrixGet(t, b, 4, 1, false)
	testBitMatrixGet(t, b, 5, 1, false)
	testBitMatrixGet(t, b, 6, 1, false)
}

func TestBitMatrix_Rotate180(t *testing.T) {
	b, _ := ParseStringToBitMatrix("...X.\n.XX..\n..XXX", "X", ".")
	b.Rotate180()

	testBitMatrixGet(t, b, 0, 0, true)
	testBitMatrixGet(t, b, 1, 0, true)
	testBitMatrixGet(t, b, 2, 0, true)
	testBitMatrixGet(t, b, 3, 0, false)
	testBitMatrixGet(t, b, 4, 0, false)

	testBitMatrixGet(t, b, 0, 1, false)
	testBitMatrixGet(t, b, 1, 1, false)
	testBitMatrixGet(t, b, 2, 1, true)
	testBitMatrixGet(t, b, 3, 1, true)
	testBitMatrixGet(t, b, 4, 1, false)

	testBitMatrixGet(t, b, 0, 2, false)
	testBitMatrixGet(t, b, 1, 2, true)
	testBitMatrixGet(t, b, 2, 2, false)
	testBitMatrixGet(t, b, 3, 2, false)
	testBitMatrixGet(t, b, 4, 2, false)
}

func TestBitMatrix_Rotate180WideWidth(t *testing.T) {
	b, _ := NewBitMatrix(130, 3)
	for i := 0; i < b.width; i++ {
		if i%3 == 0 {
			b.Set(i, 0)
		}
		if i%5 == 0 {
			b.Set(i, 1)
		}
		if i%7 == 0 {
			b.Set(i, 2)
		}
	}

	b.Rotate180()

	for i := 0; i < b.width; i++ {
		x := b.width - 1 - i
		if b.Get(x, 2) != (i%3 == 0) {
			t.Fatalf("[%v,0] must be %v", x, (i%3 == 0))
		}
		if b.Get(x, 1) != (i%5 == 0) {
			t.Fatalf("[%v,1] must be %v", x, (i%5 == 0))
		}
		if b.Get(x, 0) != (i%7 == 0) {
			t.Fatalf("[%v,2] must be %v", x, (i%7 == 0))
		}
	}
}

func TestBitMatrix_Rotate90(t *testing.T) {
	b, _ := NewBitMatrix(3, 3)
	b.Set(0, 0)
	b.Set(0, 1)
	b.Set(1, 2)
	b.Set(2, 1)

	b.Rotate90()

	testBitMatrixGet(t, b, 0, 2, true)
	testBitMatrixGet(t, b, 1, 2, true)
	testBitMatrixGet(t, b, 2, 1, true)
	testBitMatrixGet(t, b, 1, 0, true)
}

func TestGetEnclosingRectangle(t *testing.T) {

}

func TestBitMatrix_GetEnclosingRecangle(t *testing.T) {
	b, _ := NewBitMatrix(35, 35)

	n := b.GetEnclosingRectangle()
	if n != nil {
		t.Fatalf("enclosing rectangle must be nil")
	}

	b.Set(5, 8)
	b.Set(3, 10)
	b.Set(33, 20)
	r := b.GetEnclosingRectangle()
	e := []int{3, 8, 31, 13}
	if !reflect.DeepEqual(r, e) {
		t.Fatalf("rectangle is %v, expect %v", r, e)
	}
}

func TestBitMatrix_GetTopLeftOnBit(t *testing.T) {
	b, _ := NewBitMatrix(35, 35)

	if b.GetTopLeftOnBit() != nil {
		t.Fatalf("TopLeftOnBit must be nil")
	}

	b.Set(34, 34)
	r := b.GetTopLeftOnBit()
	e := []int{34, 34}
	if !reflect.DeepEqual(r, e) {
		t.Fatalf("TopLeft is %v, expect %v", r, e)
	}

	b.Set(3, 20)
	b.Set(8, 13)
	r = b.GetTopLeftOnBit()
	e = []int{8, 13}
	if !reflect.DeepEqual(r, e) {
		t.Fatalf("TopLeft is %v, expect %v", r, e)
	}

	b.Set(0, 0)
	r = b.GetTopLeftOnBit()
	e = []int{0, 0}
	if !reflect.DeepEqual(r, e) {
		t.Fatalf("TopLeft is %v, expect %v", r, e)
	}
}

func TestBitMatrix_GetBottomRightOnBit(t *testing.T) {
	b, _ := NewBitMatrix(35, 35)

	if b.GetBottomRightOnBit() != nil {
		t.Fatalf("BottomRightOnBit must be nil")
	}

	b.Set(0, 0)
	r := b.GetBottomRightOnBit()
	e := []int{0, 0}
	if !reflect.DeepEqual(r, e) {
		t.Fatalf("BottomRight is %v, expect %v", r, e)
	}
	b.Set(3, 20)
	b.Set(8, 13)
	r = b.GetBottomRightOnBit()
	e = []int{3, 20}
	if !reflect.DeepEqual(r, e) {
		t.Fatalf("BottomRight is %v, expect %v", r, e)
	}

	b.Set(34, 34)
	r = b.GetBottomRightOnBit()
	e = []int{34, 34}
	if !reflect.DeepEqual(r, e) {
		t.Fatalf("BottomRight is %v, expect %v", r, e)
	}
}

func TestBitMatrix_String(t *testing.T) {
	s := "X   X   \n  X X   \n  X   X \n"
	b, _ := ParseStringToBitMatrix(s, "X ", "  ")

	if r := b.String(); r != s {
		t.Fatalf("String is\n%s\nexpect:\n%s", r, s)
	}

	s2 := "X .X .\n.X X .\n.X .X \n"
	if r := b.ToString("X ", "."); r != s2 {
		t.Fatalf("String is\n%s\nexpect:\n%s", r, s2)
	}
}

func TestBitMatrix_OutOfRangeSetUnsetFlipAreNoOps(t *testing.T) {
	b, _ := NewBitMatrix(7, 3)
	for _, c := range [][2]int{{-1, 0}, {0, -1}, {7, 0}, {0, 3}, {-8, -8}, {-1, 1}, {6, -1}, {100, 100}} {
		b.Set(c[0], c[1])
		b.Flip(c[0], c[1])
		b.Unset(c[0], c[1])
		if b.Get(c[0], c[1]) {
			t.Fatalf("Get(%d, %d) must be false", c[0], c[1])
		}
	}
	for i, w := range b.bits {
		if w != 0 {
			t.Fatalf("out-of-range Set/Unset/Flip must not touch any bit, word %d = %032b", i, w)
		}
	}
	b.Set(6, 2)
	b.Flip(0, 0)
	if !b.Get(6, 2) || !b.Get(0, 0) {
		t.Fatalf("in-range writes must still work after out-of-range calls")
	}
}

func TestBitArray_OutOfRangeGetSetFlip(t *testing.T) {
	b := NewBitArray(5)
	for _, i := range []int{-1, -31, -32, -100, 32, 1000} {
		if b.Get(i) {
			t.Fatalf("Get(%d) must be false", i)
		}
		b.Set(i)
		b.Flip(i)
	}
	for i, w := range b.bits {
		if w != 0 {
			t.Fatalf("out-of-range Set/Flip must not touch any bit, word %d = %032b", i, w)
		}
	}
	b.Set(4)
	b.Flip(0)
	if !b.Get(4) || !b.Get(0) || b.Get(1) || b.Get(5) {
		t.Fatalf("in-range writes must still work after out-of-range calls: %v", b.bits)
	}
}
