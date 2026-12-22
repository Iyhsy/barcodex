package dmtx

import (
	"bytes"
	"fmt"
	"math/rand"
	"reflect"
	"testing"

	"github.com/Iyhsy/barcodex/codec"
	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/symbology/qr"
	"github.com/Iyhsy/barcodex/testkit"
)

const (
	dm4str = "" +
		"##  ##  ##  ##  ##  ##  ##  ##  \n" +
		"##  ####  ####  ##  ####      ##\n" +
		"####      ####  ####            \n" +
		"######  ####  ##    ####      ##\n" +
		"####                ##########  \n" +
		"######      ##    ##        ####\n" +
		"####    ####          ##        \n" +
		"######  ####  ##    ##        ##\n" +
		"##    ##  ##############        \n" +
		"##  ####  ##    ######  ####  ##\n" +
		"######  ##    ##      ######    \n" +
		"##  ####  ######        ####  ##\n" +
		"##    ##  ######  ##  ######    \n" +
		"########    ##  ##        ##  ##\n" +
		"############  ##  ######    ##  \n" +
		"################################\n"
	dm5str = "" +
		"##  ##  ##  ##  ##  ##  ##  ##  ##  \n" +
		"##########      ####  ####        ##\n" +
		"##    ##  ##########    ####    ##  \n" +
		"######  ######        ####  ########\n" +
		"##    ##  ########  ##  ##  ####    \n" +
		"##  ######  ##  ##        ##########\n" +
		"######  ##    ##    ##  ####        \n" +
		"######        ##  ####            ##\n" +
		"####  ##  ####  ##    ##  ##        \n" +
		"####  ##              ##    ########\n" +
		"######    ##        ####            \n" +
		"##  ####  ######  ##########      ##\n" +
		"####  ######    ##      ####        \n" +
		"##  ##########        ##############\n" +
		"##############  ##          ##  ##  \n" +
		"########      ##    ######  ##    ##\n" +
		"##  ##  ##        ##  ########      \n" +
		"####################################\n"
	dm7str = "" +
		"##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  \n" +
		"##        ##    ####          ##  ##    ####\n" +
		"######                  ##########  ######  \n" +
		"######    ####        ####  ####  ##    ####\n" +
		"##  ##  ####  ########  ##  ############    \n" +
		"########  ##  ##  ##              ##########\n" +
		"######  ####        ##  ####  ##      ##    \n" +
		"##  ##    ####    ######  ##  ##  ##########\n" +
		"##        ####  ##      ##        ##  ##    \n" +
		"##  ############  ########    ##  ##  ######\n" +
		"########  ##  ##  ######################    \n" +
		"##    ##    ##  ######    ####            ##\n" +
		"##  ####    ####  ##  ######      ####  ##  \n" +
		"##    ########      ######        ####  ####\n" +
		"##########  ##    ##  ##                    \n" +
		"####          ##      ##      ##############\n" +
		"####  ##############  ####  ##  ##  ####    \n" +
		"####    ######  ##  ##  ##              ####\n" +
		"####      ##  ######    ####  ####    ##    \n" +
		"####    ##################    ######  ######\n" +
		"##      ##  ######  ##      ##        ####  \n" +
		"############################################\n"
	dm25str = "" +
		"##  ##  ##  ##  ##  ##  ##  ##  ##  \n" +
		"##  ####    ##    ##    ##  ####  ##\n" +
		"####      ####  ##    ##  ####      \n" +
		"##  ######    ##    ####  ####  ####\n" +
		"##    ######  ##################    \n" +
		"##  ####    ##    ########      ####\n" +
		"####  ######      ##########  ####  \n" +
		"####################################\n"
	dm26str = "" +
		"##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  \n" +
		"##  ####    ##        ####  ######          ##  ##  ##  ##    ##\n" +
		"####      ####  ##############  ##  ##########                  \n" +
		"##  ######    ##            ########      ##        ######  ####\n" +
		"##    ######              ##    ####  ####    ##############    \n" +
		"######      ##    ##    ############      ####        ######  ##\n" +
		"############      ##    ##      ####  ####  ##    ########  ##  \n" +
		"################################################################\n"

	dm4strReader = "" +
		"                                        \n" +
		"                                        \n" +
		"    ##  ##  ##  ##  ##  ##  ##  ##      \n" +
		"    ##  ####  ####  ##  ####      ##    \n" +
		"    ####      ####  ####                \n" +
		"    ######  ####  ##    ####      ##    \n" +
		"    ####                ##########      \n" +
		"    ######      ##    ##        ####    \n" +
		"    ####    ####          ##            \n" +
		"    ######  ####  ##    ##        ##    \n" +
		"    ##    ##  ##############            \n" +
		"    ##  ####  ##    ######  ####  ##    \n" +
		"    ######  ##    ##      ######        \n" +
		"    ##  ####  ######        ####  ##    \n" +
		"    ##    ##  ######  ##  ######        \n" +
		"    ########    ##  ##        ##  ##    \n" +
		"    ############  ##  ######    ##      \n" +
		"    ################################    \n" +
		"                                        \n" +
		"                                        \n"

	dmstr = "" +
		"                                                \n" +
		"                                                \n" +
		"      ##  ##  ##  ##  ##  ##  ##  ##  ##        \n" +
		"      ##########      ####  ####        ##      \n" +
		"      ##    ##  ##########    ####    ##        \n" +
		"      ######  ######        ####  ########      \n" +
		"      ##    ##  ########  ##  ##  ####          \n" +
		"      ##  ######  ##  ##        ##########      \n" +
		"      ######  ##    ##    ##  ####              \n" +
		"      ######        ##  ####            ##      \n" +
		"      ####  ##  ####  ##    ##  ##              \n" +
		"      ####  ##              ##    ########      \n" +
		"      ######    ##        ####                  \n" +
		"      ##  ####  ######  ##########      ##      \n" +
		"      ####  ######    ##      ####              \n" +
		"      ##  ##########        ##############      \n" +
		"      ##############  ##          ##  ##        \n" +
		"      ########      ##    ######  ##    ##      \n" +
		"      ##  ##  ##        ##  ########            \n" +
		"      ####################################      \n" +
		"                                                \n" +
		"                                                \n"
)

func TestReadVersion(t *testing.T) {
	dm, _ := model.NewBitMatrix(14, 14)
	v, e := readVersion(dm)
	if e != nil {
		t.Fatalf("readVersion returns error, %v", e)
	}
	if n := v.getVersionNumber(); n != 3 {
		t.Fatalf("readVersion verNum = %v, expect 3", n)
	}
}

func TestExtractDataRegion(t *testing.T) {

	dm, _ := model.NewBitMatrix(10, 10)
	v, _ := getVersionForDimensions(14, 14)
	_, e := extractDataRegion(v, dm)
	if e == nil {
		t.Fatalf("extractDataRegion must be error")
	}

	dm, _ = model.ParseStringToBitMatrix(dm5str, "##", "  ")
	v, _ = readVersion(dm)
	b, e := extractDataRegion(v, dm)
	if e != nil {
		t.Fatalf("extractDataRegion returns error, %v", e)
	}
	expect, _ := model.ParseStringToBitMatrix(""+
		"########      ####  ####        \n"+
		"    ##  ##########    ####    ##\n"+
		"####  ######        ####  ######\n"+
		"    ##  ########  ##  ##  ####  \n"+
		"  ######  ##  ##        ########\n"+
		"####  ##    ##    ##  ####      \n"+
		"####        ##  ####            \n"+
		"##  ##  ####  ##    ##  ##      \n"+
		"##  ##              ##    ######\n"+
		"####    ##        ####          \n"+
		"  ####  ######  ##########      \n"+
		"##  ######    ##      ####      \n"+
		"  ##########        ############\n"+
		"############  ##          ##  ##\n"+
		"######      ##    ######  ##    \n"+
		"  ##  ##        ##  ########    \n", "##", "  ")
	if w, h, ew, eh := b.GetWidth(), b.GetHeight(), expect.GetWidth(), expect.GetHeight(); w != ew || h != eh {
		t.Fatalf("extractDataRegion size=%vx%v, expect %vx%v", w, h, ew, eh)
	}
	for j := 0; j < b.GetHeight(); j++ {
		for i := 0; i < b.GetWidth(); i++ {
			if bb, eb := b.Get(i, j), expect.Get(i, j); bb != eb {
				t.Fatalf("extractDataRegion [%v,%v] = %v, expect %v", i, j, bb, eb)
			}
		}
	}

	dm, _ = model.ParseStringToBitMatrix(dm26str, "##", "  ")
	v, _ = readVersion(dm)
	b, e = extractDataRegion(v, dm)
	if e != nil {
		t.Fatalf("extractDataRegion returns error, %v", e)
	}
	expect, _ = model.ParseStringToBitMatrix(""+
		"  ####    ##        ####  ##          ##  ##  ##  ##    \n"+
		"##      ####  ##############  ##########                \n"+
		"  ######    ##            ####      ##        ######  ##\n"+
		"    ######              ##  ##  ####    ##############  \n"+
		"####      ##    ##    ########      ####        ######  \n"+
		"##########      ##    ##    ##  ####  ##    ########  ##\n", "##", "  ")

	if w, h, ew, eh := b.GetWidth(), b.GetHeight(), expect.GetWidth(), expect.GetHeight(); w != ew || h != eh {
		t.Fatalf("extractDataRegion size=%vx%v, expect %vx%v", w, h, ew, eh)
	}
	for j := 0; j < b.GetHeight(); j++ {
		for i := 0; i < b.GetWidth(); i++ {
			if bb, eb := b.Get(i, j), expect.Get(i, j); bb != eb {
				t.Fatalf("extractDataRegion [%v,%v] = %v, expect %v", i, j, bb, eb)
			}
		}
	}
}

func TestReadCorner1(t *testing.T) {

	dm, _ := model.NewBitMatrix(14, 14)
	parser, _ := NewBitMatrixParser(dm)
	if n := parser.GetVersion().getVersionNumber(); n != 3 {
		t.Fatalf("DataMatrix version = %v, expect 3", n)
	}
	parser.mappingBitMatrix.Set(10, 0)
	parser.mappingBitMatrix.Set(11, 0)
	parser.mappingBitMatrix.Set(11, 1)
	parser.mappingBitMatrix.Set(11, 2)
	parser.mappingBitMatrix.Set(11, 3)
	parser.mappingBitMatrix.Set(0, 11)
	parser.mappingBitMatrix.Set(1, 11)
	parser.mappingBitMatrix.Set(2, 11)

	if b := parser.readCorner1(12, 12); b != 255 {
		t.Fatalf("readCorner1 = %v, expect 255", b)
	}
}

func TestReadCorner2(t *testing.T) {

	dm, _ := model.NewBitMatrix(16, 16)
	parser, _ := NewBitMatrixParser(dm)
	if n := parser.GetVersion().getVersionNumber(); n != 4 {
		t.Fatalf("DataMatrix version = %v, expect 4", n)
	}
	parser.mappingBitMatrix.Set(10, 0)
	parser.mappingBitMatrix.Set(11, 0)
	parser.mappingBitMatrix.Set(12, 0)
	parser.mappingBitMatrix.Set(13, 0)
	parser.mappingBitMatrix.Set(13, 1)
	parser.mappingBitMatrix.Set(0, 11)
	parser.mappingBitMatrix.Set(0, 12)
	parser.mappingBitMatrix.Set(0, 13)

	if b := parser.readCorner2(14, 14); b != 255 {
		t.Fatalf("readCorner2 = %v, expect 255", b)
	}
}

func TestReadCorner3(t *testing.T) {

	dm, _ := model.NewBitMatrix(18, 8)
	parser, _ := NewBitMatrixParser(dm)
	if n := parser.GetVersion().getVersionNumber(); n != 25 {
		t.Fatalf("DataMatrix version = %v, expect 25", n)
	}
	parser.mappingBitMatrix.Set(13, 0)
	parser.mappingBitMatrix.Set(14, 0)
	parser.mappingBitMatrix.Set(15, 0)
	parser.mappingBitMatrix.Set(13, 1)
	parser.mappingBitMatrix.Set(14, 1)
	parser.mappingBitMatrix.Set(15, 1)
	parser.mappingBitMatrix.Set(0, 5)
	parser.mappingBitMatrix.Set(15, 5)

	if b := parser.readCorner3(6, 16); b != 255 {
		t.Fatalf("readCorner3 = %v, expect 255", b)
	}
}

func TestReadCorner4(t *testing.T) {

	dm, _ := model.NewBitMatrix(32, 8)
	parser, _ := NewBitMatrixParser(dm)
	if n := parser.GetVersion().getVersionNumber(); n != 26 {
		t.Fatalf("DataMatrix version = %v, expect 26", n)
	}
	parser.mappingBitMatrix.Set(26, 0)
	parser.mappingBitMatrix.Set(27, 0)
	parser.mappingBitMatrix.Set(27, 1)
	parser.mappingBitMatrix.Set(27, 2)
	parser.mappingBitMatrix.Set(27, 3)
	parser.mappingBitMatrix.Set(0, 3)
	parser.mappingBitMatrix.Set(0, 4)
	parser.mappingBitMatrix.Set(0, 5)

	if b := parser.readCorner4(6, 28); b != 255 {
		t.Fatalf("readCorner4 = %v, expect 255", b)
	}
}

func TestReadCodewords(t *testing.T) {

	dm, _ := model.ParseStringToBitMatrix(dm7str, "##", "  ")
	expect := []byte{
		231, 54, 241, 136, 30, 181, 76, 226, 121, 15, 166, 61, 129, 192, 87, 237,
		133, 28, 178, 73, 223, 118, 14, 164, 59, 209, 104, 254, 150, 45, 185, 156,
		250, 26, 23, 222, 122, 70, 235, 125, 103, 178, 1, 9, 184, 168, 61, 131, 225, 13,
	}
	parser, _ := NewBitMatrixParser(dm)
	b, e := parser.readCodewords()
	if e != nil {
		t.Fatalf("readCodewords returns error, %v", e)
	}
	if !reflect.DeepEqual(b, expect) {
		t.Fatalf("readCodewords =\n%v,\nexpect\n%v", b, expect)
	}

	dm, _ = model.ParseStringToBitMatrix(dm4str, "##", "  ")
	expect = []byte{
		73, 102, 109, 109, 112, 33, 88, 112, 115, 109, 101, 129, 99, 7, 194, 15,
		202, 155, 119, 170, 200, 35, 246, 70,
	}
	parser, _ = NewBitMatrixParser(dm)
	b, e = parser.readCodewords()
	if e != nil {
		t.Fatalf("readCodewords returns error, %v", e)
	}
	if !reflect.DeepEqual(b, expect) {
		t.Fatalf("readCodewords =\n%v,\nexpect\n%v", b, expect)
	}

	dm, _ = model.ParseStringToBitMatrix(dm25str, "##", "  ")
	expect = []byte{
		98, 99, 100, 101, 102, 115, 244, 185, 139, 42, 95, 255,
	}
	parser, _ = NewBitMatrixParser(dm)
	b, e = parser.readCodewords()
	if e != nil {
		t.Fatalf("readCodewords returns error, %v", e)
	}
	if !reflect.DeepEqual(b, expect) {
		t.Fatalf("readCodewords =\n%v,\nexpect\n%v", b, expect)
	}

	dm, _ = model.ParseStringToBitMatrix(dm26str, "##", "  ")
	expect = []byte{
		98, 99, 100, 101, 102, 103, 129, 56, 206, 101, 202, 9, 172, 57, 10, 232,
		131, 157, 121, 70, 245,
	}
	parser, _ = NewBitMatrixParser(dm)
	b, e = parser.readCodewords()
	if e != nil {
		t.Fatalf("readCodewords returns error, %v", e)
	}
	if !reflect.DeepEqual(b, expect) {
		t.Fatalf("readCodewords =\n%v,\nexpect\n%v", b, expect)
	}

	parser.mappingBitMatrix, _ = model.NewBitMatrix(6, 6)
	_, e = parser.readCodewords()
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("readCodewords must be FormatException, %T", e)
	}
}

func TestNewBitMatrixParser(t *testing.T) {
	bm, _ := model.NewBitMatrix(5, 5)
	_, e := NewBitMatrixParser(bm)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("NewBitMatrixParser must be FormatException, %T", e)
	}

	bm, _ = model.NewBitMatrix(1, 8)
	_, e = NewBitMatrixParser(bm)
	if e == nil {
		t.Fatalf("NewBitMatrixParser must be error")
	}
}

func TestBitMatrixParser_readModule(t *testing.T) {
	bm, _ := model.NewBitMatrix(10, 10)
	bm.Set(4, 3)
	p, _ := NewBitMatrixParser(bm)

	if r := p.readModule(2, 3, 8, 8); !r {
		t.Fatalf("readModule(2,3) should be true")
	}

	if r := p.readModule(-6, 3, 8, 8); !r {
		t.Fatalf("readModule(-6,3) should be true")
	}

	if r := p.readModule(2, -5, 8, 8); !r {
		t.Fatalf("readModule(2,-5) should be true")
	}

	if r := p.readModule(10, 3, 8, 8); !r {
		t.Fatalf("readModule(2,-5) should be true")
	}
}

func TestGetDataBlocks(t *testing.T) {
	version, _ := getVersionForDimensions(10, 10)
	rawCW := make([]byte, version.getTotalCodewords()+10)
	_, e := getDataBlocks(rawCW, version)
	if e == nil {
		t.Fatalf("getDataBlocks must be error")
	}

	version, _ = getVersionForDimensions(10, 10)
	rawCW = make([]byte, version.getTotalCodewords())
	dbs, e := getDataBlocks(rawCW, version)
	if e != nil {
		t.Fatalf("getDataBlocks(ver1) returns error, %v", e)
	}
	if r := len(dbs); r != 1 {
		t.Fatalf("getDataBlocks(ver1) len = %v, expect 1", r)
	}
	for _, d := range dbs {
		if r := d.getNumDataCodewords(); r != 3 {
			t.Fatalf("getDataBlocks(ver1) numDataCodewords = %v, expect 3", r)
		}
		if r := d.getCodewords(); len(r) != 8 {
			t.Fatalf("getDataBlocks(ver1) len(codewords) = %v, expect 8", len(r))
		}
	}

	version, _ = getVersionForDimensions(52, 52)
	rawCW = make([]byte, version.getTotalCodewords())
	dbs, e = getDataBlocks(rawCW, version)
	if e != nil {
		t.Fatalf("getDataBlocks(ver1) returns error, %v", e)
	}
	if r := len(dbs); r != 2 {
		t.Fatalf("getDataBlocks(ver1) len = %v, expect 2", r)
	}
	for _, d := range dbs {
		if r := d.getNumDataCodewords(); r != 102 {
			t.Fatalf("getDataBlocks(ver1) numDataCodewords = %v, expect 102", r)
		}
		if r := d.getCodewords(); len(r) != 144 {
			t.Fatalf("getDataBlocks(ver1) len(codewords) = %v, expect 144", len(r))
		}
	}

	version, _ = getVersionForDimensions(144, 144)
	rawCW = make([]byte, version.getTotalCodewords())
	dbs, e = getDataBlocks(rawCW, version)
	if e != nil {
		t.Fatalf("getDataBlocks(ver1) returns error, %v", e)
	}
	if r := len(dbs); r != 8+2 {
		t.Fatalf("getDataBlocks(ver1) len = %v, expect 10", r)
	}
	for i := 0; i < 8; i++ {
		d := dbs[i]
		if r := d.getNumDataCodewords(); r != 156 {
			t.Fatalf("getDataBlocks(ver1) numDataCodewords = %v, expect 3", r)
		}
		if r := d.getCodewords(); len(r) != 62+156 {
			t.Fatalf("getDataBlocks(ver1) len(codewords) = %v, expect 62+156", len(r))
		}
	}
	for i := 8; i < 10; i++ {
		d := dbs[i]
		if r := d.getNumDataCodewords(); r != 155 {
			t.Fatalf("getDataBlocks(ver1) numDataCodewords = %v, expect 155", r)
		}
		if r := d.getCodewords(); len(r) != 62+155 {
			t.Fatalf("getDataBlocks(ver1) len(codewords) = %v, expect 62+155", len(r))
		}
	}
}

func testUnrandomize255State(t testing.TB, randomized, codewordPosition, expect int) {
	t.Helper()
	c := unrandomize255State(randomized, codewordPosition)
	if c != expect {
		t.Fatalf("unrandomize255State(%v,%v) = %v, expect %v", randomized, codewordPosition, c, expect)
	}
}

func TestUnrandomize255State(t *testing.T) {
	testUnrandomize255State(t, 0, 0, 255)
	testUnrandomize255State(t, 10, 0, 9)
	testUnrandomize255State(t, 255, 0, 254)
	testUnrandomize255State(t, 0, 10, 40)
	testUnrandomize255State(t, 10, 10, 50)
	testUnrandomize255State(t, 255, 10, 39)
	testUnrandomize255State(t, 0, 255, 255)
	testUnrandomize255State(t, 10, 255, 9)
	testUnrandomize255State(t, 255, 255, 254)
}

func TestDecodeBase256Segment(t *testing.T) {
	result := make([]byte, 0)
	byteSegments := make([][]byte, 0)

	bits := codec.NewBitSource([]byte{150})
	r, _, e := decodeBase256Segment(bits, result, byteSegments)
	if e != nil {
		t.Fatalf("decodeBase256Segment returns error, %v", e)
	}
	if len(r) != 0 {
		t.Fatalf("decodeBase256Segment = %v, expect []", r)
	}

	bits = codec.NewBitSource([]byte{151})
	_, _, e = decodeBase256Segment(bits, result, byteSegments)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeBase256Segment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{150, 142, 166, 187})
	expect := string([]byte{0x62, 0xe5, 0x64})
	expectSeg := [][]byte{{0x62, 0xe5, 0x64}}
	r, s, e := decodeBase256Segment(bits, result, byteSegments)
	if e != nil {
		t.Fatalf("decodeBase256Segment returns error, %v", e)
	}
	if string(r) != expect {
		t.Fatalf("decodeBase256Segment = \"%v\", expect \"%v\"", string(r), expect)
	}
	if !reflect.DeepEqual(s, expectSeg) {
		t.Fatalf("decodeBase256Segment segments = %v, expect = %v", s, expectSeg)
	}

	bits = codec.NewBitSource([]byte{144, 50,
		192, 86, 235, 129, 23, 172, 66, 215, 109, 3, 152, 46, 195, 89, 238, 132, 26,
		175, 69, 218, 112, 6, 155, 49, 198, 92, 241, 135, 29, 178, 72, 221, 115, 9,
		158, 52, 201, 95, 244, 138, 32, 181, 75, 224, 118, 12, 161, 55, 204, 98, 247,
		141, 35, 184, 78, 227, 121, 15, 164, 58, 207, 101, 250, 144, 38, 187, 81,
		230, 124, 18, 167, 61, 210, 104, 253, 147, 41, 190, 84, 233, 127, 21, 170,
		64, 213, 107, 1, 150, 44, 193, 87, 236, 130, 24, 173, 67, 216, 110, 4, 153,
		47, 196, 90, 239, 133, 27, 176, 70, 219, 113, 7, 156, 50, 199, 93, 242, 136,
		30, 179, 73, 222, 116, 10, 159, 53, 202, 96, 245, 139, 33, 182, 76, 225, 119,
		13, 162, 56, 205, 99, 248, 142, 36, 185, 79, 228, 122, 16, 165, 59, 208, 102,
		251, 145, 39, 188, 82, 231, 125, 19, 168, 62, 211, 105, 254, 148, 42, 191,
		85, 234, 128, 22, 171, 65, 214, 108, 2, 151, 45, 194, 88, 237, 131, 25, 174,
		68, 217, 111, 5, 154, 48, 197, 91, 240, 134, 28, 177, 71, 220, 114, 8, 157,
		51, 200, 94, 243, 137, 31, 180, 74, 223, 117, 11, 160, 54, 203, 97, 246, 140,
		34, 183, 77, 226, 120, 14, 163, 57, 206, 100, 249, 143, 37, 186, 80, 229,
		123, 17, 166, 60, 209, 103, 252, 146, 40, 189, 83, 232, 126, 20, 169, 63,
		212, 106, 0, 149, 43, 192,
	})
	expectSeg = [][]byte{{
		255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255,
		255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255,
		255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255,
		255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255,
		255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255,
		255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255,
		255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255,
		255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255,
		255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255,
		255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255,
		255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255,
		255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255,
		255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255,
		255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255,
		255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255,
		255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255,
	}}
	expect = string(expectSeg[0])
	r, s, e = decodeBase256Segment(bits, result, byteSegments)
	if e != nil {
		t.Fatalf("decodeBase256Segment returns error, %v", e)
	}
	if string(r) != expect {
		t.Fatalf("decodeBase256Segment = \"%v\", expect \"%v\"", string(r), expect)
	}
	if !reflect.DeepEqual(s, expectSeg) {
		t.Fatalf("decodeBase256Segment segments = %v, expect = %v", s, expectSeg)
	}
}

func TestEecodeEdifactSegment(t *testing.T) {
	result := make([]byte, 0)

	bits := codec.NewBitSource([]byte{0})
	r := decodeEdifactSegment(bits, result)
	if len(r) > 0 {
		t.Fatalf("decodeEdifactSegment = %v, expect []", r)
	}

	bits = codec.NewBitSource([]byte{0xa9, 0x57, 0xc0})
	expect := []byte{0x2a, 0x55}
	r = decodeEdifactSegment(bits, result)
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeEdifactSegment = %v, expect %v", r, expect)
	}
	if r := bits.GetBitOffset(); r != 0 {
		t.Fatalf("decodeEdifactSegment result.GetBitOffset must be 0, %v", r)
	}

	bits = codec.NewBitSource([]byte{0xa9, 0x5a, 0x95})
	expect = []byte{0x2a, 0x55, 0x2a, 0x55}
	r = decodeEdifactSegment(bits, result)
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeEdifactSegment = %v, expect %v", r, expect)
	}
	if r := bits.GetBitOffset(); r != 0 {
		t.Fatalf("decodeEdifactSegment result.GetBitOffset must be 0, %v", r)
	}
}

func TestDecodeAnsiX12Segment(t *testing.T) {
	result := make([]byte, 0)

	bits := codec.NewBitSource([]byte{})
	r, e := decodeAnsiX12Segment(bits, result)
	if e != nil {
		t.Fatalf("decodeAnsiX12Segment returns error, %v", e)
	}
	if len(r) != 0 {
		t.Fatalf("decodeAnsiX12Segment = %v, expect []", r)
	}

	bits = codec.NewBitSource([]byte{251, 0})
	_, e = decodeAnsiX12Segment(bits, result)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeAnsiX12Segment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{33, 116, 12, 169})
	expect := []byte("1A >*\r")
	r, e = decodeAnsiX12Segment(bits, result)
	if e != nil {
		t.Fatalf("decodeAnsiX12Segment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeAnsiX12Segment = %v, expect %v", r, expect)
	}

	bits = codec.NewBitSource([]byte{33, 116, 254, 0})
	expect = []byte("1A ")
	r, e = decodeAnsiX12Segment(bits, result)
	if e != nil {
		t.Fatalf("decodeAnsiX12Segment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeAnsiX12Segment = %v, expect %v", r, expect)
	}
	if r := bits.Available(); r != 8 {
		t.Fatalf("decodeAnsiX12Segment bits.Available = %v, expect 8", r)
	}

	bits = codec.NewBitSource([]byte{87, 90, 64})
	expect = []byte("9Z*")
	r, e = decodeAnsiX12Segment(bits, result)
	if e != nil {
		t.Fatalf("decodeAnsiX12Segment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeAnsiX12Segment = %v, expect %v", r, expect)
	}
	if r := bits.Available(); r != 8 {
		t.Fatalf("decodeAnsiX12Segment bits.Available = %v, expect 8", r)
	}
}

func TestDecodeTextSegment(t *testing.T) {
	result := make([]byte, 0)

	bits := codec.NewBitSource([]byte{250, 1})
	fnc1poss := intSet{}
	_, e := decodeTextSegment(bits, result, fnc1poss)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeTextSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{87, 199, 21, 41})
	expect := []byte{'a', 128 + 32, 'b', 'c'}
	r, e := decodeTextSegment(bits, result, fnc1poss)
	if e != nil {
		t.Fatalf("decodeTextSegment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeTextSegment = %v, expect %v", r, expect)
	}

	bits = codec.NewBitSource([]byte{2, 10, 187, 129})
	expect = []byte{'\r', 128}
	r, e = decodeTextSegment(bits, result, fnc1poss)
	if e != nil {
		t.Fatalf("decodeTextSegment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeTextSegment = %v, expect %v", r, expect)
	}

	bits = codec.NewBitSource([]byte{10, 161})
	_, e = decodeTextSegment(bits, result, fnc1poss)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeTextSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{6, 66, 169, 7, 10, 84})
	expect = []byte{'!', 29, 128 + 95, ' '}
	r, e = decodeTextSegment(bits, result, fnc1poss)
	if e != nil {
		t.Fatalf("decodeTextSegment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeTextSegment = %v, expect %v", r, expect)
	}

	bits = codec.NewBitSource([]byte{17, 129})
	_, e = decodeTextSegment(bits, result, fnc1poss)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeTextSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{12, 130, 187, 240})
	expect = []byte{'`', 255}
	r, e = decodeTextSegment(bits, result, fnc1poss)
	if e != nil {
		t.Fatalf("decodeTextSegment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeTextSegment = %v, expect %v", r, expect)
	}

	bits = codec.NewBitSource([]byte{25, 207, 0})
	expect = []byte("012")
	r, e = decodeTextSegment(bits, result, fnc1poss)
	if e != nil {
		t.Fatalf("decodeTextSegment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeTextSegment = %v, expect %v", r, expect)
	}
	if r := bits.Available(); r != 8 {
		t.Fatalf("decodeTextSegment rest bits = %v, expect 8", r)
	}

	bits = codec.NewBitSource([]byte{25, 207, 254, 0})
	expect = []byte("012")
	r, e = decodeTextSegment(bits, result, fnc1poss)
	if e != nil {
		t.Fatalf("decodeTextSegment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeTextSegment = %v, expect %v", r, expect)
	}
	if r := bits.Available(); r != 8 {
		t.Fatalf("decodeTextSegment rest bits = %v, expect 8", r)
	}
}

func TestDecodeC40Segment(t *testing.T) {
	result := make([]byte, 0)

	bits := codec.NewBitSource([]byte{250, 1})
	fnc1poss := intSet{}
	_, e := decodeC40Segment(bits, result, fnc1poss)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeC40Segment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{87, 199, 21, 41})
	expect := []byte{'A', 128 + 32, 'B', 'C'}
	r, e := decodeC40Segment(bits, result, fnc1poss)
	if e != nil {
		t.Fatalf("decodeC40Segment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeC40Segment = %v, expect %v", r, expect)
	}

	bits = codec.NewBitSource([]byte{2, 10, 187, 129})
	expect = []byte{'\r', 128}
	r, e = decodeC40Segment(bits, result, fnc1poss)
	if e != nil {
		t.Fatalf("decodeC40Segment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeC40Segment = %v, expect %v", r, expect)
	}

	bits = codec.NewBitSource([]byte{10, 161})
	_, e = decodeC40Segment(bits, result, fnc1poss)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeC40Segment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{6, 66, 169, 7, 10, 84})
	expect = []byte{'!', 29, 128 + 95, ' '}
	r, e = decodeC40Segment(bits, result, fnc1poss)
	if e != nil {
		t.Fatalf("decodeC40Segment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeC40Segment = %v, expect %v", r, expect)
	}

	bits = codec.NewBitSource([]byte{12, 130, 187, 240})
	expect = []byte{'`', 255}
	r, e = decodeC40Segment(bits, result, fnc1poss)
	if e != nil {
		t.Fatalf("decodeC40Segment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeC40Segment = %v, expect %v", r, expect)
	}

	bits = codec.NewBitSource([]byte{25, 207, 0})
	expect = []byte("012")
	r, e = decodeC40Segment(bits, result, fnc1poss)
	if e != nil {
		t.Fatalf("decodeTextSegment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeTextSegment = %v, expect %v", r, expect)
	}
	if r := bits.Available(); r != 8 {
		t.Fatalf("decodeTextSegment rest bits = %v, expect 8", r)
	}

	bits = codec.NewBitSource([]byte{25, 207, 254, 0})
	expect = []byte("012")
	r, e = decodeC40Segment(bits, result, fnc1poss)
	if e != nil {
		t.Fatalf("decodeTextSegment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeTextSegment = %v, expect %v", r, expect)
	}
	if r := bits.Available(); r != 8 {
		t.Fatalf("decodeTextSegment rest bits = %v, expect 8", r)
	}
}

func testDecodeAsciiSegment(t testing.TB, bits *codec.BitSource, mode Mode, result, trailer []byte) {
	t.Helper()
	r := make([]byte, 0)
	rt := make([]byte, 0)
	fnc1poss := intSet{}
	m, r, rt, e := decodeAsciiSegment(bits, r, rt, fnc1poss)
	if e != nil {
		t.Fatalf("decodeAsciiSegment(%v) return error, %v", bits, e)
	}
	if m != mode {
		t.Fatalf("decodeAsciiSegment(%v) mode = %v, expect %v", bits, m, mode)
	}
	if !reflect.DeepEqual(r, result) {
		t.Fatalf("decodeAsciiSegment(%v) = %v, expect %v", bits, r, result)
	}
	if !reflect.DeepEqual(rt, trailer) {
		t.Fatalf("decodeAsciiSegment(%v) trailer = %v, expect %v", bits, r, trailer)
	}
}

func TestDecodeAsciiSegment(t *testing.T) {
	bits := codec.NewBitSource([]byte{0})
	fnc1poss := intSet{}
	_, _, _, e := decodeAsciiSegment(bits, []byte{}, []byte{}, fnc1poss)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeAsciiSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{'A' + 1})
	mode := ModeASCIIEncode
	expect := []byte{'A'}
	trailer := []byte{}

	bits = codec.NewBitSource([]byte{129})
	mode = ModePDAEncode
	expect = []byte{}
	trailer = []byte{}
	testDecodeAsciiSegment(t, bits, mode, expect, trailer)

	bits = codec.NewBitSource([]byte{135})
	mode = ModeASCIIEncode
	expect = []byte("05")
	trailer = []byte{}
	testDecodeAsciiSegment(t, bits, mode, expect, trailer)

	bits = codec.NewBitSource([]byte{229})
	mode = ModeASCIIEncode
	expect = []byte("99")
	trailer = []byte{}
	testDecodeAsciiSegment(t, bits, mode, expect, trailer)

	bits = codec.NewBitSource([]byte{230})
	mode = ModeC40Encode
	expect = []byte{}
	trailer = []byte{}
	testDecodeAsciiSegment(t, bits, mode, expect, trailer)

	bits = codec.NewBitSource([]byte{231})
	mode = ModeBase256Encode
	expect = []byte{}
	trailer = []byte{}
	testDecodeAsciiSegment(t, bits, mode, expect, trailer)

	bits = codec.NewBitSource([]byte{232})
	mode = ModeASCIIEncode
	expect = []byte{29}
	trailer = []byte{}
	testDecodeAsciiSegment(t, bits, mode, expect, trailer)

	bits = codec.NewBitSource([]byte{233})
	mode = ModeASCIIEncode
	expect = []byte{}
	trailer = []byte{}
	testDecodeAsciiSegment(t, bits, mode, expect, trailer)
	bits = codec.NewBitSource([]byte{234})
	mode = ModeASCIIEncode
	expect = []byte{}
	trailer = []byte{}
	testDecodeAsciiSegment(t, bits, mode, expect, trailer)

	bits = codec.NewBitSource([]byte{235, 200 - 128 + 1})
	mode = ModeASCIIEncode
	expect = []byte{200}
	trailer = []byte{}
	testDecodeAsciiSegment(t, bits, mode, expect, trailer)

	bits = codec.NewBitSource([]byte{236})
	mode = ModeASCIIEncode
	expect = []byte("[)>\u001E05\u001D")
	trailer = []byte("\u001E\u0004")
	testDecodeAsciiSegment(t, bits, mode, expect, trailer)

	bits = codec.NewBitSource([]byte{237})
	mode = ModeASCIIEncode
	expect = []byte("[)>\u001E06\u001D")
	trailer = []byte("\u001E\u0004")
	testDecodeAsciiSegment(t, bits, mode, expect, trailer)

	bits = codec.NewBitSource([]byte{238})
	mode = ModeANSIX12Encode
	expect = []byte{}
	trailer = []byte{}
	testDecodeAsciiSegment(t, bits, mode, expect, trailer)

	bits = codec.NewBitSource([]byte{239})
	mode = ModeTextEncode
	expect = []byte{}
	trailer = []byte{}
	testDecodeAsciiSegment(t, bits, mode, expect, trailer)

	bits = codec.NewBitSource([]byte{240})
	mode = ModeEDIFACTEncode
	expect = []byte{}
	trailer = []byte{}
	testDecodeAsciiSegment(t, bits, mode, expect, trailer)

	bits = codec.NewBitSource([]byte{241})
	mode = ModeECIEncode
	expect = []byte{}
	trailer = []byte{}
	testDecodeAsciiSegment(t, bits, mode, expect, trailer)

	bits = codec.NewBitSource([]byte{254})
	mode = ModeASCIIEncode
	expect = []byte{}
	trailer = []byte{}
	testDecodeAsciiSegment(t, bits, mode, expect, trailer)

	for i := 250; i < 256; i++ {
		bits = codec.NewBitSource([]byte{byte(i), 'A' + 1})
		_, _, _, e := decodeAsciiSegment(bits, []byte{}, []byte{}, fnc1poss)
		if _, ok := e.(model.FormatException); !ok {
			t.Fatalf("decodeAsciiSegment must be FormatException, %T", e)
		}
	}
}

func testDecodedBitStreamParser_decode(t testing.TB, bytes []byte, str string, segments [][]byte) {
	t.Helper()
	r, e := decodeBitStream(bytes)
	if e != nil {
		t.Fatalf("DecodedBitStreamParser_decode(%v) returns error, %v", bytes, e)
	}
	if s := r.GetText(); s != str {
		t.Fatalf("DecodedBitStreamParser_decode(%v) = \"%v\", expect \"%v\"", bytes, s, str)
	}
	if r := r.GetByteSegments(); !reflect.DeepEqual(r, segments) {
		t.Fatalf("DecodedBitStreamParser_decode(%v) byteSegments = %v, expect %v", bytes, r, segments)
	}
}

func TestDecodedBitStreamParser_decode(t *testing.T) {
	bytes := []byte{'a' + 1, 0}
	_, e := decodeBitStream(bytes)
	if e == nil {
		t.Fatalf("DecodedBitStreamParser_decode must be error")
	}

	bytes = []byte{'a' + 1, 'b' + 1, 'c' + 1, 131}
	str := "abc01"
	segments := [][]byte(nil)
	testDecodedBitStreamParser_decode(t, bytes, str, segments)

	bytes = []byte{'a' + 1, 236, 'b' + 1, 237, 'c' + 1}
	str = "a[)>\u001E05\u001Db[)>\u001E06\u001Dc\u001E\u0004\u001E\u0004"
	segments = [][]byte(nil)
	testDecodedBitStreamParser_decode(t, bytes, str, segments)

	bytes = []byte{230, 87, 169, 254, 239, 87, 169}
	str = "A!a!"
	segments = [][]byte(nil)
	testDecodedBitStreamParser_decode(t, bytes, str, segments)

	bytes = []byte{
		238, 7, 48,
		254, 240, 0xa9, 0x57, 0xc0,
		231, 219, 208, 233, 253,
		34, 129, 34, 34,
	}
	str = "*1Z*Ubåd!"
	segments = [][]byte{{0x62, 0xe5, 0x64}}
	testDecodedBitStreamParser_decode(t, bytes, str, segments)
}

func TestDecodedBitStreamParser_decode_SymbologyModifire(t *testing.T) {

	bytes := []byte{'0' + 1}
	sm := 1
	r, e := decodeBitStream(bytes)
	if e != nil {
		t.Fatalf("decode error: %v", e)
	}
	if s := r.GetSymbologyModifier(); s != sm {
		t.Fatalf("SymbologModifier = %v, expect %v", s, sm)
	}

	bytes = []byte{232}
	sm = 2
	r, e = decodeBitStream(bytes)
	if e != nil {
		t.Fatalf("decode error: %v", e)
	}
	if s := r.GetSymbologyModifier(); s != sm {
		t.Fatalf("SymbologModifier = %v, expect %v", s, sm)
	}

	bytes = []byte{'0' + 1, 232}
	sm = 3
	r, e = decodeBitStream(bytes)
	if e != nil {
		t.Fatalf("decode error: %v", e)
	}
	if s := r.GetSymbologyModifier(); s != sm {
		t.Fatalf("SymbologModifier = %v, expect %v", s, sm)
	}

	bytes = []byte{241, 27, '0' + 1}
	sm = 4
	r, e = decodeBitStream(bytes)
	if e != nil {
		t.Fatalf("decode error: %v", e)
	}
	if s := r.GetSymbologyModifier(); s != sm {
		t.Fatalf("SymbologModifier = %v, expect %v", s, sm)
	}

	bytes = []byte{241, 27, 232, '0' + 1}
	sm = 5
	r, e = decodeBitStream(bytes)
	if e != nil {
		t.Fatalf("decode error: %v", e)
	}
	if s := r.GetSymbologyModifier(); s != sm {
		t.Fatalf("SymbologModifier = %v, expect %v", s, sm)
	}

	bytes = []byte{241, 27, '0' + 1, 232, '0' + 1}
	sm = 6
	r, e = decodeBitStream(bytes)
	if e != nil {
		t.Fatalf("decode error: %v", e)
	}
	if s := r.GetSymbologyModifier(); s != sm {
		t.Fatalf("SymbologModifier = %v, expect %v", s, sm)
	}
}

func TestMode_String(t *testing.T) {
	if s := ModePDAEncode.String(); s != "PAD_ENCODE" {
		t.Fatalf("PAD_ENCODE string = %v", s)
	}
	if s := ModeASCIIEncode.String(); s != "ASCII_ENCODE" {
		t.Fatalf("ASCII_ENCODE string = %v", s)
	}
	if s := ModeC40Encode.String(); s != "C40_ENCODE" {
		t.Fatalf("C40_ENCODE string = %v", s)
	}
	if s := ModeTextEncode.String(); s != "TEXT_ENCODE" {
		t.Fatalf("TEXT_ENCODE string = %v", s)
	}
	if s := ModeANSIX12Encode.String(); s != "ANSIX12_ENCODE" {
		t.Fatalf("ANSIX12_ENCODE string = %v", s)
	}
	if s := ModeEDIFACTEncode.String(); s != "EDIFACT_ENCODE" {
		t.Fatalf("EDIFACT_ENCODE string = %v", s)
	}
	if s := ModeBase256Encode.String(); s != "BASE256_ENCODE" {
		t.Fatalf("BASE256_ENCODE string = %v", s)
	}
	if s := ModeECIEncode.String(); s != "ECI_ENCODE" {
		t.Fatalf("ECI_ENCODE string = %v", s)
	}
	if s := Mode(-1).String(); s != "" {
		t.Fatalf("unknown mode string = \"%v\"", s)
	}
}

func TestDecodeBoolMap(t *testing.T) {
	d := NewDecoder()

	_, e := d.DecodeBoolMap([][]bool{{}})
	if e == nil {
		t.Fatalf("DecodeBoolMap must be error")
	}

	bits, _ := model.ParseStringToBitMatrix(dm7str, "##", "  ")
	bmap := make([][]bool, bits.GetHeight())
	for j := 0; j < len(bmap); j++ {
		bmap[j] = make([]bool, bits.GetWidth())
		for i := 0; i < len(bmap[j]); i++ {
			bmap[j][i] = bits.Get(i, j)
		}
	}
	r, e := d.DecodeBoolMap(bmap)
	if e != nil {
		t.Fatalf("DecodeBoolMap returns error, %v", e)
	}
	expect := "0123456789"
	if s := r.GetText(); s != expect {
		t.Fatalf("DecodeBoolMap text = \"%v\", expect \"%v\"", s, expect)
	}
}

func TestDecode(t *testing.T) {
	d := NewDecoder()

	bits, _ := model.NewBitMatrix(1, 1)
	_, e := d.Decode(bits)
	if e == nil {
		t.Fatalf("Decode must be error")
	}

	bits, _ = model.ParseStringToBitMatrix(dm4str, "##", "  ")
	r, e := d.Decode(bits)
	if e != nil {
		t.Fatalf("Decode returns error, %v", e)
	}
	expect := "Hello World"
	if s := r.GetText(); s != expect {
		t.Fatalf("Decode text = \"%v\", expect \"%v\"", s, expect)
	}

	bits.SetRegion(3, 3, 5, 5)
	r, e = d.Decode(bits)
	if e != nil {
		t.Fatalf("Decode returns error, %v", e)
	}
	if s := r.GetText(); s != expect {
		t.Fatalf("Decode text = \"%v\", expect \"%v\"", s, expect)
	}

	bits.SetRegion(3, 3, 10, 10)
	r, e = d.Decode(bits)
	if _, ok := e.(model.ChecksumException); !ok {
		t.Fatalf("Decode must be ChecksumException, %T", e)
	}
}

func testVersion(t testing.TB, row, col int,
	verNum, symbolRow, symbolCol, dataRegionRow, dataRegionCol, totalCW int,
	ecCW int, ecbs []ECB, str string) {
	t.Helper()

	v, e := getVersionForDimensions(row, col)
	if e != nil {
		t.Fatalf("getVersionForDimensions(%v, %v) returns error, %v", row, col, e)
	}

	if r := v.getVersionNumber(); r != verNum {
		t.Fatalf("versions(%v,%v) versionNumber = %v, expect %v", row, col, r, verNum)
	}
	if r := v.getSymbolSizeRows(); r != symbolRow {
		t.Fatalf("versions(%v,%v) symbolSizeRow = %v, expect %v", row, col, r, symbolRow)
	}
	if r := v.getSymbolSizeColumns(); r != symbolCol {
		t.Fatalf("versions(%v,%v) symbolSizeColumns = %v, expect %v", row, col, r, symbolCol)
	}
	if r := v.getDataRegionSizeRows(); r != dataRegionRow {
		t.Fatalf("versions(%v,%v) dataRegionSizeRow = %v, expect %v", row, col, r, dataRegionRow)
	}
	if r := v.getDataRegionSizeColumns(); r != dataRegionCol {
		t.Fatalf("versions(%v,%v) dataRegionSizeColumns = %v, expect %v", row, col, r, dataRegionCol)
	}
	if r := v.getTotalCodewords(); r != totalCW {
		t.Fatalf("versions(%v,%v) getTotalCodewords = %v, expect %v", row, col, r, totalCW)
	}
	ecb := v.getECBlocks()
	if r := ecb.getECCodewords(); r != ecCW {
		t.Fatalf("versions(%v,%v) ecCodewords = %v, expect %v", row, col, r, ecCW)
	}
	if r := ecb.getECBlocks(); !reflect.DeepEqual(r, ecbs) {
		t.Fatalf("versions(%v,%v) ecBlocks = %v, expect %v", row, col, r, ecbs)
	}

	if r := v.String(); r != str {
		t.Fatalf("versions(%v,%v) Strng = %v, expect %v", row, col, r, str)
	}
}

func TestVersion(t *testing.T) {
	_, e := getVersionForDimensions(11, 10)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("getVersionForDimensions(11, 10) must be FormatException, %T", e)
	}

	_, e = getVersionForDimensions(10, 11)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("getVersionForDimensions(10, 11) must be FormatException, %T", e)
	}

	_, e = getVersionForDimensions(146, 146)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("getVersionForDimensions(146, 146) must be FormatException, %T", e)
	}

	testVersion(t, 10, 10, 1, 10, 10, 8, 8, 8, 5, []ECB{{1, 3}}, "1")

	testVersion(t, 144, 144, 24, 144, 144, 22, 22, 2178, 62, []ECB{{8, 156}, {2, 155}}, "24")

	testVersion(t, 16, 48, 30, 16, 48, 14, 22, 77, 28, []ECB{{1, 49}}, "30")
}

func TestNewEncoderContxt(t *testing.T) {
	_, e := NewEncoderContext("あ")
	if e == nil {
		t.Fatalf("NewEncoderContext must be error")
	}

	ctx, e := NewEncoderContext("båd")
	if e != nil {
		t.Fatalf("NewEncoderContext returns error: %v", e)
	}
	expectmsg := []byte{0x62, 0xe5, 0x64}
	if msg := ctx.GetMessage(); !reflect.DeepEqual(msg, expectmsg) {
		t.Fatalf("NewEncoderContext msg = %v, expect %v", msg, expectmsg)
	}
	if c := ctx.GetCurrentChar(); c != 0x62 {
		t.Fatalf("GetCurrentChar = 0x%2x, expect 0x62", c)
	}
	ctx.pos++
	if c := ctx.GetCurrent(); c != 0xe5 {
		t.Fatalf("GetCurrentChar = 0x%2x, expect 0xe5", c)
	}
}

func TestEncoderContext_Codewords(t *testing.T) {
	ctx, _ := NewEncoderContext("abcdefg")

	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, []byte{}) {
		t.Fatalf("GetCodewords = %v, expect []", r)
	}

	ctx.WriteCodewords([]byte("abc"))
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, []byte("abc")) {
		t.Fatalf("GetCodewords = %v, expect [97 98 99]", r)
	}

	ctx.WriteCodeword('d')
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, []byte("abcd")) {
		t.Fatalf("GetCodewords = %v, expect [97 98 99 100]", r)
	}

	if r := ctx.GetCodewordCount(); r != 4 {
		t.Fatalf("GetCodewordCount = %v, expect 4", r)
	}
}

func TestEncoderContext_NewEncoding(t *testing.T) {
	ctx, _ := NewEncoderContext("abcdefg")

	if r := ctx.GetNewEncoding(); r != -1 {
		t.Fatalf("GetNewEncoding = %v, expect -1", r)
	}

	ctx.SignalEncoderChange(1)
	if r := ctx.GetNewEncoding(); r != 1 {
		t.Fatalf("GetNewEncoding = %v, expect 1", r)
	}

	ctx.ResetEncoderSignal()
	if r := ctx.GetNewEncoding(); r != -1 {
		t.Fatalf("GetNewEncoding = %v, expect -1", r)
	}
}

func TestEncoderContext_CharCount(t *testing.T) {
	ctx, _ := NewEncoderContext("abcdefg")

	if r := ctx.GetRemainingCharacters(); r != 7 {
		t.Fatalf("GetRemainingCharacters = %v, expect 7", r)
	}

	ctx.SetSkipAtEnd(2)
	if r := ctx.GetRemainingCharacters(); r != 5 {
		t.Fatalf("GetRemainingCharacters = %v, expect 5", r)
	}

	ctx.pos += 2
	if r := ctx.GetRemainingCharacters(); r != 3 {
		t.Fatalf("GetRemainingCharacters = %v, expect 5", r)
	}
	if !ctx.HasMoreCharacters() {
		t.Fatalf("HasMoreCharacters = false, expect true")
	}

	ctx.pos += 3
	if r := ctx.GetRemainingCharacters(); r != 0 {
		t.Fatalf("GetRemainingCharacters = %v, expect 0", r)
	}
	if ctx.HasMoreCharacters() {
		t.Fatalf("HasMoreCharacters = true, expect false")
	}
}

func TestEncoderContext_SymbolInfo(t *testing.T) {
	ctx, _ := NewEncoderContext("abcdefg")
	ctx.WriteCodewords([]byte("abcdefg"))

	if si := ctx.GetSymbolInfo(); si != nil {
		t.Fatalf("GetSymbolInfo must be nil, %v", si)
	}

	if e := ctx.UpdateSymbolInfo(); e != nil {
		t.Fatalf("UpdateSymbolInfo returns error: %v", e)
	}

	si := ctx.GetSymbolInfo()
	if si == nil {
		t.Fatalf("GetSymbolInfo = nil")
	}
	if w, h := si.GetSymbolWidth(), si.GetSymbolHeight(); w != 14 || h != 14 {
		t.Fatalf("GetSymbolInfo wxh = %vx%v, expect 14x14", w, h)
	}

	ctx.ResetSymbolInfo()
	if si := ctx.GetSymbolInfo(); si != nil {
		t.Fatalf("GetSymbolInfo = %v, expect nil", si)
	}

	ctx.SetSymbolShape(ShapeForceRectangle)
	if e := ctx.UpdateSymbolInfo(); e != nil {
		t.Fatalf("UpdateSymbolInfo returns error: %v", e)
	}
	si = ctx.GetSymbolInfo()
	if si == nil {
		t.Fatalf("GetSymbolInfo = nil")
	}
	if w, h := si.GetSymbolWidth(), si.GetSymbolHeight(); w != 32 || h != 8 {
		t.Fatalf("GetSymbolInfo wxh = %vx%v, expect 32x8", w, h)
	}

	ctx.ResetSymbolInfo()
	ctx.SetSymbolShape(ShapeForceSquare)
	minSize, _ := model.NewDimension(16, 16)
	ctx.SetSizeConstraints(minSize, nil)
	if e := ctx.UpdateSymbolInfo(); e != nil {
		t.Fatalf("UpdateSymbolInfo returns error: %v", e)
	}
	si = ctx.GetSymbolInfo()
	if si == nil {
		t.Fatalf("GetSymbolInfo = nil")
	}
	if w, h := si.GetSymbolWidth(), si.GetSymbolHeight(); w != 16 || h != 16 {
		t.Fatalf("GetSymbolInfo wxh = %vx%v, expect 16x16", w, h)
	}

	if e := ctx.UpdateSymbolInfoByLength(1559); e == nil {
		t.Fatalf("UpdateSymbolInfoByLength(1559) must be error")
	}
}

func TestCreateECCBlock(t *testing.T) {
	_, e := createECCBlock([]byte{}, 0)
	if e == nil {
		t.Fatalf("createECCBlock must be error")
	}

	b, e := createECCBlock([]byte{1, 2, 3, 4, 113}, 7)
	expect := []byte{207, 172, 22, 211, 108, 152, 0}
	if e != nil {
		t.Fatalf("createECCBlock returns error: %v", e)
	}
	if !reflect.DeepEqual(b, expect) {
		t.Fatalf("createECCBlock = %v, expect %v", b, expect)
	}
}

func TestEncodeECC200(t *testing.T) {
	_, e := EncodeECC200([]byte{}, symbols[0])
	if e == nil {
		t.Fatalf("encodeECC200 must be error")
	}

	_, e = EncodeECC200([]byte{1}, NewSymbolInfo(false, 1, 1, 10, 10, 1))
	if e == nil {
		t.Fatalf("encodeECC200 must be error")
	}

	cw := []byte{1, 2, 3}
	expect := []byte{1, 2, 3, 53, 46, 95, 0, 75}
	sb, e := EncodeECC200(cw, symbols[0])
	if e != nil {
		t.Fatalf("encodeECC200 returns error: %v", e)
	}
	if !reflect.DeepEqual(sb, expect) {
		t.Fatalf("encodeECC200 = %v, expect %v", sb, expect)
	}

	cw = make([]byte, 204)
	for i := range cw {
		cw[i] = byte(i % 256)
	}
	expect = []byte{
		0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19,
		20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39,
		40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59,
		60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79,
		80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99,
		100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115,
		116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131,
		132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147,
		148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163,
		164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179,
		180, 181, 182, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195,
		196, 197, 198, 199, 200, 201, 202, 203, 66, 250, 127, 172, 140, 182, 251, 108,
		195, 81, 219, 5, 68, 215, 97, 22, 237, 200, 215, 8, 137, 118, 91, 106, 105, 1,
		52, 172, 95, 125, 35, 242, 142, 53, 6, 198, 132, 225, 183, 248, 101, 102, 124,
		165, 207, 191, 240, 190, 189, 155, 124, 104, 108, 137, 132, 219, 59, 90, 18, 251,
		104, 115, 121, 48, 44, 225, 25, 62, 207, 94, 129, 153, 228, 143, 112, 127, 234,
		76, 117, 244, 144, 241, 209, 202,
	}
	sb, e = EncodeECC200(cw, symbols[20])
	if e != nil {
		t.Fatalf("encodeECC200 returns error: %v", e)
	}
	if !reflect.DeepEqual(sb, expect) {
		t.Fatalf("encodeECC200 = %v, expect %v", sb, expect)
	}
}

func TestRandomize253State(t *testing.T) {
	if r := randomize253State(1); r != 25 {
		t.Fatalf("randomize253State(1) = %v, expect 25", r)
	}
	if r := randomize253State(2); r != 175 {
		t.Fatalf("randomize253State(2) = %v, expect 175", r)
	}
	if r := randomize253State(10); r != 101 {
		t.Fatalf("randomize253State(10) = %v, expect 101", r)
	}
}

func TestFindMinimums(t *testing.T) {
	mins := make([]byte, 6)
	intCharCounts := make([]int, 6)
	min := findMinimums(
		[]float64{7.2, 1.5, 6, 2.2, 5, 2}, intCharCounts, 100, mins)

	if min != 2 {
		t.Fatalf("findMinimums min = %v, expect 2", min)
	}
	if !reflect.DeepEqual(intCharCounts, []int{8, 2, 6, 3, 5, 2}) {
		t.Fatalf("findMinimums intCharCounts = %v, expect [8 2 6 3 5 2]", intCharCounts)
	}
	if !reflect.DeepEqual(mins, []byte{0, 1, 0, 0, 0, 1}) {
		t.Fatalf("findMinimums intCharCounts = %v, expect [0 1 0 0 0 1]", mins)
	}
}

func TestGetMinimumCount(t *testing.T) {
	if r := getMinimumCount([]byte{0, 0, 0, 0, 0, 0}); r != 0 {
		t.Fatalf("getMinimumCount = %v, expect 0", r)
	}
	if r := getMinimumCount([]byte{0, 1, 0, 1, 1, 0}); r != 3 {
		t.Fatalf("getMinimumCount = %v, expect 3", r)
	}
	if r := getMinimumCount([]byte{1, 1, 1, 1, 1, 1}); r != 6 {
		t.Fatalf("getMinimumCount = %v, expect 6", r)
	}
}

func TestHighLevelEncoder_isDigit(t *testing.T) {
	if isDigit('/') != false {
		t.Fatalf("isDigit('/') must false")
	}
	if isDigit('0') != true {
		t.Fatalf("isDigit('0') must true")
	}
	if isDigit('9') != true {
		t.Fatalf("isDigit('9') must true")
	}
	if isDigit(':') != false {
		t.Fatalf("isDigit(':') must false")
	}
}

func TestHighLevelEncoder_isExtendedASCII(t *testing.T) {
	if isExtendedASCII(' ') != false {
		t.Fatalf("isExtendedASCII(' ') must false")
	}
	if isExtendedASCII(0x7f) != false {
		t.Fatalf("isExtendedASCII(0x7f) must false")
	}
	if isExtendedASCII(0x80) != true {
		t.Fatalf("isExtendedASCII(0x80) must true")
	}
	if isExtendedASCII(0xff) != true {
		t.Fatalf("isExtendedASCII(0xff) must true")
	}
}

func TestIsNativeC40(t *testing.T) {
	tcs := []byte{' ', '0', '9', 'A', 'Z'}
	fcs := []byte{'!', '@', '^', 'a', '~'}
	for _, c := range tcs {
		if isNativeC40(c) != true {
			t.Fatalf("isNativeC40(%v) must true", c)
		}
	}
	for _, c := range fcs {
		if isNativeC40(c) != false {
			t.Fatalf("isNativeC40(%v) must false", c)
		}
	}
}

func TestIsNativeText(t *testing.T) {
	tcs := []byte{' ', '0', '9', 'a', 'z'}
	fcs := []byte{'!', '@', '^', 'A', '~'}
	for _, c := range tcs {
		if isNativeText(c) != true {
			t.Fatalf("isNativeText(%v) must true", c)
		}
	}
	for _, c := range fcs {
		if isNativeText(c) != false {
			t.Fatalf("isNativeText(%v) must false", c)
		}
	}
}

func TestIsNativeX12(t *testing.T) {
	tcs := []byte{'\r', '*', '>', ' ', '0', '9', 'A', 'Z'}
	fcs := []byte{'!', '@', '^', 'a', '~'}
	for _, c := range tcs {
		if isNativeX12(c) != true {
			t.Fatalf("isNativeX12(%v) must true", c)
		}
	}
	for _, c := range fcs {
		if isNativeX12(c) != false {
			t.Fatalf("isNativeX12(%v) must false", c)
		}
	}
}

func TestIsNativeEDIFACT(t *testing.T) {
	tcs := []byte{' ', '!', '@', '0', 'A', '^'}
	fcs := []byte{'\r', '_', 'a', '~'}
	for _, c := range tcs {
		if isNativeEDIFACT(c) != true {
			t.Fatalf("isNativeEDIFACT(%v) must true", c)
		}
	}
	for _, c := range fcs {
		if isNativeEDIFACT(c) != false {
			t.Fatalf("isNativeEDIFACT(%v) must false", c)
		}
	}
}

func TestIsSpecialB256(t *testing.T) {
	if isSpecialB256(0) {
		t.Fatalf("isSpecialB256 must false (not implemented yet)")
	}
}

func TestHighLevelEncoder_determineConsecutiveDigitCount(t *testing.T) {
	msg := []byte("   0123bc")
	if r := determineConsecutiveDigitCount(msg, 0); r != 0 {
		t.Fatalf("determineConsecutiveDigitCount = %v, expect 0", r)
	}
	if r := determineConsecutiveDigitCount(msg, 2); r != 0 {
		t.Fatalf("determineConsecutiveDigitCount = %v, expect 0", r)
	}
	if r := determineConsecutiveDigitCount(msg, 3); r != 4 {
		t.Fatalf("determineConsecutiveDigitCount = %v, expect 4", r)
	}
	if r := determineConsecutiveDigitCount(msg, 6); r != 1 {
		t.Fatalf("determineConsecutiveDigitCount = %v, expect 1", r)
	}
	if r := determineConsecutiveDigitCount(msg, 7); r != 0 {
		t.Fatalf("determineConsecutiveDigitCount = %v, expect 0", r)
	}
}

func TestHighLevelEncoder_lookAheadTest(t *testing.T) {
	msg := []byte{}
	pos := 0
	mode := asciiEncodation
	expect := asciiEncodation
	if r := lookAheadTest(msg, pos, mode); r != expect {
		t.Fatalf("lookAheadTest = %v, expect %v", r, expect)
	}

	msg = []byte("000")
	pos = 0
	mode = base256Encodation
	expect = asciiEncodation
	if r := lookAheadTest(msg, pos, mode); r != expect {
		t.Fatalf("lookAheadTest = %v, expect %v", r, expect)
	}

	msg = []byte{0xff, 0xff, 0xff, 0xff}
	pos = 1
	mode = asciiEncodation
	expect = base256Encodation
	if r := lookAheadTest(msg, pos, mode); r != expect {
		t.Fatalf("lookAheadTest = %v, expect %v", r, expect)
	}

	msg = []byte("^^^")
	pos = 1
	mode = edifactEncodation
	expect = edifactEncodation
	if r := lookAheadTest(msg, pos, mode); r != expect {
		t.Fatalf("lookAheadTest = %v, expect %v", r, expect)
	}

	msg = []byte(" 0a")
	pos = 1
	mode = textEncodation
	expect = textEncodation
	if r := lookAheadTest(msg, pos, mode); r != expect {
		t.Fatalf("lookAheadTest = %v, expect %v", r, expect)
	}

	msg = []byte("*>\r")
	pos = 1
	mode = x12Encodation
	expect = x12Encodation
	if r := lookAheadTest(msg, pos, mode); r != expect {
		t.Fatalf("lookAheadTest = %v, expect %v", r, expect)
	}

	msg = []byte(" 0A")
	pos = 1
	mode = c40Encodation
	expect = c40Encodation
	if r := lookAheadTest(msg, pos, mode); r != expect {
		t.Fatalf("lookAheadTest = %v, expect %v", r, expect)
	}

	msg = []byte("000000")
	pos = 1
	mode = base256Encodation
	expect = asciiEncodation
	if r := lookAheadTest(msg, pos, mode); r != expect {
		t.Fatalf("lookAheadTest = %v, expect %v", r, expect)
	}

	msg = []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	pos = 1
	mode = asciiEncodation
	expect = base256Encodation
	if r := lookAheadTest(msg, pos, mode); r != expect {
		t.Fatalf("lookAheadTest = %v, expect %v", r, expect)
	}

	msg = []byte("^^^^^^^^^^^")
	pos = 1
	mode = asciiEncodation
	expect = edifactEncodation
	if r := lookAheadTest(msg, pos, mode); r != expect {
		t.Fatalf("lookAheadTest = %v, expect %v", r, expect)
	}

	msg = []byte(" 0a 0a 0a")
	pos = 1
	mode = asciiEncodation
	expect = textEncodation
	if r := lookAheadTest(msg, pos, mode); r != expect {
		t.Fatalf("lookAheadTest = %v, expect %v", r, expect)
	}

	msg = []byte("*>\r*>\r*>\r")
	pos = 1
	mode = asciiEncodation
	expect = x12Encodation
	if r := lookAheadTest(msg, pos, mode); r != expect {
		t.Fatalf("lookAheadTest = %v, expect %v", r, expect)
	}

	msg = []byte(" 0A 0A")
	pos = 1
	mode = c40Encodation
	expect = c40Encodation
	if r := lookAheadTest(msg, pos, mode); r != expect {
		t.Fatalf("lookAheadTest = %v, expect %v", r, expect)
	}

	msg = []byte(" 0A 0A 0A 0A 0A 0")
	pos = 1
	mode = asciiEncodation
	expect = c40Encodation
	if r := lookAheadTest(msg, pos, mode); r != expect {
		t.Fatalf("lookAheadTest = %v, expect %v", r, expect)
	}

	msg = []byte(" 0A 0A 0A 0A 0A 0*")
	pos = 1
	mode = asciiEncodation
	expect = x12Encodation
	if r := lookAheadTest(msg, pos, mode); r != expect {
		t.Fatalf("lookAheadTest = %v, expect %v", r, expect)
	}

	msg = []byte(" 0A 0A 0A 0A 0A 0A^")
	pos = 1
	mode = asciiEncodation
	expect = c40Encodation
	if r := lookAheadTest(msg, pos, mode); r != expect {
		t.Fatalf("lookAheadTest = %v, expect %v", r, expect)
	}
}

func TestEncodeHighLevel(t *testing.T) {
	shape := ShapeForceNone

	_, e := EncodeHighLevel("Mосква", shape, nil, nil)
	if e == nil {
		t.Fatalf("EncodeHighLevel(Mосква) must be error")
	}

	str := string(make([]byte, 1559))
	_, e = EncodeHighLevel(str, shape, nil, nil)
	if e == nil {
		t.Fatalf("EncodeHighLevel([1559]) must be error")
	}

	str = " 0A 0A 0A 0A000000"
	expect := []byte{
		230, 19, 111, 19, 111, 19, 111, 19, 111, 254, 130, 130, 130, 129, 87, 237, 133, 28,
	}
	min, _ := model.NewDimension(16, 16)
	b, e := EncodeHighLevel(str, shape, min, nil)
	if e != nil {
		t.Fatalf("EncodeHighLevel returns error: %v", e)
	}
	if !reflect.DeepEqual(b, expect) {
		t.Fatalf("EncodeHighLevel = %v, expect %v", b, expect)
	}

	str = "[)>\u001E05\u001Daaaaaa\u001E\u0004"
	b, e = EncodeHighLevel(str, shape, nil, nil)
	expect = []byte{236, 239, 89, 191, 89, 191, 254, 129}
	if e != nil {
		t.Fatalf("EncodeHighLevel returns error: %v", e)
	}
	if !reflect.DeepEqual(b, expect) {
		t.Fatalf("EncodeHighLevel = %v, expect %v", b, expect)
	}

	str = "[)>\u001E06\u001Daaaaaa\u001E\u0004"
	b, e = EncodeHighLevel(str, shape, nil, nil)
	expect = []byte{237, 239, 89, 191, 89, 191, 254, 129}
	if e != nil {
		t.Fatalf("EncodeHighLevel returns error: %v", e)
	}
	if !reflect.DeepEqual(b, expect) {
		t.Fatalf("EncodeHighLevel = %v, expect %v", b, expect)
	}
}

func TestSymbolInfo(t *testing.T) {
	s := NewSymbolInfo(false, 3, 5, 8, 8, 1)
	if r := s.GetSymbolDataWidth(); r != 8 {
		t.Fatalf("GetSymbolDataWidth = %v, expect 8", r)
	}
	if r := s.GetSymbolDataHeight(); r != 8 {
		t.Fatalf("GetSymbolDataHeight = %v, expect 8", r)
	}
	if r := s.GetSymbolWidth(); r != 10 {
		t.Fatalf("GetSymbolWidth = %v, expect 10", r)
	}
	if r := s.GetSymbolHeight(); r != 10 {
		t.Fatalf("GetSymbolHeight = %v, expect 10", r)
	}
	if r := s.GetCodewordCount(); r != 8 {
		t.Fatalf("GetCodewordCount = %v, expect 8", r)
	}
	if r := s.GetInterleavedBlockCount(); r != 1 {
		t.Fatalf("GetInterleavedBlockCount = %v, expect 1", r)
	}
	if r := s.GetDataCapacity(); r != 3 {
		t.Fatalf("GetDataCapacity = %v, expect 3", r)
	}
	if r := s.GetErrorCodewords(); r != 5 {
		t.Fatalf("GetErrorCodewords = %v, expect 5", r)
	}
	if r := s.GetMatrixWidth(); r != 8 {
		t.Fatalf("GetMatrixWidth = %v, expect 8", r)
	}
	if r := s.GetMatrixHeight(); r != 8 {
		t.Fatalf("GetMatrixHeight = %v, expect 8", r)
	}
	if r := s.GetDataLengthForInterleavedBlock(0); r != 3 {
		t.Fatalf("GetDataLengthForInterleavedBlock = %v, expect 3", r)
	}
	if r := s.GetErrorLengthForInterleavedBlock(0); r != 5 {
		t.Fatalf("GetErrorLengthForInterleavedBlock = %v, expect 5", r)
	}

	s = NewSymbolInfo(true, 5, 7, 16, 6, 1)
	if r := s.GetSymbolDataWidth(); r != 16 {
		t.Fatalf("GetSymbolDataWidth = %v, expect 16", r)
	}
	if r := s.GetSymbolDataHeight(); r != 6 {
		t.Fatalf("GetSymbolDataHeight = %v, expect 6", r)
	}
	if r := s.GetSymbolWidth(); r != 18 {
		t.Fatalf("GetSymbolWidth = %v, expect 18", r)
	}
	if r := s.GetSymbolHeight(); r != 8 {
		t.Fatalf("GetSymbolHeight = %v, expect 8", r)
	}
	if r := s.GetCodewordCount(); r != 12 {
		t.Fatalf("GetCodewordCount = %v, expect 12", r)
	}
	if r := s.GetInterleavedBlockCount(); r != 1 {
		t.Fatalf("GetInterleavedBlockCount = %v, expect 1", r)
	}
	if r := s.GetDataCapacity(); r != 5 {
		t.Fatalf("GetDataCapacity = %v, expect 5", r)
	}
	if r := s.GetErrorCodewords(); r != 7 {
		t.Fatalf("GetErrorCodewords = %v, expect 7", r)
	}
	if r := s.GetMatrixWidth(); r != 16 {
		t.Fatalf("GetMatrixWidth = %v, expect 16", r)
	}
	if r := s.GetMatrixHeight(); r != 6 {
		t.Fatalf("GetMatrixHeight = %v, expect 6", r)
	}
	if r := s.GetDataLengthForInterleavedBlock(0); r != 5 {
		t.Fatalf("GetDataLengthForInterleavedBlock = %v, expect 5", r)
	}
	if r := s.GetErrorLengthForInterleavedBlock(0); r != 7 {
		t.Fatalf("GetErrorLengthForInterleavedBlock = %v, expect 7", r)
	}

	s = NewSymbolInfoRS(false, 204, 84, 24, 24, 4, 102, 42)
	if r := s.GetSymbolDataWidth(); r != 48 {
		t.Fatalf("GetSymbolDataWidth = %v, expect 48", r)
	}
	if r := s.GetSymbolDataHeight(); r != 48 {
		t.Fatalf("GetSymbolDataHeight = %v, expect 48", r)
	}
	if r := s.GetSymbolWidth(); r != 52 {
		t.Fatalf("GetSymbolWidth = %v, expect 52", r)
	}
	if r := s.GetSymbolHeight(); r != 52 {
		t.Fatalf("GetSymbolHeight = %v, expect 52", r)
	}
	if r := s.GetCodewordCount(); r != 288 {
		t.Fatalf("GetCodewordCount = %v, expect 288", r)
	}
	if r := s.GetInterleavedBlockCount(); r != 2 {
		t.Fatalf("GetInterleavedBlockCount = %v, expect 2", r)
	}
	if r := s.GetDataCapacity(); r != 204 {
		t.Fatalf("GetDataCapacity = %v, expect 204", r)
	}
	if r := s.GetErrorCodewords(); r != 84 {
		t.Fatalf("GetErrorCodewords = %v, expect 84", r)
	}
	if r := s.GetMatrixWidth(); r != 24 {
		t.Fatalf("GetMatrixWidth = %v, expect 24", r)
	}
	if r := s.GetMatrixHeight(); r != 24 {
		t.Fatalf("GetMatrixHeight = %v, expect 24", r)
	}
	if r := s.GetDataLengthForInterleavedBlock(0); r != 102 {
		t.Fatalf("GetDataLengthForInterleavedBlock = %v, expect 102", r)
	}
	if r := s.GetErrorLengthForInterleavedBlock(0); r != 42 {
		t.Fatalf("GetErrorLengthForInterleavedBlock = %v, expect 42", r)
	}
}

func TestSymbolInfo_Lookup(t *testing.T) {
	_, e := LookupSymbolInfo(1559, ShapeForceNone, nil, nil, true)
	if e == nil {
		t.Fatalf("SymbolInfo_Lookup must be error")
	}
	r, e := LookupSymbolInfo(1559, ShapeForceNone, nil, nil, false)
	if r != nil || e != nil {
		t.Fatalf("SymbolInfo_Lookup = (%v, %v), expect (nil, nil)", r, e)
	}

	r, e = LookupSymbolInfo(10, ShapeForceSquare, nil, nil, true)
	if e != nil {
		t.Fatalf("SymbolInfo_Lookup returns error: %v", e)
	}
	if r == nil {
		t.Fatalf("SymbolInfo_Lookup returns nil")
	}
	if r.rectangular {
		t.Fatalf("SymbolInfo_Lookup shape must be square, %v", r)
	}
	if r.dataCapacity != 12 {
		t.Fatalf("SymbolInfo_Lookup data capacity != 12, %v", r)
	}

	r, e = LookupSymbolInfo(5, ShapeForceRectangle, nil, nil, true)
	if e != nil {
		t.Fatalf("SymbolInfo_Lookup returns error: %v", e)
	}
	if r == nil {
		t.Fatalf("SymbolInfo_Lookup returns nil")
	}
	if !r.rectangular {
		t.Fatalf("SymbolInfo_Lookup shape must be rectangular, %v", r)
	}
	if r.dataCapacity != 5 {
		t.Fatalf("SymbolInfo_Lookup data capacity != 5, %v", r)
	}
	if w, h := r.GetSymbolDataWidth(), r.GetSymbolDataHeight(); w != 16 || h != 6 {
		t.Fatalf("SymbolInfo_Lookup symbol datasize = %vx%v, expect 16x6", w, h)
	}

	minSize, _ := model.NewDimension(32, 10)
	r, e = LookupSymbolInfo(10, ShapeForceNone, minSize, nil, true)
	if e != nil {
		t.Fatalf("SymbolInfo_Lookup returns error: %v", e)
	}
	if r == nil {
		t.Fatalf("SymbolInfo_Lookup returns nil")
	}
	if w, h := r.GetSymbolWidth(), r.GetSymbolHeight(); w != 36 || h != 12 {
		t.Fatalf("SymbolInfo_Lookup symbol size = %vx%v, expect 36x12", w, h)
	}

	maxSize, _ := model.NewDimension(30, 20)
	r, e = LookupSymbolInfo(10, ShapeForceNone, nil, maxSize, true)
	if e != nil {
		t.Fatalf("SymbolInfo_Lookup returns error: %v", e)
	}
	if r == nil {
		t.Fatalf("SymbolInfo_Lookup returns nil")
	}
	if w, h := r.GetSymbolWidth(), r.GetSymbolHeight(); w != 16 || h != 16 {
		t.Fatalf("SymbolInfo_Lookup symbol size = %vx%v, expect 16x16", w, h)
	}
}

func TestSymbolInfo_getHorizontalDataRegions(t *testing.T) {
	s := NewSymbolInfo(false, 3, 5, 8, 8, 1)
	if r := s.getHorizontalDataRegions(); r != 1 {
		t.Fatalf("getHorizontalDataRegions = %v, expect 1", r)
	}

	s.dataRegions = 2
	if r := s.getHorizontalDataRegions(); r != 2 {
		t.Fatalf("getHorizontalDataRegions = %v, expect 2", r)
	}

	s.dataRegions = 4
	if r := s.getHorizontalDataRegions(); r != 2 {
		t.Fatalf("getHorizontalDataRegions = %v, expect 2", r)
	}

	s.dataRegions = 16
	if r := s.getHorizontalDataRegions(); r != 4 {
		t.Fatalf("getHorizontalDataRegions = %v, expect 4", r)
	}

	s.dataRegions = 36
	if r := s.getHorizontalDataRegions(); r != 6 {
		t.Fatalf("getHorizontalDataRegions = %v, expect 6", r)
	}

	s.dataRegions = 0
	if r := s.getHorizontalDataRegions(); r != 0 {
		t.Fatalf("getHorizontalDataRegions = %v, expect 0", r)
	}

	for _, s := range symbols {
		r := s.getHorizontalDataRegions()
		if r == 0 {
			t.Fatalf("getHorizontalDataRegions == 0, SymbolInfo=%v", s)
		}
	}
}

func TestSymbolInfo_getVerticalDataRegions(t *testing.T) {
	s := NewSymbolInfo(false, 3, 5, 8, 8, 1)
	if r := s.getVerticalDataRegions(); r != 1 {
		t.Fatalf("getVerticalDataRegions = %v, expect 1", r)
	}

	s.dataRegions = 2
	if r := s.getVerticalDataRegions(); r != 1 {
		t.Fatalf("getVerticalDataRegions = %v, expect 1", r)
	}

	s.dataRegions = 4
	if r := s.getVerticalDataRegions(); r != 2 {
		t.Fatalf("getVerticalDataRegions = %v, expect 2", r)
	}

	s.dataRegions = 36
	if r := s.getVerticalDataRegions(); r != 6 {
		t.Fatalf("getVerticalDataRegions = %v, expect 6", r)
	}

	s.dataRegions = 5
	if r := s.getVerticalDataRegions(); r != 0 {
		t.Fatalf("getVerticalDataRegions = %v, expect 0", r)
	}

	for _, s := range symbols {
		r := s.getVerticalDataRegions()
		if r == 0 {
			t.Fatalf("getVerticalDataRegions == 0, SymbolInfo=%v", s)
		}
	}
}

func TestSymbolInfo_String(t *testing.T) {
	s := NewSymbolInfo(false, 3, 5, 8, 8, 1)
	expect := "Square Symbpl: data region 8x8, symbol size 10x10, symbol data size 8x8, codewords 3+5"
	if str := s.String(); str != expect {
		t.Fatalf("String = \"%v\", expect \"%v\"", str, expect)
	}

	s = NewSymbolInfo(true, 5, 7, 16, 6, 1)
	expect = "Rectangular Symbpl: data region 16x6, symbol size 18x8, symbol data size 16x6, codewords 5+7"
	if str := s.String(); str != expect {
		t.Fatalf("String = \"%v\", expect \"%v\"", str, expect)
	}
}

func TestDatamatrixSymbolInfo144(t *testing.T) {
	s := NewSymbolInfo144()

	if r := s.GetInterleavedBlockCount(); r != 10 {
		t.Fatalf("GetInterleavedBlockCount = %v, expect 10", r)
	}

	if r := s.GetDataLengthForInterleavedBlock(8); r != 156 {
		t.Fatalf("GetDataLengthForInterleavedBlock(8) = %v, expect 156", r)
	}

	if r := s.GetDataLengthForInterleavedBlock(9); r != 155 {
		t.Fatalf("GetDataLengthForInterleavedBlock(9) = %v, expect 155", r)
	}
}

func TestASCIIEncoder_getEncodingMode(t *testing.T) {
	enc := NewASCIIEncoder()
	if r := enc.getEncodingMode(); r != asciiEncodation {
		t.Fatalf("getEncodingMode = %v, expect %v", r, asciiEncodation)
	}
}

func TestEncodeASCIIDigits(t *testing.T) {
	_, e := encodeASCIIDigits('0', 'a')
	if e == nil {
		t.Fatalf("encodeASCIIDigits must be error")
	}

	r, e := encodeASCIIDigits('9', '1')
	if e != nil {
		t.Fatalf("encodeASCIIDigits returns error: %v", e)
	}
	if r != 221 {
		t.Fatalf("encodeASCIIDigits = %v, expect 139", r)
	}
}

func TestASCIIEncoder_encode(t *testing.T) {
	enc := NewASCIIEncoder()

	ctx, _ := NewEncoderContext("12")
	ctx.SignalEncoderChange(asciiEncodation)
	newMode := asciiEncodation
	expect := []byte{142}
	e := enc.encode(ctx)
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	if r := ctx.GetNewEncoding(); r != newMode {
		t.Fatalf("encode newEncoding = %v, expect %v", r, newMode)
	}
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode codewords = %v, expect %v", r, expect)
	}

	ctx, _ = NewEncoderContext("")
	ctx.msg = []byte{'A', 0xff, 0xff, 0xff, 0xff}
	ctx.SignalEncoderChange(asciiEncodation)
	newMode = base256Encodation
	expect = []byte{latchToBase256}
	e = enc.encode(ctx)
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	if r := ctx.GetNewEncoding(); r != newMode {
		t.Fatalf("encode newEncoding = %v, expect %v", r, newMode)
	}
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode codewords = %v, expect %v", r, expect)
	}

	ctx, _ = NewEncoderContext(" 0A 0A")
	ctx.SignalEncoderChange(asciiEncodation)
	newMode = c40Encodation
	expect = []byte{latchToC40}
	e = enc.encode(ctx)
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	if r := ctx.GetNewEncoding(); r != newMode {
		t.Fatalf("encode newEncoding = %v, expect %v", r, newMode)
	}
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode codewords = %v, expect %v", r, expect)
	}

	ctx, _ = NewEncoderContext("*>\r*>\r*>\r")
	ctx.SignalEncoderChange(asciiEncodation)
	newMode = x12Encodation
	expect = []byte{latchToANSIX12}
	e = enc.encode(ctx)
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	if r := ctx.GetNewEncoding(); r != newMode {
		t.Fatalf("encode newEncoding = %v, expect %v", r, newMode)
	}
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode codewords = %v, expect %v", r, expect)
	}

	ctx, _ = NewEncoderContext(" 0a 0a 0a")
	ctx.SignalEncoderChange(asciiEncodation)
	newMode = textEncodation
	expect = []byte{latchToText}
	e = enc.encode(ctx)
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	if r := ctx.GetNewEncoding(); r != newMode {
		t.Fatalf("encode newEncoding = %v, expect %v", r, newMode)
	}
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode codewords = %v, expect %v", r, expect)
	}

	ctx, _ = NewEncoderContext("^^^^^^^^^^^^")
	ctx.SignalEncoderChange(asciiEncodation)
	newMode = edifactEncodation
	expect = []byte{latchToEDIFACT}
	e = enc.encode(ctx)
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	if r := ctx.GetNewEncoding(); r != newMode {
		t.Fatalf("encode newEncoding = %v, expect %v", r, newMode)
	}
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode codewords = %v, expect %v", r, expect)
	}

	ctx, _ = NewEncoderContext("")
	ctx.msg = []byte{128, '0', '0', '0', '0', '0', '0'}
	ctx.SignalEncoderChange(asciiEncodation)
	newMode = asciiEncodation
	expect = []byte{upperShift, 1}
	e = enc.encode(ctx)
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	if r := ctx.GetNewEncoding(); r != newMode {
		t.Fatalf("encode newEncoding = %v, expect %v", r, newMode)
	}
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode codewords = %v, expect %v", r, expect)
	}

	ctx, _ = NewEncoderContext("aa")
	ctx.SignalEncoderChange(asciiEncodation)
	newMode = asciiEncodation
	expect = []byte{0x62}
	e = enc.encode(ctx)
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	if r := ctx.GetNewEncoding(); r != newMode {
		t.Fatalf("encode newEncoding = %v, expect %v", r, newMode)
	}
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode codewords = %v, expect %v", r, expect)
	}
}

func TestBase256Encoder_getEncodingMode(t *testing.T) {
	enc := NewBase256Encoder()
	mode := enc.getEncodingMode()
	if mode != base256Encodation {
		t.Fatalf("getEncodingMode = %v, expect %v", mode, base256Encodation)
	}
}

func TestRandomize255State(t *testing.T) {
	ch := byte(10)
	pos := 0
	expect := byte(11)
	if r := base256Randomize255State(ch, pos); r != expect {
		t.Fatalf("randomize255State(%v,%v) = %v, expect %v", ch, pos, r, expect)
	}

	ch = byte(105)
	pos = 1
	expect = byte(255)
	if r := base256Randomize255State(ch, pos); r != expect {
		t.Fatalf("randomize255State(%v,%v) = %v, expect %v", ch, pos, r, expect)
	}

	ch = byte(25)
	pos = 5
	expect = byte(5)
	if r := base256Randomize255State(ch, pos); r != expect {
		t.Fatalf("randomize255State(%v,%v) = %v, expect %v", ch, pos, r, expect)
	}
}

func unrandom255State(ch byte, pos int) byte {
	pr := ((149 * pos) % 255) + 1
	v := int(ch) - pr
	if v < 0 {
		v += 256
	}
	return byte(v)
}

func TestBase256Encoder_encode(t *testing.T) {
	enc := NewBase256Encoder()

	ctx, _ := NewEncoderContext("")
	ctx.msg = make([]byte, 1560)
	e := enc.encode(ctx)
	if e == nil {
		t.Fatalf("encode must be error")
	}

	ctx, _ = NewEncoderContext("")
	ctx.SignalEncoderChange(base256Encodation)
	ctx.msg = make([]byte, 1556)
	e = enc.encode(ctx)
	if e == nil {
		t.Fatalf("encode must be error")
	}

	ctx, _ = NewEncoderContext("")
	ctx.SignalEncoderChange(base256Encodation)
	ctx.msg = make([]byte, 250)
	for i := range ctx.msg {
		ctx.msg[i] = 'A'
	}
	e = enc.encode(ctx)
	if r := ctx.GetCodewordCount(); r != 252 {
		t.Fatalf("encode codeword count = %v, expect 252", r)
	}
	if r := unrandom255State(ctx.codewords[0], 1); r != 250 {
		t.Fatalf("encode unrandom([0]) = %v, expect 250", r)
	}
	if r := unrandom255State(ctx.codewords[1], 2); r != 0 {
		t.Fatalf("encode unrandom([1]) = %v, expect 0", r)
	}
	for i := 2; i < len(ctx.codewords); i++ {
		if r := unrandom255State(ctx.codewords[i], i+1); r != 'A' {
			t.Fatalf("encode urandom([%d]) = %v, expect %v", i, r, 'A')
		}
	}

	ctx, _ = NewEncoderContext("")
	ctx.SignalEncoderChange(base256Encodation)
	ctx.msg = make([]byte, 250)
	for i := 0; i < 100; i++ {
		ctx.msg[i] = 'A'
	}
	for i := 0; i < 10; i++ {
		ctx.msg[100+i] = '0'
	}
	e = enc.encode(ctx)
	if r := ctx.GetNewEncoding(); r != asciiEncodation {
		t.Fatalf("encode newEncoding = %v, expect %v", r, asciiEncodation)
	}
	if r := ctx.GetCodewordCount(); r != 101 {
		t.Fatalf("encode codeword count = %v, expect 101", r)
	}
	if r := unrandom255State(ctx.codewords[0], 1); r != 100 {
		t.Fatalf("encode unrandom([0]) = %v, expect 100", r)
	}
	for i := 1; i < len(ctx.codewords); i++ {
		if r := unrandom255State(ctx.codewords[i], i+1); r != 'A' {
			t.Fatalf("encode urandom([%d]) = %v, expect %v", i, r, 'A')
		}
	}
}

func TestC40Encoder_getEncodingMode(t *testing.T) {
	enc := NewC40Encoder()
	if r := enc.getEncodingMode(); r != c40Encodation {
		t.Fatalf("getEncodingMode %v, expect %v", r, c40Encodation)
	}
}

func TestC40EncodeToCodewords(t *testing.T) {
	sb := []byte{3, 4, 5}
	r := c40EncodeToCodewords(sb)
	expect := []byte{19, 102}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("c40EncodeToCodewords = %v, expect %v", r, expect)
	}
}

func testC40EncodeChar(t testing.TB, c byte, expn int, expb []byte) {
	t.Helper()
	n, b := c40EncodeChar(c, make([]byte, 0))
	if n != expn {
		t.Fatalf("c40EncodeChar(%v) num=%v, expect %v", c, n, expn)
	}
	if !reflect.DeepEqual(b, expb) {
		t.Fatalf("c40EncodeChar(%v) buffer=%v, expect %v", c, b, expb)
	}
}

func TestC40EncodeChar(t *testing.T) {
	testC40EncodeChar(t, ' ', 1, []byte{3})
	testC40EncodeChar(t, '5', 1, []byte{9})
	testC40EncodeChar(t, 'K', 1, []byte{24})
	testC40EncodeChar(t, '\n', 2, []byte{0, 10})
	testC40EncodeChar(t, '%', 2, []byte{1, 4})
	testC40EncodeChar(t, '=', 2, []byte{1, 18})
	testC40EncodeChar(t, '^', 2, []byte{1, 25})
	testC40EncodeChar(t, 'i', 2, []byte{2, 9})
	testC40EncodeChar(t, 0xda, 3, []byte{1, 0x1e, 39})
	testC40EncodeChar(t, 0x8f, 4, []byte{1, 0x1e, 0, 0x0f})
}

func TestC40HandleEOD(t *testing.T) {

	ctx, _ := NewEncoderContext("")
	ctx.SignalEncoderChange(c40Encodation)
	e := c40HandleEOD(ctx, make([]byte, 3000))
	if e == nil {
		t.Fatalf("c40HandleEOD must be error")
	}

	ctx, _ = NewEncoderContext("")
	ctx.SignalEncoderChange(c40Encodation)
	e = c40HandleEOD(ctx, make([]byte, 10))
	if e == nil {
		t.Fatalf("c40HandleEOD must be error")
	}

	ctx, _ = NewEncoderContext("     000000")
	ctx.pos = 5
	ctx.SignalEncoderChange(c40Encodation)
	e = c40HandleEOD(ctx, []byte{3, 3, 3, 3, 3})
	if e != nil {
		t.Fatalf("c40HandleEOD returns error: %v", e)
	}
	expect := []byte{19, 60, 19, 57, 254}
	if cws := ctx.GetCodewords(); !reflect.DeepEqual(cws, expect) {
		t.Fatalf("c40HandleEOD codewords=%v, expect=%v", cws, expect)
	}
	if ctx.pos != 5 {
		t.Fatalf("c40HandleEOD ctx.pos = %v, expect 6", ctx.pos)
	}

	ctx, _ = NewEncoderContext("       000000")
	ctx.pos = 7
	ctx.SignalEncoderChange(c40Encodation)
	e = c40HandleEOD(ctx, []byte{3, 3, 3, 3, 3, 3, 3})
	if e != nil {
		t.Fatalf("c40HandleEOD returns error: %v", e)
	}
	expect = []byte{19, 60, 19, 60, 254}
	if cws := ctx.GetCodewords(); !reflect.DeepEqual(cws, expect) {
		t.Fatalf("c40HandleEOD codewords=%v, expect=%v", cws, expect)
	}
	if ctx.pos != 6 {
		t.Fatalf("c40HandleEOD ctx.pos = %v, expect 6", ctx.pos)
	}

	ctx, _ = NewEncoderContext("      000000")
	ctx.pos = 6
	ctx.SignalEncoderChange(c40Encodation)
	e = c40HandleEOD(ctx, []byte{3, 3, 3, 3, 3, 3})
	if e != nil {
		t.Fatalf("c40HandleEOD returns error: %v", e)
	}
	expect = []byte{19, 60, 19, 60, 254}
	if cws := ctx.GetCodewords(); !reflect.DeepEqual(cws, expect) {
		t.Fatalf("c40HandleEOD codewords=%v, expect=%v", cws, expect)
	}
	if ctx.pos != 6 {
		t.Fatalf("c40HandleEOD ctx.pos = %v, expect 6", ctx.pos)
	}
}

func TestC40Encoder_encode(t *testing.T) {
	enc := NewC40Encoder()

	ctx, _ := NewEncoderContext("0A 0A 0A 0A 0A")
	dim, _ := model.NewDimension(10, 10)
	ctx.SetSizeConstraints(dim, dim)
	e := enc.encode(ctx)
	if e == nil {
		t.Fatalf("encode must be error")
	}

	ctx, _ = NewEncoderContext("0A 0A 0A 0A 0A")
	ctx.SignalEncoderChange(c40Encodation)
	expect := []byte{27, 52, 27, 52, 27, 52, 27, 52, 254}
	e = enc.encode(ctx)
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	if cws := ctx.GetCodewords(); !reflect.DeepEqual(cws, expect) {
		t.Fatalf("encode codewords=%v, expect=%v", cws, expect)
	}

	ctx, _ = NewEncoderContext(" A A A A A A000000")
	ctx.SignalEncoderChange(c40Encodation)
	expect = []byte{20, 244, 88, 7, 20, 244, 88, 7, 254}
	e = enc.encode(ctx)
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	if cws := ctx.GetCodewords(); !reflect.DeepEqual(cws, expect) {
		t.Fatalf("encode codewords=%v, expect=%v", cws, expect)
	}
	if ctx.pos != 12 {
		t.Fatalf("encode context.pos = %v, expect 12", ctx.pos)
	}
}

func TestEdifactEncoder_getEncodingMode(t *testing.T) {
	enc := NewEdifactEncoder()
	if r := enc.getEncodingMode(); r != edifactEncodation {
		t.Fatalf("getEncodingMode = %v, expect %v", r, edifactEncodation)
	}
}

func TestEdifactEncodeToCodewords(t *testing.T) {
	_, e := edifactEncodeToCodewords([]byte{})
	if e == nil {
		t.Fatalf("edifactEncodeToCodewords must be error")
	}

	sb, e := edifactEncodeToCodewords([]byte{10})
	expect := []byte{40}
	if e != nil {
		t.Fatalf("edifactEncodeToCodewords returns error: %v", e)
	}
	if !reflect.DeepEqual(sb, expect) {
		t.Fatalf("edifactEncodeToCodewords = %v, expect %v", sb, expect)
	}

	sb, e = edifactEncodeToCodewords([]byte{10, 20, 30, 40})
	expect = []byte{41, 71, 168}
	if e != nil {
		t.Fatalf("edifactEncodeToCodewords returns error: %v", e)
	}
	if !reflect.DeepEqual(sb, expect) {
		t.Fatalf("edifactEncodeToCodewords = %v, expect %v", sb, expect)
	}
}

func TestEdifactEncodeChar(t *testing.T) {
	sb := make([]byte, 0)

	_, e := edifactEncodeChar(31, sb)
	if e == nil {
		t.Fatalf("edifactEncodeChar must be error")
	}

	_, e = edifactEncodeChar(95, sb)
	if e == nil {
		t.Fatalf("edifactEncodeChar must be error")
	}

	r, e := edifactEncodeChar(32, sb)
	if e != nil {
		t.Fatalf("edifactEncodeChar returns error: %v", e)
	}
	if !reflect.DeepEqual(r, []byte{32}) {
		t.Fatalf("edifactEncodeChar = %v, expect [32]", r)
	}

	r, e = edifactEncodeChar(63, sb)
	if e != nil {
		t.Fatalf("edifactEncodeChar returns error: %v", e)
	}
	if !reflect.DeepEqual(r, []byte{63}) {
		t.Fatalf("edifactEncodeChar = %v, expect [63]", r)
	}

	r, e = edifactEncodeChar(64, sb)
	if e != nil {
		t.Fatalf("edifactEncodeChar returns error: %v", e)
	}
	if !reflect.DeepEqual(r, []byte{0}) {
		t.Fatalf("edifactEncodeChar = %v, expect [0]", r)
	}

	r, e = edifactEncodeChar(94, sb)
	if e != nil {
		t.Fatalf("edifactEncodeChar returns error: %v", e)
	}
	if !reflect.DeepEqual(r, []byte{30}) {
		t.Fatalf("edifactEncodeChar = %v, expect [30]", r)
	}
}

func TestEdifactHandleEOD(t *testing.T) {
	ctx, _ := NewEncoderContext("")
	ctx.SignalEncoderChange(edifactEncodation)
	e := edifactHandleEOD(ctx, []byte{})
	if e != nil {
		t.Fatalf("edifactHandleEOD returns error: %v", e)
	}
	if r := ctx.GetCodewordCount(); r != 0 {
		t.Fatalf("context codeword count = %v, expect 0", r)
	}

	ctx, _ = NewEncoderContext("")
	ctx.SignalEncoderChange(edifactEncodation)
	ctx.codewords = make([]byte, 1559)
	e = edifactHandleEOD(ctx, []byte{31})
	if e == nil {
		t.Fatalf("edifactHandleEOD must be error")
	}

	ctx, _ = NewEncoderContext("@")
	ctx.SignalEncoderChange(edifactEncodation)
	ctx.codewords = make([]byte, 1558)
	e = edifactHandleEOD(ctx, []byte{31})
	if e == nil {
		t.Fatalf("edifactHandleEOD must be error")
	}

	ctx, _ = NewEncoderContext("@@@")
	ctx.SignalEncoderChange(edifactEncodation)
	ctx.pos = 1
	ctx.codewords = make([]byte, 3)
	e = edifactHandleEOD(ctx, []byte{31})
	if e != nil {
		t.Fatalf("edifactHandleEOD returns error: %v", e)
	}
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, []byte{0, 0, 0}) {
		t.Fatalf("context codewords = %v, expect [0 0 0]", r)
	}

	ctx, _ = NewEncoderContext("AAAA")
	ctx.SignalEncoderChange(edifactEncodation)
	ctx.pos = 4
	e = edifactHandleEOD(ctx, []byte{1, 1, 1, 1, 31})
	if e == nil {
		t.Fatalf("edifactHandleEOD must be error")
	}

	ctx, _ = NewEncoderContext("AA")
	ctx.SignalEncoderChange(edifactEncodation)
	ctx.pos = 2
	ctx.codewords = make([]byte, 1557)
	e = edifactHandleEOD(ctx, []byte{1, 1, 31})
	if e == nil {
		t.Fatalf("edifactHandleEOD must be error")
	}

	ctx, _ = NewEncoderContext("??")
	ctx.SignalEncoderChange(edifactEncodation)
	ctx.pos = 2
	e = edifactHandleEOD(ctx, []byte{63, 63, 31})
	if e != nil {
		t.Fatalf("edifactHandleEOD returns error: %v", e)
	}
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, []byte{255, 247, 192}) {
		t.Fatalf("context codewords = %v, expect [255 247 192]", r)
	}

	ctx, _ = NewEncoderContext("??")
	ctx.SignalEncoderChange(edifactEncodation)
	ctx.pos = 2
	ctx.codewords = make([]byte, 1)
	e = edifactHandleEOD(ctx, []byte{63, 63, 31})
	if e != nil {
		t.Fatalf("edifactHandleEOD returns error: %v", e)
	}
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, []byte{0}) {
		t.Fatalf("context codewords = %v, expect [0]", r)
	}
	if ctx.pos != 0 {
		t.Fatalf("context pos = %v, expect 0", ctx.pos)
	}
}

func TestEdifactEncoder_encode(t *testing.T) {
	enc := NewEdifactEncoder()

	ctx, _ := NewEncoderContext("~")
	e := enc.encode(ctx)
	if e == nil {
		t.Fatalf("encode must be error")
	}

	ctx, _ = NewEncoderContext("AAAA00000000")
	e = enc.encode(ctx)
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	expect := []byte{4, 16, 65, 124}
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode codewords = %v, expect %v", r, expect)
	}
	if ctx.pos != 4 {
		t.Fatalf("encode context.pos = %v, expect 4", ctx.pos)
	}
	if r := ctx.GetNewEncoding(); r != asciiEncodation {
		t.Fatalf("encode context.newEncoding = %v, expect %v", r, asciiEncodation)
	}
}

func TestTextEncoder_getEncodingMode(t *testing.T) {
	enc := NewTextEncoder()
	if r := enc.getEncodingMode(); r != textEncodation {
		t.Fatalf("getEncodingMode = %v, expect %v", r, textEncodation)
	}
}

func testTextEncodeChar(t testing.TB, c byte, expn int, expb []byte) {
	t.Helper()
	n, b := textEncodeChar(c, []byte{})
	if n != expn {
		t.Fatalf("textEncodeChar(%v) n = %v, expect %v", c, n, expn)
	}
	if !reflect.DeepEqual(b, expb) {
		t.Fatalf("textEncodeChar(%v) bs = %v, expect %v", c, b, expb)
	}
}

func TestTextEncodeChar(t *testing.T) {
	testTextEncodeChar(t, ' ', 1, []byte{3})
	testTextEncodeChar(t, '0', 1, []byte{4})
	testTextEncodeChar(t, '9', 1, []byte{13})
	testTextEncodeChar(t, 'a', 1, []byte{14})
	testTextEncodeChar(t, 'z', 1, []byte{39})
	testTextEncodeChar(t, '\n', 2, []byte{0, 10})
	testTextEncodeChar(t, '*', 2, []byte{1, 9})
	testTextEncodeChar(t, '=', 2, []byte{1, 18})
	testTextEncodeChar(t, '^', 2, []byte{1, 25})
	testTextEncodeChar(t, '`', 2, []byte{2, 0})
	testTextEncodeChar(t, 'A', 2, []byte{2, 1})
	testTextEncodeChar(t, 'Z', 2, []byte{2, 26})
	testTextEncodeChar(t, '~', 2, []byte{2, 30})
	testTextEncodeChar(t, 0xb0, 3, []byte{1, 0x1e, 4})
	testTextEncodeChar(t, 0xfe, 4, []byte{1, 0x1e, 2, 30})
}

func TestTextEncoder_encode(t *testing.T) {
	enc := NewTextEncoder()
	ctx, _ := NewEncoderContext("Label")
	ctx.SignalEncoderChange(textEncodation)

	e := enc.encode(ctx)
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	if ctx.HasMoreCharacters() {
		t.Fatalf("context HasMoreCharacters = true, expect false")
	}
	expect := []byte{14, 111, 96, 170, 254}
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, expect) {
		t.Fatalf("context codewords = %v, expect %v", r, expect)
	}
}

func TestX12Encoder_getEncodingMode(t *testing.T) {
	enc := NewX12Encoder()
	if r := enc.getEncodingMode(); r != x12Encodation {
		t.Fatalf("getEncodingMode != %v, expect %v", r, x12Encodation)
	}
}

func testX12EncodeChar(t testing.TB, c, expect byte) {
	t.Helper()
	sb, e := x12EncodeChar(c, []byte{})
	if e != nil {
		t.Fatalf("x12EncodeChar(%v) returns error: %v", c, e)
	}
	if !reflect.DeepEqual(sb, []byte{expect}) {
		t.Fatalf("x12EncodeChar(%v) sb = %v, expect [%v]", c, sb, expect)
	}
}

func TestX12EncodeChar(t *testing.T) {
	_, e := x12EncodeChar('^', []byte{})
	if e == nil {
		t.Fatalf("x12EncodeChar must be error")
	}

	testX12EncodeChar(t, '\r', 0)
	testX12EncodeChar(t, '*', 1)
	testX12EncodeChar(t, '>', 2)
	testX12EncodeChar(t, ' ', 3)
	testX12EncodeChar(t, '0', 4)
	testX12EncodeChar(t, '9', 13)
	testX12EncodeChar(t, 'A', 14)
	testX12EncodeChar(t, 'Z', 39)
}

func TestX12HandleEOD(t *testing.T) {
	ctx, _ := NewEncoderContext("")
	ctx.codewords = make([]byte, 1559)
	e := x12HandleEOD(ctx, []byte{})
	if e == nil {
		t.Fatalf("x12HandleEOD must be error")
	}

	ctx, _ = NewEncoderContext("AAA0")
	ctx.symbolInfo = symbols[10]
	ctx.pos = 4
	ctx.codewords = []byte{89, 191}
	e = x12HandleEOD(ctx, []byte{1})
	if e != nil {
		t.Fatalf("x12HandleEOD returns error: %v", e)
	}
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, []byte{89, 191, 254}) {
		t.Fatalf("context codewords = %v, expect [89 191 254]", r)
	}
	if ctx.pos != 3 {
		t.Fatalf("context pos = %v, expect 3", ctx.pos)
	}
}

func TestX12Encoder_encode(t *testing.T) {
	enc := NewX12Encoder()

	ctx, _ := NewEncoderContext("^")
	ctx.SignalEncoderChange(x12Encodation)
	e := enc.encode(ctx)
	if e == nil {
		t.Fatalf("encode must be error")
	}

	ctx, _ = NewEncoderContext("AAA000000")
	ctx.SignalEncoderChange(x12Encodation)
	e = enc.encode(ctx)
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	expect := []byte{89, 191, 254}
	if r := ctx.GetCodewords(); !reflect.DeepEqual(r, expect) {
		t.Fatalf("context codewords = %v, expect %v", r, expect)
	}
	if ctx.pos != 3 {
		t.Fatalf("context pos = %v, expect 3", ctx.pos)
	}
	if r := ctx.GetNewEncoding(); r != asciiEncodation {
		t.Fatalf("context nextEncoding = %v, expect %v", r, asciiEncodation)
	}
}

func TestDefaultPlacement_module(t *testing.T) {
	cw := make([]byte, 8)
	cw[0] = 255
	cw[1] = 0xaa
	cw[2] = 255
	p := NewDefaultPlacement(cw, 8, 8)

	p.module(0, 0, 1, 1)
	if p.bits[0] != 1 {
		t.Fatalf("module(0,0) bits[0]=%v, expect 1", p.bits[0])
	}
	p.module(0, 1, 1, 2)
	if p.bits[1] != 0 {
		t.Fatalf("module(0,0) bits[1]=%v, expect 0", p.bits[1])
	}

	p.module(2, -2, 0, 1)
	if p.bits[8*2+8-2] != 1 {
		t.Fatalf("module(0,0) bits[1]=%v, expect 1", p.bits[1])
	}

	p.module(-2, 2, 2, 1)
	if p.bits[8*(8-2)+2] != 1 {
		t.Fatalf("module(0,0) bits[1]=%v, expect 1", p.bits[1])
	}
}

func testBits(t testing.TB, p *DefaultPlacement, x, y int, expect int8) {
	t.Helper()
	pos := p.numcols*y + x
	bits := p.getBits()
	if r := bits[pos]; r != expect {
		t.Fatalf("bits(%v,%v) = %v, expect %v", x, y, r, expect)
	}
}

func TestDefaultPlacement_utah(t *testing.T) {
	cw := make([]byte, 12)
	cw[0] = 0x55
	cw[1] = 0xaa
	cw[2] = 0x55
	cw[3] = 0xaa
	p := NewDefaultPlacement(cw, 10, 10)

	p.utah(4, 0, 0)
	testBits(t, p, 8, 0, 0)
	testBits(t, p, 9, 0, 1)
	testBits(t, p, 8, 1, 0)
	testBits(t, p, 9, 1, 1)
	testBits(t, p, 0, 3, 0)
	testBits(t, p, 8, 2, 1)
	testBits(t, p, 9, 2, 0)
	testBits(t, p, 0, 4, 1)

	p.utah(2, 2, 1)
	testBits(t, p, 0, 0, 1)
	testBits(t, p, 1, 0, 0)
	testBits(t, p, 0, 1, 1)
	testBits(t, p, 1, 1, 0)
	testBits(t, p, 2, 1, 1)
	testBits(t, p, 0, 2, 0)
	testBits(t, p, 1, 2, 1)
	testBits(t, p, 2, 2, 0)

	p.utah(0, 4, 2)
	testBits(t, p, 0, 8, 0)
	testBits(t, p, 1, 8, 1)
	testBits(t, p, 0, 9, 0)
	testBits(t, p, 1, 9, 1)
	testBits(t, p, 2, 9, 0)
	testBits(t, p, 2, 0, 1)
	testBits(t, p, 3, 0, 0)
	testBits(t, p, 4, 0, 1)

	p.utah(1, 7, 3)
	testBits(t, p, 3, 9, 1)
	testBits(t, p, 4, 9, 0)
	testBits(t, p, 5, 0, 1)
	testBits(t, p, 6, 0, 0)
	testBits(t, p, 7, 0, 1)
	testBits(t, p, 5, 1, 0)
	testBits(t, p, 6, 1, 1)
	testBits(t, p, 7, 1, 0)

	p.utah(3, 5, 4)
	testBits(t, p, 3, 1, 0)
	testBits(t, p, 4, 1, 0)
	testBits(t, p, 3, 2, 0)
	testBits(t, p, 4, 2, 0)
	testBits(t, p, 5, 2, 0)
	testBits(t, p, 3, 3, 0)
	testBits(t, p, 4, 3, 0)
	testBits(t, p, 5, 3, 0)
}

func TestDefaultPlacement_corner1(t *testing.T) {
	cw := make([]byte, 18)
	cw[7] = 0x55
	p := NewDefaultPlacement(cw, 12, 12)
	p.corner1(7)
	testBits(t, p, 0, 11, 0)
	testBits(t, p, 1, 11, 1)
	testBits(t, p, 2, 11, 0)
	testBits(t, p, 10, 0, 1)
	testBits(t, p, 11, 0, 0)
	testBits(t, p, 11, 1, 1)
	testBits(t, p, 11, 2, 0)
	testBits(t, p, 11, 3, 1)
}

func TestDefaultPlacement_corner2(t *testing.T) {
	cw := make([]byte, 24)
	cw[7] = 0x55
	p := NewDefaultPlacement(cw, 14, 14)
	p.corner2(7)
	testBits(t, p, 0, 11, 0)
	testBits(t, p, 0, 12, 1)
	testBits(t, p, 0, 13, 0)
	testBits(t, p, 10, 0, 1)
	testBits(t, p, 11, 0, 0)
	testBits(t, p, 12, 0, 1)
	testBits(t, p, 13, 0, 0)
	testBits(t, p, 13, 1, 1)
}

func TestDefaultPlacement_corner3(t *testing.T) {
	cw := make([]byte, 21)
	cw[0] = 0x55
	p := NewDefaultPlacement(cw, 28, 6)
	p.corner3(0)
	testBits(t, p, 0, 5, 0)
	testBits(t, p, 0, 4, 1)
	testBits(t, p, 0, 3, 0)
	testBits(t, p, 26, 0, 1)
	testBits(t, p, 27, 0, 0)
	testBits(t, p, 27, 1, 1)
	testBits(t, p, 27, 2, 0)
	testBits(t, p, 27, 3, 1)
}

func TestDefaultPlacement_corner4(t *testing.T) {
	cw := make([]byte, 12)
	cw[6] = 0x55
	p := NewDefaultPlacement(cw, 16, 6)
	p.corner4(6)
	testBits(t, p, 0, 5, 0)
	testBits(t, p, 15, 5, 1)
	testBits(t, p, 13, 0, 0)
	testBits(t, p, 14, 0, 1)
	testBits(t, p, 15, 0, 0)
	testBits(t, p, 13, 1, 1)
	testBits(t, p, 14, 1, 0)
	testBits(t, p, 15, 1, 1)
}

func testPlace(t testing.TB, p *DefaultPlacement, m *model.BitMatrix) {
	t.Helper()
	col := p.getNumcols()
	row := p.getNumrows()

	if w, h := m.GetWidth(), m.GetHeight(); col != w || row != h {
		t.Fatalf("DefaultPlacement(%vx%v) numcols/numrows expect %vx%v", col, row, w, h)
	}

	p.Place()

	for j := 0; j < row; j++ {
		for i := 0; i < col; i++ {
			if a, b := p.GetBit(i, j), m.Get(i, j); a != b {
				t.Fatalf("DefaultPlacement(%vx%v) bits[%v,%v] =%v, expect %v", col, row, i, j, a, b)
			}
		}
	}
}

func TestDefaultPlacement_Place(t *testing.T) {
	cw := make([]byte, 24)
	for i := 0; i < len(cw); i++ {
		cw[i] = 0xaa
	}

	p := NewDefaultPlacement(cw[:12], 10, 10)
	expect, _ := model.ParseStringToBitMatrix(""+
		"##    ##  ##  ####  \n"+
		"##  ####    ##  ##  \n"+
		"  ##  ##  ####    ##\n"+
		"####    ##  ##  ####\n"+
		"  ##  ####    ##  ##\n"+
		"    ##  ##  ####    \n"+
		"  ####    ##  ##  ##\n"+
		"##  ##  ####    ##  \n"+
		"##    ##  ##  ####  \n"+
		"##  ####    ##    ##\n"+
		"", "##", "  ")
	testPlace(t, p, expect)

	p = NewDefaultPlacement(cw[:18], 12, 12)
	expect, _ = model.ParseStringToBitMatrix(""+
		"##    ##  ##  ####    ##\n"+
		"##  ####    ##  ##  ##  \n"+
		"  ##  ##  ####    ##  ##\n"+
		"####    ##  ##  ####    \n"+
		"  ##  ####    ##  ##  ##\n"+
		"    ##  ##  ####    ##  \n"+
		"  ####    ##  ##  ####  \n"+
		"##  ##  ####    ##  ##  \n"+
		"##    ##  ##  ####    ##\n"+
		"##  ####    ##  ##  ####\n"+
		"  ##  ##  ####    ##  ##\n"+
		"##  ##  ##  ##  ####    \n", "##", "  ")
	testPlace(t, p, expect)

	p = NewDefaultPlacement(cw[:24], 14, 14)
	expect, _ = model.ParseStringToBitMatrix(""+
		"##    ##  ##  ####    ##  ##\n"+
		"##  ####    ##  ##  ####    \n"+
		"  ##  ##  ####    ##  ##  ##\n"+
		"####    ##  ##  ####    ##  \n"+
		"  ##  ####    ##  ##  ####  \n"+
		"    ##  ##  ####    ##  ##  \n"+
		"  ####    ##  ##  ####    ##\n"+
		"##  ##  ####    ##  ##  ####\n"+
		"##    ##  ##  ####    ##  ##\n"+
		"##  ####    ##  ##  ####    \n"+
		"  ##  ##  ####    ##  ##  ##\n"+
		"####    ##  ##  ####    ##  \n"+
		"  ##  ####    ##  ##  ####  \n"+
		"##  ##  ##  ####    ##    ##\n"+
		"", "##", "  ")
	testPlace(t, p, expect)

	p = NewDefaultPlacement(cw[:21], 28, 6)
	expect, _ = model.ParseStringToBitMatrix(""+
		"##    ##  ##  ####    ##  ##  ####    ##  ##  ####    ##\n"+
		"##  ####    ##  ##  ####    ##  ##  ####    ##  ##  ##  \n"+
		"  ##  ##  ####    ##  ##  ####    ##  ##  ####    ##  ##\n"+
		"####    ##  ##  ####    ##  ##  ####    ##  ##  ####    \n"+
		"  ##  ####    ##  ##  ####    ##  ##  ####    ##  ##  ##\n"+
		"##  ##  ##  ####    ##  ##  ####    ##  ##  ####    ##  \n"+
		"", "##", "  ")
	testPlace(t, p, expect)

	p = NewDefaultPlacement(cw[:12], 16, 6)
	expect, _ = model.ParseStringToBitMatrix(""+
		"##    ##  ##  ####    ##  ##  ##\n"+
		"##  ####    ##  ##  ####    ##  \n"+
		"  ##  ##  ####    ##  ##  ####  \n"+
		"####    ##  ##  ####    ##  ##  \n"+
		"  ##  ####    ##  ##  ####    ##\n"+
		"##  ##  ##  ####    ##  ##  ##  \n"+
		"", "##", "  ")
	testPlace(t, p, expect)

}

func TestModuleSize(t *testing.T) {
	image, _ := model.NewBitMatrix(10, 10)
	leftTopBlack := []int{3, 3}

	_, e := moduleSize(leftTopBlack, image)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("moduleSize must be NotFoundException, %T", e)
	}

	image.SetRegion(3, 3, 7, 7)
	_, e = moduleSize(leftTopBlack, image)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("moduleSize must be NotFoundException, %T", e)
	}

	image.Clear()
	image.SetRegion(3, 3, 3, 3)
	m, e := moduleSize(leftTopBlack, image)
	if e != nil {
		t.Fatalf("moduleSize returns error, %v", e)
	}
	if m != 3 {
		t.Fatalf("moduleSize = %v, expect 3", m)
	}
}

func TestExtractPureBits(t *testing.T) {
	image, _ := model.NewBitMatrix(10, 8)

	_, e := extractPureBits(image)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("extractPureBits must be NotFoundException, %T", e)
	}

	image.SetRegion(3, 3, 7, 5)
	_, e = extractPureBits(image)
	if e == nil {
		t.Fatalf("extractPureBits must be error")
	}

	image.Clear()
	image.SetRegion(0, 0, 9, 8)
	_, e = extractPureBits(image)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("extractPureBits must be NotFoundException, %T", e)
	}

	image, _ = model.ParseStringToBitMatrix(dmstr, "##", "  ")
	image = testkit.ExpandBitMatrix(image, 2)
	expect, _ := model.ParseStringToBitMatrix(""+
		"##  ##  ##  ##  ##  ##  ##  ##  ##  \n"+
		"##########      ####  ####        ##\n"+
		"##    ##  ##########    ####    ##  \n"+
		"######  ######        ####  ########\n"+
		"##    ##  ########  ##  ##  ####    \n"+
		"##  ######  ##  ##        ##########\n"+
		"######  ##    ##    ##  ####        \n"+
		"######        ##  ####            ##\n"+
		"####  ##  ####  ##    ##  ##        \n"+
		"####  ##              ##    ########\n"+
		"######    ##        ####            \n"+
		"##  ####  ######  ##########      ##\n"+
		"####  ######    ##      ####        \n"+
		"##  ##########        ##############\n"+
		"##############  ##          ##  ##  \n"+
		"########      ##    ######  ##    ##\n"+
		"##  ##  ##        ##  ########      \n"+
		"####################################\n", "##", "  ")

	b, e := extractPureBits(image)
	if e != nil {
		t.Fatalf("extractPureBits returns error, %v", e)
	}
	for j := 0; j < expect.GetHeight(); j++ {
		for i := 0; i < expect.GetWidth(); i++ {
			if b.Get(i, j) != expect.Get(i, j) {
				t.Fatalf("bits(%v,%v) = %v, expect %v", i, j, b.Get(i, j), expect.Get(i, j))
			}
		}
	}
}

func TestDataMatrixReader_Reset(t *testing.T) {
	d := NewReader()
	d.Reset()
}

func TestDataMatrixReader_DecodePureBarcode(t *testing.T) {
	reader := NewReader()
	hints := model.DecodeHints{
		model.DecodeHintPureBarcode: true,
	}

	img, _ := model.NewBitMatrix(10, 10)
	bmp := testkit.NewBinaryBitmapFromBitMatrix(img)
	_, e := reader.Decode(bmp, hints)
	if e == nil {
		t.Fatalf("Decode must be error")
	}

	img.SetRegion(0, 0, 10, 10)
	bmp = testkit.NewBinaryBitmapFromBitMatrix(img)
	_, e = reader.Decode(bmp, hints)
	if e == nil {
		t.Fatalf("Decode must be error")
	}

	img, _ = model.ParseStringToBitMatrix(dm4strReader, "##", "  ")
	img.SetRegion(5, 5, 10, 10)
	bmp = testkit.NewBinaryBitmapFromBitMatrix(testkit.ExpandBitMatrix(img, 2))
	_, e = reader.Decode(bmp, hints)
	if e == nil {
		t.Fatalf("Decode must be error")
	}

	img, _ = model.ParseStringToBitMatrix(dm4strReader, "##", "  ")
	bmp = testkit.NewBinaryBitmapFromBitMatrix(testkit.ExpandBitMatrix(img, 2))
	result, e := reader.Decode(bmp, hints)
	if e != nil {
		t.Fatalf("Decode returns error, %v", e)
	}
	expect := "Hello World"
	if r := result.GetText(); r != expect {
		t.Fatalf("Decode result=\"%v\", expect \"%v\"", r, expect)
	}
}

func TestDataMatrixReader_DecodeWithoutHints(t *testing.T) {
	reader := NewReader()

	img, _ := model.NewBitMatrix(10, 10)
	bmp := testkit.NewBinaryBitmapFromBitMatrix(img)
	_, e := reader.DecodeWithoutHints(bmp)
	if e == nil {
		t.Fatalf("Decode must be error")
	}

	img.SetRegion(0, 0, 10, 10)
	bmp = testkit.NewBinaryBitmapFromBitMatrix(img)
	_, e = reader.DecodeWithoutHints(bmp)
	if e == nil {
		t.Fatalf("Decode must be error")
	}

	img, _ = model.NewBitMatrix(40, 40)
	bmp = testkit.NewBinaryBitmapFromBitMatrix(img)
	_, e = reader.DecodeWithoutHints(bmp)
	if e == nil {
		t.Fatalf("Decode must be error")
	}

	img, _ = model.ParseStringToBitMatrix(dm4strReader, "##", "  ")
	img.SetRegion(5, 5, 10, 10)
	bmp = testkit.NewBinaryBitmapFromBitMatrix(testkit.ExpandBitMatrix(img, 2))
	_, e = reader.DecodeWithoutHints(bmp)
	if e == nil {
		t.Fatalf("Decode must be error")
	}

	img, _ = model.ParseStringToBitMatrix(dmstr, "##", "  ")
	bmp = testkit.NewBinaryBitmapFromBitMatrix(testkit.ExpandBitMatrix(img, 4))
	result, e := reader.DecodeWithoutHints(bmp)
	if e != nil {
		t.Fatalf("Decode returns error, %v\n", e)
	}
	expect := "Testing C40"
	if r := result.GetText(); r != expect {
		t.Fatalf("Decode result=\"%v\", expect \"%v\"", r, expect)
	}
}

func TestDataMatrixReader_Decode(t *testing.T) {
	reader := NewReader()
	format := model.FormatDataMatrix
	pure := model.DecodeHints{
		model.DecodeHintPureBarcode: true,
	}

	tests := []struct {
		file     string
		wants    string
		hints    model.DecodeHints
		metadata map[model.ResultMetadataType]interface{}
	}{

		{
			"testdata/0123456789.png", "0123456789", nil,
			map[model.ResultMetadataType]interface{}{
				model.MetadataSymbologyIdentifier: "]d1",
			},
		},
		{"testdata/C40.png", "Testing C40", pure, nil},
		{"testdata/EDIFACT.png", "EDIFACTEDIFACT", pure, nil},
		{"testdata/GUID.png", "10f27ce-acb7-4e4e-a7ae-a0b98da6ed4a", nil, nil},
		{"testdata/HelloWorld_Text_L_Kaywa.png", "Hello World", pure, nil},
		{"testdata/HelloWorld_Text_L_Kaywa_1_error_byte.png", "Hello World", pure, nil},
		{"testdata/HelloWorld_Text_L_Kaywa_2_error_byte.png", "Hello World", pure, nil},
		{"testdata/HelloWorld_Text_L_Kaywa_3_error_byte.png", "Hello World", pure, nil},
		{"testdata/HelloWorld_Text_L_Kaywa_4_error_byte.png", "Hello World", pure, nil},
		{"testdata/X12.png", "X12X12X12X12", pure, nil},
		{"testdata/abcd-18x8.png", "abcde", pure, nil},
		{"testdata/abcd-26x12.png", "abcdefghijklm", pure, nil},
		{"testdata/abcd-32x8.png", "abcdef", pure, nil},
		{"testdata/abcd-36x12.png", "abcdefghijklmnopq", pure, nil},
		{"testdata/abcd-36x16.png", "abcdefghijklmnopqrstuvwxyz", pure, nil},
		{"testdata/abcd-48x16.png", "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVW", pure, nil},
		{"testdata/abcd-52x52-IDAutomation.png", "abcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcd", pure, nil},
		{"testdata/abcd-52x52.png", "abcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcd", pure, nil},
		{"testdata/abcdefg-64x64.png", "" +
			"abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890!@#$%^&*(),./\\" +
			"abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890!@#$%^&*(),./\\" +
			"abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890!@#$%^&*(),./\\", pure, nil},
		{"testdata/abcdefg.png", "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890!@#$%^&*(),./\\", pure, nil},
		{"testdata/URL_L_Kayway.png", "http://example.com/", pure, nil},

		{"testdata/01.png", "http://google.com/m", nil, nil},
		{"testdata/02.png", "http://google.com/m", nil, nil},
		{"testdata/04.png", "http://google.com/m", nil, nil},
		{"testdata/05.png", "http://google.com/m", nil, nil},
		{"testdata/06.png", "http://google.com/m", nil, nil},
		{"testdata/07.png", "http://google.com/m", nil, nil},
		{"testdata/08.png", "http://google.com/m", nil, nil},
		{"testdata/09.png", "This is a test of our DataMatrix support using a longer piece of text, and therefore a more dense barcode.", nil, nil},
		{"testdata/10.png", "This is a test of our DataMatrix support using a longer piece of text, and therefore a more dense barcode.", nil, nil},
		{"testdata/12.png", "This is a test of our DataMatrix support using a longer piece of text, and therefore a more dense barcode.", nil, nil},
		{"testdata/13.png", "This is a test of our DataMatrix support using a longer piece of text, and therefore a more dense barcode.", nil, nil},
		{"testdata/14.png", "This is a test of our DataMatrix support using a longer piece of text, and therefore a more dense barcode.", nil, nil},
		{"testdata/15.png", "This is a test of our DataMatrix support using a longer piece of text, and therefore a more dense barcode.", nil, nil},

		{"testdata/3/abcd-36x20.png", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijkl", nil, nil},
		{"testdata/3/abcd-40x26.png", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxy", pure, nil},
		{"testdata/3/abcd-44x20.png", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcd", pure, nil},
		{"testdata/3/abcd-48x8.png", "abcdefghijklmnopqrstuvwxy", nil, nil},
		{"testdata/3/abcd-48x22.png", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzab", nil, nil},
		{"testdata/3/abcd-48x24.png", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmn", nil, nil},
		{"testdata/3/abcd-48x26.png", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabc", nil, nil},
		{"testdata/3/abcd-64x8.png", "abcdefghijklmnopqrstuvwxyzabcdefgh", pure, nil},
		{"testdata/3/abcd-64x12.png", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijk", pure, nil},
		{"testdata/3/abcd-64x16.png", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklm", pure, nil},
		{"testdata/3/abcd-64x20.png", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrst", nil, nil},
		{"testdata/3/abcd-64x24.png", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcd", pure, nil},
		{"testdata/3/abcd-64x26.png", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrs", pure, nil},
		{"testdata/3/abcd-80x8.png", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrst", pure, nil},
		{"testdata/3/abcd-88x12.png", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnop", pure, nil},
		{"testdata/3/abcd-96x8.png", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabc", pure, nil},
		{"testdata/3/abcd-120x8.png", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrst", pure, nil},
		{"testdata/3/abcd-144x8.png", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklmno", pure, nil},
	}
	for _, test := range tests {
		testkit.TestFile(t, reader, test.file, test.wants, format, test.hints, test.metadata)
	}
}

func TestNewDetector(t *testing.T) {
	img, _ := model.NewBitMatrix(1, 1)

	_, e := NewDetector(img)
	if e == nil {
		t.Fatalf("NewDetector must be error")
	}

	img, _ = model.NewBitMatrix(50, 50)
	d, e := NewDetector(img)
	if e != nil {
		t.Fatalf("NewDetector returns error, %v", e)
	}
	if d == nil {
		t.Fatalf("detector is nil")
	}
	if d.image != img {
		t.Fatalf("idetector.image != img")
	}
	if d.rectangleDetector == nil {
		t.Fatalf("detecotr.rectangleDetector is nil")
	}
}

func TestAbs(t *testing.T) {
	if r := abs(0); r != 0 {
		t.Fatalf("abs(0) = %v, expect 0", r)
	}
	if r := abs(10); r != 10 {
		t.Fatalf("abs(0) = %v, expect 10", r)
	}
	if r := abs(-20); r != 20 {
		t.Fatalf("abs(0) = %v, expect 20", r)
	}
}

func TestMax(t *testing.T) {
	if r := max(-1, 10); r != 10 {
		t.Fatalf("max(-1, 10) = %v, expect 10", r)
	}
	if r := max(20, 10); r != 20 {
		t.Fatalf("max(20, 10) = %v, expect 20", r)
	}
}

func TestMin(t *testing.T) {
	if r := min(-1, 10); r != -1 {
		t.Fatalf("min(-1, 10) = %v, expect -1", r)
	}
	if r := min(20, 10); r != 10 {
		t.Fatalf("min(-1, 10) = %v, expect 10", r)
	}
}

func checkResultPoint(r model.ResultPoint, x, y float64) bool {
	return r != nil && r.GetX() == x && r.GetY() == y
}

func TestShiftPoint(t *testing.T) {
	point := model.NewResultPoint(10, 10)
	to := model.NewResultPoint(30, 50)
	r := shiftPoint(point, to, 4)
	if !checkResultPoint(r, 14, 18) {
		t.Fatalf("shiftPoint = %v, expect {14 18}", r)
	}
}

func TestMoveAway(t *testing.T) {
	point := model.NewResultPoint(10, 10)

	r := moveAway(point, 15, 15)
	if !checkResultPoint(r, 9, 9) {
		t.Fatalf("shiftPoint = %v, expect {9 9}", r)
	}
	r = moveAway(point, 5, 15)
	if !checkResultPoint(r, 11, 9) {
		t.Fatalf("shiftPoint = %v, expect {11 9}", r)
	}
	r = moveAway(point, 15, 5)
	if !checkResultPoint(r, 9, 11) {
		t.Fatalf("shiftPoint = %v, expect {9 11}", r)
	}
	r = moveAway(point, 5, 5)
	if !checkResultPoint(r, 11, 11) {
		t.Fatalf("shiftPoint = %v, expect {11 11}", r)
	}
}

func TestDetectSolid1(t *testing.T) {
	img, _ := model.NewBitMatrix(50, 50)
	det, _ := NewDetector(img)
	points := make([]model.ResultPoint, 4)
	points[0] = model.NewResultPoint(10, 10)
	points[1] = model.NewResultPoint(10, 39)
	points[2] = model.NewResultPoint(39, 10)
	points[3] = model.NewResultPoint(39, 39)

	img.SetRegion(10, 10, 30, 30)

	img.Unset(25, 39)
	img.Unset(39, 25)
	img.Unset(25, 10)
	r := det.detectSolid1(points)
	expect := []model.ResultPoint{
		points[2], points[0], points[1], points[3],
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("detectSolid1 = %v, expect %v", r, expect)
	}

	img.Unset(10, 25)
	img.Set(25, 39)
	r = det.detectSolid1(points)
	expect = []model.ResultPoint{
		points[0], points[1], points[3], points[2],
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("detectSolid1 = %v, expect %v", r, expect)
	}

	img.Unset(25, 39)
	img.Set(39, 25)
	r = det.detectSolid1(points)
	expect = []model.ResultPoint{
		points[1], points[3], points[2], points[0],
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("detectSolid1 = %v, expect %v", r, expect)
	}

	img.Unset(39, 25)
	img.Set(25, 10)
	r = det.detectSolid1(points)
	expect = []model.ResultPoint{
		points[3], points[2], points[0], points[1],
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("detectSolid1 = %v, expect %v", r, expect)
	}
}

func TestDetectSolid2(t *testing.T) {
	img, _ := model.NewBitMatrix(50, 50)
	det, _ := NewDetector(img)

	img.SetRegion(10, 10, 5, 30)
	img.SetRegion(20, 10, 5, 5)
	img.SetRegion(30, 10, 5, 5)
	img.SetRegion(35, 15, 5, 5)
	img.SetRegion(35, 25, 5, 5)
	img.SetRegion(10, 35, 30, 5)
	pointA := model.NewResultPoint(10, 10)
	pointB := model.NewResultPoint(10, 39)
	pointC := model.NewResultPoint(39, 39)
	pointD := model.NewResultPoint(34, 10)
	expect := []model.ResultPoint{pointA, pointB, pointC, pointD}

	r := det.detectSolid2([]model.ResultPoint{pointA, pointB, pointC, pointD})
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("detectSolid2 = %v, expect %v", r, expect)
	}

	r = det.detectSolid2([]model.ResultPoint{pointD, pointA, pointB, pointC})
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("detectSolid2 = %v, expect %v", r, expect)
	}
}

func TestCorrectTopRight(t *testing.T) {
	img, _ := model.NewBitMatrix(50, 50)
	det, _ := NewDetector(img)
	points := make([]model.ResultPoint, 4)

	img.SetRegion(20, 0, 5, 30)
	img.SetRegion(30, 0, 5, 5)
	img.SetRegion(40, 0, 6, 5)
	img.SetRegion(45, 5, 5, 5)
	img.SetRegion(45, 15, 5, 5)
	img.SetRegion(20, 25, 30, 5)
	points[0] = model.NewResultPoint(20, 0)
	points[1] = model.NewResultPoint(20, 29)
	points[2] = model.NewResultPoint(49, 29)
	points[3] = model.NewResultPoint(45, 0)
	r := det.correctTopRight(points)
	if r != nil {
		t.Fatalf("correctTopRight must be nil, %v", r)
	}

	img.Clear()
	img.SetRegion(18, 3, 5, 30)
	img.SetRegion(28, 3, 5, 5)
	img.SetRegion(38, 3, 5, 5)
	img.SetRegion(43, 8, 5, 5)
	img.SetRegion(43, 18, 5, 5)
	img.SetRegion(18, 28, 30, 5)
	points[0] = model.NewResultPoint(18, 3)
	points[1] = model.NewResultPoint(18, 32)
	points[2] = model.NewResultPoint(47, 32)
	points[3] = model.NewResultPoint(42, 3)
	r = det.correctTopRight(points)
	if !checkResultPoint(r, 47.8, 3) {
		t.Fatalf("correctTopRight = %v, expect {47.8 3}", r)
	}

	points[3] = model.NewResultPoint(47, 8)
	r = det.correctTopRight(points)
	if !checkResultPoint(r, 47, 2.2) {
		t.Fatalf("correctTopRight = %v, expect {47 2.2}", r)
	}

	img.Clear()
	img.SetRegion(10, 10, 5, 30)
	img.SetRegion(20, 10, 5, 5)
	img.SetRegion(30, 10, 5, 5)
	img.SetRegion(35, 15, 5, 5)
	img.SetRegion(35, 25, 5, 5)
	img.SetRegion(10, 35, 30, 5)
	points[0] = model.NewResultPoint(10, 10)
	points[1] = model.NewResultPoint(10, 39)
	points[2] = model.NewResultPoint(39, 39)
	points[3] = model.NewResultPoint(34, 10)
	r = det.correctTopRight(points)
	if !checkResultPoint(r, 39.8, 10) {
		t.Fatalf("correctTopRight = %v, expect {39.8 10}", r)
	}

	points[3] = model.NewResultPoint(39, 15)
	r = det.correctTopRight(points)
	if !checkResultPoint(r, 39, 9.2) {
		t.Fatalf("correctTopRight = %v, expect {39 9.2}", r)
	}
}

func TestShiftToModuleCenter(t *testing.T) {
	img, _ := model.NewBitMatrix(100, 100)
	det, _ := NewDetector(img)
	img.SetRegion(10, 10, 5, 80)
	img.SetRegion(10, 85, 80, 5)
	for i := 1; i < 8; i++ {
		img.SetRegion(10+i*10, 10, 5, 5)
		img.SetRegion(85, 5+i*10, 5, 5)
	}
	img.SetRegion(85, 10, 5, 5)

	points := []model.ResultPoint{
		model.NewResultPoint(10, 10),
		model.NewResultPoint(10, 89),
		model.NewResultPoint(89, 89),
		model.NewResultPoint(89, 10),
	}

	r := det.shiftToModuleCenter(points)

	if x, y := r[0].GetX(), r[0].GetY(); x <= 10 || x >= 12 || y <= 10 || y >= 12 {
		t.Fatalf("points[0] = %v, expect 10<x<12, 10<y<12", r[0])
	}
	if x, y := r[1].GetX(), r[1].GetY(); x <= 10 || x >= 13 || y <= 87 || y >= 89 {
		t.Fatalf("points[1] = %v, expect 10<x<12, 87<y<89", r[1])
	}
	if x, y := r[2].GetX(), r[2].GetY(); x <= 87 || x >= 89 || y <= 87 || y >= 89 {
		t.Fatalf("points[2] = %v, expect 87<x<89, 87<y<89", r[2])
	}
	if x, y := r[3].GetX(), r[3].GetY(); x <= 87 || x >= 89 || y <= 10 || y >= 13 {
		t.Fatalf("points[3] = %v, expect 10<x<13, 10<y<13", r[3])
	}
}

func TestTransitionsBetween(t *testing.T) {
	img, _ := model.NewBitMatrix(30, 30)
	det, _ := NewDetector(img)

	from := model.NewResultPoint(5, 5)
	to := model.NewResultPoint(25, 8)

	img.SetRegion(8, 5, 3, 4)
	img.SetRegion(13, 5, 3, 4)
	img.SetRegion(18, 5, 3, 4)
	img.SetRegion(23, 5, 3, 4)

	tr := det.transitionsBetween(from, to)
	if tr != 7 {
		t.Fatalf("transitionsBetween transitions = %v, expect 7", tr)
	}

	to = from
	from = model.NewResultPoint(8, 25)

	img.SetRegion(5, 10, 5, 5)
	img.SetRegion(5, 25, 5, 5)

	tr = det.transitionsBetween(from, to)
	if tr != 3 {
		t.Fatalf("transitionsBetween transitions = %v, expect 3", tr)
	}
}

func TestDetector_Detect(t *testing.T) {
	img, _ := model.NewBitMatrix(50, 50)
	det, _ := NewDetector(img)

	_, e := det.Detect()
	if e == nil {
		t.Fatalf("Detect must be error")
	}

	img.SetRegion(18, 2, 5, 30)
	img.SetRegion(28, 2, 5, 5)
	img.SetRegion(38, 2, 10, 5)
	img.SetRegion(43, 7, 5, 5)
	img.SetRegion(43, 17, 5, 5)
	img.SetRegion(18, 27, 30, 5)
	_, e = det.Detect()
	if e == nil {
		t.Fatalf("Detect must be error")
	}

	img, _ = model.NewBitMatrix(100, 100)
	img.SetRegion(10, 10, 5, 80)
	img.SetRegion(10, 85, 80, 5)
	for i := 1; i < 8; i++ {
		img.SetRegion(10+i*10, 10, 5, 5)
		img.SetRegion(85, 5+i*10, 5, 5)
	}
	img.Unset(11, 11)
	img.Unset(87, 87)
	det, _ = NewDetector(img)

	r, e := det.Detect()
	if e != nil {
		t.Fatalf("Detect returns error, %v", e)
	}
	rp := r.GetPoints()
	if x, y := rp[0].GetX(), rp[0].GetY(); x <= 10 || x >= 12 || y <= 10 || y >= 12 {
		t.Fatalf("points[0] = %v, expect 10<x<12, 10<y<12", rp[0])
	}
	if x, y := rp[1].GetX(), rp[1].GetY(); x <= 10 || x >= 13 || y <= 87 || y >= 89 {
		t.Fatalf("points[1] = %v, expect 10<x<12, 87<y<89", rp[1])
	}
	if x, y := rp[2].GetX(), rp[2].GetY(); x <= 87 || x >= 89 || y <= 87 || y >= 89 {
		t.Fatalf("points[2] = %v, expect 87<x<89, 87<y<89", rp[2])
	}
	if x, y := rp[3].GetX(), rp[3].GetY(); x <= 87 || x >= 89 || y <= 10 || y >= 13 {
		t.Fatalf("points[3] = %v, expect 10<x<13, 10<y<13", rp[3])
	}

	sampler := codec.GetGridSampler()
	codec.SetGridSampler(testkit.DummyGridSampler{})
	_, e = det.Detect()
	codec.SetGridSampler(sampler)
	if e == nil {
		t.Fatalf("Detect must be error")
	}

	img, _ = model.ParseStringToBitMatrix(""+
		"                                                \n"+
		"                                                \n"+
		"      ##  ##  ##  ##  ##  ##  ##  ##  ##        \n"+
		"      ##########      ####  ####        ##      \n"+
		"      ##    ##  ##########    ####    ##        \n"+
		"      ######  ######        ####  ########      \n"+
		"      ##    ##  ########  ##  ##  ####          \n"+
		"      ##  ######  ##  ##        ##########      \n"+
		"      ######  ##    ##    ##  ####              \n"+
		"      ######        ##  ####            ##      \n"+
		"      ####  ##  ####  ##    ##  ##              \n"+
		"      ####  ##              ##    ########      \n"+
		"      ######    ##        ####                  \n"+
		"      ##  ####  ######  ##########      ##      \n"+
		"      ####  ######    ##      ####              \n"+
		"      ##  ##########        ##############      \n"+
		"      ##############  ##          ##  ##        \n"+
		"      ########      ##    ######  ##    ##      \n"+
		"      ##  ##  ##        ##  ########            \n"+
		"      ####################################      \n"+
		"                                                \n"+
		"                                                \n", "##", "  ")
	expect, _ := model.ParseStringToBitMatrix(""+
		"##  ##  ##  ##  ##  ##  ##  ##  ##  \n"+
		"##########      ####  ####        ##\n"+
		"##    ##  ##########    ####    ##  \n"+
		"######  ######        ####  ########\n"+
		"##    ##  ########  ##  ##  ####    \n"+
		"##  ######  ##  ##        ##########\n"+
		"######  ##    ##    ##  ####        \n"+
		"######        ##  ####            ##\n"+
		"####  ##  ####  ##    ##  ##        \n"+
		"####  ##              ##    ########\n"+
		"######    ##        ####            \n"+
		"##  ####  ######  ##########      ##\n"+
		"####  ######    ##      ####        \n"+
		"##  ##########        ##############\n"+
		"##############  ##          ##  ##  \n"+
		"########      ##    ######  ##    ##\n"+
		"##  ##  ##        ##  ########      \n"+
		"####################################\n", "##", "  ")

	det, _ = NewDetector(testkit.ExpandBitMatrix(img, 4))
	r, e = det.Detect()
	if e != nil {
		t.Fatalf("Detect returns error, %v", e)
	}
	bits := r.GetBits()
	for j := 0; j < expect.GetHeight(); j++ {
		for i := 0; i < expect.GetWidth(); i++ {
			if bits.Get(i, j) != expect.Get(i, j) {
				t.Fatalf("bits(%v,%v) = %v, expect %v", i, j, bits.Get(i, j), expect.Get(i, j))
			}
		}
	}
}

func TestConvertByteMatrixToBitMatrix(t *testing.T) {
	src, _ := model.ParseStringToBitMatrix(""+
		"##  ##  ##  ##  ##  ##  ##  ##  \n"+
		"##  ####  ####  ##  ####      ##\n"+
		"####      ####  ####            \n"+
		"######  ####  ##    ####      ##\n"+
		"####                ##########  \n"+
		"######      ##    ##        ####\n"+
		"####    ####          ##        \n"+
		"######  ####  ##    ##        ##\n"+
		"##    ##  ##############        \n"+
		"##  ####  ##    ######  ####  ##\n"+
		"######  ##    ##      ######    \n"+
		"##  ####  ######        ####  ##\n"+
		"##    ##  ######  ##  ######    \n"+
		"########    ##  ##        ##  ##\n"+
		"############  ##  ######    ##  \n"+
		"################################\n", "##", "  ")
	bm := qr.NewByteMatrix(src.GetWidth(), src.GetHeight())
	for j := 0; j < bm.GetHeight(); j++ {
		for i := 0; i < bm.GetWidth(); i++ {
			bm.SetBool(i, j, src.Get(i, j))
		}
	}

	b, e := convertByteMatrixToBitMatrix(bm, 48, 35, 0)
	if e != nil {
		t.Fatalf("convertByteMatrixToBitMatrix returns error: %v", e)
	}
	expect := "" +
		"                                                                                                \n" +
		"                X X     X X     X X     X X     X X     X X     X X     X X                     \n" +
		"                X X     X X     X X     X X     X X     X X     X X     X X                     \n" +
		"                X X     X X X X     X X X X     X X     X X X X             X X                 \n" +
		"                X X     X X X X     X X X X     X X     X X X X             X X                 \n" +
		"                X X X X             X X X X     X X X X                                         \n" +
		"                X X X X             X X X X     X X X X                                         \n" +
		"                X X X X X X     X X X X     X X         X X X X             X X                 \n" +
		"                X X X X X X     X X X X     X X         X X X X             X X                 \n" +
		"                X X X X                                 X X X X X X X X X X                     \n" +
		"                X X X X                                 X X X X X X X X X X                     \n" +
		"                X X X X X X             X X         X X                 X X X X                 \n" +
		"                X X X X X X             X X         X X                 X X X X                 \n" +
		"                X X X X         X X X X                     X X                                 \n" +
		"                X X X X         X X X X                     X X                                 \n" +
		"                X X X X X X     X X X X     X X         X X                 X X                 \n" +
		"                X X X X X X     X X X X     X X         X X                 X X                 \n" +
		"                X X         X X     X X X X X X X X X X X X X X                                 \n" +
		"                X X         X X     X X X X X X X X X X X X X X                                 \n" +
		"                X X     X X X X     X X         X X X X X X     X X X X     X X                 \n" +
		"                X X     X X X X     X X         X X X X X X     X X X X     X X                 \n" +
		"                X X X X X X     X X         X X             X X X X X X                         \n" +
		"                X X X X X X     X X         X X             X X X X X X                         \n" +
		"                X X     X X X X     X X X X X X                 X X X X     X X                 \n" +
		"                X X     X X X X     X X X X X X                 X X X X     X X                 \n" +
		"                X X         X X     X X X X X X     X X     X X X X X X                         \n" +
		"                X X         X X     X X X X X X     X X     X X X X X X                         \n" +
		"                X X X X X X X X         X X     X X                 X X     X X                 \n" +
		"                X X X X X X X X         X X     X X                 X X     X X                 \n" +
		"                X X X X X X X X X X X X     X X     X X X X X X         X X                     \n" +
		"                X X X X X X X X X X X X     X X     X X X X X X         X X                     \n" +
		"                X X X X X X X X X X X X X X X X X X X X X X X X X X X X X X X X                 \n" +
		"                X X X X X X X X X X X X X X X X X X X X X X X X X X X X X X X X                 \n" +
		"                                                                                                \n" +
		"                                                                                                \n"
	if str := b.String(); str != expect {
		t.Fatalf("convertByteMatrixToBitMatrix:\n%vexpect:\n%v", str, expect)
	}

	b, e = convertByteMatrixToBitMatrix(bm, 10, 10, 0)
	if e != nil {
		t.Fatalf("convertByteMatrixToBitMatrix returns error: %v", e)
	}
	expect = "" +
		"X   X   X   X   X   X   X   X   \n" +
		"X   X X   X X   X   X X       X \n" +
		"X X       X X   X X             \n" +
		"X X X   X X   X     X X       X \n" +
		"X X                 X X X X X   \n" +
		"X X X       X     X         X X \n" +
		"X X     X X           X         \n" +
		"X X X   X X   X     X         X \n" +
		"X     X   X X X X X X X         \n" +
		"X   X X   X     X X X   X X   X \n" +
		"X X X   X     X       X X X     \n" +
		"X   X X   X X X         X X   X \n" +
		"X     X   X X X   X   X X X     \n" +
		"X X X X     X   X         X   X \n" +
		"X X X X X X   X   X X X     X   \n" +
		"X X X X X X X X X X X X X X X X \n"
	if str := b.String(); str != expect {
		t.Fatalf("convertByteMatrixToBitMatrix:\n%vexpect:\n%v", str, expect)
	}
}

func TestEncodeLowLevel(t *testing.T) {
	cw := make([]byte, 24)
	for i := 0; i < len(cw); i++ {
		cw[i] = 0xaa
	}

	symbol := NewSymbolInfo(false, 5, 7, 10, 10, 1)
	placement := NewDefaultPlacement(cw[:12], 10, 10)
	placement.Place()

	bm, e := encodeLowLevel(placement, symbol, 14, 16, 0)
	if e != nil {
		t.Fatalf("encodeLowLevel returns error: %v", e)
	}
	expect := "" +
		"                            \n" +
		"                            \n" +
		"  X   X   X   X   X   X     \n" +
		"  X X     X   X   X X   X   \n" +
		"  X X   X X     X   X       \n" +
		"  X   X   X   X X     X X   \n" +
		"  X X X     X   X   X X     \n" +
		"  X   X   X X     X   X X   \n" +
		"  X     X   X   X X         \n" +
		"  X   X X     X   X   X X   \n" +
		"  X X   X   X X     X       \n" +
		"  X X     X   X   X X   X   \n" +
		"  X X   X X     X     X     \n" +
		"  X X X X X X X X X X X X   \n" +
		"                            \n" +
		"                            \n"
	if str := bm.String(); str != expect {
		t.Fatalf("encodeLowLevel:\n%v\nexpect:\n%v", str, expect)
	}
}

func TestDataMatrixWriter_Encode(t *testing.T) {
	writer := NewWriter()

	_, e := writer.EncodeWithoutHint("", model.FormatDataMatrix, 10, 10)
	if e == nil {
		t.Fatalf("Encode must be error")
	}

	_, e = writer.EncodeWithoutHint("123456", model.FormatQRCode, 10, 10)
	if e == nil {
		t.Fatalf("Encode must be error")
	}

	_, e = writer.EncodeWithoutHint("123456", model.FormatDataMatrix, -1, 10)
	if e == nil {
		t.Fatalf("Encode must be error")
	}

	_, e = writer.EncodeWithoutHint("123456", model.FormatDataMatrix, 10, -1)
	if e == nil {
		t.Fatalf("Encode must be error")
	}

	hint := make(model.EncodeHints)

	hint[model.EncodeHintMaxSize], _ = model.NewDimension(5, 5)
	_, e = writer.Encode("123456", model.FormatDataMatrix, 10, 10, hint)
	if e == nil {
		t.Fatalf("Encode must be error")
	}

	hint[model.EncodeHintDataMatrixShape] = ShapeForceRectangle
	hint[model.EncodeHintMinSize], _ = model.NewDimension(5, 5)
	hint[model.EncodeHintMaxSize], _ = model.NewDimension(20, 20)
	b, e := writer.Encode("123456", model.FormatDataMatrix, 20, 20, hint)
	expect := "" +
		"                                        \n" +
		"                                        \n" +
		"                                        \n" +
		"                                        \n" +
		"                                        \n" +
		"                                        \n" +
		"  X   X   X   X   X   X   X   X   X     \n" +
		"  X X     X           X X           X   \n" +
		"  X X       X     X X   X X X X   X     \n" +
		"  X X     X X       X       X X X   X   \n" +
		"  X X X X   X X     X X X     X         \n" +
		"  X   X X X X       X       X   X X X   \n" +
		"  X         X X X X   X X   X X   X     \n" +
		"  X X X X X X X X X X X X X X X X X X   \n" +
		"                                        \n" +
		"                                        \n" +
		"                                        \n" +
		"                                        \n" +
		"                                        \n" +
		"                                        \n"
	if e != nil {
		t.Fatalf("Encode returns error: %v", e)
	}
	if str := b.String(); str != expect {
		t.Fatalf("Encode:\n%vexpect:\n%v", str, expect)
	}

	contents := "Hello, world!"
	b, e = writer.Encode(contents, model.FormatDataMatrix, 100, 100, nil)
	if e != nil {
		t.Fatalf("Encode returns error: %v", e)
	}
	bmp := testkit.NewBinaryBitmapFromBitMatrix(b)
	reader := NewReader()
	result, e := reader.DecodeWithoutHints(bmp)
	if e != nil {
		t.Fatalf("Decode returns error: %v", e)
	}
	if txt := result.GetText(); txt != contents {
		t.Fatalf("result = \"%v\", expect \"%v\"", txt, contents)
	}
}

func randomPrintable(n, seed int) string {
	r := rand.New(rand.NewSource(int64(seed)))
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(0x20 + r.Intn(95))
	}
	return string(b)
}

func TestEncodeECC200InterleavesECFor144x144(t *testing.T) {
	si := NewSymbolInfo144()
	if si.GetInterleavedBlockCount() != 10 {
		t.Fatalf("block count = %d, want 10", si.GetInterleavedBlockCount())
	}
	rng := rand.New(rand.NewSource(1))
	data := make([]byte, si.GetDataCapacity())
	for i := range data {
		data[i] = byte(rng.Intn(256))
	}
	full, err := EncodeECC200(data, si)
	if err != nil {
		t.Fatalf("EncodeECC200: %v", err)
	}
	var v *Version
	for _, cand := range versions {
		if cand != nil && cand.getVersionNumber() == 24 {
			v = cand
		}
	}
	if v == nil {
		t.Fatalf("version 24 not found")
	}
	blocks, err := getDataBlocks(full, v)
	if err != nil {
		t.Fatalf("getDataBlocks: %v", err)
	}
	if len(blocks) != 10 {
		t.Fatalf("got %d blocks, want 10", len(blocks))
	}
	for b := 0; b < 10; b++ {
		dataLen := si.GetDataLengthForInterleavedBlock(b + 1)
		want := make([]byte, 0, dataLen)
		for d := b; d < si.GetDataCapacity(); d += 10 {
			want = append(want, data[d])
		}
		ec, err := createECCBlock(want, si.GetErrorLengthForInterleavedBlock(b+1))
		if err != nil {
			t.Fatalf("createECCBlock: %v", err)
		}
		got := blocks[b].codewords
		if !bytes.Equal(got[:dataLen], want) || !bytes.Equal(got[dataLen:], ec) {
			t.Fatalf("block %d mismatch after de-interleaving", b)
		}
	}
}

func TestDataMatrixRoundTripAcrossSymbolSizes(t *testing.T) {
	cases := []struct {
		width, contentLen int
	}{
		{36, 80}, {80, 440}, {96, 680}, {120, 1030}, {132, 1280}, {144, 1540},
	}
	for _, tc := range cases {
		content := randomPrintable(tc.contentLen, 1)
		cw, err := EncodeHighLevel(content, ShapeForceNone, nil, nil)
		if err != nil {
			t.Fatalf("%dx%d: EncodeHighLevel: %v", tc.width, tc.width, err)
		}
		si, err := LookupSymbolInfo(len(cw), ShapeForceNone, nil, nil, false)
		if err != nil {
			t.Fatalf("%dx%d: LookupSymbolInfo: %v", tc.width, tc.width, err)
		}
		if si.GetSymbolWidth() != tc.width {
			t.Fatalf("content length %d selected %dx%d, want %d", tc.contentLen, si.GetSymbolWidth(), si.GetSymbolHeight(), tc.width)
		}
		for _, pxPerModule := range []int{6, 8, 10, 11, 12, 20} {
			t.Run(fmt.Sprintf("%dpx@%d", tc.width, pxPerModule), func(t *testing.T) {
				px := tc.width * pxPerModule
				m, err := NewWriter().Encode(content, model.FormatDataMatrix, px, px, nil)
				if err != nil {
					t.Fatalf("Encode: %v", err)
				}
				result, err := NewReader().Decode(testkit.NewBinaryBitmapFromBitMatrix(m), nil)
				if err != nil {
					t.Fatalf("Decode(%dpx): %v", px, err)
				}
				if result.GetText() != content {
					t.Fatalf("text mismatch at %dpx", px)
				}
			})
		}
	}
}

func TestDataMatrixWriterQuietZone(t *testing.T) {
	raw, err := NewWriter().Encode("quiet zone", model.FormatDataMatrix, 0, 0, nil)
	if err != nil {
		t.Fatalf("Encode raw: %v", err)
	}
	mw := raw.GetWidth()
	const px = 8

	m, err := NewWriter().Encode("quiet zone", model.FormatDataMatrix, mw*px, mw*px, nil)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if m.GetWidth() != mw*px || m.GetHeight() != mw*px {
		t.Fatalf("output = %dx%d, want %dx%d", m.GetWidth(), m.GetHeight(), mw*px, mw*px)
	}
	tl, br := m.GetTopLeftOnBit(), m.GetBottomRightOnBit()
	if tl == nil || br == nil {
		t.Fatalf("symbol missing in output")
	}
	mult := (mw * px) / (mw + 2*dmtxWriter_QUIET_ZONE_SIZE)
	if tl[0] < dmtxWriter_QUIET_ZONE_SIZE*mult || tl[1] < dmtxWriter_QUIET_ZONE_SIZE*mult ||
		br[0] > m.GetWidth()-1-dmtxWriter_QUIET_ZONE_SIZE*mult || br[1] > m.GetHeight()-1-dmtxWriter_QUIET_ZONE_SIZE*mult {
		t.Fatalf("default quiet zone too small: topLeft=%v bottomRight=%v in %dx%d (module=%dpx)", tl, br, m.GetWidth(), m.GetHeight(), mult)
	}

	const margin = 3
	m2, err := NewWriter().Encode("quiet zone", model.FormatDataMatrix, mw*px, mw*px, model.EncodeHints{
		model.EncodeHintMargin: margin,
	})
	if err != nil {
		t.Fatalf("Encode margin: %v", err)
	}
	mult2 := (mw * px) / (mw + 2*margin)
	tl2 := m2.GetTopLeftOnBit()
	if tl2[0] < margin*mult2 || tl2[1] < margin*mult2 {
		t.Fatalf("margin hint ignored: topLeft=%v in %dx%d (module=%dpx)", tl2, m2.GetWidth(), m2.GetHeight(), mult2)
	}
}
