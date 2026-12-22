package qr

import (
	"fmt"
	"github.com/Iyhsy/barcodex/codec"
	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/testkit"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"math"
	"math/rand"
	"reflect"
	"sort"
	"testing"
	"unsafe"
)

func TestDecodedBitStreamParsser_parseECIValue(t *testing.T) {
	bits := codec.NewBitSource([]byte{})
	_, e := parseECIValue(bits)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("parseECIValue must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{0x01})
	r, e := parseECIValue(bits)
	if e != nil {
		t.Fatalf("parseECIValue returns error, %v", e)
	}
	if r != 0x01 {
		t.Fatalf("parseECIValue = 0x%02x, expect 0x01", r)
	}

	bits = codec.NewBitSource([]byte{0xa2})
	_, e = parseECIValue(bits)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("parseECIValue must be FormatException, %T", e)
	}
	bits = codec.NewBitSource([]byte{0xa2, 0x22})
	r, e = parseECIValue(bits)
	if e != nil {
		t.Fatalf("parseECIValue returns error, %v", e)
	}
	if r != 0x2222 {
		t.Fatalf("parseECIValue = 0x%04x, expect 0x2222", r)
	}

	bits = codec.NewBitSource([]byte{0xd2, 0x34})
	_, e = parseECIValue(bits)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("parseECIValue must be FormatException, %T", e)
	}
	bits = codec.NewBitSource([]byte{0xd2, 0x34, 0x56})
	r, e = parseECIValue(bits)
	if e != nil {
		t.Fatalf("parseECIValue returns error, %v", e)
	}
	if r != 0x123456 {
		t.Fatalf("parseECIValue = 0x%06x, expect 0x123456", r)
	}

	bits = codec.NewBitSource([]byte{0xff})
	_, e = parseECIValue(bits)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("parseECIValue must be FormatException, %T", e)
	}
}

func TestDecodedBitStreamParser_decodeNumericSegment(t *testing.T) {
	var e error
	var bits *codec.BitSource
	result := make([]byte, 0, 10)

	bits = codec.NewBitSource([]byte{0x1e})
	_, e = decodeNumericSegment(bits, result[:0], 3)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeNumericSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{0xfa, 0x00})
	_, e = decodeNumericSegment(bits, result[:0], 3)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeNumericSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{0x1e, 0xdc, 0x80})
	result, e = decodeNumericSegment(bits, result[:0], 6)
	if e != nil {
		t.Fatalf("decodeNumericSegment returns error, %v", e)
	}
	if string(result) != "123456" {
		t.Fatalf("decodeNumericSegment = \"%s\", expect \"123456\"", string(result))
	}

	bits = codec.NewBitSource([]byte{})
	_, e = decodeNumericSegment(bits, result[:0], 2)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeNumericSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{0xc8})
	result, e = decodeNumericSegment(bits, result[:0], 2)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeNumericSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{0xc6})
	result, e = decodeNumericSegment(bits, result[:0], 2)
	if e != nil {
		t.Fatalf("decodeNumericSegment returns error, %v", e)
	}
	if string(result) != "99" {
		t.Fatalf("decodeNumericSegment = \"%s\", expect \"99\"", string(result))
	}

	bits = codec.NewBitSource([]byte{})
	_, e = decodeNumericSegment(bits, result[:0], 1)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeNumericSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{0xa0})
	_, e = decodeNumericSegment(bits, result[:0], 1)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeNumericSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{0x90})
	result, e = decodeNumericSegment(bits, result[:0], 1)
	if e != nil {
		t.Fatalf("decodeNumericSegment returns error, %v", e)
	}
	if string(result) != "9" {
		t.Fatalf("decodeNumericSegment = \"%s\", expect \"9\"", string(result))
	}
}

func TestDecodedBitStreamParser_decodeAlphanumericSegment(t *testing.T) {
	var e error
	var bits *codec.BitSource
	result := make([]byte, 0, 10)

	bits = codec.NewBitSource([]byte{0x00})
	_, e = decodeAlphanumericSegment(bits, result[:0], 3, false)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeAlphanumericSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{0xfd, 0x20})
	_, e = decodeAlphanumericSegment(bits, result[:0], 2, false)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeAlphanumericSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{})
	_, e = decodeAlphanumericSegment(bits, result[:0], 1, false)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeAlphanumericSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{0xb4})
	_, e = decodeAlphanumericSegment(bits, result[:0], 1, false)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeAlphanumericSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{0x39, 0xa6, 0x00})
	result, e = decodeAlphanumericSegment(bits, result[:0], 3, false)
	if e != nil {
		t.Fatalf("decodeAlphanumericSegment returns error, %v", e)
	}
	if string(result) != "ABC" {
		t.Fatalf("decodeAlphanumericSegment = \"%s\", expect \"ABC\"", string(result))
	}

	bits = codec.NewBitSource([]byte{0x3d, 0x1a, 0xe7, 0x5d, 0x00})
	expect := []byte{'A', '%', 'B', 0x1d, 'C'}
	result, e = decodeAlphanumericSegment(bits, result[:0], 6, true)
	if e != nil {
		t.Fatalf("decodeAlphanumericSegment returns error, %v", e)
	}
	if !reflect.DeepEqual(result, expect) {
		t.Fatalf("decodeAlphanumericSegment = %v, expect %v", result, expect)
	}
}

func TestDecodedBitStreamParser_decodeByteSegment(t *testing.T) {
	var e error
	var bits *codec.BitSource
	result := make([]byte, 0, 10)
	byteSegments := make([][]byte, 0, 1)

	bits = codec.NewBitSource([]byte{})
	_, _, e = decodeByteSegment(bits, result, 1, nil, byteSegments, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeByteSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{0x8b, 0xe0, 0x8b, 0x9b})
	hints := make(model.DecodeHints)
	hints[model.DecodeHintCharacterSet] = "dummy"
	_, _, e = decodeByteSegment(bits, result, 4, nil, byteSegments, hints)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeByteSegment must be FormatException, %T", e)
	}

	bytes := []byte{0x8b, 0xe0, 0x8b, 0x9b}
	bits = codec.NewBitSource(bytes)
	expect := []byte("金魚")
	r, bs, e := decodeByteSegment(bits, result, 4, codec.ECISJIS, byteSegments, nil)
	if e != nil {
		t.Fatalf("decodeByteSegment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeByteSegment result = %v, expect %v", r, expect)
	}
	if !reflect.DeepEqual(bs, [][]byte{bytes}) {
		t.Fatalf("decodeByteSegment byteSegments = %v, expect %v", bs, [][]byte{bytes})
	}

	bits = codec.NewBitSource(expect)
	r, bs, e = decodeByteSegment(bits, result, len(expect), nil, byteSegments, nil)
	if e != nil {
		t.Fatalf("decodeByteSegment returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("decodeByteSegment result = %v, expect %v", r, expect)
	}
	if !reflect.DeepEqual(bs, [][]byte{expect}) {
		t.Fatalf("decodeByteSegment byteSegments = %v, expect %v", bs, [][]byte{expect})
	}
}

func TestDecodedBitStreamParser_decodeKanjiSegment(t *testing.T) {
	var e error
	var bits *codec.BitSource
	result := make([]byte, 0, 10)

	bits = codec.NewBitSource([]byte{0xf0})
	_, e = decodeKanjiSegment(bits, result, 1)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeKanjiSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{0xf0, 0x62, 0x7c, 0x60})
	result, e = decodeKanjiSegment(bits, result[:0], 2)
	if e != nil {
		t.Fatalf("decodeKanjiSegment returns error, %v", e)
	}
	if string(result) != "餃子" {
		t.Fatalf("decodeKanjiSegment = \"%s\", expect \"餃子\"", string(result))
	}
}

func TestDecodedBitStreamParser_decodeHanziSegment(t *testing.T) {
	var e error
	var bits *codec.BitSource
	result := make([]byte, 0, 10)

	bits = codec.NewBitSource([]byte{0xf0})
	_, e = decodeHanziSegment(bits, result, 1)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decodeHanjiSegment must be FormatException, %T", e)
	}

	bits = codec.NewBitSource([]byte{0x02, 0x00, 0xf4, 0x40})
	result, e = decodeHanziSegment(bits, result[:0], 2)
	if e != nil {
		t.Fatalf("decodeHanziSegment returns error, %v", e)
	}
	if string(result) != "♂安" {
		t.Fatalf("decodeHanziSegment = \"%s\", expect \"♂安\"", string(result))
	}

	bits = codec.NewBitSource([]byte{0x0c, 0x08})
	result, e = decodeHanziSegment(bits, result[:0], 1)
	if e != nil {
		t.Fatalf("decodeHanziSegment returns error, %v", e)
	}
	if string(result) != "ア" {
		t.Fatalf("decodeHanziSegment = \"%s\", expect \"ア\"", string(result))
	}
}

func TestDecodedBitStreamParsser_DecodeNormalModes(t *testing.T) {
	var bytes []byte
	var e error
	var result *codec.DecoderResult
	var ver, _ = GetVersionForNumber(1)

	bytes = []byte{0x60}
	_, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must be FormatException, %T", e)
	}

	bytes = []byte{
		0x10, 0x10, 0x7b, 0x42, 0x01, 0x9c, 0xd3, 0x20,
		0x0b, 0xc1, 0x89, 0xf1, 0x40, 0x4e, 0x7a, 0xee,
		0x7a, 0x70,
	}
	result, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if e != nil {
		t.Fatalf("Decode returns error, %v", e)
	}
	if s := result.GetText(); s != "1234ABC餃子邂遘" {
		t.Fatalf("Decode result = \"%v\", expect \"1234ABC餃子邂遘\"", s)
	}

	bytes = []byte{0x10}
	_, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must be FormatException, %T", e)
	}

	bytes = []byte{0x10, 0x13, 0xff, 0xff}
	_, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must be FormatException, %T", e)
	}

	bytes = []byte{0x20, 0x1f}
	_, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must be FormatException, %T", e)
	}

	bytes = []byte{0x80, 0x6f, 0xff, 0xff}
	_, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must be FormatException, %T", e)
	}

	bytes = []byte{0x40, 0x20}
	_, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must be FormatException, %T", e)
	}
}

func TestDecodedBitStreamParser_DecodeWithCharcterSet(t *testing.T) {
	var bytes []byte
	var e error
	var result *codec.DecoderResult
	var ver, _ = GetVersionForNumber(1)

	bytes = []byte{
		0x70, 0x14, 0x04, 0x57, 0x65, 0x69, 0xdf,
		0x71, 0x44, 0x04, 0x8b, 0xe0, 0x8b, 0x9b,
	}
	result, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if e != nil {
		t.Fatalf("Decode returns error, %v", e)
	}
	if s := result.GetText(); s != "Weiß金魚" {
		t.Fatalf("Decode result = \"%v\", expect \"Weiß金魚\"", s)
	}

	bytes = []byte{0x7f, 0xff}
	_, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must be FormatException, %T", e)
	}

	bytes = []byte{0x78, 0x40, 0x00}
	_, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must be FormatException, %T", e)
	}
}

func TestDecodedBitStreamPars_decodeHanziSegment(t *testing.T) {
	var bytes []byte
	var e error
	var result *codec.DecoderResult
	var ver, _ = GetVersionForNumber(1)

	bytes = []byte{0xd1, 0x03, 0x02, 0x00, 0xf4, 0x43, 0x02}
	result, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if e != nil {
		t.Fatalf("Decode returns error, %v", e)
	}
	if s := result.GetText(); s != "♂安ア" {
		t.Fatalf("Decode result = \"%v\", expect \"♂安ア\"", s)
	}

	bytes = []byte{0x10, 0x04, 0x74}
	_, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must be FormatException, %T", e)
	}

	bytes = []byte{0x10, 0x04, 0x74, 0x40}
	_, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must be FormatException, %T", e)
	}

	bytes = []byte{0x10, 0x04, 0x74, 0x40, 0xc0}
	_, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must be FormatException, %T", e)
	}
}

func TestDecodedBitStreamPars_decodeStructuredAppend(t *testing.T) {
	var bytes []byte
	var e error
	var result *codec.DecoderResult
	var ver, _ = GetVersionForNumber(1)

	bytes = []byte{0x31, 0x3a, 0xb0}
	result, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if e != nil {
		t.Fatalf("Decode returns error, %v", e)
	}
	if parity := result.GetStructuredAppendParity(); parity != 0xab {
		t.Fatalf("structured append parity = 0x%02x, expect 0xab", parity)
	}
	if seqNum := result.GetStructuredAppendSequenceNumber(); seqNum != 0x13 {
		t.Fatalf("structured append parity = 0x%02x, expect 0x13", seqNum)
	}

	bytes = []byte{0x31, 0x3a}
	_, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must be FormatException, %T", e)
	}

	bytes = []byte{0x31}
	_, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must be FormatException, %T", e)
	}
}

func TestDecodedBitStreamPars_decodeGS1(t *testing.T) {
	var bytes []byte
	var e error
	var result *codec.DecoderResult
	var ver, _ = GetVersionForNumber(1)

	bytes = []byte{
		0x91, 0x07, 0x40, 0xa7, 0xac, 0xea, 0x80, 0x15,
		0x9e, 0x4f, 0xca, 0x52, 0xd2, 0xd3, 0x84, 0x09,
		0xd5, 0xe0, 0x28, 0xfd, 0x82, 0xf0, 0xc0,
	}
	result, e = decodeBitStream(bytes, ver, ECLevelM, nil)
	if e != nil {
		t.Fatalf("Decode returns error, %v", e)
	}
	expect := "01049123451234591597033130128\x1d10ABC123"
	if text := result.GetText(); text != expect {
		t.Fatalf("Decode result: \"%v\", expect \"%v\" ", text, expect)
	}
}

func TestDecodedBitStreamParser_Decode_SymbologyModifier(t *testing.T) {
	tests := []struct {
		symbologyModifier int
		bytes             []byte
	}{
		{4, []byte{0x57, 0x1a, 0x00}},
		{6, []byte{0x71, 0xa9, 0x00}},
		{2, []byte{0x71, 0xa0}},
		{3, []byte{0x50}},
		{5, []byte{0x90}},
		{1, []byte{0x00}},
	}
	for _, test := range tests {
		r, e := decodeBitStream(test.bytes, versions[0], ECLevelL, nil)
		if e != nil {
			t.Fatalf("decode error (%v): %v", test.symbologyModifier, e)
		}
		if sm := r.GetSymbologyModifier(); sm != test.symbologyModifier {
			t.Fatalf("symbologyModifier = %v, wants %v", sm, test.symbologyModifier)
		}
	}
}

func TestDecoder_Decode(t *testing.T) {
	decoder := NewDecoder()
	var result *codec.DecoderResult
	var e error

	bits, _ := model.ParseStringToBitMatrix(qrstr, "##", "  ")
	rbits := testkit.MirrorBitMatrix(bits)

	result, e = decoder.Decode(bits, nil)
	if e != nil {
		t.Fatalf("Decode returns error, %v", e)
	}
	if r := result.GetText(); r != "hello" {
		t.Fatalf("Decoder result text=\"%v\", expect \"hello\"", r)
	}

	result, e = decoder.Decode(rbits, nil)
	if e != nil {
		t.Fatalf("Decode returns error, %v", e)
	}
	if r := result.GetText(); r != "hello" {
		t.Fatalf("Decoder result text=\"%v\", expect \"hello\"", r)
	}

	bits, _ = model.NewSquareBitMatrix(1)
	_, e = decoder.Decode(bits, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must be FormatException, %T", e)
	}

	bits, _ = model.ParseStringToBitMatrix(qrstr, "##", "  ")
	for i := 0; i < 21; i++ {
		bits.Unset(i, 8)
	}
	_, e = decoder.Decode(bits, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must be FormatException, %T", e)
	}

	bits, _ = model.ParseStringToBitMatrix(qrstr, "##", "  ")
	bits.SetRegion(10, 10, 10, 10)
	_, e = decoder.Decode(bits, nil)
	if _, ok := e.(model.ChecksumException); !ok {
		t.Fatalf("Decode must be ChecksumException, %T", e)
	}

	bits, _ = model.ParseStringToBitMatrix(qrstr, "##", "  ")
	result, e = decoder.DecodeWithoutHint(bits)
	if e != nil {
		t.Fatalf("DecodeWithoutHint returns error, %v", e)
	}
	if r := result.GetText(); r != "hello" {
		t.Fatalf("DecodeWithoutHint result text=\"%v\", expect \"hello\"", r)
	}
}

func TestDecoder_DecodeBoolMap(t *testing.T) {
	decoder := NewDecoder()
	bits, _ := model.ParseStringToBitMatrix(qrstr, "##", "  ")
	w := bits.GetWidth()
	h := bits.GetHeight()
	boolmap := make([][]bool, h)
	for j := 0; j < h; j++ {
		boolmap[j] = make([]bool, w)
		for i := 0; i < bits.GetWidth(); i++ {
			boolmap[j][i] = bits.Get(i, j)
		}
	}

	_, e := decoder.DecodeBoolMap([][]bool{}, nil)
	if e == nil {
		t.Fatalf("DecodeBoolMap must be error")
	}

	result, e := decoder.DecodeBoolMap(boolmap, nil)
	if e != nil {
		t.Fatalf("DecodeBoolMap returns error, %v", e)
	}
	if r := result.GetText(); r != "hello" {
		t.Fatalf("DecodeBoolMap result text=\"%v\", expect \"hello\"", r)
	}

	result, e = decoder.DecodeBoolMapWithoutHint(boolmap)
	if e != nil {
		t.Fatalf("DecodeBoolMapWithoutHint returns error, %v", e)
	}
	if r := result.GetText(); r != "hello" {
		t.Fatalf("DecodeBoolMapWithoutHint result text=\"%v\", expect \"hello\"", r)
	}
}

func TestDecoder_decode(t *testing.T) {
	var bits *model.BitMatrix
	var parser *BitMatrixParser
	var e error
	decoder := NewDecoder()

	bits, _ = model.NewSquareBitMatrix(45)
	parser, _ = NewBitMatrixParser(bits)
	_, e = decoder.decode(parser, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decode must be FormatException, %T", e)
	}

	bits, _ = model.ParseStringToBitMatrix(qrstr, "##", "  ")
	for i := 0; i < 21; i++ {
		bits.Unset(i, 8)
	}
	parser, _ = NewBitMatrixParser(bits)
	_, e = decoder.decode(parser, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("decode must be FormatException, %T", e)
	}

	bits, _ = model.ParseStringToBitMatrix(qrstr, "##", "  ")
	bits.SetRegion(10, 10, 10, 10)
	parser, _ = NewBitMatrixParser(bits)
	_, e = decoder.decode(parser, nil)
	if _, ok := e.(model.ChecksumException); !ok {
		t.Fatalf("decode must be ChecksumException, %T", e)
	}

	bits, _ = model.ParseStringToBitMatrix(qrstr, "##", "  ")
	parser, _ = NewBitMatrixParser(bits)
	result, e := decoder.decode(parser, nil)
	if e != nil {
		t.Fatalf("decode returns error, %v", e)
	}
	if r := result.GetText(); r != "hello" {
		t.Fatalf("decoder result text=\"%v\", expect \"hello\"", r)
	}
}

var qrstr = "" +
	"##############    ##  ####  ##############\n" +
	"##          ##  ####  ##    ##          ##\n" +
	"##  ######  ##  ####    ##  ##  ######  ##\n" +
	"##  ######  ##    ##  ##    ##  ######  ##\n" +
	"##  ######  ##  ##      ##  ##  ######  ##\n" +
	"##          ##  ##    ####  ##          ##\n" +
	"##############  ##  ##  ##  ##############\n" +
	"                ##########                \n" +
	"####  ##    ####  ####      ######  ####  \n" +
	"  ##########  ######        ##        ####\n" +
	"    ####  ########  ##  ####      ####  ##\n" +
	"      ##  ##    ##    ##          ##  ####\n" +
	"        ##  ####  ####  ##  ##  ##        \n" +
	"                ########      ####  ##  ##\n" +
	"##############  ######    ##  ##  ######  \n" +
	"##          ##    ##########  ####        \n" +
	"##  ######  ##    ##  ##    ######      ##\n" +
	"##  ######  ##  ##  ####      ##  ########\n" +
	"##  ######  ##    ####  ##      ##  ##  ##\n" +
	"##          ##  ######    ####            \n" +
	"##############  ##  ######    ##  ##  ##  "

func TestNewBitMatrixParser(t *testing.T) {
	img, _ := model.NewSquareBitMatrix(20)
	_, e := NewBitMatrixParser(img)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("NewBitMatrixParser(20x20) must be FormatException, %T", e)
	}

	img, _ = model.NewSquareBitMatrix(22)
	_, e = NewBitMatrixParser(img)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("NewBitMatrixParser(22x22) must be FormatException, %T", e)
	}

	img, _ = model.NewSquareBitMatrix(21)
	p, e := NewBitMatrixParser(img)
	if e != nil {
		t.Fatalf("NewBitMatrixParser(21x21) returns error, %v", e)
	}
	if p.bitMatrix != img {
		t.Fatalf("p.bitMatrix = %p, expect %p", p.bitMatrix, img)
	}
	if p.parsedVersion != nil {
		t.Fatalf("p.parsedVersion is not nil, %p", p.parsedVersion)
	}
	if p.parsedFormatInfo != nil {
		t.Fatalf("p.parsedFormatInfo is not nil, %p", p.parsedFormatInfo)
	}
	if p.mirror != false {
		t.Fatalf("p.mirror is not false")
	}
}

func TestBitMatrixParser_setMirror(t *testing.T) {
	img, _ := model.NewSquareBitMatrix(21)
	p, _ := NewBitMatrixParser(img)

	p.parsedVersion = &Version{}
	p.parsedFormatInfo = &FormatInformation{}

	p.SetMirror(true)
	if p.mirror != true {
		t.Fatalf("p.mirror must be true")
	}
	if p.parsedVersion != nil {
		t.Fatalf("p.parsedVersion must be nil")
	}
	if p.parsedFormatInfo != nil {
		t.Fatalf("p.parsedFormatInfo must be nil")
	}

	p.SetMirror(false)
	if p.mirror != false {
		t.Fatalf("p.mirror must be false")
	}
}

func TestBitMatrixParser_copyBit(t *testing.T) {
	img, _ := model.NewSquareBitMatrix(21)
	for i := 0; i < 21; i++ {
		if i%2 == 0 {
			img.Set(i, 10)
		}
		if i%3 == 0 {
			img.Set(i, 11)
		}
	}
	p, _ := NewBitMatrixParser(img)

	bits := 0
	bits = p.copyBit(10, 10, bits)
	bits = p.copyBit(11, 10, bits)
	bits = p.copyBit(12, 10, bits)
	bits = p.copyBit(13, 10, bits)
	if bits != 10 {
		t.Fatalf("bits = %v, expect 10", bits)
	}

	p.SetMirror(true)
	bits = 0
	bits = p.copyBit(10, 6, bits)
	bits = p.copyBit(11, 6, bits)
	bits = p.copyBit(12, 6, bits)
	bits = p.copyBit(13, 6, bits)
	if bits != 12 {
		t.Fatalf("bits = %v, expect 12", bits)
	}
}

func TestBitMatrixParser_ReadFormatInformation(t *testing.T) {
	img, _ := model.ParseStringToBitMatrix(qrstr, "##", "  ")
	p, _ := NewBitMatrixParser(img)

	info, e := p.ReadFormatInformation()
	if e != nil {
		t.Fatalf("ReadFormatInformation returns error, %v", e)
	}
	if r := info.GetErrorCorrectionLevel(); r != ECLevelL {
		t.Fatalf("ErrorCollectionLevel = %v, expect L", r)
	}
	if r := info.GetDataMask(); r != 7 {
		t.Fatalf("DataMask = %v, expect 7", r)
	}

	info2, e := p.ReadFormatInformation()
	if e != nil {
		t.Fatalf("ReadFormatInformation returns error, %v", e)
	}
	if info != info2 {
		t.Fatalf("info and info2 must be same, %p, %p", info, info2)
	}

	for i := 0; i < 21; i++ {
		img.Unset(i, 8)
	}
	p, _ = NewBitMatrixParser(img)

	info, e = p.ReadFormatInformation()
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("ReadFormatInformation must return FormatException, %T", e)
	}

}

func testBitMatrixParser_ReadVersion(t testing.TB, img *model.BitMatrix, expect_version int) {
	t.Helper()
	p, _ := NewBitMatrixParser(img)
	ver, e := p.ReadVersion()
	if e != nil {
		t.Fatalf("ReadVersion returns error, %v", e)
	}
	vernum := ver.GetVersionNumber()
	if vernum != expect_version {
		t.Fatalf("VersionNumber = %v, expect %v", vernum, expect_version)
	}
}

func TestBitMatrixParser_ReadVersion(t *testing.T) {

	img, _ := model.ParseStringToBitMatrix(qrstr, "##", "  ")
	p, _ := NewBitMatrixParser(img)
	ver, e := p.ReadVersion()
	if e != nil {
		t.Fatalf("ReadVersion returns error, %v", e)
	}
	if r := ver.GetVersionNumber(); r != 1 {
		t.Fatalf("VersionNumber = %v, expect 1", r)
	}

	img, _ = model.NewSquareBitMatrix(41)
	testBitMatrixParser_ReadVersion(t, img, 6)

	dim := 85
	img, _ = model.NewSquareBitMatrix(dim)
	img.Set(dim-10, 5)
	img.Set(dim-11, 4)
	img.Set(dim-10, 3)
	img.Set(dim-11, 2)
	img.Set(dim-10, 1)
	img.Set(dim-11, 1)
	img.Set(dim-9, 0)
	img.Set(dim-11, 0)
	testBitMatrixParser_ReadVersion(t, img, 17)

	dim = 141
	img, _ = model.NewSquareBitMatrix(dim)
	img.Set(5, dim-10)
	img.Set(5, dim-11)
	img.Set(4, dim-9)
	img.Set(4, dim-10)
	img.Set(4, dim-11)
	img.Set(3, dim-11)
	img.Set(2, dim-11)
	img.Set(1, dim-10)
	testBitMatrixParser_ReadVersion(t, img, 31)

	p, _ = NewBitMatrixParser(img)
	ver1, _ := p.ReadVersion()
	ver2, _ := p.ReadVersion()
	if ver1 != ver2 {
		t.Fatalf("ver1(%p) != ver2(%p)", ver1, ver2)
	}

	img.Clear()
	p, _ = NewBitMatrixParser(img)
	_, e = p.ReadVersion()
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("ReadVersion must be FormatException, %T", e)
	}
}

func TestBitMatrixParser_ReadCodewords(t *testing.T) {
	img, _ := model.NewSquareBitMatrix(85)
	img.SetRegion(8, 0, 1, 85)
	p, _ := NewBitMatrixParser(img)
	_, e := p.ReadCodewords()
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("ReadCodewords() must be FormatException, %T", e)
	}

	img.Clear()

	img.Set(0, 7)
	img.Set(1, 7)
	img.Set(4, 7)
	img.Set(5, 7)
	img.Set(7, 5)
	img.Set(7, 3)
	img.Set(7, 2)
	img.Set(7, 1)
	img.Set(7, 0)
	p, _ = NewBitMatrixParser(img)
	_, e = p.ReadCodewords()
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("ReadCodewords() must be FormatException, %T", e)
	}

	img, _ = model.ParseStringToBitMatrix(qrstr, "##", "  ")
	p, _ = NewBitMatrixParser(img)
	words, e := p.ReadCodewords()
	if e != nil {
		t.Fatalf("ReadCodewords returns error, %v", e)
	}
	expect := []byte{
		0x40, 0x56, 0x86, 0x56, 0xc6, 0xc6, 0xf0, 0xec, 0x11, 0xec,
		0x11, 0xec, 0x11, 0xec, 0x11, 0xec, 0x11, 0xec, 0x11, 0x25,
		0x19, 0xd0, 0xd2, 0x68, 0x59, 0x39,
	}
	if !reflect.DeepEqual(words, expect) {
		t.Fatalf("codewords different:\n %v\nexpect:\n %v", words, expect)
	}
}

func compareBitMatrix(t testing.TB, img, expect *model.BitMatrix) {
	t.Helper()
	if img.GetWidth() != expect.GetWidth() || img.GetHeight() != expect.GetHeight() {
		t.Fatalf("BitMatrix size different, (%v, %v), expect (%v, %v)",
			img.GetWidth(), img.GetHeight(), expect.GetWidth(), expect.GetHeight())
	}
	for y := 0; y < img.GetHeight(); y++ {
		for x := 0; x < img.GetWidth(); x++ {
			if img.Get(x, y) != expect.Get(x, y) {
				t.Fatalf("BitMatrix different on %v, %v", x, y)
			}
		}
	}
}

func TestBitMatrixParser_Remask(t *testing.T) {
	masked, _ := model.ParseStringToBitMatrix(""+
		"  ##  ##  ##    ########      ##  ##  ##  \n"+
		"##    ########  ##  ##      ########    ##\n"+
		"    ####  ##    ########    ##          ##\n"+
		"######  ########          ########  ######\n"+
		"  ##  ####    ##          ##    ####  ##  \n"+
		"########    ####  ##  ######  ##      ##  \n"+
		"  ##  ##  ##                  ##  ##  ##  \n"+
		"      ######    ##      ##    ######      \n"+
		"  ##  ######  ##  ##  ####  ####  ##  ##  \n"+
		"    ##  ##      ##    ##  ######  ##    ##\n"+
		"####  ##  ##        ##      ##    ##  ##  \n"+
		"  ####    ##  ##  ##  ##  ######  ##      \n"+
		"##  ##        ######                ##  ##\n"+
		"      ######    ##                ####  ##\n"+
		"  ######        ####  ######  ####    ##  \n"+
		"####  ##  ######    ##  ##      ####  ##  \n"+
		"  ##  ####    ######  ######  ####  ####  \n"+
		"####    ##  ####  ######  ####    ####    \n"+
		"      ##        ####        ##            \n"+
		"##    ########  ##    ##  ##########      \n"+
		"  ######        ##            ####  ####  ", "##", "  ")
	unmasked, _ := model.ParseStringToBitMatrix(qrstr, "##", "  ")

	img, _ := model.ParseStringToBitMatrix(qrstr, "##", "  ")
	p, _ := NewBitMatrixParser(img)

	p.Remask()
	compareBitMatrix(t, img, unmasked)

	p.ReadFormatInformation()
	p.Remask()
	compareBitMatrix(t, img, masked)

	p.Remask()
	compareBitMatrix(t, img, unmasked)
}

func TestBitMatrixParser_Mirror(t *testing.T) {
	mirrored, _ := model.ParseStringToBitMatrix(""+
		"##############  ##          ##############\n"+
		"##          ##  ####        ##          ##\n"+
		"##  ######  ##    ####      ##  ######  ##\n"+
		"##  ######  ##  ########    ##  ######  ##\n"+
		"##  ######  ##    ##    ##  ##  ######  ##\n"+
		"##          ##    ######    ##          ##\n"+
		"##############  ##  ##  ##  ##############\n"+
		"                ######  ##                \n"+
		"  ####  ########  ######  ####    ##  ####\n"+
		"########      ######    ##########  ####  \n"+
		"            ######  ##  ########  ########\n"+
		"####  ##  ##  ##      ##  ##  ######    ##\n"+
		"##  ##  ########    ##  ##    ##    ##  ##\n"+
		"                    ##      ####      ##  \n"+
		"##############  ####    ##      ##    ##  \n"+
		"##          ##  ##        ##########    ##\n"+
		"##  ######  ##  ##      ####  ####  ##    \n"+
		"##  ######  ##      ####    ##    ##    ##\n"+
		"##  ######  ##  ##  ##    ####    ####    \n"+
		"##          ##  ####  ##    ##    ##    ##\n"+
		"##############    ######  ##    ######    ", "##", "  ")
	unmirrored, _ := model.ParseStringToBitMatrix(qrstr, "##", "  ")
	img, _ := model.ParseStringToBitMatrix(qrstr, "##", "  ")

	p, _ := NewBitMatrixParser(img)

	p.Mirror()
	compareBitMatrix(t, img, mirrored)

	p.Mirror()
	compareBitMatrix(t, img, unmirrored)
}

func testDataBlocks(t testing.TB, block *DataBlock, expectnum int, expectwords []byte) {
	t.Helper()
	if n := block.GetNumDataCodewords(); n != expectnum {
		t.Fatalf("NumDataCodeWords = %v, expect %v", n, expectnum)
	}
	if words := block.GetCodewords(); !reflect.DeepEqual(words, expectwords) {
		t.Fatalf("CodeWords = \n%v\nexpect:\n%v", words, expectwords)
	}
}

func TestDataBlock_GetDataBlocks(t *testing.T) {
	version, _ := GetVersionForNumber(5)
	ecLeve := ECLevelH
	words := make([]byte, version.GetTotalCodewords())
	for i := range words {
		words[i] = byte(i % 256)
	}

	_, e := getDataBlocks([]byte{}, version, ecLeve)
	if e == nil {
		t.Fatalf("Getdatablocks must be error")
	}

	num0 := 11
	words0 := []byte{
		0x00, 0x04, 0x08, 0x0c, 0x10, 0x14, 0x18, 0x1c, 0x20, 0x24, 0x28,
		0x2e, 0x32, 0x36, 0x3a, 0x3e, 0x42, 0x46, 0x4a, 0x4e, 0x52, 0x56,
		0x5a, 0x5e, 0x62, 0x66, 0x6a, 0x6e, 0x72, 0x76, 0x7a, 0x7e, 0x82,
	}
	num1 := 11
	words1 := []byte{
		0x01, 0x05, 0x09, 0x0d, 0x11, 0x15, 0x19, 0x1d, 0x21, 0x25, 0x29,
		0x2f, 0x33, 0x37, 0x3b, 0x3f, 0x43, 0x47, 0x4b, 0x4f, 0x53, 0x57,
		0x5b, 0x5f, 0x63, 0x67, 0x6b, 0x6f, 0x73, 0x77, 0x7b, 0x7f, 0x83,
	}
	num2 := 12
	words2 := []byte{
		0x02, 0x06, 0x0a, 0x0e, 0x12, 0x16, 0x1a, 0x1e, 0x22, 0x26, 0x2a,
		0x2c, 0x30, 0x34, 0x38, 0x3c, 0x40, 0x44, 0x48, 0x4c, 0x50, 0x54,
		0x58, 0x5c, 0x60, 0x64, 0x68, 0x6c, 0x70, 0x74, 0x78, 0x7c, 0x80, 0x84,
	}
	num3 := 12
	words3 := []byte{
		0x03, 0x07, 0x0b, 0x0f, 0x13, 0x17, 0x1b, 0x1f, 0x23, 0x27, 0x2b,
		0x2d, 0x31, 0x35, 0x39, 0x3d, 0x41, 0x45, 0x49, 0x4d, 0x51, 0x55,
		0x59, 0x5d, 0x61, 0x65, 0x69, 0x6d, 0x71, 0x75, 0x79, 0x7d, 0x81, 0x85,
	}

	blocks, e := getDataBlocks(words, version, ecLeve)
	if e != nil {
		t.Fatalf("Getdatablocks returns error, %v", e)
	}
	if l := len(blocks); l != 4 {
		t.Fatalf("len(blocks) = %v, expect 4", l)
	}
	testDataBlocks(t, blocks[0], num0, words0)
	testDataBlocks(t, blocks[1], num1, words1)
	testDataBlocks(t, blocks[2], num2, words2)
	testDataBlocks(t, blocks[3], num3, words3)
}

func testMask(t testing.TB, mask DataMask, dimension int, condition func(int, int) bool) {
	t.Helper()
	bits, _ := model.NewSquareBitMatrix(dimension)
	mask.UnmaskBitMatrix(bits, dimension)
	for i := 0; i < dimension; i++ {
		for j := 0; j < dimension; j++ {
			if condition(i, j) != bits.Get(j, i) {
				t.Fatalf("(%v, %v)", i, j)
			}
		}
	}
}

func testMaskAcrossDimensions(t testing.TB, reference int, condition func(int, int) bool) {
	t.Helper()
	mask := DataMaskValues[reference]
	for version := 1; version <= 40; version++ {
		dimension := 17 + 4*version
		testMask(t, mask, dimension, condition)
	}
}

func TestMask0(t *testing.T) {
	testMaskAcrossDimensions(t, 0, func(i, j int) bool {
		return (i+j)%2 == 0
	})
}

func TestMask1(t *testing.T) {
	testMaskAcrossDimensions(t, 1, func(i, j int) bool {
		return i%2 == 0
	})
}

func TestMask2(t *testing.T) {
	testMaskAcrossDimensions(t, 2, func(i, j int) bool {
		return j%3 == 0
	})
}

func TestMask3(t *testing.T) {
	testMaskAcrossDimensions(t, 3, func(i, j int) bool {
		return (i+j)%3 == 0
	})
}

func TestMask4(t *testing.T) {
	testMaskAcrossDimensions(t, 4, func(i, j int) bool {
		return (i/2+j/3)%2 == 0
	})
}

func TestMask5(t *testing.T) {
	testMaskAcrossDimensions(t, 5, func(i, j int) bool {
		return (i*j)%2+(i*j)%3 == 0
	})
}

func TestMask6(t *testing.T) {
	testMaskAcrossDimensions(t, 6, func(i, j int) bool {
		return ((i*j)%2+(i*j)%3)%2 == 0
	})
}

func TestMask7(t *testing.T) {
	testMaskAcrossDimensions(t, 7, func(i, j int) bool {
		return ((i+j)%2+(i*j)%3)%2 == 0
	})
}

func testErrorCorrectionLevel_ForBits(t testing.TB, bits uint, expect ErrorCorrectionLevel) {
	t.Helper()
	r, e := ECLevelForBits(bits)
	if e != nil {
		t.Fatalf("ForBits(0) returns error, %v", e)
	}
	if r != expect {
		t.Fatalf("ForBits(%v) != %v, expect %v", bits, r, expect)
	}
}

func TestErrorCorrectionLevel_ForBits(t *testing.T) {

	if _, e := ECLevelForBits(4); e == nil {
		t.Fatalf("ForBits(4) must be error")
	}

	testErrorCorrectionLevel_ForBits(t, 0, ECLevelM)
	testErrorCorrectionLevel_ForBits(t, 1, ECLevelL)
	testErrorCorrectionLevel_ForBits(t, 2, ECLevelH)
	testErrorCorrectionLevel_ForBits(t, 3, ECLevelQ)
}

func TestErrorCorrectionLevel_GetBits(t *testing.T) {
	if r := ECLevelM.GetBits(); r != 0 {
		t.Fatalf("M.GetBits = %v, expect 0", r)
	}
	if r := ECLevelL.GetBits(); r != 1 {
		t.Fatalf("L.GetBits = %v, expect 1", r)
	}
	if r := ECLevelH.GetBits(); r != 2 {
		t.Fatalf("H.GetBits = %v, expect 2", r)
	}
	if r := ECLevelQ.GetBits(); r != 3 {
		t.Fatalf("Q.GetBits = %v, expect 3", r)
	}
}

func TestErrorCorrectionLevel_String(t *testing.T) {
	if s := ECLevelL.String(); s != "L" {
		t.Fatalf("ErrorCorrectionLevel_L string is %v, expect L", s)
	}
	if s := ECLevelM.String(); s != "M" {
		t.Fatalf("ErrorCorrectionLevel_M string is %v, expect M", s)
	}
	if s := ECLevelQ.String(); s != "Q" {
		t.Fatalf("ErrorCorrectionLevel_Q string is %v, expect Q", s)
	}
	if s := ECLevelH.String(); s != "H" {
		t.Fatalf("ErrorCorrectionLevel_H string is %v, expect H", s)
	}
	if s := ErrorCorrectionLevel(-1).String(); s != "" {
		t.Fatalf("invalid ErrorCorrectionLevel string must be \"\", %v", s)
	}
}

func TestErrorCorrectionLevel_ValueOf(t *testing.T) {
	ecl, e := ParseECLevel("M")
	if e != nil {
		t.Fatalf("ValueOf(M) returns error, %v", e)
	}
	if ecl != ECLevelM {
		t.Fatalf("ValueOf(M) = %v, expect M", ecl)
	}

	ecl, e = ParseECLevel("L")
	if e != nil {
		t.Fatalf("ValueOf(L) returns error, %v", e)
	}
	if ecl != ECLevelL {
		t.Fatalf("ValueOf(L) = %v, expect L", ecl)
	}

	ecl, e = ParseECLevel("H")
	if e != nil {
		t.Fatalf("ValueOf(H) returns error, %v", e)
	}
	if ecl != ECLevelH {
		t.Fatalf("ValueOf(H) = %v, expect H", ecl)
	}

	ecl, e = ParseECLevel("Q")
	if e != nil {
		t.Fatalf("ValueOf(Q) returns error, %v", e)
	}
	if ecl != ECLevelQ {
		t.Fatalf("ValueOf(Q) = %v, expect Q", ecl)
	}

	_, e = ParseECLevel("A")
	if e == nil {
		t.Fatalf("ValueOf(A) must be error")
	}
}

var (
	MASKED_TEST_FORMAT_INFO   = uint(0x2BED)
	UNMASKED_TEST_FORMAT_INFO = uint(MASKED_TEST_FORMAT_INFO ^ 0x5412)
)

func testFormatInformation_NumBitsDiffering(t testing.TB, a, b uint, expect int) {
	t.Helper()
	if r := numBitsDiffering(a, b); r != expect {
		t.Fatalf("numBitsDiffering(%v,%v) = %v, expect %v", a, b, r, expect)
	}
}

func TestFormatInformation_NumBitsDiffering(t *testing.T) {
	testFormatInformation_NumBitsDiffering(t, 1, 1, 0)
	testFormatInformation_NumBitsDiffering(t, 0, 2, 1)
	testFormatInformation_NumBitsDiffering(t, 1, 2, 2)
	testFormatInformation_NumBitsDiffering(t, 0xffffffff, 0, 32)
}

func TestFormatInformation_Decode(t *testing.T) {
	f1 := decodeFormatInformation(MASKED_TEST_FORMAT_INFO, MASKED_TEST_FORMAT_INFO)
	if f1 == nil {
		t.Fatalf("FormatInformation is nil")
	}
	if r := f1.GetDataMask(); r != 0x07 {
		t.Fatalf("DataMask is %v, expect 7", r)
	}
	if r := f1.GetErrorCorrectionLevel(); r != ECLevelQ {
		t.Fatalf("ErrorCorrectionLevel is %v, expect Q", r)
	}

	f2 := decodeFormatInformation(UNMASKED_TEST_FORMAT_INFO, MASKED_TEST_FORMAT_INFO)

	if *f1 != *f2 {
		t.Fatalf("not same f1 and f2, f1=%v, f2=%v", *f1, *f2)
	}
}

func TestFormatInformation_DecodeWithBitDifference(t *testing.T) {
	expected := decodeFormatInformation(MASKED_TEST_FORMAT_INFO, MASKED_TEST_FORMAT_INFO)

	f := decodeFormatInformation(
		MASKED_TEST_FORMAT_INFO^0x01, MASKED_TEST_FORMAT_INFO^0x01)
	if *f != *expected {
		t.Fatalf("not same with masked 0x01, %v, expect %v", *f, *expected)
	}

	f = decodeFormatInformation(
		MASKED_TEST_FORMAT_INFO^0x03, MASKED_TEST_FORMAT_INFO^0x03)
	if *f != *expected {
		t.Fatalf("not same with masked 0x03, %v, expect %v", *f, *expected)
	}

	f = decodeFormatInformation(
		MASKED_TEST_FORMAT_INFO^0x07, MASKED_TEST_FORMAT_INFO^0x07)
	if *f != *expected {
		t.Fatalf("not same with masked 0x07, %v, expect %v", *f, *expected)
	}

	f = decodeFormatInformation(
		MASKED_TEST_FORMAT_INFO^0x0f, MASKED_TEST_FORMAT_INFO^0x0f)
	if f != nil {
		t.Fatalf("Decode with invalid formatInfo must return nil")
	}
}

func TestFormatInformation_DecodeWithMisread(t *testing.T) {
	expected := decodeFormatInformation(
		MASKED_TEST_FORMAT_INFO, MASKED_TEST_FORMAT_INFO)
	f := decodeFormatInformation(
		MASKED_TEST_FORMAT_INFO^0x03, MASKED_TEST_FORMAT_INFO^0x0F)

	if *f != *expected {
		t.Fatalf("not same with missread, %v, expect %v", *f, *expected)
	}

}

func TestQRCodeDecoderMetaData(t *testing.T) {
	points := []model.ResultPoint{
		model.NewResultPoint(10, 50),
		model.NewResultPoint(10, 10),
		model.NewResultPoint(50, 10),
	}

	md := NewDecoderMetaData(false)
	if md.IsMirrored() {
		t.Fatalf("IsMirrored must be false")
	}
	md.ApplyMirroredCorrection(points)
	if points[0].GetX() != 10 || points[0].GetY() != 50 {
		t.Fatalf("points[0] = (%v,%v), expect (10,50)", points[0].GetX(), points[0].GetY())
	}
	if points[1].GetX() != 10 || points[1].GetY() != 10 {
		t.Fatalf("points[1] = (%v,%v), expect (10,10)", points[1].GetX(), points[1].GetY())
	}
	if points[2].GetX() != 50 || points[2].GetY() != 10 {
		t.Fatalf("points[2] = (%v,%v), expect (50,10)", points[2].GetX(), points[2].GetY())
	}

	md = NewDecoderMetaData(true)
	if !md.IsMirrored() {
		t.Fatalf("IsMirrored must be true")
	}
	md.ApplyMirroredCorrection(points)
	if points[0].GetX() != 50 || points[0].GetY() != 10 {
		t.Fatalf("points[0] = (%v,%v), expect (50,10)", points[0].GetX(), points[0].GetY())
	}
	if points[1].GetX() != 10 || points[1].GetY() != 10 {
		t.Fatalf("points[1] = (%v,%v), expect (10,10)", points[1].GetX(), points[1].GetY())
	}
	if points[2].GetX() != 10 || points[2].GetY() != 50 {
		t.Fatalf("points[2] = (%v,%v), expect (10,50)", points[2].GetX(), points[2].GetY())
	}

}

func testModeForBits(t testing.TB, bits int, expect *Mode) {
	t.Helper()
	mode, e := ModeForBits(bits)
	if e != nil {
		t.Fatalf("ModeForBits(%v) returns error, %v", bits, e)
	}
	if mode != expect {
		t.Fatalf("ModeForBits(%v) = %v, expect %v", bits, mode, expect)
	}
}

func TestModeForBits(t *testing.T) {
	testModeForBits(t, 0, ModeTerminator)
	testModeForBits(t, 1, ModeNumeric)
	testModeForBits(t, 2, ModeAlphanumeric)
	testModeForBits(t, 3, ModeStructuredAppend)
	testModeForBits(t, 4, ModeByte)
	testModeForBits(t, 5, ModeFNC1FirstPosition)
	testModeForBits(t, 7, ModeECI)
	testModeForBits(t, 8, ModeKanji)
	testModeForBits(t, 9, ModeFNC1SecondPosition)
	testModeForBits(t, 0xD, ModeHanzi)

	if _, e := ModeForBits(6); e == nil {
		t.Fatalf("ModeForBits(6) must be error")
	}
}

func TestModeNumeric(t *testing.T) {
	mode := ModeNumeric
	if r := mode.GetBits(); r != 1 {
		t.Fatalf("Bits = %v, expect 1", r)
	}

	ver, _ := GetVersionForNumber(9)
	if r := mode.GetCharacterCountBits(ver); r != 10 {
		t.Fatalf("CharacterCountBits(ver=9) = %v, expect 10", r)
	}
	ver, _ = GetVersionForNumber(10)
	if r := mode.GetCharacterCountBits(ver); r != 12 {
		t.Fatalf("CharacterCountBits(ver=10) = %v, expect 12", r)
	}
	ver, _ = GetVersionForNumber(26)
	if r := mode.GetCharacterCountBits(ver); r != 12 {
		t.Fatalf("CharacterCountBits(ver=26) = %v, expect 12", r)
	}
	ver, _ = GetVersionForNumber(27)
	if r := mode.GetCharacterCountBits(ver); r != 14 {
		t.Fatalf("CharacterCountBits(ver=23) = %v, expect 14", r)
	}
}

func TestModeAlphaNumeric(t *testing.T) {
	mode := ModeAlphanumeric
	if r := mode.GetBits(); r != 2 {
		t.Fatalf("Bits = %v, expect 2", r)
	}

	ver, _ := GetVersionForNumber(9)
	if r := mode.GetCharacterCountBits(ver); r != 9 {
		t.Fatalf("CharacterCountBits(ver=9) = %v, expect 9", r)
	}
	ver, _ = GetVersionForNumber(10)
	if r := mode.GetCharacterCountBits(ver); r != 11 {
		t.Fatalf("CharacterCountBits(ver=10) = %v, expect 11", r)
	}
	ver, _ = GetVersionForNumber(26)
	if r := mode.GetCharacterCountBits(ver); r != 11 {
		t.Fatalf("CharacterCountBits(ver=26) = %v, expect 11", r)
	}
	ver, _ = GetVersionForNumber(27)
	if r := mode.GetCharacterCountBits(ver); r != 13 {
		t.Fatalf("CharacterCountBits(ver=23) = %v, expect 13", r)
	}
}

func testMode_String(t testing.TB, mode *Mode, expect string) {
	t.Helper()
	str := mode.String()
	if str != expect {
		t.Fatalf("String = \"%v\", expect \"%v\"", str, expect)
	}
}

func TestMode_String(t *testing.T) {
	testMode_String(t, ModeTerminator, "TERMINATOR")
	testMode_String(t, ModeNumeric, "NUMERIC")
	testMode_String(t, ModeAlphanumeric, "ALPHANUMERIC")
	testMode_String(t, ModeStructuredAppend, "STRUCTURED_APPEND")
	testMode_String(t, ModeByte, "BYTE")
	testMode_String(t, ModeECI, "ECI")
	testMode_String(t, ModeKanji, "KANJI")
	testMode_String(t, ModeFNC1FirstPosition, "FNC1_FIRST_POSITION")
	testMode_String(t, ModeFNC1SecondPosition, "FNC1_SECOND_POSITION")
	testMode_String(t, ModeHanzi, "HANZI")

	testMode_String(t, nil, "")
}

func checkVersion(t testing.TB, v *Version, number, dimension int) {
	t.Helper()
	if v == nil {
		t.Fatalf("Version is nil, number=%d, dimension=%d", number, dimension)
	}
	num := v.GetVersionNumber()
	if num != number {
		t.Fatalf("version number is %v, expect %v", num, number)
	}
	if num > 1 {
		l := len(v.GetAlignmentPatternCenters())
		if l == 0 {
			t.Fatalf("AlignmentPatternCenters is empty")
		}
	}
	dim := v.GetDimensionForVersion()
	if dim != dimension {
		t.Fatalf("DimensionForVersion is %v, expect %v", dim, dimension)
	}

	if l := len(v.ecBlocks); l != 4 {
		t.Fatalf("ecBlocks must has 4 ECBlocks, %v", l)
	}

	if _, e := v.buildFunctionPattern(); e != nil {
		t.Fatalf("BuildFunctionPattern failed, (%d,%d), %v", number, dimension, e)
	}
}

func TestVersionForNumber(t *testing.T) {
	_, e := GetVersionForNumber(0)
	if e == nil {
		t.Fatalf("GetVersionForNumber(0) must be error")
	}
	for i := 1; i <= 40; i++ {
		v, _ := GetVersionForNumber(i)
		checkVersion(t, v, i, 4*i+17)
	}
}

func TestGetProvisionalVersionForDimension(t *testing.T) {
	for i := 1; i <= 40; i++ {
		v, e := GetProvisionalVersionForDimension(4*i + 17)
		if e != nil {
			t.Fatalf("GetProvisiionalVersionForDimension(%v * i + 17) failed: %v", i, e)
		}
		if n := v.GetVersionNumber(); n != i {
			t.Fatalf("VersionNumber is %v, expect %v", n, i)
		}
	}
}

func doTestVersion(t testing.TB, exceptedVersion, mask int) {
	t.Helper()
	v, e := decodeVersionInformation(mask)
	if e != nil {
		t.Fatalf("decodeVersionInformation(%v) failed: %v", mask, e)
	}
	if n := v.GetVersionNumber(); n != exceptedVersion {
		t.Fatalf("decodeVersionInformation(%v) version number is %v, expect %v", mask, n, exceptedVersion)
	}
}

func TestDecodeVersionInformation(t *testing.T) {
	doTestVersion(t, 7, 0x07C94)
	doTestVersion(t, 12, 0x0C762)
	doTestVersion(t, 17, 0x1145D)
	doTestVersion(t, 22, 0x168C9)
	doTestVersion(t, 27, 0x1B08E)
	doTestVersion(t, 32, 0x209D5)
}

func TestVersion1(t *testing.T) {
	v := NewVersion(1, []int{},
		ECBlocks{7, []ECB{{1, 19}}},
		ECBlocks{10, []ECB{{1, 16}}},
		ECBlocks{13, []ECB{{1, 13}}},
		ECBlocks{17, []ECB{{1, 9}}})

	if r := v.GetTotalCodewords(); r != 26 {
		t.Fatalf("totalCodewords = %v, expect 26", r)
	}

	ecbs := v.GetECBlocksForLevel(-1)
	if ecbs != nil {
		t.Fatalf("ECBlocksForLevel(-1) must return nil")
	}

	ecbs = v.GetECBlocksForLevel(ECLevelL)
	expect := &ECBlocks{7, []ECB{{1, 19}}}
	if !reflect.DeepEqual(ecbs, expect) {
		t.Fatalf("ECBlocksForLevel(L) is %v, expect %v", ecbs, expect)
	}
	ecbs = v.GetECBlocksForLevel(ECLevelM)
	expect = &ECBlocks{10, []ECB{{1, 16}}}
	if !reflect.DeepEqual(ecbs, expect) {
		t.Fatalf("ECBlocksForLevel(M) is %v, expect %v", ecbs, expect)
	}
	ecbs = v.GetECBlocksForLevel(ECLevelQ)
	expect = &ECBlocks{13, []ECB{{1, 13}}}
	if !reflect.DeepEqual(ecbs, expect) {
		t.Fatalf("ECBlocksForLevel(Q) is %v, expect %v", ecbs, expect)
	}
	ecbs = v.GetECBlocksForLevel(ECLevelH)
	expect = &ECBlocks{17, []ECB{{1, 9}}}
	if !reflect.DeepEqual(ecbs, expect) {
		t.Fatalf("ECBlocksForLevel(H) is %v, expect %v", ecbs, expect)
	}

	if r := ecbs.GetTotalECCodewords(); r != 17 {
		t.Fatalf("ECBlocks.GetNumBlocks is %v, expect 9", r)
	}
}

func TestVersion_GetProvisionalVersionForDimensionFail(t *testing.T) {
	_, e := GetProvisionalVersionForDimension(3)
	if e == nil {
		t.Fatalf("GetProvisionalVersionForDimension(3) must be error")
	}

	_, e = GetProvisionalVersionForDimension(181)
	if e == nil {
		t.Fatalf("GetProvisionalVersionForDimension(3) must be error")
	}
}

func TestVersion_BuildFunctionPatternFail(t *testing.T) {

	v := &Version{-5, []int{}, []ECBlocks{}, 0}
	_, e := v.buildFunctionPattern()
	if e == nil {
		t.Fatalf("BuildFunctionPatturn must be error")
	}
}

func TestDecodeVersionInformationUnmatch(t *testing.T) {
	v, e := decodeVersionInformation(0x0C763)
	if e != nil {
		t.Fatalf("decodeVersionInformation(0x0C763) failed :%v", e)
	}
	if n := v.GetVersionNumber(); n != 12 {
		t.Fatalf("best version number is %v, expect 12", n)
	}

	if _, e := decodeVersionInformation(0); e == nil {
		t.Fatalf("decodeVersionInformation(0) must be error")
	}
}

func TestVersion_String(t *testing.T) {
	v, _ := decodeVersionInformation(0x0C763)
	if str := v.String(); str != "12" {
		t.Fatalf("String = \"%v\", expect \"12\"", str)
	}
	v = nil
	if str := v.String(); str != "" {
		t.Fatalf("String = \"%v\", expect \"\"", str)
	}
}

func unsetRegionDetector(image *model.BitMatrix, x, y, w, h int) {
	for i := y; i < y+h; i++ {
		for j := x; j < x+w; j++ {
			image.Unset(j, i)
		}
	}
}

func TestAlignmentPatternFinder_centerFromEnd(t *testing.T) {
	stateCount := []int{1, 2, 3}
	end := 10
	expect := float64(6)
	if r := alignmentPatternCenterFromEnd(stateCount, end); r != expect {
		t.Fatalf("centerFromEnd(%v, %v) = %v, expect %v", stateCount, end, r, expect)
	}
}

func TestAlignmentPatternFinder_foundPatternCross(t *testing.T) {
	image, _ := model.NewBitMatrix(10, 10)
	f := NewAlignmentPatternFinder(image, 0, 0, 10, 10, 2, nil)

	stateCount := []int{2, 2, 2}
	if !f.foundPatternCross(stateCount) {
		t.Fatalf("foundPatternCross(%v) returns false, expect true", stateCount)
	}

	f.moduleSize = 1
	if f.foundPatternCross(stateCount) {
		t.Fatalf("foundPatternCross(%v) returns true, expect false", stateCount)
	}
}

func TestAlignmentPatternFinder_crossCheckVertical(t *testing.T) {
	image, _ := model.NewBitMatrix(6, 6)
	image.SetRegion(0, 0, 6, 6)

	f := NewAlignmentPatternFinder(image, 0, 0, 5, 5, 1, nil)

	if r := f.crossCheckVertical(2, 2, 1, 3); !math.IsNaN(r) {
		t.Fatalf("crossCheckVertical() must return NaN, %v", r)
	}

	image.Unset(2, 0)
	image.Unset(2, 1)
	if r := f.crossCheckVertical(2, 2, 1, 3); !math.IsNaN(r) {
		t.Fatalf("crossCheckVertical() must return NaN, %v", r)
	}

	image.Set(2, 0)
	if r := f.crossCheckVertical(2, 2, 1, 3); !math.IsNaN(r) {
		t.Fatalf("crossCheckVertical() must return NaN, %v", r)
	}

	image.Unset(2, 3)
	image.Unset(2, 4)
	image.Unset(2, 5)
	if r := f.crossCheckVertical(2, 2, 1, 3); !math.IsNaN(r) {
		t.Fatalf("crossCheckVertical() must return NaN, %v", r)
	}

	image.Set(2, 5)
	if r := f.crossCheckVertical(2, 2, 2, 10); !math.IsNaN(r) {
		t.Fatalf("crossCheckVertical() must return NaN, %v", r)
	}

	if r := f.crossCheckVertical(2, 2, 2, 3); !math.IsNaN(r) {
		t.Fatalf("crossCheckVertical() must return NaN, %v", r)
	}

	image.Set(2, 4)
	if r := f.crossCheckVertical(2, 2, 2, 3); r != 2.5 {
		t.Fatalf("crossCheckVertical() = %v, expect 2.5", r)
	}
}

func TestAlignmentPattern_handlePossibleCenter(t *testing.T) {
	image, _ := model.NewBitMatrix(10, 10)
	image.SetRegion(0, 0, 10, 10)

	var foundPoint *AlignmentPattern
	rpCallback := func(p model.ResultPoint) {
		foundPoint = p.(*AlignmentPattern)
	}

	f := NewAlignmentPatternFinder(image, 0, 0, 10, 10, 1, rpCallback)

	stateCount := []int{1, 1, 1}

	r := f.handlePossibleCenter(stateCount, 3, 3)
	if r != nil {
		t.Fatalf("handlePossibleCenter() must be nil")
	}
	if foundPoint != nil {
		t.Fatalf("RsultPointCallback called, %v", foundPoint)
	}

	unsetRegionDetector(image, 1, 1, 3, 3)
	image.Set(2, 2)
	foundPoint = nil
	expoint := NewAlignmentPattern(2.5, 2.5, 1)

	r = f.handlePossibleCenter(stateCount, 2, 4)
	if r != nil {
		t.Fatalf("handlePossibleCenter() must be nil")
	}
	if !reflect.DeepEqual(foundPoint, expoint) {
		t.Fatalf("foundPoint = %v, expect %v", foundPoint, expoint)
	}

	foundPoint = nil

	r = f.handlePossibleCenter(stateCount, 2, 4)
	if !reflect.DeepEqual(r, expoint) {
		t.Fatalf("handlePossibleCenter() = %v, expect %v", r, expoint)
	}
	if foundPoint != nil {
		t.Fatalf("RsultPointCallback called, %v", foundPoint)
	}

	unsetRegionDetector(image, 6, 6, 3, 3)
	image.Set(7, 7)
	foundPoint = nil
	expoint = NewAlignmentPattern(7.5, 7.5, 1)

	r = f.handlePossibleCenter(stateCount, 7, 9)
	if r != nil {
		t.Fatalf("handlePossibleCenter() must be nil")
	}
	if !reflect.DeepEqual(foundPoint, expoint) {
		t.Fatalf("foundPoint = %v, expect %v", foundPoint, expoint)
	}
}

func TestAlignmentPatternFinder_Find(t *testing.T) {
	image, _ := model.NewBitMatrix(30, 30)

	f := NewAlignmentPatternFinder(image, 0, 0, 0, 0, 1, nil)

	r, e := f.Find()
	if r != nil || e == nil {
		t.Fatalf("Find must be error, %v, %v", r, e)
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("error must be NotFoundException, %T", e)
	}

	image.SetRegion(1, 1, 5, 5)
	unsetRegionDetector(image, 2, 2, 3, 3)
	image.Set(3, 3)
	expect := NewAlignmentPattern(3.5, 3.5, 1)

	image.SetRegion(9, 9, 12, 12)
	unsetRegionDetector(image, 10, 10, 9, 10)
	image.SetRegion(13, 13, 3, 4)
	expect2 := NewAlignmentPattern(14.5, 15, 3)

	f.width = 10
	f.height = 10
	r, e = f.Find()
	if e != nil {
		t.Fatalf("find failed, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("find returns %v, expect %v", r, expect)
	}

	f.startX = 8
	f.startY = 8
	f.width = 15
	f.height = 15
	f.moduleSize = 3
	r, e = f.Find()
	if e != nil {
		t.Fatalf("find failed, %v", e)
	}
	if !reflect.DeepEqual(r, expect2) {
		t.Fatalf("find returns %v, expect %v", r, expect2)
	}

	f.startX = 0
	f.startY = 0
	f.width = 5
	f.height = 5
	f.moduleSize = 1
	r, e = f.Find()
	if e != nil {
		t.Fatalf("find failed, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("find returns %v, expect %v", r, expect)
	}
}

func TestNewAlignmentPattern(t *testing.T) {
	a := NewAlignmentPattern(1.5, 2.5, 3.5)
	if a.GetX() != 1.5 && a.GetY() != 2.5 {
		t.Fatalf("x,y = %v,%v, expect 1.5,2.5", a.GetX(), a.GetY())
	}
	if a.estimatedModuleSize != 3.5 {
		t.Fatalf("estimatedModuleSize = %v, expect 3.5", a.estimatedModuleSize)
	}
}

func TestAlignmentPattern_AboutEquals(t *testing.T) {
	a := NewAlignmentPattern(10.2, 15.3, 1.0)
	if a.AboutEquals(1.0, 15, 12) {
		t.Fatalf("AboutEquals(1.0,15,11) must be false")
	}
	if a.AboutEquals(1.0, 14, 10) {
		t.Fatalf("AboutEquals(1.0,14,10) must be false")
	}
	if a.AboutEquals(0.1, 15, 10) {
		t.Fatalf("AboutEquals(0.1,15,10) must be false")
	}
	if a.AboutEquals(2.1, 15, 10) {
		t.Fatalf("AboutEquals(2.1,15,10) must be false")
	}

	if !a.AboutEquals(1.1, 15, 10) {
		t.Fatalf("AboutEquals(1.1,15,10) must be true")
	}
}

func TestAlignmentPattern_CombineEstimate(t *testing.T) {
	a := NewAlignmentPattern(10.5, 15.5, 1.0)

	a2 := a.CombineEstimate(12.0, 12.0, 2.5)

	if r := a2.GetX(); r != 11.25 {
		t.Fatalf("a2.x = %v, expect 11.25", r)
	}
	if r := a2.GetY(); r != 13.75 {
		t.Fatalf("a2.y = %v, expect 13.75", r)
	}
	if r := a2.estimatedModuleSize; r != 1.75 {
		t.Fatalf("a2.estimatedModuleSize = %v, expect 1.75", r)
	}
}

func makeAlignPattern(image *model.BitMatrix, x, y int) {
	image.SetRegion(x-2, y-2, 5, 5)
	unsetRegionDetector(image, x-1, y-1, 3, 3)
	image.Set(x, y)
}

func makeAlignPattern3(image *model.BitMatrix, x, y int) {
	image.SetRegion(x-7, y-7, 15, 15)
	unsetRegionDetector(image, x-4, y-4, 9, 9)
	image.SetRegion(x-1, y-1, 3, 3)
}

func makePattern3(image *model.BitMatrix, x, y int) {
	image.SetRegion(x-10, y-10, 21, 21)
	unsetRegionDetector(image, x-7, y-7, 15, 15)
	image.SetRegion(x-4, y-4, 9, 9)
}

func TestNewDetector(t *testing.T) {
	image, _ := model.NewBitMatrix(10, 10)
	d := NewDetector(image)

	if r := d.GetImage(); r != image {
		t.Fatalf("GetImage returns %p, expect %p", r, image)
	}

	if r := d.GetResultPointCallback(); r != nil {
		t.Fatalf("GetResultPointCallback must be nil")
	}
}

func TestDetector_findAlingmentInReagion(t *testing.T) {
	image, _ := model.NewBitMatrix(10, 10)
	d := NewDetector(image)

	_, e := d.findAlignmentInRegion(5, 10, 10, 3)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("findAlignmentInRegion must be NotFoundException")
	}

	image, _ = model.NewBitMatrix(20, 10)
	d = NewDetector(image)
	_, e = d.findAlignmentInRegion(5, 10, 10, 3)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("findAlignmentInRegion must be NotFoundException")
	}

	image, _ = model.NewBitMatrix(40, 40)
	image.SetRegion(5, 5, 30, 30)

	unsetRegionDetector(image, 7, 7, 6, 6)
	image.SetRegion(9, 9, 2, 2)
	unsetRegionDetector(image, 28, 20, 6, 6)
	image.SetRegion(30, 22, 2, 2)
	unsetRegionDetector(image, 15, 28, 6, 6)
	image.SetRegion(17, 30, 2, 2)

	d = NewDetector(image)
	ap, e := d.findAlignmentInRegion(2, 28, 30, 8)

	if e != nil {
		t.Fatalf("findAlignmentInRegion returns error: %v", e)
	}

	ex := NewAlignmentPattern(31, 23, 2)
	if ap.GetX() != ex.GetX() || ap.GetY() != ex.GetY() || ap.estimatedModuleSize != ex.estimatedModuleSize {
		t.Fatalf("findAlignmentInRegion returns %v, expect %v", ap, ex)
	}
}

func TestDetector_sizeOfBlackWhiteBlackRun(t *testing.T) {
	image, _ := model.NewBitMatrix(20, 20)
	d := NewDetector(image)

	s := d.sizeOfBlackWhiteBlackRun(5, 3, 18, 10)
	if !math.IsNaN(s) {
		t.Fatalf("size must be NaN, %v", s)
	}

	image.SetRegion(9, 0, 4, 20)
	s = d.sizeOfBlackWhiteBlackRun(5, 3, 17, 12)
	if s != 10 {
		t.Fatalf("size must be 10, %v", s)
	}

	image.Clear()
	image.SetRegion(0, 10, 20, 4)
	s = d.sizeOfBlackWhiteBlackRun(12, 17, 3, 5)
	if s != 10 {
		t.Fatalf("size must be 10, %v", s)
	}

	image.Clear()
	image.SetRegion(5, 3, 1, 1)
	image.SetRegion(16, 11, 2, 2)
	s = d.sizeOfBlackWhiteBlackRun(5, 3, 16, 12)
	if s != 15 {
		t.Fatalf("size must be 15, %v", s)
	}
}

func TestDetector_sizeOfBlackWhiteBlackRunBothWays(t *testing.T) {
	image, _ := model.NewBitMatrix(30, 30)
	d := NewDetector(image)

	image.SetRegion(16, 0, 3, 30)
	image.SetRegion(12, 0, 3, 30)
	s := d.sizeOfBlackWhiteBlackRunBothWays(15, 15, 27, 24)
	if s != 9 {
		t.Fatalf("size = %v, expect 9", s)
	}

	image.Clear()
	image.SetRegion(16-10, 0, 3, 30)
	image.SetRegion(12-10, 0, 3, 30)
	s = d.sizeOfBlackWhiteBlackRunBothWays(15-10, 15-10, 27-10, 24-10)
	if s != 9 {
		t.Fatalf("size = %v, expect 9", s)
	}

	image.Clear()
	image.SetRegion(16+10, 0, 3, 30)
	image.SetRegion(12+10, 0, 3, 30)
	s = d.sizeOfBlackWhiteBlackRunBothWays(15+10, 15+10, 3+10, 6+10)
	if s != 9 {
		t.Fatalf("size = %v, expect 9", s)
	}

	image.Clear()
	image.SetRegion(0, 16-5, 30, 3)
	image.SetRegion(0, 12-5, 30, 3)
	s = d.sizeOfBlackWhiteBlackRunBothWays(15-5, 15-5, 24-5, 27-5)
	if s != 9 {
		t.Fatalf("size = %v, expect 9", s)
	}

	image.Clear()
	image.SetRegion(0, 16+5, 30, 3)
	image.SetRegion(0, 12+5, 30, 3)
	s = d.sizeOfBlackWhiteBlackRunBothWays(15+5, 15+5, 6+5, 3+5)
	if s != 9 {
		t.Fatalf("size = %v, expect 9", s)
	}
}

func TestDetector_calculateModuleSizeOneWay(t *testing.T) {
	image, _ := model.NewBitMatrix(100, 100)
	makePattern(image, 20, 20, 3)
	makePattern(image, 80, 20, 3)
	d := NewDetector(image)

	p1 := model.NewResultPoint(20, 20)
	p2 := model.NewResultPoint(80, 20)

	s := d.calculateModuleSizeOneWay(p1, p2)
	if s != 3 {
		t.Fatalf("size = %v, expect 3", s)
	}

	image.Clear()
	makePattern(image, 20, 20, 4)
	s = d.calculateModuleSizeOneWay(p1, p2)
	if s != 4 {
		t.Fatalf("size = %v, expect 4", s)
	}

	image.Clear()
	makePattern(image, 20, 80, 2)
	p2 = model.NewResultPoint(20, 80)
	s = d.calculateModuleSizeOneWay(p1, p2)
	if s != 2 {
		t.Fatalf("size = %v, expect 2", s)
	}
}

func TestDetector_calculateModuleSize(t *testing.T) {
	image, _ := model.NewBitMatrix(100, 100)
	makePattern(image, 20, 20, 4)
	makePattern(image, 20, 80, 5)
	makePattern(image, 80, 20, 3)

	d := NewDetector(image)
	topLeft := model.NewResultPoint(20, 20)
	topRight := model.NewResultPoint(80, 20)
	bottomLeft := model.NewResultPoint(20, 80)

	s := d.calculateModuleSize(topLeft, topRight, bottomLeft)
	if s != 4 {
		t.Fatalf("size = %v, expect 4", s)
	}
}

func TestDetector_computeDimension(t *testing.T) {
	image, _ := model.NewBitMatrix(100, 100)
	d := NewDetector(image)
	topLeft := model.NewResultPoint(20, 20)
	topRight := model.NewResultPoint(80, 20)
	bottomLeft := model.NewResultPoint(20, 80)

	r, e := d.computeDimension(topLeft, topRight, bottomLeft, 2)
	if e != nil {
		t.Fatalf("computeDimension returns error, %v", e)
	}
	if r != 37 {
		t.Fatalf("computeDimension returns %v, expect 37", r)
	}

	bottomLeft = model.NewResultPoint(20, 75)
	r, e = d.computeDimension(topLeft, topRight, bottomLeft, 2)
	if e != nil {
		t.Fatalf("computeDimension returns error, %v", e)
	}
	if r != 37 {
		t.Fatalf("computeDimension returns %v, expect 37", r)
	}

	bottomLeft = model.NewResultPoint(20, 85)
	r, e = d.computeDimension(topLeft, topRight, bottomLeft, 2)
	if e != nil {
		t.Fatalf("computeDimension returns error, %v", e)
	}
	if r != 37 {
		t.Fatalf("computeDimension returns %v, expect 37", r)
	}

	bottomLeft = model.NewResultPoint(20, 72)
	_, e = d.computeDimension(topLeft, topRight, bottomLeft, 2)
	if e == nil {
		t.Fatalf("computeDimension must be error")
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("computeDimension must be NotFoundException, %v", e)
	}
}

func TestDetector_createTransform(t *testing.T) {

	topLeft := model.NewResultPoint(20, 20)
	topRight := model.NewResultPoint(20, 80)
	bottomLeft := model.NewResultPoint(80, 20)
	alignmentPattern := NewAlignmentPattern(75, 75, 1)

	transform := createTransform(topLeft, topRight, bottomLeft, alignmentPattern, 1)
	v := reflect.ValueOf(transform).Elem()
	if r := v.FieldByName("a11").Float(); r != -31.5 {
		t.Fatalf("transform.a11 = %v, expect -31.5", r)
	}
	if r := v.FieldByName("a21").Float(); r != -328.5 {
		t.Fatalf("transform.a21 = %v, expect -328.5", r)
	}
	if r := v.FieldByName("a31").Float(); r != 1665 {
		t.Fatalf("transform.a31 = %v, expect 1665", r)
	}
	if r := v.FieldByName("a12").Float(); r != -328.5 {
		t.Fatalf("transform.a12 = %v, expect -328.5", r)
	}
	if r := v.FieldByName("a22").Float(); r != -31.5 {
		t.Fatalf("transform.a22 = %v, expect -31.5", r)
	}
	if r := v.FieldByName("a32").Float(); r != 1665 {
		t.Fatalf("transform.a32 = %v, expect 1665", r)
	}
	if r := v.FieldByName("a13").Float(); r != -1.575 {
		t.Fatalf("transform.a13 = %v, expect -1.575", r)
	}
	if r := v.FieldByName("a23").Float(); r != -1.575 {
		t.Fatalf("transform.a23 = %v, expect -1.575", r)
	}
	if r := v.FieldByName("a33").Float(); r != 31.275 {
		t.Fatalf("transform.a33 = %v, expect 31.275", r)
	}

	topLeft = model.NewResultPoint(20, 50)
	topRight = model.NewResultPoint(50, 20)
	bottomLeft = model.NewResultPoint(50, 80)
	transform = createTransform(topLeft, topRight, bottomLeft, nil, 2)

	v = reflect.ValueOf(transform).Elem()
	if r := v.FieldByName("a11").Float(); r != -150 {
		t.Fatalf("transform.a11 = %v, expect -150", r)
	}
	if r := v.FieldByName("a21").Float(); r != -150 {
		t.Fatalf("transform.a21 = %v, expect -150", r)
	}
	if r := v.FieldByName("a31").Float(); r != 1550 {
		t.Fatalf("transform.a31 = %v, expect 1550", r)
	}
	if r := v.FieldByName("a12").Float(); r != 150 {
		t.Fatalf("transform.a12 = %v, expect 150", r)
	}
	if r := v.FieldByName("a22").Float(); r != -150 {
		t.Fatalf("transform.a22 = %v, expect -150", r)
	}
	if r := v.FieldByName("a32").Float(); r != 1250 {
		t.Fatalf("transform.a32 = %v, expect 1250", r)
	}
	if r := v.FieldByName("a13").Float(); r != 0 {
		t.Fatalf("transform.a13 = %v, expect 0", r)
	}
	if r := v.FieldByName("a23").Float(); r != 0 {
		t.Fatalf("transform.a23 = %v, expect 0", r)
	}
	if r := v.FieldByName("a33").Float(); r != 25 {
		t.Fatalf("transform.a33 = %v, expect 25", r)
	}
}

func TestDetector_ProcessFinderPatternInfo(t *testing.T) {
	image, _ := model.NewBitMatrix(300, 300)
	d := NewDetector(image)

	image.SetRegion(18, 18, 5, 5)
	unsetRegionDetector(image, 19, 19, 3, 3)
	image.Set(20, 20)
	image.SetRegion(28, 18, 5, 5)
	unsetRegionDetector(image, 29, 19, 3, 3)
	image.Set(30, 20)
	image.SetRegion(18, 28, 5, 5)
	unsetRegionDetector(image, 19, 29, 3, 3)
	image.Set(20, 30)
	info := FinderPatternInfo{
		topLeft:    NewFinderPattern1(20, 20, 1),
		topRight:   NewFinderPattern1(30, 20, 1),
		bottomLeft: NewFinderPattern1(20, 30, 1),
	}
	_, e := d.ProcessFinderPatternInfo(&info)
	if e == nil {
		t.Fatalf("ProcessFinderPatternInfo must be error")
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("ProcessFinderPatternInfo must be NotFoundException, %v", e)
	}

	image.Clear()
	makePattern(image, 20, 20, 1)
	makePattern(image, 20, 80, 1)
	makePattern(image, 72, 20, 1)
	info.topRight = NewFinderPattern1(20, 80, 1)
	info.bottomLeft = NewFinderPattern1(72, 20, 1)
	_, e = d.ProcessFinderPatternInfo(&info)
	if e == nil {
		t.Fatalf("ProcessFinderPatternInfo must be error")
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("ProcessFinderPatternInfo must be NotFoundException, %v", e)
	}

	image.Clear()
	makePattern(image, 20, 20, 1)
	makePattern(image, 20, 270, 1)
	makePattern(image, 270, 20, 1)
	info.topRight = NewFinderPattern1(20, 270, 1)
	info.bottomLeft = NewFinderPattern1(270, 20, 1)
	_, e = d.ProcessFinderPatternInfo(&info)
	if e == nil {
		t.Fatalf("ProcessFinderPatternInfo must be error")
	}
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("ProcessFinderPatternInfo must be FormatException, %v", e)
	}

	image.Clear()
	makePattern(image, 20, 20, 1)
	makePattern(image, 35, 20, 1)
	makePattern(image, 20, 35, 1)
	info.topLeft = NewFinderPattern1(20, 20, 1)
	info.topRight = NewFinderPattern1(35, 20, 1)
	info.bottomLeft = NewFinderPattern1(20, 35, 1)
	r, e := d.ProcessFinderPatternInfo(&info)
	if e != nil {
		t.Fatalf("ProcessFinderPatternInfo returns error, %v", e)
	}
	if c := len(r.GetPoints()); c != 3 {
		t.Fatalf("points has %v members, expect 3", c)
	}
	if p := r.GetPoints()[0]; p != info.bottomLeft {
		t.Fatalf("points[0] is not bottomLeft (%p, %p)", p, info.bottomLeft)
	}
	if p := r.GetPoints()[1]; p != info.topLeft {
		t.Fatalf("points[0] is not topLeft (%p, %p)", p, info.topLeft)
	}
	if p := r.GetPoints()[2]; p != info.topRight {
		t.Fatalf("points[0] is not topRight (%p, %p)", p, info.topRight)
	}

	image.Clear()

	makePattern(image, 13, 13, 1)
	makePattern(image, 13+38, 13, 1)
	makePattern(image, 13, 13+38, 1)
	info.topLeft = NewFinderPattern1(13, 13, 1)
	info.topRight = NewFinderPattern1(13+38, 13, 1)
	info.bottomLeft = NewFinderPattern1(13, 13+38, 1)
	makeAlignPattern(image, 10+6, 10+22)
	makeAlignPattern(image, 10+22, 10+6)
	makeAlignPattern(image, 10+22, 10+22)
	makeAlignPattern(image, 10+22, 10+38)
	makeAlignPattern(image, 10+38, 10+22)
	makeAlignPattern(image, 10+38, 10+38)
	r, e = d.ProcessFinderPatternInfo(&info)
	if e != nil {
		t.Fatalf("ProcessFinderPatternInfo returns error, %v", e)
	}
	if c := len(r.GetPoints()); c != 4 {
		t.Fatalf("points has %v members, expect 4", c)
	}
	if p := r.GetPoints()[0]; p != info.bottomLeft {
		t.Fatalf("points[0] is not bottomLeft (%p, %p)", p, info.bottomLeft)
	}
	if p := r.GetPoints()[1]; p != info.topLeft {
		t.Fatalf("points[1] is not topLeft (%p, %p)", p, info.topLeft)
	}
	if p := r.GetPoints()[2]; p != info.topRight {
		t.Fatalf("points[2] is not topRight (%p, %p)", p, info.topRight)
	}
	if p := r.GetPoints()[3]; p.GetX() != 48.5 || p.GetY() != 48.5 {
		t.Fatalf("alignmentPattern is (%v,%v), expect (48.5,48.5)", p.GetX(), p.GetY())
	}

	image.Clear()
	makePattern(image, 290, 20, 1)
	makePattern(image, 250, 60, 1)
	makePattern(image, 290, 100, 1)
	info.topLeft = NewFinderPattern1(250, 60, 1)
	info.topRight = NewFinderPattern1(290, 20, 1)
	info.bottomLeft = NewFinderPattern1(290, 100, 1)
	r, e = d.ProcessFinderPatternInfo(&info)
	if e == nil {
		t.Fatalf("ProcessFinderPatternInfo must be error")
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("ProcessFinderPatternInfo must be NotFoundException, %v", e)
	}
}

func TestDetector_DetectWithHint(t *testing.T) {
	cbpoints := make([]model.ResultPoint, 0)
	callback := model.ResultPointCallback(func(p model.ResultPoint) {
		cbpoints = append(cbpoints, p)
	})

	hints := make(model.DecodeHints)
	hints[model.DecodeHintNeedResultPointCallback] = callback

	image, _ := model.NewBitMatrix(45, 45)
	makePattern(image, 10+3, 10+3, 1)
	makePattern(image, 10+3+22, 10+3, 1)
	makePattern(image, 10+3, 10+3+22, 1)
	makeAlignPattern(image, 10+22, 10+22)

	d := NewDetector(image)
	r, e := d.Detect(hints)
	if e != nil {
		t.Fatalf("Detect returns error, %v", e)
	}
	if len(cbpoints) != 4 {
		t.Fatalf("Callback count is %v, expect 4", len(cbpoints))
	}

	if p := r.GetPoints()[0]; p.GetX() != 13.5 || p.GetY() != 35.5 {
		t.Fatalf("points[0] = (%v,%v), expect (13.5,35.5)", p.GetX(), p.GetY())
	}

	if p := r.GetPoints()[1]; p.GetX() != 13.5 || p.GetY() != 13.5 {
		t.Fatalf("points[1] = (%v,%v), expect (13.5,13.5)", p.GetX(), p.GetY())
	}

	if p := r.GetPoints()[2]; p.GetX() != 35.5 || p.GetY() != 13.5 {
		t.Fatalf("points[2] = (%v,%v), expect (35.5,13.5)", p.GetX(), p.GetY())
	}

	if p := r.GetPoints()[3]; p.GetX() != 32.5 || p.GetY() != 32.5 {
		t.Fatalf("points[3] = (%v,%v), expect (32.5,32.5)", p.GetX(), p.GetY())
	}

	for _, p := range cbpoints {
		if !(p.GetX() == 13.5 && p.GetY() == 35.5) &&
			!(p.GetX() == 13.5 && p.GetY() == 13.5) &&
			!(p.GetX() == 35.5 && p.GetY() == 13.5) &&
			!(p.GetX() == 32.5 && p.GetY() == 32.5) {
			t.Fatalf("invalid callbacked point (%v,%v)", p.GetX(), p.GetY())
		}
	}
}

func TestDetector_DetectWithoutHint(t *testing.T) {

	image, _ := model.NewBitMatrix(120, 120)

	d := NewDetector(image)
	_, e := d.DetectWithoutHints()
	if e == nil {
		t.Fatalf("DetectWithoutHints must be error")
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("DetectWithoutHints must be NotFoundException, %v", e)
	}

	makePattern3(image, 20, 20)
	makePattern3(image, 96, 21)
	makePattern3(image, 22, 97)
	makeAlignPattern3(image, 89, 88)
	r, e := d.DetectWithoutHints()
	if e != nil {
		t.Fatalf("Detect returns error, %v", e)
	}

	if p := r.GetPoints()[0]; p.GetX() != 22.5 || p.GetY() != 97.5 {
		t.Fatalf("points[0] = (%v,%v), expect (22.5,97.5)", p.GetX(), p.GetY())
	}

	if p := r.GetPoints()[1]; p.GetX() != 20.5 || p.GetY() != 20.5 {
		t.Fatalf("points[1] = (%v,%v), expect (20.5,20.5)", p.GetX(), p.GetY())
	}

	if p := r.GetPoints()[2]; p.GetX() != 96.5 || p.GetY() != 21.5 {
		t.Fatalf("points[2] = (%v,%v), expect (96.5,21.5)", p.GetX(), p.GetY())
	}

	if p := r.GetPoints()[3]; p.GetX() != 89.5 || p.GetY() != 88.5 {
		t.Fatalf("points[3] = (%v,%v), expect (32.5,32.5)", p.GetX(), p.GetY())
	}

	bits := r.GetBits()
	normalizedstr := "" +
		"X X X X X X X                                       X X X X X X X \n" +
		"X           X                                       X           X \n" +
		"X   X X X   X                                       X   X X X   X \n" +
		"X   X X X   X                                       X   X X X   X \n" +
		"X   X X X   X                                       X   X X X   X \n" +
		"X           X                                       X           X \n" +
		"X X X X X X X                                       X X X X X X X \n" +
		"                                                                  \n" +
		"                                                                  \n" +
		"                                                                  \n" +
		"                                                                  \n" +
		"                                                                  \n" +
		"                                                                  \n" +
		"                                                                  \n" +
		"                                                                  \n" +
		"                                                                  \n" +
		"                                                                  \n" +
		"                                                                  \n" +
		"                                                                  \n" +
		"                                                                  \n" +
		"                                                                  \n" +
		"                                                                  \n" +
		"                                                                  \n" +
		"                                                                  \n" +
		"                                                X X X X X         \n" +
		"                                                X       X         \n" +
		"X X X X X X X                                   X   X   X         \n" +
		"X           X                                   X       X         \n" +
		"X   X X X   X                                   X X X X X         \n" +
		"X   X X X   X                                                     \n" +
		"X   X X X   X                                                     \n" +
		"X           X                                                     \n" +
		"X X X X X X X                                                     \n"

	normalized, _ := model.ParseStringToBitMatrix(normalizedstr, "X ", "  ")

	if normalized.GetWidth() != bits.GetWidth() || normalized.GetHeight() != bits.GetHeight() {
		t.Fatalf("bits = %vx%v, normalized = %vx%v",
			bits.GetWidth(), bits.GetHeight(), normalized.GetWidth(), normalized.GetHeight())
	}

	for j := 0; j < bits.GetHeight(); j++ {
		for i := 0; i < bits.GetWidth(); i++ {
			if bits.Get(i, j) != normalized.Get(i, j) {
				t.Fatalf("bits[%v,%v] = %v, expect %v", i, j, bits.Get(i, j), normalized.Get(i, j))
			}
		}
	}
}

func makePattern(image *model.BitMatrix, x, y, m int) {
	image.SetRegion(x-(3*m), y-(3*m), 7*m, 7*m)
	unsetRegionDetector(image, x-(2*m), y-(2*m), 5*m, 5*m)
	image.SetRegion(x-m, y-m, 3*m, 3*m)
}

func TestNewFinderPatternFinder(t *testing.T) {
	image, _ := model.NewBitMatrix(10, 10)
	f := NewFinderPatternFinder(image, nil)
	if r := f.GetImage(); r != image {
		t.Fatalf("GetImage ptr=%p, expect %p", r, image)
	}
	if r := f.GetPossibleCenters(); r == nil {
		t.Fatalf("PossibleCenters is nil")
	}
}

func TestFinderPatternFinder_centerFromEnd(t *testing.T) {
	sc := []int{2, 5, 11, 7, 3}
	end := 23
	e := 7.5
	if r := finderPatternCenterFromEnd(sc, end); r != e {
		t.Fatalf("centerFromEnd = %v, expect %v", r, e)
	}
}

func TestFinderPatternFinder_foundPatternCross(t *testing.T) {
	sc := []int{0, 0, 0, 0, 0}
	if foundPatternCross(sc) {
		t.Fatalf("foundPatternCross(%v) must be false", sc)
	}

	sc = []int{1, 1, 2, 1, 1}
	if foundPatternCross(sc) {
		t.Fatalf("foundPatternCross(%v) must be false", sc)
	}

	sc = []int{4, 13, 30, 13, 10}
	if foundPatternCross(sc) {
		t.Fatalf("foundPatternCross(%v) must be false", sc)
	}

	sc = []int{8, 7, 20, 9, 6}
	if !foundPatternCross(sc) {
		t.Fatalf("foundPatternCross(%v) must be true", sc)
	}
}

func TestFinderPatternFinder_foundPatternDiagonal(t *testing.T) {
	stateCount := []int{0, 0, 0, 0, 0}
	if foundPatternDiagonal(stateCount) {
		t.Fatalf("foundPatternDiagonal must return false")
	}

	stateCount = []int{1, 1, 1, 1, 2}
	if foundPatternDiagonal(stateCount) {
		t.Fatalf("foundPatternDiagonal must return false")
	}

	stateCount = []int{1, 1, 3, 1, 1}
	if !foundPatternDiagonal(stateCount) {
		t.Fatalf("foundPatternDiagonal must return true")
	}

	stateCount = []int{11, 10, 29, 9, 11}
	if !foundPatternDiagonal(stateCount) {
		t.Fatalf("foundPatternDiagonal must return true")
	}
}

func TestFinderPatternFinder_ShiftCounts2(t *testing.T) {
	sc := []int{2, 3, 5, 7, 11}
	shiftCounts2(sc)
	e := []int{5, 7, 11, 1, 0}

	if !reflect.DeepEqual(sc, e) {
		t.Fatalf("ShiftPattern2 result %v, expect %v", sc, e)
	}
}

func TestFinderPatternFinder_crossCheckDiagonal(t *testing.T) {
	image, _ := model.NewBitMatrix(7, 7)
	f := NewFinderPatternFinder(image, nil)
	if f.crossCheckDiagonal(3, 3) {
		t.Fatalf("crossCheckDiagonal must return false")
	}

	image.Set(3, 3)
	if f.crossCheckDiagonal(3, 3) {
		t.Fatalf("crossCheckDiagonal must return false")
	}

	image.Set(0, 0)
	image.Set(1, 1)
	image.Set(2, 2)
	if f.crossCheckDiagonal(3, 3) {
		t.Fatalf("crossCheckDiagonal must return false")
	}

	image.Unset(1, 1)
	if f.crossCheckDiagonal(3, 3) {
		t.Fatalf("crossCheckDiagonal must return false")
	}

	image.Set(4, 4)
	image.Set(5, 5)
	image.Set(6, 6)
	if f.crossCheckDiagonal(3, 3) {
		t.Fatalf("crossCheckDiagonal must return false")
	}

	image.Unset(5, 5)
	if !f.crossCheckDiagonal(3, 3) {
		t.Fatalf("crossCheckDiagonal must return true")
	}
}

func TestFinderPatternFinder_CrossCheckVertical(t *testing.T) {
	image, _ := model.NewBitMatrix(7, 7)
	f := NewFinderPatternFinder(image, nil)

	for i := 0; i < 7; i++ {
		image.Set(3, i)
	}
	r := f.CrossCheckVertical(3, 3, 1, 1)
	if !math.IsNaN(r) {
		t.Fatalf("CrossCheckVertical returns not NaN, %v", r)
	}

	image.Unset(3, 0)
	r = f.CrossCheckVertical(3, 3, 1, 1)
	if !math.IsNaN(r) {
		t.Fatalf("CrossCheckVertical returns not NaN, %v", r)
	}

	image.Set(3, 0)
	image.Set(3, 1)
	image.Unset(3, 2)
	r = f.CrossCheckVertical(3, 3, 1, 1)
	if !math.IsNaN(r) {
		t.Fatalf("CrossCheckVertical returns not NaN, %v", r)
	}

	image.Set(3, 0)
	image.Unset(3, 1)
	image.Set(3, 2)
	r = f.CrossCheckVertical(3, 3, 1, 1)
	if !math.IsNaN(r) {
		t.Fatalf("CrossCheckVertical returns not NaN, %v", r)
	}

	image.Unset(3, 6)
	r = f.CrossCheckVertical(3, 3, 1, 1)
	if !math.IsNaN(r) {
		t.Fatalf("CrossCheckVertical returns not NaN, %v", r)
	}

	image.Set(3, 6)
	image.Set(3, 5)
	image.Unset(3, 4)
	r = f.CrossCheckVertical(3, 3, 2, 1)
	if !math.IsNaN(r) {
		t.Fatalf("CrossCheckVertical returns not NaN, %v", r)
	}

	image.Unset(3, 5)
	image.Set(3, 4)
	r = f.CrossCheckVertical(3, 3, 2, 1)
	if !math.IsNaN(r) {
		t.Fatalf("CrossCheckVertical returns not NaN, %v", r)
	}

	image.Unset(3, 6)
	image.Set(3, 5)
	image.Unset(3, 4)
	r = f.CrossCheckVertical(3, 3, 2, 7)
	if !math.IsNaN(r) {
		t.Fatalf("CrossCheckVertical returns not NaN, %v", r)
	}

	image.Set(3, 6)
	image.Unset(3, 5)
	image.Set(3, 4)
	r = f.CrossCheckVertical(3, 3, 2, 7)
	if math.IsNaN(r) {
		t.Fatalf("CrossCheckVertical returns NaN")
	}
}

func TestFinderPatternFinder_CrossCheckHorizontal(t *testing.T) {
	image, _ := model.NewBitMatrix(7, 7)
	f := NewFinderPatternFinder(image, nil)

	for i := 0; i < 7; i++ {
		image.Set(i, 3)
	}
	r := f.CrossCheckHorizontal(3, 3, 1, 1)
	if !math.IsNaN(r) {
		t.Fatalf("CrossCheckHorizontal returns not NaN, %v", r)
	}

	image.Unset(0, 3)
	r = f.CrossCheckHorizontal(3, 3, 1, 1)
	if !math.IsNaN(r) {
		t.Fatalf("CrossCheckHorizontal returns not NaN, %v", r)
	}

	image.Set(0, 3)
	image.Set(1, 3)
	image.Unset(2, 3)
	r = f.CrossCheckHorizontal(3, 3, 1, 1)
	if !math.IsNaN(r) {
		t.Fatalf("CrossCheckHorizontal returns not NaN, %v", r)
	}

	image.Set(0, 3)
	image.Unset(1, 3)
	image.Set(2, 3)
	r = f.CrossCheckHorizontal(3, 3, 1, 1)
	if !math.IsNaN(r) {
		t.Fatalf("CrossCheckHorizontal returns not NaN, %v", r)
	}

	image.Unset(6, 3)
	r = f.CrossCheckHorizontal(3, 3, 1, 1)
	if !math.IsNaN(r) {
		t.Fatalf("CrossCheckHorizontal returns not NaN, %v", r)
	}

	image.Set(6, 3)
	image.Set(5, 3)
	image.Unset(4, 3)
	r = f.CrossCheckHorizontal(3, 3, 2, 1)
	if !math.IsNaN(r) {
		t.Fatalf("CrossCheckHorizontal returns not NaN, %v", r)
	}

	image.Unset(5, 3)
	image.Set(4, 3)
	r = f.CrossCheckHorizontal(3, 3, 2, 1)
	if !math.IsNaN(r) {
		t.Fatalf("CrossCheckHorizontal returns not NaN, %v", r)
	}

	image.Unset(6, 3)
	image.Set(5, 3)
	image.Unset(4, 3)
	r = f.CrossCheckHorizontal(3, 3, 2, 7)
	if !math.IsNaN(r) {
		t.Fatalf("CrossCheckHorizontal returns not NaN, %v", r)
	}

	image.Set(6, 3)
	image.Unset(5, 3)
	image.Set(4, 3)
	r = f.CrossCheckHorizontal(3, 3, 2, 7)
	if math.IsNaN(r) {
		t.Fatalf("CrossCheckHorizontal returns NaN")
	}
}

func TestFinderPatternFinder_HandlePossibleCenter(t *testing.T) {
	image, _ := model.NewBitMatrix(20, 20)

	var calledPoint model.ResultPoint
	callback := func(point model.ResultPoint) {
		calledPoint = point
	}
	f := NewFinderPatternFinder(image, callback)

	makePattern(image, 5, 5, 1)
	image.SetRegion(2, 4, 7, 3)
	sc := []int{1, 1, 3, 1, 1}
	i := 5
	j := 9
	if f.HandlePossibleCenter(sc, i, j) {
		t.Fatalf("HandlePossibleCenter(%v,%v,%v) must be false", sc, i, j)
	}

	makePattern(image, 5, 5, 1)
	if !f.HandlePossibleCenter(sc, i, j) {
		t.Fatalf("HandlePossibleCenter(%v,%v,%v) must be true", sc, i, j)
	}
	if calledPoint == nil || calledPoint.GetX() != 5.5 || calledPoint.GetY() != 5.5 {
		t.Fatalf("calledPoint must be {5.5,5.5}, %v", calledPoint)
	}

	calledPoint = nil
	unsetRegionDetector(image, 2, 2, 7, 7)
	makePattern(image, 5, 6, 1)
	if !f.HandlePossibleCenter(sc, i, j) {
		t.Fatalf("HandlePossibleCenter(%v,%v,%v) must be true", sc, i, j)
	}
	if calledPoint != nil {
		t.Fatalf("calledPoint must be nil, %v", calledPoint)
	}
}

func TestFinderPatternFinder_HandlePossibleCenterWithPureBarcode(t *testing.T) {
	image, _ := model.NewBitMatrix(20, 20)
	f := NewFinderPatternFinder(image, nil)

	makePattern(image, 5, 5, 1)
	sc := []int{1, 1, 3, 1, 1}
	i := 5
	j := 9
	if !f.HandlePossibleCenterWithPureBarcode(sc, i, j, true) {
		t.Fatalf("HandlePossibleCenter(%v,%v,%v) must be true", sc, i, j)
	}
}

func TestFinderPatternFinder_FindRowSkip(t *testing.T) {
	image, _ := model.NewBitMatrix(20, 20)
	f := NewFinderPatternFinder(image, nil)

	f.possibleCenters = append(f.possibleCenters, NewFinderPattern1(5, 5, 1))
	if r := f.FindRowSkip(); r != 0 {
		t.Fatalf("FindRowSkip returns %v, expect 0", r)
	}

	f.possibleCenters = append(f.possibleCenters, NewFinderPattern(5, 10, 1, 2))
	if r := f.FindRowSkip(); r != 0 {
		t.Fatalf("FindRowSkip returns %v, expect 0", r)
	}
	if f.hasSkipped {
		t.Fatalf("hasSkipped must be false")
	}

	f.possibleCenters = append(f.possibleCenters, NewFinderPattern(10, 10, 1, 2))
	if r := f.FindRowSkip(); r != 2 {
		t.Fatalf("FindRowSkip returns %v, expect 0", 2)
	}
	if !f.hasSkipped {
		t.Fatalf("hasSkipped must be true")
	}
}

func TestNewFinderPatternFinder_HaveMultiplyConfirmedCenters(t *testing.T) {
	image, _ := model.NewBitMatrix(20, 20)
	f := NewFinderPatternFinder(image, nil)
	if f.HaveMultiplyConfirmedCenters() {
		t.Fatalf("HaveMultiplyConfirmedCenters must be false")
	}

	f.possibleCenters = []*FinderPattern{
		NewFinderPattern(10, 10, 2, 2),
		NewFinderPattern(10, 20, 2, 2),
		NewFinderPattern(20, 10, 2, 2),
	}

	if !f.HaveMultiplyConfirmedCenters() {
		t.Fatalf("HaveMultiplyConfirmedCenters must be true")
	}
}

func TestFinderPatternFinder_SelectBestPatterns(t *testing.T) {
	image, _ := model.NewBitMatrix(50, 50)
	f := NewFinderPatternFinder(image, nil)

	_, e := f.SelectBestPatterns()
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("SelectBestPatterns must be NotFoundException, %v", e)
	}

	f.possibleCenters = []*FinderPattern{
		NewFinderPattern(20, 10, 4, 2),
		NewFinderPattern(10, 10, 2, 2),
		NewFinderPattern(10, 20, 2, 2),
		NewFinderPattern(20, 20, 4, 2),
	}
	_, e = f.SelectBestPatterns()
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("SelectBestPatterns must be NotFoundException, %v", e)
	}

	f.possibleCenters = []*FinderPattern{
		NewFinderPattern(20, 5, 2, 2),
		NewFinderPattern(10, 10, 2, 2),
		NewFinderPattern(10, 20, 2, 2),
		NewFinderPattern(20, 10, 2, 1),
		NewFinderPattern(20, 5, 1, 2),
		NewFinderPattern(30, 30, 2, 2),
	}
	r, e := f.SelectBestPatterns()
	if e != nil {
		t.Fatalf("SelectBestPatterns returns error, %v", e)
	}

	expect1 := NewFinderPattern(20, 10, 2, 1)
	expect2 := NewFinderPattern(10, 10, 2, 2)
	expect3 := NewFinderPattern(10, 20, 2, 2)

	for _, fp := range r {
		if *fp != *expect1 && *fp != *expect2 && *fp != *expect3 {
			t.Fatalf("%v is not contained, [%v, %v, %v]", fp, expect1, expect2, expect3)
		}
	}
}

func TestFinderPatternFinder_SelectBestPatterns2(t *testing.T) {

	tests := []struct {
		input []*FinderPattern
		wants []*FinderPattern
	}{
		{
			input: []*FinderPattern{
				NewFinderPattern(60, 60, 8, 2),
				NewFinderPattern(1420, 60, 8, 2),
				NewFinderPattern(304, 1352, 9.142857, 4),
				NewFinderPattern(60, 1420, 8, 12),
			},
			wants: []*FinderPattern{
				NewFinderPattern(60, 60, 8, 2),
				NewFinderPattern(1420, 60, 8, 2),
				NewFinderPattern(60, 1420, 8, 12),
			},
		},
		{
			input: []*FinderPattern{
				NewFinderPattern(60, 63.5, 4.857142857142857, 2),
				NewFinderPattern(203, 61.5, 3.6428571428571432, 2),
				NewFinderPattern(74, 157, 7, 1),
				NewFinderPattern(54.5, 216, 4.214285714285714, 6),
			},
			wants: []*FinderPattern{
				NewFinderPattern(203, 61.5, 3.6428571428571432, 2),
				NewFinderPattern(54.5, 216, 4.214285714285714, 6),
				NewFinderPattern(60, 63.5, 4.857142857142857, 2),
			},
		},
	}

	for i, test := range tests {
		finder := &FinderPatternFinder{
			possibleCenters: test.input,
		}

		ptns, e := finder.SelectBestPatterns()
		if e != nil {
			t.Fatalf("[%d] SelectBestPatterns returns error: %v", i, e)
		}
		if len(ptns) != 3 {
			t.Fatalf("[%d] result count = %v, wants 3", i, len(ptns))
		}

		for _, p := range test.wants {
			if *ptns[0] != *p && *ptns[1] != *p && *ptns[2] != *p {
				t.Fatalf("[%d] result = [%v, %v, %v], must contains %v",
					i, ptns[0], ptns[1], ptns[2], p)
			}
		}
	}
}

func TestFinderPatternFinder_Find(t *testing.T) {
	s := "                                                          \n" +
		"                                                          \n" +
		"                                                          \n" +
		"        ##############      ##  ##  ##############        \n" +
		"        ##          ##          ##  ##          ##        \n" +
		"        ##  ######  ##  ##  ##      ##  ######  ##        \n" +
		"        ##  ######  ##          ##  ##  ######  ##        \n" +
		"        ##  ######  ##    ##  ####  ##  ######  ##        \n" +
		"        ##          ##    ######    ##          ##        \n" +
		"        ##############  ##  ##  ##  ##############        \n" +
		"                        ##  ##                            \n" +
		"        ######  ##########  ##  ######      ##            \n" +
		"          ##  ##        ########  ##  ##      ####        \n" +
		"        ##    ####  ##  ########  ######  ########        \n" +
		"            ####  ##  ####    ######  ####    ##          \n" +
		"                ##  ##    ##  ##  ######                  \n" +
		"                        ##  ##      ####    ######        \n" +
		"        ##############  ##  ##  ##      ##  ######        \n" +
		"        ##          ##  ######      ######    ####        \n" +
		"        ##  ######  ##  ####    ##  ##        ####        \n" +
		"        ##  ######  ##    ######  ##  ##    ####          \n" +
		"        ##  ######  ##  ########  ####  ##  ##  ##        \n" +
		"        ##          ##  ##  ########    ##    ##          \n" +
		"        ##############  ########  ######      ####        \n" +
		"                                                          \n" +
		"                                                          \n" +
		"                                                          \n"
	image, _ := model.ParseStringToBitMatrix(s, "##", "  ")

	expect := FinderPatternInfo{
		bottomLeft: NewFinderPattern(7.5, 20.5, 1, 2),
		topLeft:    NewFinderPattern(7.5, 6.5, 1, 2),
		topRight:   NewFinderPattern(21.5, 6.5, 1, 2),
	}

	f := NewFinderPatternFinder(image, nil)
	fi, e := f.Find(nil)

	if e != nil {
		t.Fatalf("Find failed: %v", e)
	}

	if *fi.bottomLeft != *expect.bottomLeft {
		t.Fatalf("bottomLeft is %v, expect %v", fi.bottomLeft, expect.bottomLeft)
	}
	if *fi.topLeft != *expect.topLeft {
		t.Fatalf("topLeft is %v, expect %v", fi.topLeft, expect.topLeft)
	}
	if *fi.topRight != *expect.topRight {
		t.Fatalf("topRight is %v, expect %v", fi.topRight, expect.topRight)
	}
}

func TestFinderPatternFinder_Find2(t *testing.T) {
	image, _ := model.NewBitMatrix(40, 40)
	f := NewFinderPatternFinder(image, nil)

	image.SetRegion(0, 0, 22, 22)
	unsetRegionDetector(image, 2, 2, 18, 18)
	makePattern(image, 10, 10, 2)

	fi, e := f.Find(nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("Find must be NotFoundException, %v", e)
	}

	makePattern(image, 10, 32, 2)
	makePattern(image, 32, 32, 2)

	fi, e = f.Find(nil)
	if e != nil {
		t.Fatalf("Find failed: %v", e)
	}

	expect := FinderPatternInfo{
		bottomLeft: NewFinderPattern(33, 33, 2, 2),
		topLeft:    NewFinderPattern(11, 33, 2, 2),
		topRight:   NewFinderPattern(11, 11, 2, 6),
	}

	if *fi.bottomLeft != *expect.bottomLeft {
		t.Fatalf("bottomLeft is %v, expect %v", fi.bottomLeft, expect.bottomLeft)
	}
	if *fi.topLeft != *expect.topLeft {
		t.Fatalf("topLeft is %v, expect %v", fi.topLeft, expect.topLeft)
	}
	if *fi.topRight != *expect.topRight {
		t.Fatalf("topRight is %v, expect %v", fi.topRight, expect.topRight)
	}
}

func TestFinderPatternInfo(t *testing.T) {
	bl := NewFinderPattern(1, 2, 3, 4)
	tl := NewFinderPattern(2, 3, 4, 5)
	tr := NewFinderPattern(3, 4, 5, 6)

	fpi := NewFinderPatternInfo(bl, tl, tr)
	if fpi == nil {
		t.Fatal("NewFinderPatternInfo returns nil")
	}

	if r := fpi.GetBottomLeft(); r != bl {
		t.Fatalf("BottomLeft is not match, %v, %v", r, bl)
	}
	if r := fpi.GetTopLeft(); r != tl {
		t.Fatalf("TopLeft is not match, %v, %v", r, tl)
	}
	if r := fpi.GetTopRight(); r != tr {
		t.Fatalf("TopRight is not match, %v, %v", r, tr)
	}
}

func TestNewFinderPattern1(t *testing.T) {
	f := NewFinderPattern1(10, 20, 5)
	if r := f.GetX(); r != 10 {
		t.Fatalf("GetX() = %v, expect 10", r)
	}
	if r := f.GetY(); r != 20 {
		t.Fatalf("GetY() = %v, expect 20", r)
	}
	if r := f.GetEstimatedModuleSize(); r != 5 {
		t.Fatalf("GetEstimatedModuleSize() = %v, expect 5", r)
	}
	if r := f.GetCount(); r != 1 {
		t.Fatalf("GetCount() = %v, expect 1", r)
	}
}

func testFinderPattern_AboutEquals(t testing.TB, f *FinderPattern, moduleSize, i, j float64, expect bool) {
	t.Helper()
	if r := f.AboutEquals(moduleSize, i, j); r != expect {
		t.Fatalf("AboutEquals(%v,%v,%v) = %v, expect %v", moduleSize, i, j, r, expect)
	}
}

func TestFinderPattern_AboutEquals(t *testing.T) {
	f := NewFinderPattern(10, 20, 4.5, 2)
	testFinderPattern_AboutEquals(t, f, 4, 21, 11, true)
	testFinderPattern_AboutEquals(t, f, 3, 21, 11, true)
	testFinderPattern_AboutEquals(t, f, 10, 21, 11, false)
	testFinderPattern_AboutEquals(t, f, 4, 20, 40, false)
	testFinderPattern_AboutEquals(t, f, 4, 40, 10, false)
}

func TestFinderPattern_CombineEstimate(t *testing.T) {
	f := NewFinderPattern(10, 20, 4, 3)
	f2 := f.CombineEstimate(5, 8, 2)
	expect := NewFinderPattern(9.5, 16.25, 3.5, 4)
	if *f2 != *expect {
		t.Fatalf("CombinedEstimate = %v, expect %v", f2, expect)
	}
}

func TestEncoder_calculateMaskPenalty(t *testing.T) {
	matrix := makeCheckerMatrix(15)
	matrix.SetBool(5, 4, true)
	matrix.SetBool(6, 5, true)
	matrix.SetBool(1, 14, true)
	matrix.SetBool(3, 14, true)

	expect := 3 + 3 + 40 + 0
	if r := calculateMaskPenalty(matrix); r != expect {
		t.Fatalf("calculateMaskPenalty = %v, expect %v", r, expect)
	}

	for i := 8; i < 15; i++ {
		for j := 8; j < 15; j++ {
			matrix.SetBool(i, j, false)
		}
	}
	expect = 81 + 111 + 40 + 10
	if r := calculateMaskPenalty(matrix); r != expect {
		t.Fatalf("calculateMaskPenalty = %v, expect %v", r, expect)
	}
}

func TestEncoder_recommendVersion(t *testing.T) {
	headerBits := model.NewBitArray(4)

	v, e := recommendVersion(ECLevelL, ModeAlphanumeric, headerBits,
		model.NewBitArray((200/2)*11))
	if e != nil {
		t.Fatalf("recommendVersion returns error: %v", e)
	}
	if v.GetVersionNumber() != 7 {
		t.Fatalf("recommendVersion = %v, expect 7", v)
	}

	v, e = recommendVersion(ECLevelH, ModeByte, headerBits,
		model.NewBitArray(1273*8))
	if e != nil {
		t.Fatalf("recommendVersion returns error: %v", e)
	}
	if v.GetVersionNumber() != 40 {
		t.Fatalf("recommendVersion = %v, expect 40", v)
	}

	v, e = recommendVersion(ECLevelH, ModeByte, headerBits,
		model.NewBitArray(1274*8))
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("recommendVersion must be WriterException, %T", e)
	}
}

func TestEncoder_isOnlyDoubleByteKanji(t *testing.T) {
	if isOnlyDoubleByteKanji("fræ") {
		t.Fatalf("isOnlyDoubleByteKanji(fræ) must be false")
	}
	if isOnlyDoubleByteKanji("金魚!") {
		t.Fatalf("isOnlyDoubleByteKanji(金魚!) must be false")
	}
	if isOnlyDoubleByteKanji("ｶﾀｶﾅ") {
		t.Fatalf("isOnlyDoubleByteKanji(ｶﾀｶﾅ) must be false")
	}
	if !isOnlyDoubleByteKanji("邂遘") {
		t.Fatalf("isOnlyDoubleByteKanji(邂遘) must be true")
	}
}

func TestEncoder_chooseMode(t *testing.T) {
	content := "漢字モード"
	expect := ModeKanji
	if m := chooseMode(content, japanese.ShiftJIS, false); m != expect {
		t.Fatalf("chooseMode(%v, Shift_JIS) = %v mode, expect %v mode", content, m, expect)
	}

	content = "12345"
	expect = ModeNumeric
	if m := chooseMode(content, nil, false); m != expect {
		t.Fatalf("chooseMode(%v) = %v mode, expect %v mode", content, m, expect)
	}

	content = "12345ABCDE"
	expect = ModeAlphanumeric
	if m := chooseMode(content, nil, false); m != expect {
		t.Fatalf("chooseMode(%v) = %v mode, expect %v mode", content, m, expect)
	}

	content = "12345ABCDEabcde"
	expect = ModeByte
	if m := chooseMode(content, nil, false); m != expect {
		t.Fatalf("chooseMode(%v) = %v mode, expect %v mode", content, m, expect)
	}

	content = ""
	expect = ModeByte
	if m := chooseMode(content, nil, false); m != expect {
		t.Fatalf("chooseMode(%v) = %v mode, expect %v mode", content, m, expect)
	}
}

func TestEncoder_getNumDataBytesAndNumECBytesForBlockID(t *testing.T) {
	ver, _ := GetVersionForNumber(5)
	ecbs := ver.GetECBlocksForLevel(ECLevelH)
	numTotalBytes := ver.GetTotalCodewords()
	numRSBlocks := ecbs.GetNumBlocks()

	_, _, e := getNumDataBytesAndNumECBytesForBlockID(numTotalBytes, 10, numRSBlocks, 5)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("getNumDataBytesAndNumECBytesForBlockID must be WriterException, %T", e)
	}

	dbytes, ecbytes, e := getNumDataBytesAndNumECBytesForBlockID(numTotalBytes, 10, numRSBlocks, 0)
	if e != nil {
		t.Fatalf("getNumDataBytesAndNumECBytesForBlockID returns error, %v", e)
	}
	if dbytes != 2 || ecbytes != 31 {
		t.Fatalf("getNumDataBytesAndNumECBytesForBlockID = %v,%v, expect 2,31", dbytes, ecbytes)
	}

	dbytes, ecbytes, e = getNumDataBytesAndNumECBytesForBlockID(numTotalBytes, 10, numRSBlocks, 3)
	if e != nil {
		t.Fatalf("getNumDataBytesAndNumECBytesForBlockID returns error, %v", e)
	}
	if dbytes != 3 || ecbytes != 31 {
		t.Fatalf("getNumDataBytesAndNumECBytesForBlockID = %v,%v, expect 3,31", dbytes, ecbytes)
	}
}

func TestEncoder_generateECBytes(t *testing.T) {
	_, e := generateECBytes([]byte{1, 2, 3}, 0)
	if e == nil {
		t.Fatalf("generateECBytes must be error")
	}

	ecbytes, e := generateECBytes([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9}, 5)
	expect := []int{52, 151, 95, 170, 87}
	if e != nil {
		t.Fatalf("generateECBytes returns error, %v", e)
	}
	if reflect.DeepEqual(ecbytes, expect) {
		t.Fatalf("generateECBytes = %v, expect %v", ecbytes, expect)
	}
}

func TestEncoder_interleaveWithECBytes(t *testing.T) {
	ver, _ := GetVersionForNumber(3)
	totalcw := ver.GetTotalCodewords()
	numecb := ver.GetECBlocksForLevel(ECLevelH).GetNumBlocks()

	bits := model.NewEmptyBitArray()

	_, e := interleaveWithECBytes(bits, totalcw, 1, numecb)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("interleaveWithECBytes must be WriterException, %T", e)
	}

	_, e = interleaveWithECBytes(bits, totalcw, 0, numecb)
	if e == nil {
		t.Fatalf("interleaveWithECBytes must be error")
	}

	bits = model.NewBitArray(40)
	_, e = interleaveWithECBytes(bits, totalcw, bits.GetSizeInBytes(), numecb)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("interleaveWithECBytes must be WriterException, %T", e)
	}

	bits = model.NewEmptyBitArray()
	bits.AppendBits(0x12345678, 32)
	finalbits, e := interleaveWithECBytes(bits, totalcw, bits.GetSizeInBytes(), numecb)
	if e != nil {
		t.Fatalf("interleaveWithECBytes returns error, %v", e)
	}
	expects := "" +
		"...X..X..X.X.XX...XX.X...XXXX......XX...XXXX..XXXXXX..X...XXXX.X" +
		"XX.XX..X..X.X.X..X..XXXX..X.X.XXX..XX......X..X....XXXX....X..XX" +
		"XXXXX.XXX..XX...X....X..X.XXX...X.XXX.X.XXX.XXX...XXX.....XXXX.X" +
		".XXX.XXX...X.XX....XX..XXXXXX...X.XX.XX......X.XX..X.XXX..X.XX.X" +
		".X.XX.XX.X.XXXX.X.X....X.XXX..X..X..X.XXXX..X.XXX.X.X..X.X......" +
		"XXXX.X.X.....X.X..XXXXX....XXXX.X.XXX...XX.X....XXX.XXX...X.X.X." +
		"X..X.......XXXXX.X..X.....XXXXXX...X.XX....X.XX....XX.XXXX.X.X.X" +
		"..X....XXX...XX.XXX.X..XXX..XX......X..XX...XXX.XX....XX.XX.X.X." +
		"X..X...X..XXX.XXXX..XX.XXXX.XX...XX......X..X..X"
	if r := finalbits.GetSize(); r != len(expects) {
		t.Fatalf("interleaveWithECBytes result size = %v, expect %v", r, len(expects))
	}
	for i := 0; i < len(expects); i++ {
		if r, expect := finalbits.Get(i), expects[i] == 'X'; r != expect {
			t.Fatalf("interleaveWithECBytes result[%v] = %v, expect %v", i, r, expect)
		}
	}
}

func TestEncoder_terminateBits(t *testing.T) {
	var bits *model.BitArray
	var e error

	bits = model.NewBitArray(128)
	e = terminateBits(15, bits)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("terminateBits must be WriterException, %T", e)
	}

	bits = model.NewEmptyBitArray()
	bits.AppendBits(0x1234, 16)
	e = terminateBits(8, bits)

	buf := make([]byte, 8)
	bits.ToBytes(0, buf, 0, 8)
	if buf[0] != 0x12 {
		t.Fatalf("terminateBits array bytes[0] = 0x%02x, expect 0x12", buf[0])
	}
	if buf[1] != 0x34 {
		t.Fatalf("terminateBits array bytes[1] = 0x%02x, expect 0x34", buf[0])
	}
	if buf[2] != 0x00 {
		t.Fatalf("terminateBits array bytes[2] = 0x%02x, expect 0x00", buf[0])
	}
	if buf[3] != 0xec {
		t.Fatalf("terminateBits array bytes[3] = 0x%02x, expect 0xec", buf[0])
	}
	if buf[4] != 0x11 {
		t.Fatalf("terminateBits array bytes[4] = 0x%02x, expect 0x11", buf[0])
	}
	if buf[5] != 0xec {
		t.Fatalf("terminateBits array bytes[5] = 0x%02x, expect 0xec", buf[0])
	}
	if buf[6] != 0x11 {
		t.Fatalf("terminateBits array bytes[6] = 0x%02x, expect 0x11", buf[0])
	}
	if buf[7] != 0xec {
		t.Fatalf("terminateBits array bytes[7] = 0x%02x, expect 0xec", buf[0])
	}
}

func TestEncoder_appendNumericBytes(t *testing.T) {
	bits := model.NewEmptyBitArray()
	appendNumericBytes("12345", bits)

	expects := "00011110110101101"
	if r := bits.GetSize(); r != len(expects) {
		t.Fatalf("appendNumericBytes result size = %v, expect %v", r, len(expects))
	}
	for i := 0; i < len(expects); i++ {
		if r, expect := bits.Get(i), expects[i] == '1'; r != expect {
			t.Fatalf("appendNumericBytes result[%v] = %v, expect %v", i, r, expect)
		}
	}

	bits = model.NewEmptyBitArray()
	appendNumericBytes("1234", bits)

	expects = "00011110110100"
	if r := bits.GetSize(); r != len(expects) {
		t.Fatalf("appendNumericBytes result size = %v, expect %v", r, len(expects))
	}
	for i := 0; i < len(expects); i++ {
		if r, expect := bits.Get(i), expects[i] == '1'; r != expect {
			t.Fatalf("appendNumericBytes result[%v] = %v, expect %v", i, r, expect)
		}
	}
}

func TestEncoder_appendAlphanumericBytes(t *testing.T) {
	var e error
	bits := model.NewEmptyBitArray()

	e = appendAlphanumericBytes("a", bits)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("appendAlphanumericBytes must be WriterException, %T", e)
	}
	e = appendAlphanumericBytes("1a", bits)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("appendAlphanumericBytes must be WriterException, %T", e)
	}

	e = appendAlphanumericBytes("%1A", bits)
	if e != nil {
		t.Fatalf("appendAlphanumericBytes returns error, %v", e)
	}

	expects := "11010101111001010"
	if r := bits.GetSize(); r != len(expects) {
		t.Fatalf("appendAlphanumericBytes result size = %v, expect %v", r, len(expects))
	}
	for i := 0; i < len(expects); i++ {
		if r, expect := bits.Get(i), expects[i] == '1'; r != expect {
			t.Fatalf("appendAlphanumericBytes result[%v] = %v, expect %v", i, r, expect)
		}
	}
}

func TestEncoder_append8BitBytes(t *testing.T) {
	var e error
	bits := model.NewEmptyBitArray()

	e = append8BitBytes("金魚", bits, charmap.ISO8859_1)
	if e == nil {
		t.Fatalf("append8BitBytes must be error")
	}

	e = append8BitBytes("金魚", bits, codec.ShiftJISCharset)
	if e != nil {
		t.Fatalf("append8BitBytes returns error, %v", e)
	}

	expects := "10001011111000001000101110011011"
	if r := bits.GetSize(); r != len(expects) {
		t.Fatalf("append8BitBytes result size = %v, expect %v", r, len(expects))
	}
	for i := 0; i < len(expects); i++ {
		if r, expect := bits.Get(i), expects[i] == '1'; r != expect {
			t.Fatalf("append8BitBytes result[%v] = %v, expect %v", i, r, expect)
		}
	}
}

func TestEncoder_appendKanjiBytes(t *testing.T) {
	var e error
	bits := model.NewEmptyBitArray()

	e = appendKanjiBytes("båd", bits)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("appendKanjiBytes must be WriterException, %T", e)
	}

	e = appendKanjiBytes("金魚!", bits)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("appendKanjiBytes must be WriterException, %T", e)
	}

	e = appendKanjiBytes("ｶﾀｶﾅ", bits)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("appendKanjiBytes must be WriterException, %T", e)
	}

	e = appendKanjiBytes("金魚邂遘", bits)
	if e != nil {
		t.Fatalf("appendKanjiBytes returns error, %v", e)
	}

	expects := "0100000100000001111101101111100111011101110011100111"
	if r := bits.GetSize(); r != len(expects) {
		t.Fatalf("appendKanjiBytes result size = %v, expect %v", r, len(expects))
	}
	for i := 0; i < len(expects); i++ {
		if r, expect := bits.Get(i), expects[i] == '1'; r != expect {
			t.Fatalf("appendKanjiBytes result[%v] = %v, expect %v", i, r, expect)
		}
	}
}

func TestEncoder_appendLengthInfo(t *testing.T) {

	ver, _ := GetVersionForNumber(1)
	bits := model.NewEmptyBitArray()
	e := appendLengthInfo(256, ver, ModeKanji, bits)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("appendLengthInfo must be WriterException, %T", e)
	}
	e = appendLengthInfo(10, ver, ModeKanji, bits)
	if e != nil {
		t.Fatalf("appendLengthInfo returns error, %v", e)
	}
	expects := "00001010"
	if r := bits.GetSize(); r != len(expects) {
		t.Fatalf("appendLengthInfo result size = %v, expect %v", r, len(expects))
	}
	for i := 0; i < len(expects); i++ {
		if r, expect := bits.Get(i), expects[i] == '1'; r != expect {
			t.Fatalf("appendLengthInfo result[%v] = %v, expect %v", i, r, expect)
		}
	}

	ver, _ = GetVersionForNumber(28)
	bits = model.NewEmptyBitArray()
	e = appendLengthInfo(16384, ver, ModeNumeric, bits)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("appendLengthInfo must be WriterException, %T", e)
	}
	e = appendLengthInfo(3669, ver, ModeNumeric, bits)
	if e != nil {
		t.Fatalf("appendLengthInfo returns error, %v", e)
	}
	expects = "00111001010101"
	if r := bits.GetSize(); r != len(expects) {
		t.Fatalf("appendLengthInfo result size = %v, expect %v", r, len(expects))
	}
	for i := 0; i < len(expects); i++ {
		if r, expect := bits.Get(i), expects[i] == '1'; r != expect {
			t.Fatalf("appendLengthInfo result[%v] = %v, expect %v", i, r, expect)
		}
	}
}

func TestEncoder_chooseMaskPattern(t *testing.T) {
	eclevel := ECLevelM
	ver, _ := GetVersionForNumber(1)

	matrix := NewByteMatrix(15, 15)
	bits := model.NewEmptyBitArray()
	_, e := chooseMaskPattern(bits, eclevel, ver, matrix)
	if e == nil {
		t.Fatalf("chooseMaskPattern must be error")
	}

	bits = model.NewEmptyBitArray()
	for i := 0; i < 25; i++ {
		bits.AppendBits(0xaa, 8)
	}
	matrix = NewByteMatrix(21, 21)
	mask, e := chooseMaskPattern(bits, eclevel, ver, matrix)
	if e != nil {
		t.Fatalf("chooseMaskPattern returns error, %v", e)
	}
	if mask != 1 {
		t.Fatalf("chooseMaskPattern = %v, expect 1", mask)
	}

	bits = model.NewEmptyBitArray()
	for i := 0; i < 25; i++ {
		bits.AppendBits(0xa5, 8)
	}
	matrix = NewByteMatrix(21, 21)
	mask, e = chooseMaskPattern(bits, eclevel, ver, matrix)
	if e != nil {
		t.Fatalf("chooseMaskPattern returns error, %v", e)
	}
	if mask != 7 {
		t.Fatalf("chooseMaskPattern = %v, expect 7", mask)
	}
}

func testDecode(t testing.TB, qr *Code, content string) {
	t.Helper()
	matrix, _ := model.ParseStringToBitMatrix(qr.matrix.String(), " 1", " 0")
	result, e := NewDecoder().Decode(matrix, nil)
	if e != nil {
		t.Fatalf("testDecode(%v) cannot decode, %v", content, e)
	}
	if result.GetText() != content {
		t.Fatalf("testDecode(%v) result missmatch, %v", content, result.GetText())
	}
}

func TestEncoder_encode(t *testing.T) {
	hints := model.EncodeHints{model.EncodeHintCharacterSet: "SJIS"}
	qr, e := Encode("漢字モード", ECLevelH, hints)
	if e != nil {
		t.Fatalf("encode returns error, %v", e)
	}
	if r := qr.GetMode(); r != ModeKanji {
		t.Fatalf("encoded mode = %v, expect %v", r, ModeKanji)
	}
	if r := qr.GetECLevel(); r != ECLevelH {
		t.Fatalf("encoded ecLevel = %v, expect %v", r, ECLevelH)
	}
	testDecode(t, qr, "漢字モード")

	hints = model.EncodeHints{model.EncodeHintCharacterSet: "UTF-8"}
	qr, e = Encode("8Byteモード", ECLevelM, hints)
	if e != nil {
		t.Fatalf("encode returns error, %v", e)
	}
	if r := qr.GetMode(); r != ModeByte {
		t.Fatalf("encoded mode = %v, expect %v", r, ModeByte)
	}
	if r := qr.GetECLevel(); r != ECLevelM {
		t.Fatalf("encoded ecLevel = %v, expect %v", r, ECLevelM)
	}
	testDecode(t, qr, "8Byteモード")

	hints = model.EncodeHints{model.EncodeHintGS1Format: "True"}
	qr, e = Encode("01049123451234591597033130128\x1d10ABC123", ECLevelQ, hints)
	if e != nil {
		t.Fatalf("encode returns error, %v", e)
	}
	if r := qr.GetMode(); r != ModeAlphanumeric {
		t.Fatalf("encoded mode = %v, expect %v", r, ModeAlphanumeric)
	}
	if r := qr.GetECLevel(); r != ECLevelQ {
		t.Fatalf("encoded ecLevel = %v, expect %v", r, ECLevelQ)
	}
	testDecode(t, qr, "01049123451234591597033130128\x1d10ABC123")

	hints = model.EncodeHints{model.EncodeHintQRVersion: "7"}
	qr, e = Encode("01234567890", ECLevelL, hints)
	if e != nil {
		t.Fatalf("encode returns error, %v", e)
	}
	if r := qr.GetMode(); r != ModeNumeric {
		t.Fatalf("encoded mode = %v, expect %v", r, ModeNumeric)
	}
	if r := qr.GetECLevel(); r != ECLevelL {
		t.Fatalf("encoded ecLevel = %v, expect %v", r, ECLevelL)
	}
	if r := qr.GetVersion(); r.GetVersionNumber() != 7 {
		t.Fatalf("encoded version = %v, expect %v", r, 7)
	}
	testDecode(t, qr, "01234567890")

	qr, e = EncodeWithoutHint("http://example.com", ECLevelH)
	if r := qr.GetECLevel(); r != ECLevelH {
		t.Fatalf("encoded ecLevel = %v, expect %v", r, ECLevelH)
	}
	testDecode(t, qr, "http://example.com")

	hints = make(model.EncodeHints)
	hints[model.EncodeHintQRMaskPattern] = 1
	qr, e = Encode("http://example.com", ECLevelH, hints)
	if e != nil {
		t.Fatalf("Encoder_encoder returns error: %v", e)
	}
	if mask, wants := qr.GetMaskPattern(), 1; mask != wants {
		t.Fatalf("Encoder_encode maskPattern = %v, wants %v", mask, wants)
	}

	hints[model.EncodeHintQRMaskPattern] = "2"
	qr, e = Encode("http://example.com", ECLevelH, hints)
	if e != nil {
		t.Fatalf("Encoder_encoder returns error: %v", e)
	}
	if mask, wants := qr.GetMaskPattern(), 2; mask != wants {
		t.Fatalf("Encoder_encode maskPattern = %v, wants %v", mask, wants)
	}

	hints[model.EncodeHintQRMaskPattern] = 10
	qr, e = Encode("http://example.com", ECLevelH, hints)
	if e != nil {
		t.Fatalf("Encoder_encoder returns error: %v", e)
	}
	if mask, wants := qr.GetMaskPattern(), 7; mask != wants {
		t.Fatalf("Encoder_encode maskPattern = %v, wants %v", mask, wants)
	}
}

func TestEncoder_encodeFail(t *testing.T) {

	hints := model.EncodeHints{model.EncodeHintCharacterSet: "ISO-8859-1"}
	_, e := Encode("エラー", ECLevelH, hints)
	if e == nil {
		t.Fatalf("encode must be error")
	}

	hints = model.EncodeHints{model.EncodeHintQRVersion: "41"}
	_, e = Encode("エラー", ECLevelH, hints)
	if e == nil {
		t.Fatalf("encode must be error")
	}

	hints = model.EncodeHints{model.EncodeHintQRVersion: "1"}
	_, e = Encode("123456789012345678", ECLevelH, hints)
	if e == nil {
		t.Fatalf("encode must be error")
	}

	hints = model.EncodeHints{model.EncodeHintCharacterSet: "UTF-8"}
	content := "🍣🍻🍣🍻🍣🍻🍣🍻🍣🍻🍣🍻"
	for len(content) < 1273 {
		content = content + content
	}
	_, e = Encode(content, ECLevelH, hints)
	if e == nil {
		t.Fatalf("encode must be error")
	}

	hints = model.EncodeHints{model.EncodeHintCharacterSet: "Dummy"}
	_, e = Encode("Dummy", ECLevelH, hints)
	if e == nil {
		t.Fatalf("encode must be error")
	}
}

func TestBlockPair(t *testing.T) {
	data := []byte{1, 2, 3, 4, 5}
	ecb := []byte{3, 5, 7}

	b := NewBlockPair(data, ecb)

	if r := b.GetDataBytes(); !reflect.DeepEqual(r, data) {
		t.Fatalf("GetDataBytes = %v, expect %v", r, data)
	}
	if r := b.GetErrorCorrectionBytes(); !reflect.DeepEqual(r, ecb) {
		t.Fatalf("GetErrorCorrectionBytes = %v, expect %v", r, ecb)
	}
}

func TestQRCode(t *testing.T) {
	qr := NewCode()

	str := "<<\n" +
		" mode: \n" +
		" ecLevel: M\n" +
		" version: \n" +
		" maskPattern: -1\n" +
		" matrix: nil\n" +
		">>\n"
	if r := qr.String(); r != str {
		t.Fatalf("String:%vexpect:%v", r, str)
	}

	if r := qr.GetMode(); r != nil {
		t.Fatalf("GetMode must be nil, %v", r)
	}
	qr.SetMode(ModeAlphanumeric)
	if r := qr.GetMode(); r != ModeAlphanumeric {
		t.Fatalf("GetMode = %v, expect %v", r, ModeAlphanumeric)
	}

	if r := qr.GetECLevel(); r != ECLevelM {
		t.Fatalf("GetECLevel = %v, expect %v", r, ECLevelM)
	}
	qr.SetECLevel(ECLevelH)
	if r := qr.GetECLevel(); r != ECLevelH {
		t.Fatalf("GetECLevel = %v, expect %v", r, ECLevelH)
	}

	if r := qr.GetVersion(); r != nil {
		t.Fatalf("GetVersion must be nil, %v", r)
	}
	version, _ := GetVersionForNumber(10)
	qr.SetVersion(version)
	if r := qr.GetVersion(); r != version {
		t.Fatalf("GetVersion = %v, expect %v", r, version)
	}

	if r := qr.GetMaskPattern(); IsValidMaskPattern(r) {
		t.Fatalf("GetMaskPattern must be invalid mask pattern, %v", r)
	}
	qr.SetMaskPattern(4)
	if r := qr.GetMaskPattern(); r != 4 {
		t.Fatalf("GetMaskPattern = %v, expect %v", r, 4)
	}

	if r := qr.GetMatrix(); r != nil {
		t.Fatalf("GetMatrix must be nil, %v", r)
	}
	matrix := NewByteMatrix(3, 3)
	qr.SetMatrix(matrix)
	if r := qr.GetMatrix(); r != matrix {
		t.Fatalf("GetMatrix = %v, expect %v", r, matrix)
	}

	str = "<<\n" +
		" mode: ALPHANUMERIC\n" +
		" ecLevel: H\n" +
		" version: 10\n" +
		" maskPattern: 4\n" +
		" matrix:\n" +
		" 0 0 0\n" +
		" 0 0 0\n" +
		" 0 0 0\n" +
		">>\n"
	if r := qr.String(); r != str {
		t.Fatalf("String:%vexpect:%v", r, str)
	}
}

func TestQRCode_IsValidMaskPattern(t *testing.T) {
	if IsValidMaskPattern(-1) {
		t.Fatalf("IsValidMaskPattern(-1) must be false")
	}
	if !IsValidMaskPattern(0) {
		t.Fatalf("IsValidMaskPattern(0) must be true")
	}
	if !IsValidMaskPattern(NumMaskPatterns - 1) {
		t.Fatalf("IsValidMaskPattern(QRCode_NUM_MASK_PATERNS - 1) must be true")
	}
	if IsValidMaskPattern(NumMaskPatterns) {
		t.Fatalf("IsValidMaskPattern(QRCode_NUM_MASK_PATERNS) must be false")
	}
}

func TestNewByteMatrix(t *testing.T) {
	bm := NewByteMatrix(3, 5)

	if r := bm.GetHeight(); r != 5 {
		t.Fatalf("GetHeight = %v, expect 5", r)
	}
	if r := bm.GetWidth(); r != 3 {
		t.Fatalf("GetWidth = %v, expect 3", r)
	}
	arr := bm.GetArray()
	expect := [][]int8{{0, 0, 0}, {0, 0, 0}, {0, 0, 0}, {0, 0, 0}, {0, 0, 0}}
	if !reflect.DeepEqual(arr, expect) {
		t.Fatalf("GetArr = %v, expect %v", arr, expect)
	}
}

func TestByteMatrix_SetGet(t *testing.T) {
	bm := NewByteMatrix(3, 5)

	bm.Set(1, 1, 1)
	bm.Set(2, 2, 0)
	bm.SetBool(0, 3, true)
	bm.SetBool(1, 4, false)
	if r := bm.Get(0, 0); r != 0 {
		t.Fatalf("Get(0,0) = %v, expect 0", r)
	}
	if r := bm.Get(1, 1); r != 1 {
		t.Fatalf("Get(1,1) = %v, expect 1", r)
	}
	if r := bm.Get(2, 2); r != 0 {
		t.Fatalf("Get(2,2) = %v, expect 0", r)
	}
	if r := bm.Get(0, 3); r != 1 {
		t.Fatalf("Get(0,3) = %v, expect 1", r)
	}
	if r := bm.Get(1, 4); r != 0 {
		t.Fatalf("Get(1,4) = %v, expect 0", r)
	}

	arr := bm.GetArray()
	expect := [][]int8{{0, 0, 0}, {0, 1, 0}, {0, 0, 0}, {1, 0, 0}, {0, 0, 0}}
	if !reflect.DeepEqual(arr, expect) {
		t.Fatalf("GetArr = %v, expect %v", arr, expect)
	}
}

func TestByteMatrix_Clear(t *testing.T) {
	bm := NewByteMatrix(3, 2)

	bm.Clear(1)
	arr := bm.GetArray()
	expect := [][]int8{{1, 1, 1}, {1, 1, 1}}
	if !reflect.DeepEqual(arr, expect) {
		t.Fatalf("GetArr = %v, expect %v", arr, expect)
	}
}

func TestByteMatrix_String(t *testing.T) {
	bm := NewByteMatrix(3, 3)
	bm.Set(1, 0, 1)
	bm.Set(1, 1, 2)
	bm.Set(2, 1, 1)
	bm.Set(0, 2, 1)
	bm.Set(1, 2, 1)
	bm.Set(2, 2, 1)
	expect := " 0 1 0\n 0   1\n 1 1 1\n"
	if s := bm.String(); s != expect {
		t.Fatalf("String:\n%v\nexpect:\n%v", s, expect)
	}
}

func stringsToByteMatrix(str string) *ByteMatrix {
	bytes := make([][]int8, 1)
	bytes[0] = make([]int8, 0)
	y := 0
	for i := 0; i < len(str); i++ {
		if str[i] == '\n' {
			bytes = append(bytes, make([]int8, 0))
			y++
			continue
		}
		i++
		var b int8
		switch str[i] {
		case '1':
			b = 1
		case '0':
			b = 0
		default:
			b = -1
		}
		bytes[y] = append(bytes[y], b)
	}

	return &ByteMatrix{bytes, len(bytes[0]), len(bytes)}
}

func TestEmbedPositionDetectionPatternsAndSeparators(t *testing.T) {
	var matrix *ByteMatrix
	var e error

	matrix = NewByteMatrix(17, 17)
	clearMatrix(matrix)
	matrix.SetBool(0, 7, true)
	e = embedPositionDetectionPatternsAndSeparators(matrix)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("embed must be WriterException, %T", e)
	}

	clearMatrix(matrix)
	matrix.SetBool(7, 0, true)
	e = embedPositionDetectionPatternsAndSeparators(matrix)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("embed must be WriterException, %T", e)
	}

	clearMatrix(matrix)
	e = embedPositionDetectionPatternsAndSeparators(matrix)
	if e != nil {
		t.Fatalf("embed returns error, %v", e)
	}
	expect := stringsToByteMatrix("" +
		" 1 1 1 1 1 1 1 0   0 1 1 1 1 1 1 1\n" +
		" 1 0 0 0 0 0 1 0   0 1 0 0 0 0 0 1\n" +
		" 1 0 1 1 1 0 1 0   0 1 0 1 1 1 0 1\n" +
		" 1 0 1 1 1 0 1 0   0 1 0 1 1 1 0 1\n" +
		" 1 0 1 1 1 0 1 0   0 1 0 1 1 1 0 1\n" +
		" 1 0 0 0 0 0 1 0   0 1 0 0 0 0 0 1\n" +
		" 1 1 1 1 1 1 1 0   0 1 1 1 1 1 1 1\n" +
		" 0 0 0 0 0 0 0 0   0 0 0 0 0 0 0 0\n" +
		"                                  \n" +
		" 0 0 0 0 0 0 0 0                  \n" +
		" 1 1 1 1 1 1 1 0                  \n" +
		" 1 0 0 0 0 0 1 0                  \n" +
		" 1 0 1 1 1 0 1 0                  \n" +
		" 1 0 1 1 1 0 1 0                  \n" +
		" 1 0 1 1 1 0 1 0                  \n" +
		" 1 0 0 0 0 0 1 0                  \n" +
		" 1 1 1 1 1 1 1 0                  ")
	if !reflect.DeepEqual(matrix.GetArray(), expect.GetArray()) {
		t.Fatalf("matrix bits:\n%vexpect:\n%v", matrix, expect)
	}
}

func TestEmbedBasicPatterns(t *testing.T) {
	var e error
	ver, _ := GetVersionForNumber(1)
	d := ver.GetDimensionForVersion()
	matrix := NewByteMatrix(d, d)

	clearMatrix(matrix)
	matrix.SetBool(7, 0, true)
	e = embedBasicPatterns(ver, matrix)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("embed must be WriterException, %T", e)
	}

	clearMatrix(matrix)
	matrix.SetBool(8, 13, false)
	e = embedBasicPatterns(ver, matrix)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("embed must be WriterException, %T", e)
	}

	clearMatrix(matrix)
	e = embedBasicPatterns(ver, matrix)
	if e != nil {
		t.Fatalf("embed returns error, %v", e)
	}
	expect := stringsToByteMatrix("" +
		" 1 1 1 1 1 1 1 0           0 1 1 1 1 1 1 1\n" +
		" 1 0 0 0 0 0 1 0           0 1 0 0 0 0 0 1\n" +
		" 1 0 1 1 1 0 1 0           0 1 0 1 1 1 0 1\n" +
		" 1 0 1 1 1 0 1 0           0 1 0 1 1 1 0 1\n" +
		" 1 0 1 1 1 0 1 0           0 1 0 1 1 1 0 1\n" +
		" 1 0 0 0 0 0 1 0           0 1 0 0 0 0 0 1\n" +
		" 1 1 1 1 1 1 1 0 1 0 1 0 1 0 1 1 1 1 1 1 1\n" +
		" 0 0 0 0 0 0 0 0           0 0 0 0 0 0 0 0\n" +
		"             1                            \n" +
		"             0                            \n" +
		"             1                            \n" +
		"             0                            \n" +
		"             1                            \n" +
		" 0 0 0 0 0 0 0 0 1                        \n" +
		" 1 1 1 1 1 1 1 0                          \n" +
		" 1 0 0 0 0 0 1 0                          \n" +
		" 1 0 1 1 1 0 1 0                          \n" +
		" 1 0 1 1 1 0 1 0                          \n" +
		" 1 0 1 1 1 0 1 0                          \n" +
		" 1 0 0 0 0 0 1 0                          \n" +
		" 1 1 1 1 1 1 1 0                          ")
	if !reflect.DeepEqual(matrix.GetArray(), expect.GetArray()) {
		t.Fatalf("matrix bits:\n%vexpect:\n%v", matrix, expect)
	}

	ver, _ = GetVersionForNumber(7)
	d = ver.GetDimensionForVersion()
	matrix = NewByteMatrix(d, d)
	clearMatrix(matrix)
	e = embedBasicPatterns(ver, matrix)
	if e != nil {
		t.Fatalf("embed returns error, %v", e)
	}
	expect = stringsToByteMatrix("" +
		" 1 1 1 1 1 1 1 0                                                           0 1 1 1 1 1 1 1\n" +
		" 1 0 0 0 0 0 1 0                                                           0 1 0 0 0 0 0 1\n" +
		" 1 0 1 1 1 0 1 0                                                           0 1 0 1 1 1 0 1\n" +
		" 1 0 1 1 1 0 1 0                                                           0 1 0 1 1 1 0 1\n" +
		" 1 0 1 1 1 0 1 0                         1 1 1 1 1                         0 1 0 1 1 1 0 1\n" +
		" 1 0 0 0 0 0 1 0                         1 0 0 0 1                         0 1 0 0 0 0 0 1\n" +
		" 1 1 1 1 1 1 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 1 1 1 1 1 1\n" +
		" 0 0 0 0 0 0 0 0                         1 0 0 0 1                         0 0 0 0 0 0 0 0\n" +
		"             1                           1 1 1 1 1                                        \n" +
		"             0                                                                            \n" +
		"             1                                                                            \n" +
		"             0                                                                            \n" +
		"             1                                                                            \n" +
		"             0                                                                            \n" +
		"             1                                                                            \n" +
		"             0                                                                            \n" +
		"             1                                                                            \n" +
		"             0                                                                            \n" +
		"             1                                                                            \n" +
		"             0                                                                            \n" +
		"         1 1 1 1 1                       1 1 1 1 1                       1 1 1 1 1        \n" +
		"         1 0 0 0 1                       1 0 0 0 1                       1 0 0 0 1        \n" +
		"         1 0 1 0 1                       1 0 1 0 1                       1 0 1 0 1        \n" +
		"         1 0 0 0 1                       1 0 0 0 1                       1 0 0 0 1        \n" +
		"         1 1 1 1 1                       1 1 1 1 1                       1 1 1 1 1        \n" +
		"             0                                                                            \n" +
		"             1                                                                            \n" +
		"             0                                                                            \n" +
		"             1                                                                            \n" +
		"             0                                                                            \n" +
		"             1                                                                            \n" +
		"             0                                                                            \n" +
		"             1                                                                            \n" +
		"             0                                                                            \n" +
		"             1                                                                            \n" +
		"             0                                                                            \n" +
		"             1                           1 1 1 1 1                       1 1 1 1 1        \n" +
		" 0 0 0 0 0 0 0 0 1                       1 0 0 0 1                       1 0 0 0 1        \n" +
		" 1 1 1 1 1 1 1 0                         1 0 1 0 1                       1 0 1 0 1        \n" +
		" 1 0 0 0 0 0 1 0                         1 0 0 0 1                       1 0 0 0 1        \n" +
		" 1 0 1 1 1 0 1 0                         1 1 1 1 1                       1 1 1 1 1        \n" +
		" 1 0 1 1 1 0 1 0                                                                          \n" +
		" 1 0 1 1 1 0 1 0                                                                          \n" +
		" 1 0 0 0 0 0 1 0                                                                          \n" +
		" 1 1 1 1 1 1 1 0                                                                          ")
	if !reflect.DeepEqual(matrix.GetArray(), expect.GetArray()) {
		t.Fatalf("matrix bits:\n%vexpect:\n%v", matrix, expect)
	}
}

func TestFindMsbSet(t *testing.T) {
	if r := findMSBSet(0); r != 0 {
		t.Fatalf("findMsbSet(0) = %d, expect 0", r)
	}
	if r := findMSBSet(1); r != 1 {
		t.Fatalf("findMsbSet(1) = %d, expect 1", r)
	}
	if r := findMSBSet(255); r != 8 {
		t.Fatalf("findMsbSet(255) = %d, expect 8", r)
	}
}

func TestCalculateBCHCode(t *testing.T) {
	if _, e := calculateBCHCode(0, 0); e == nil {
		t.Fatalf("calculateBCHCode(0,0) must be error")
	}

	c, e := calculateBCHCode(7, matrixUtil_VERSION_INFO_POLY)
	if e != nil {
		t.Fatalf("calculateBCHCode returns error, %v", e)
	}
	if c != 0xc94 {
		t.Fatalf("calculateBCHCode(7) = 0x%x, expect 0xc94", c)
	}

}

func TestMakeTypeInfoBits(t *testing.T) {
	var e error
	ecl := ECLevelL
	bits := model.NewEmptyBitArray()

	e = makeTypeInfoBits(ecl, 8, bits)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("makeTypeInfoBits must be WriterException, %T", e)
	}

	bits.AppendBit(true)
	e = makeTypeInfoBits(ecl, 7, bits)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("makeTypeInfoBits must be WriterException, %T", e)
	}

	bits = model.NewEmptyBitArray()
	e = makeTypeInfoBits(ecl, 5, bits)
	if e != nil {
		t.Fatalf("makeTypeInfoBits returns error, %v", e)
	}

	expect := []bool{
		true, true, false, false, false, true, true, false,
		false, false, true, true, false, false, false,
	}
	for i, b := range expect {
		if r := bits.Get(i); r != b {
			t.Fatalf("TypeInfo bits[%v] = %v, expect %v", i, r, b)
		}
	}
}

func TestEmbedTypeInfo(t *testing.T) {
	var e error
	ecl := ECLevelH
	matrix := NewByteMatrix(21, 21)
	clearMatrix(matrix)

	e = embedTypeInfo(ecl, 9, matrix)
	if e == nil {
		t.Fatalf("embedTypeInfo must be error")
	}

	clearMatrix(matrix)
	e = embedTypeInfo(ecl, 5, matrix)
	if e != nil {
		t.Fatalf("embedTypeInfo returns error, %v", e)
	}

	expects := [][]int{
		{0, 8, 8, 20, 0},
		{1, 8, 8, 19, 0},
		{2, 8, 8, 18, 0},
		{3, 8, 8, 17, 0},
		{4, 8, 8, 16, 0},
		{5, 8, 8, 15, 1},
		{7, 8, 8, 14, 0},
		{8, 8, 13, 8, 0},
		{8, 7, 14, 8, 1},
		{8, 5, 15, 8, 0},
		{8, 4, 16, 8, 1},
		{8, 3, 17, 8, 0},
		{8, 2, 18, 8, 1},
		{8, 1, 19, 8, 0},
		{8, 0, 20, 8, 1},
	}
	for _, exp := range expects {
		if r := matrix.Get(exp[0], exp[1]); int(r) != exp[4] {
			t.Fatalf("embeded typeInfo matrix(%v,%v) = %v, expect %v", exp[0], exp[1], r, exp[4])
		}
		if r := matrix.Get(exp[2], exp[3]); int(r) != exp[4] {
			t.Fatalf("embeded typeInfo matrix(%v,%v) = %v, expect %v", exp[2], exp[3], r, exp[4])
		}
	}
}

func TestMakeVersionInfoBits(t *testing.T) {
	ver, _ := GetVersionForNumber(10)

	bits := model.NewEmptyBitArray()
	bits.AppendBit(true)
	e := makeVersionInfoBits(ver, bits)
	if _, ok := e.(model.WriterException); !ok {
		t.Fatalf("makeVersionInfoBits must be WriterException, %T", e)
	}

	bits = model.NewEmptyBitArray()
	e = makeVersionInfoBits(ver, bits)
	if e != nil {
		t.Fatalf("makeVersionInfoBits returns error, %v", e)
	}

	expects := []bool{
		false, false, true, false, true, false,
		false, true, false, false, true, true,
		false, true, false, false, true, true,
	}
	for i, expect := range expects {
		if r := bits.Get(i); r != expect {
			t.Fatalf("makeVersionInfoBits [%v] = %v, expect %v", i, r, expect)
		}
	}
}

func TestEmbedVersionInfo(t *testing.T) {
	ver, _ := GetVersionForNumber(6)
	d := ver.GetDimensionForVersion()
	matrix := NewByteMatrix(d, d)
	clearMatrix(matrix)

	e := maybeEmbedVersionInfo(ver, matrix)
	if e != nil {
		t.Fatalf("maybeEmbedVersionInfo(ver=6) returns error, %v", e)
	}
	for y := 0; y < d; y++ {
		for x := 0; x < d; x++ {
			if !isEmpty(matrix.Get(x, y)) {
				t.Fatalf("matrix (%v,%v) must be empty", x, y)
			}
		}
	}

	ver, _ = GetVersionForNumber(10)
	d = ver.GetDimensionForVersion()
	matrix = NewByteMatrix(d, d)
	e = maybeEmbedVersionInfo(ver, matrix)
	if e != nil {
		t.Fatalf("maybeEmbedVersionInfo(ver=10) returns error, %v", e)
	}
	expectBits := []int8{0, 0, 1, 0, 1, 0, 0, 1, 0, 0, 1, 1, 0, 1, 0, 0, 1, 1}
	expectPos := [][]int{
		{5, 48}, {5, 47}, {5, 46}, {4, 48}, {4, 47}, {4, 46},
		{3, 48}, {3, 47}, {3, 46}, {2, 48}, {2, 47}, {2, 46},
		{1, 48}, {1, 47}, {1, 46}, {0, 48}, {0, 47}, {0, 46},
	}
	for i, p := range expectPos {
		if r := matrix.Get(p[0], p[1]); r != expectBits[i] {
			t.Fatalf("matrix (%v,%v) = %v, expect %v", p[0], p[1], r, expectBits[i])
		}
		if r := matrix.Get(p[1], p[0]); r != expectBits[i] {
			t.Fatalf("matrix (%v,%v) = %v, expect %v", p[1], p[0], r, expectBits[i])
		}
	}
}

func TestEmbedDataBits(t *testing.T) {
	var e error
	ver, _ := GetVersionForNumber(7)
	d := ver.GetDimensionForVersion()
	ecLevel := ECLevelM
	matrix := NewByteMatrix(d, d)

	clearMatrix(matrix)
	embedBasicPatterns(ver, matrix)
	embedTypeInfo(ecLevel, 0, matrix)
	maybeEmbedVersionInfo(ver, matrix)
	e = embedDataBits(model.NewEmptyBitArray(), 8, matrix)
	if e == nil {
		t.Fatalf("embedDataBits must be error")
	}

	clearMatrix(matrix)
	embedBasicPatterns(ver, matrix)
	embedTypeInfo(ecLevel, 0, matrix)
	maybeEmbedVersionInfo(ver, matrix)
	e = embedDataBits(model.NewBitArray((124+72+1)*8), 0, matrix)
	if e == nil {
		t.Fatalf("embedDataBits must be error")
	}

	dataBits := model.NewEmptyBitArray()
	for i := 0; i < (124 + 72 - 1); i++ {
		dataBits.AppendBits(i, 8)
	}

	pos := [][]int{
		{18, 30}, {17, 30},
		{18, 31}, {17, 31},
		{18, 32}, {17, 32},
		{18, 33}, {17, 33},
	}

	clearMatrix(matrix)
	embedBasicPatterns(ver, matrix)
	embedTypeInfo(ecLevel, 0, matrix)
	maybeEmbedVersionInfo(ver, matrix)
	e = embedDataBits(dataBits, -1, matrix)
	if e != nil {
		t.Fatalf("embedDataBits returns error, %v", e)
	}
	v := 0
	for _, p := range pos {
		v = (v * 2) + int(matrix.Get(p[0], p[1]))
	}
	if v != 125 {
		t.Fatalf("embedDataBits 125th byte = %v, expect 125", v)
	}

	matrix = NewByteMatrix(d, d)
	clearMatrix(matrix)
	embedBasicPatterns(ver, matrix)
	embedTypeInfo(ecLevel, 0, matrix)
	maybeEmbedVersionInfo(ver, matrix)
	e = embedDataBits(dataBits, 0, matrix)
	if e != nil {
		t.Fatalf("embedDataBits returns error, %v", e)
	}
	v = 0
	for _, p := range pos {
		v <<= 1
		b, _ := getDataMaskBit(0, p[0], p[1])
		i := matrix.Get(p[0], p[1])
		if (b && i == 0) || (!b && i == 1) {
			v |= 1
		}
	}
	if v != 125 {
		t.Fatalf("embedDataBits 125th byte = %v, expect 125", v)
	}
}

func TestMatrixUtil_buildMatrix(t *testing.T) {
	var e error
	var matrix *ByteMatrix
	ver, _ := GetVersionForNumber(1)

	matrix = NewByteMatrix(15, 15)
	e = buildMatrix(nil, ECLevelM, ver, 0, matrix)
	if e == nil {
		t.Fatalf("buildMatrix must be error")
	}

	matrix = NewByteMatrix(21, 21)
	e = buildMatrix(nil, ECLevelM, ver, 8, matrix)
	if e == nil {
		t.Fatalf("buildMatrix must be error")
	}

	qrstr := "" +
		"##############    ##  ####  ##############\n" +
		"##          ##  ####  ##    ##          ##\n" +
		"##  ######  ##  ####    ##  ##  ######  ##\n" +
		"##  ######  ##    ##  ##    ##  ######  ##\n" +
		"##  ######  ##  ##      ##  ##  ######  ##\n" +
		"##          ##  ##    ####  ##          ##\n" +
		"##############  ##  ##  ##  ##############\n" +
		"                ##########                \n" +
		"####  ##    ####  ####      ######  ####  \n" +
		"  ##########  ######        ##        ####\n" +
		"    ####  ########  ##  ####      ####  ##\n" +
		"      ##  ##    ##    ##          ##  ####\n" +
		"        ##  ####  ####  ##  ##  ##        \n" +
		"                ########      ####  ##  ##\n" +
		"##############  ######    ##  ##  ######  \n" +
		"##          ##    ##########  ####        \n" +
		"##  ######  ##    ##  ##    ######      ##\n" +
		"##  ######  ##  ##  ####      ##  ########\n" +
		"##  ######  ##    ####  ##      ##  ##  ##\n" +
		"##          ##  ######    ####            \n" +
		"##############  ##  ######    ##  ##  ##  "
	img, _ := model.ParseStringToBitMatrix(qrstr, "##", "  ")
	hellodata := []int{
		0x40, 0x56, 0x86, 0x56, 0xc6, 0xc6, 0xf0, 0xec, 0x11, 0xec,
		0x11, 0xec, 0x11, 0xec, 0x11, 0xec, 0x11, 0xec, 0x11, 0x25,
		0x19, 0xd0, 0xd2, 0x68, 0x59, 0x39,
	}
	bits := model.NewEmptyBitArray()
	for _, c := range hellodata {
		bits.AppendBits(c, 8)
	}
	e = buildMatrix(bits, ECLevelL, ver, 7, matrix)

	for y := 0; y < matrix.GetHeight(); y++ {
		for x := 0; x < matrix.GetWidth(); x++ {
			b := matrix.Get(x, y) == 1
			exp := img.Get(x, y)
			if b != exp {
				t.Fatalf("bits (%v,%v) = %v, expect %v", x, y, b, exp)
			}
		}
	}
}

func TestEmbedTimingPatterns(t *testing.T) {
	version, _ := GetVersionForNumber(40)
	dimension := version.GetDimensionForVersion()
	matrix := NewByteMatrix(dimension, dimension)
	matrix.Clear(-1)

	embedTimingPatterns(matrix)

	for i := 8; i < matrix.GetWidth()-8; i++ {
		bit := matrix.Get(i, 6)
		wants := (i + 1) % 2
		if bit != int8(wants) {
			t.Fatalf("matrix(%d,6) = %v, wants %v", i, bit, wants)
		}
	}

	for i := 8; i < matrix.GetHeight()-8; i++ {
		bit := matrix.Get(6, i)
		wants := (i + 1) % 2
		if bit != int8(wants) {
			t.Fatalf("matrix(6, %d) = %v, wants %v", i, bit, wants)
		}
	}
}

func makeCheckerMatrix(size int) *ByteMatrix {
	matrix := NewByteMatrix(size, size)
	for j := 0; j < size; j++ {
		for i := j % 2; i < size; i += 2 {
			matrix.SetBool(i, j, true)
		}
	}
	return matrix
}

func TestMaskUtil_applyMaskPenaltyRule1(t *testing.T) {
	matrix := makeCheckerMatrix(15)

	for i := 0; i < 5; i++ {
		matrix.SetBool(i+3, 3, true)
		matrix.SetBool(i+2, 8, true)
		matrix.SetBool(3, i+3, true)
		matrix.SetBool(8, i+1, true)

		matrix.SetBool(i+8, 5, false)
		matrix.SetBool(i+1, 6, false)
		matrix.SetBool(10, i+8, false)
		matrix.SetBool(12, i+6, false)
		matrix.SetBool(13, i+10, false)
	}

	p1 := applyMaskPenaltyRule1Internal(matrix, false)
	if p1 != 23 {
		t.Fatalf("PenaltyRule1(vertical) = %v, expect 23", p1)
	}

	p2 := applyMaskPenaltyRule1Internal(matrix, true)
	if p2 != 14 {
		t.Fatalf("PenaltyRule1(vertical) = %v, expect 23", p2)
	}

	if p := applyMaskPenaltyRule1(matrix); p != (23 + 14) {
		t.Fatalf("PenaltyRule1 = %v, expect %v", p, 23+14)
	}
}

func TestMaskUtil_applyMaskPenaltyRule2(t *testing.T) {
	matrix := makeCheckerMatrix(15)

	matrix.SetBool(3, 3, false)
	matrix.SetBool(4, 4, false)
	matrix.SetBool(10, 4, false)
	matrix.SetBool(11, 5, false)

	matrix.SetBool(8, 9, true)
	matrix.SetBool(9, 10, true)
	matrix.SetBool(4, 7, true)
	matrix.SetBool(5, 8, true)
	matrix.SetBool(4, 9, true)

	if p := applyMaskPenaltyRule2(matrix); p != 5*3 {
		t.Fatalf("PenaltyRule2 = %v, expect %v", p, 5*3)
	}
}

func TestMaskUtil_applyMaskPenaltyRule3(t *testing.T) {
	matrix := NewByteMatrix(15, 15)

	matrix.SetBool(4, 0, true)
	matrix.SetBool(6, 0, true)
	matrix.SetBool(7, 0, true)
	matrix.SetBool(8, 0, true)
	matrix.SetBool(10, 0, true)

	matrix.SetBool(8, 14, true)
	matrix.SetBool(10, 14, true)
	matrix.SetBool(11, 14, true)
	matrix.SetBool(12, 14, true)
	matrix.SetBool(14, 14, true)

	matrix.SetBool(4, 2, true)
	matrix.SetBool(4, 3, true)
	matrix.SetBool(4, 4, true)
	matrix.SetBool(4, 6, true)

	matrix.SetBool(14, 8, true)
	matrix.SetBool(14, 10, true)
	matrix.SetBool(14, 11, true)
	matrix.SetBool(14, 12, true)
	matrix.SetBool(14, 14, true)

	if p := applyMaskPenaltyRule3(matrix); p != 4*40 {
		t.Fatalf("PenaltyRule3 = %v, expect %v", p, 4*40)
	}
}

func TestMaskUtil_isWhiteHorizontal(t *testing.T) {
	arr := []int8{0, 0, 0, 0, 0, 1, 1, 1, 1, 1, 0, 0, 0, 0, 0}

	if r := isWhiteHorizontal(arr, -1, 4); r != true {
		t.Fatalf("isWhiteHorizontal(-1,4) must be %v", !r)
	}

	if r := isWhiteHorizontal(arr, 0, 8); r != false {
		t.Fatalf("isWhiteHorizontal(0,8) must be %v", !r)
	}

	if r := isWhiteHorizontal(arr, 8, 14); r != false {
		t.Fatalf("isWhiteHorizontal(8,14) must be %v", !r)
	}

	if r := isWhiteHorizontal(arr, 15, 20); r != true {
		t.Fatalf("isWhiteHorizontal(15,20) must be %v", !r)
	}
}

func TestMaskUtil_isWhiteVertical(t *testing.T) {
	arr := [][]int8{
		{0, 0, 1},
		{0, 0, 1},
		{0, 0, 0},
		{0, 1, 0},
		{0, 0, 0},
	}

	if r := isWhiteVertical(arr, 0, -1, 6); r != true {
		t.Fatalf("isWhiteVertical(0, -1, 6) must be %v", !r)
	}

	if r := isWhiteVertical(arr, 1, 0, 3); r != true {
		t.Fatalf("isWhiteVertical(0, 0, 3) must be %v", !r)
	}

	if r := isWhiteVertical(arr, 1, 0, 4); r != false {
		t.Fatalf("isWhiteVertical(0, 0, 3) must be %v", !r)
	}

	if r := isWhiteVertical(arr, 2, 2, 5); r != true {
		t.Fatalf("isWhiteVertical(0, 0, 3) must be %v", !r)
	}
}

func TestMaskUtil_applyMaskPenaltyRule4(t *testing.T) {
	matrix := NewByteMatrix(3, 3)

	if p := applyMaskPenaltyRule4(matrix); p != 100 {
		t.Fatalf("PenaltyRule4 = %v, expect 100", p)
	}

	matrix.SetBool(0, 0, true)
	matrix.SetBool(0, 1, true)
	matrix.SetBool(0, 2, true)
	if p := applyMaskPenaltyRule4(matrix); p != 30 {
		t.Fatalf("PenaltyRule4 = %v, expect 30", p)
	}

	matrix.SetBool(1, 0, true)
	matrix.SetBool(1, 1, true)
	if p := applyMaskPenaltyRule4(matrix); p != 10 {
		t.Fatalf("PenaltyRule4 = %v, expect 10", p)
	}
}

func testMaskPattern(t testing.TB, maskPattern int, isMasked func(int, int) bool) {
	t.Helper()
	for x := 0; x < 30; x++ {
		for y := 0; y < 30; y++ {
			bit, e := getDataMaskBit(maskPattern, x, y)
			if e != nil {
				t.Fatalf("getDataMaskBit(%v,%v,%v) returns error, %v", maskPattern, x, y, e)
			}
			if expect := isMasked(x, y); bit != expect {
				t.Fatalf("getDataMaskBit(%v,%v,%v) = %v, expect %v", maskPattern, x, y, bit, expect)
			}
		}
	}
}

func TestMaskUtil_getDataMaskBit(t *testing.T) {
	testMaskPattern(t, 0, func(j, i int) bool {
		return (i+j)%2 == 0
	})
	testMaskPattern(t, 1, func(j, i int) bool {
		return i%2 == 0
	})
	testMaskPattern(t, 2, func(j, i int) bool {
		return j%3 == 0
	})
	testMaskPattern(t, 3, func(j, i int) bool {
		return (i+j)%3 == 0
	})
	testMaskPattern(t, 4, func(j, i int) bool {
		return (i/2+j/3)%2 == 0
	})
	testMaskPattern(t, 5, func(j, i int) bool {
		return (i*j)%2+(i*j)%3 == 0
	})

	testMaskPattern(t, 6, func(j, i int) bool {
		return ((i*j)%2+(i*j)%3)%2 == 0
	})
	testMaskPattern(t, 7, func(j, i int) bool {
		return ((i+j)%2+(i*j)%3)%2 == 0
	})

	if _, e := getDataMaskBit(-1, 0, 0); e == nil {
		t.Fatalf("getDataMaskBit(-1,0,0) must be error")
	}
	if _, e := getDataMaskBit(8, 0, 0); e == nil {
		t.Fatalf("getDataMaskBit(8,0,0) must be error")
	}
}

func TestNewQRCodeReader(t *testing.T) {
	reader := NewReader().(*Reader)
	if reader.GetDecoder() == nil {
		t.Fatalf("decoder must not be nil")
	}
}

func TestQRCodeReader_DecodeBitMatrixSource(t *testing.T) {
	reader := NewReader()
	var matrix *model.BitMatrix
	var bmp *model.BinaryBitmap
	var e error

	qrstr := "" +
		"                                                          \n" +
		"                                                          \n" +
		"                                                          \n" +
		"                                                          \n" +
		"        ##############      ##  ##  ##############        \n" +
		"        ##          ##          ##  ##          ##        \n" +
		"        ##  ######  ##  ##  ##      ##  ######  ##        \n" +
		"        ##  ######  ##          ##  ##  ######  ##        \n" +
		"        ##  ######  ##    ##  ####  ##  ######  ##        \n" +
		"        ##          ##    ######    ##          ##        \n" +
		"        ##############  ##  ##  ##  ##############        \n" +
		"                        ##  ##                            \n" +
		"        ######  ##########  ##  ######      ##            \n" +
		"          ##  ##        ########  ##  ##      ####        \n" +
		"        ##    ####  ##  ########  ######  ########        \n" +
		"            ####  ##  ####    ######  ####    ##          \n" +
		"                ##  ##    ##  ##  ######                  \n" +
		"                        ##  ##      ####    ######        \n" +
		"        ##############  ##  ##  ##      ##  ######        \n" +
		"        ##          ##  ######      ######    ####        \n" +
		"        ##  ######  ##  ####    ##  ##        ####        \n" +
		"        ##  ######  ##    ######  ##  ##    ####          \n" +
		"        ##  ######  ##  ########  ####  ##  ##  ##        \n" +
		"        ##          ##  ##  ########    ##    ##          \n" +
		"        ##############  ########  ######      ####        \n" +
		"                                                          \n" +
		"                                                          \n" +
		"                                                          \n" +
		"                                                          \n"
	hints := make(model.DecodeHints)
	hints[model.DecodeHintPureBarcode] = true

	matrix, _ = model.NewSquareBitMatrix(1)
	bmp = testkit.NewBinaryBitmapFromBitMatrix(matrix)
	_, e = reader.DecodeWithoutHints(bmp)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("Decode must be NotFoundException, %T", e)
	}

	matrix, _ = model.NewSquareBitMatrix(50)
	bmp = testkit.NewBinaryBitmapFromBitMatrix(matrix)
	_, e = reader.DecodeWithoutHints(bmp)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("Decode must be NotFoundException, %T", e)
	}
	_, e = reader.Decode(bmp, hints)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("Decode must be NotFoundException, %T", e)
	}

	matrix, _ = model.ParseStringToBitMatrix(qrstr, "##", "  ")
	matrix.SetRegion(15, 15, 10, 10)
	bmp = testkit.NewBinaryBitmapFromBitMatrix(matrix)
	_, e = reader.DecodeWithoutHints(bmp)
	if _, ok := e.(model.ChecksumException); !ok {
		t.Fatalf("Decode must be ChecksumException, %T", e)
	}
	_, e = reader.Decode(bmp, hints)
	if _, ok := e.(model.ChecksumException); !ok {
		t.Fatalf("Decode must be ChecksumException, %T", e)
	}

	matrix, _ = model.ParseStringToBitMatrix(qrstr, "##", "  ")
	bmp = testkit.NewBinaryBitmapFromBitMatrix(matrix)
	textexpect := "hello\n"
	r, e := reader.DecodeWithoutHints(bmp)
	if e != nil {
		t.Fatalf("Decode returns error, %v", e)
	}
	if txt := r.GetText(); txt != textexpect {
		t.Fatalf("Decode text = \"%v\", expect \"%v\"", txt, textexpect)
	}
	r, e = reader.Decode(bmp, hints)
	if e != nil {
		t.Fatalf("Decode returns error, %v", e)
	}
	if txt := r.GetText(); txt != textexpect {
		t.Fatalf("Decode text = \"%v\", expect \"%v\"", txt, textexpect)
	}
}

func TestQRCodeReader_moduleSize(t *testing.T) {
	reader := NewReader().(*Reader)
	matrix, _ := model.ParseStringToBitMatrix(""+
		"                 \n"+
		" ##############  \n"+
		" ##############  \n"+
		" ##          ##  \n"+
		" ##          ##  \n"+
		" ##  ######  ##  \n"+
		" ##  ######  ##  \n"+
		" ##  ######  ##  \n"+
		" ##  ######  ##  \n"+
		" ##  ######  ##  \n"+
		" ##  ######  ##  \n"+
		" ##          ##  \n"+
		" ##          ##  \n"+
		" ##############  \n"+
		" ##############  \n"+
		"                 \n"+
		"                 \n", "#", " ")
	s, e := reader.moduleSize([]int{1, 1}, matrix)
	if e != nil {
		t.Fatalf("moduleSize returns error, %v", e)
	}
	if s != 2 {
		t.Fatalf("moduleSize = %v, expect 2", s)
	}

	matrix.SetRegion(0, 0, matrix.GetWidth(), matrix.GetHeight())
	s, e = reader.moduleSize([]int{1, 1}, matrix)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("moduleSize must be NotFoundException, %T", e)
	}
}

func TestQRCodeReader_extractPureBits(t *testing.T) {
	reader := NewReader().(*Reader)
	matrix, _ := model.NewBitMatrix(32, 32)
	var r *model.BitMatrix
	var e error

	_, e = reader.extractPureBits(matrix)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("moduleSize must be NotFoundException, %T", e)
	}

	matrix.SetRegion(5, 5, 20, 20)
	_, e = reader.extractPureBits(matrix)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("moduleSize must be NotFoundException, %T", e)
	}

	matrix.Clear()
	matrix.SetRegion(20, 5, 7, 1)
	matrix.SetRegion(26, 6, 1, 6)
	matrix.SetRegion(5, 7, 20, 14)
	matrix.Set(15, 21)

	_, e = reader.extractPureBits(matrix)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("moduleSize must be NotFoundException, %T", e)
	}

	matrix.Unset(15, 21)
	_, e = reader.extractPureBits(matrix)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("moduleSize must be NotFoundException, %T", e)
	}

	matrix.Clear()
	matrix.Set(5, 5)
	matrix.SetRegion(7, 7, 3, 3)
	matrix.Set(11, 11)
	r, e = reader.extractPureBits(matrix)
	if e != nil {
		t.Fatalf("extractPureBits returns error, %v", e)
	}
	if w, h := r.GetWidth(), r.GetHeight(); w != 7 || h != 7 {
		t.Fatalf("extracted size = %v,%v, expect 7,7", w, h)
	}
	expect := "" +
		"X      \n" +
		"       \n" +
		"  XXX  \n" +
		"  XXX  \n" +
		"  XXX  \n" +
		"       \n" +
		"      X\n"
	if str := r.ToString("X", " "); str != expect {
		t.Fatalf("extracted:\n%vexpect:\n%v", str, expect)
	}
}

func TestQRCodeReader_Reset(t *testing.T) {
	reader := NewReader()
	reader.Reset()
}

func testDecodeImage(t testing.TB, file, expect string) *model.Result {
	t.Helper()
	bmp := testkit.NewBinaryBitmapFromFile(file)
	r, e := NewReader().Decode(bmp, nil)
	if e != nil {
		t.Fatalf("Decode(%s) returns error, %v", file, e)
	}

	if f := r.GetBarcodeFormat(); f != model.FormatQRCode {
		t.Fatalf("Decode(%s) format is not QR_COODE, %v", file, f)
	}

	if txt := r.GetText(); txt != expect {
		t.Fatalf("Decode(%s) text = \n\"%v\", expect \n\"%v\"", file, txt, expect)
	}
	return r
}

func testStructuredAppend(t testing.TB, file string, metadata map[model.ResultMetadataType]interface{}, seq, parity int) {
	t.Helper()
	s, ok := metadata[model.MetadataStructuredAppendSequence]
	if !ok {
		t.Fatalf("Decode(%s) ResultMetadata must have STRUCTURED_APPEND_SEQUENCE", file)
	}
	if s != seq {
		t.Fatalf("Decode(%s) STRUCTURED_APPEND_SEQUENCE = 0x%02x, expect 0x%02x", file, s, seq)
	}

	p, ok := metadata[model.MetadataStructuredAppendParity]
	if !ok {
		t.Fatalf("Decode(%s) ResultMetadata must have STRUCTURED_APPEND_PARITY", file)
	}
	if p != parity {
		t.Fatalf("Decode(%s) STRUCTURED_APPEND_PARITY = 0x%02x, expect 0x%02x", file, p, parity)
	}
}

func TestQRCodeReader_DecodeImage(t *testing.T) {
	var file string
	var result *model.Result

	file = "testdata/version1.png"
	result = testDecodeImage(t, file, "QR Code Symbol")
	points := result.GetResultPoints()

	if points[0].GetX() < points[1].GetX()-10 || points[1].GetX()+10 < points[0].GetX() {
		t.Fatalf("ResultPoint BottomLeft.X != TopLeft.X")
	}
	if points[2].GetY() < points[1].GetY()-10 || points[1].GetY()+10 < points[2].GetY() {
		t.Fatalf("ResultPoint TopRight.Y != TopLeft.Y")
	}
	file = "testdata/version1_mirrored.png"
	result = testDecodeImage(t, file, "QR Code Symbol")
	points = result.GetResultPoints()
	if points[0].GetX() < points[1].GetX()-10 || points[1].GetX()+10 < points[0].GetX() {
		t.Fatalf("ResultPoint BottomLeft.X != TopLeft.X")
	}
	if points[2].GetY() < points[1].GetY()-10 || points[1].GetY()+10 < points[2].GetY() {
		t.Fatalf("ResultPoint TopRight.Y != TopLeft.Y")
	}

	file = "testdata/qrcode-1.jpg"
	testDecodeImage(t, file, "MECARD:N:Google 411,;TEL:18665881077;;")

	file = "testdata/qrcode-2.jpg"
	testDecodeImage(t, file,
		"UI office hours signup\r\nhttp://www.corp.google.com/sparrow/ui_office_hours/ \r\n")

	file = "testdata/qrcode-3.jpg"
	testDecodeImage(t, file, "MECARD:N:Sean Owen;TEL:+12125658770;EMAIL:srowen@google.com;;")

	file = "testdata/qrcode-4.jpg"
	testDecodeImage(t, file, "MECARD:N:Sean Owen;TEL:+12125658770;EMAIL:srowen@google.com;;")

	file = "testdata/structured_append_1.png"
	result = testDecodeImage(t, file, "ABCDEFGHIJKLMN")
	testStructuredAppend(t, file, result.GetResultMetadata(), 0x03, 1)

	file = "testdata/structured_append_2.png"
	result = testDecodeImage(t, file, "OPQRSTUVWXYZ0123")
	testStructuredAppend(t, file, result.GetResultMetadata(), 0x13, 1)

	file = "testdata/structured_append_3.png"
	result = testDecodeImage(t, file, "456789ABCDEFGHIJ")
	testStructuredAppend(t, file, result.GetResultMetadata(), 0x23, 1)

	file = "testdata/structured_append_4.png"
	result = testDecodeImage(t, file, "KLMNOPQRSTUVWXYZ")
	testStructuredAppend(t, file, result.GetResultMetadata(), 0x33, 1)
}

func TestQRCodeReaderBlackbox(t *testing.T) {
	reader := NewReader()
	format := model.FormatQRCode

	tests := []struct {
		file     string
		wants    string
		hints    model.DecodeHints
		metadata map[model.ResultMetadataType]interface{}
	}{

		{
			"testdata/qrcode-1/1.png", "MEBKM:URL:http\\://en.wikipedia.org/wiki/Main_Page;;", nil,
			map[model.ResultMetadataType]interface{}{
				model.MetadataSymbologyIdentifier: "]Q1",
			},
		},
		{"testdata/qrcode-1/2.png", "MEBKM:URL:http\\://en.wikipedia.org/wiki/Main_Page;;", nil, nil},
		{"testdata/qrcode-1/3.png", "MEBKM:URL:http\\://en.wikipedia.org/wiki/Main_Page;;", nil, nil},
		{"testdata/qrcode-1/4.png", "MEBKM:URL:http\\://en.wikipedia.org/wiki/Main_Page;;", nil, nil},
		{"testdata/qrcode-1/5.png", "MEBKM:URL:http\\://en.wikipedia.org/wiki/Main_Page;;", nil, nil},
		{"testdata/qrcode-1/6.png", "MEBKM:URL:http\\://en.wikipedia.org/wiki/Main_Page;;", nil, nil},
		{"testdata/qrcode-1/7.png", "MEBKM:URL:http\\://en.wikipedia.org/wiki/Main_Page;;", nil, nil},
		{"testdata/qrcode-1/8.png", "MEBKM:URL:http\\://en.wikipedia.org/wiki/Main_Page;;", nil, nil},
		{"testdata/qrcode-1/9.png", "MEBKM:URL:http\\://en.wikipedia.org/wiki/Main_Page;;", nil, nil},
		{"testdata/qrcode-1/10.png", "MEBKM:URL:http\\://en.wikipedia.org/wiki/Main_Page;;", nil, nil},
		{"testdata/qrcode-1/11.png", "MEBKM:URL:http\\://en.wikipedia.org/wiki/Main_Page;;", nil, nil},
		{"testdata/qrcode-1/12.png", "MEBKM:URL:http\\://en.wikipedia.org/wiki/Main_Page;;", nil, nil},
		{"testdata/qrcode-1/13.png", "http://google.com/gwt/n?u=bluenile.com", nil, nil},

		{"testdata/qrcode-1/15.png", "http://google.com/gwt/n?u=bluenile.com", nil, nil},
		{"testdata/qrcode-1/16.png", "Sean Owen\r\nsrowen@google.com\r\n917-364-2918\r\nhttp://awesome-thoughts.com", nil, nil},
		{"testdata/qrcode-1/17.png", "Sean Owen\r\nsrowen@google.com\r\n917-364-2918\r\nhttp://awesome-thoughts.com", nil, nil},
		{"testdata/qrcode-1/18.png", "Sean Owen\r\nsrowen@google.com\r\n917-364-2918\r\nhttp://awesome-thoughts.com", nil, nil},
		{"testdata/qrcode-1/19.png", "Sean Owen\r\nsrowen@google.com\r\n917-364-2918\r\nhttp://awesome-thoughts.com", nil, nil},
		{"testdata/qrcode-1/20.png", "Sean Owen\r\nsrowen@google.com\r\n917-364-2918\r\nhttp://awesome-thoughts.com", nil, nil},

		{
			"testdata/qrcode-6/1.png", "1234567890", nil,
			map[model.ResultMetadataType]interface{}{
				model.MetadataSymbologyIdentifier: "]Q1",
			},
		},
		{"testdata/qrcode-6/2.png", "1234567890", nil, nil},
		{"testdata/qrcode-6/3.png", "1234567890", nil, nil},
		{"testdata/qrcode-6/4.png", "1234567890", nil, nil},
		{"testdata/qrcode-6/5.png", "1234567890", nil, nil},
		{"testdata/qrcode-6/6.png", "1234567890", nil, nil},
		{"testdata/qrcode-6/7.png", "1234567890", nil, nil},
		{"testdata/qrcode-6/8.png", "1234567890", nil, nil},
		{"testdata/qrcode-6/9.png", "1234567890", nil, nil},
		{"testdata/qrcode-6/10.png", "1234567890", nil, nil},
		{"testdata/qrcode-6/11.png", "1234567890", nil, nil},
		{"testdata/qrcode-6/12.png", "1234567890", nil, nil},
		{"testdata/qrcode-6/13.png", "1234567890", nil, nil},
		{"testdata/qrcode-6/14.png", "1234567890", nil, nil},
		{"testdata/qrcode-6/15.png", "TEST", nil, nil},
	}
	for _, test := range tests {
		testkit.TestFile(t, reader, test.file, test.wants, format, test.hints, test.metadata)
	}
}

var multiQrStr = "" +
	"##############      ##  ##  ##############        ##############      ##  ##  ##############\n" +
	"##          ##          ##  ##          ##        ##          ##          ##  ##          ##\n" +
	"##  ######  ##  ##  ##      ##  ######  ##        ##  ######  ##  ##  ##      ##  ######  ##\n" +
	"##  ######  ##          ##  ##  ######  ##        ##  ######  ##          ##  ##  ######  ##\n" +
	"##  ######  ##    ##  ####  ##  ######  ##        ##  ######  ##    ##  ####  ##  ######  ##\n" +
	"##          ##    ######    ##          ##        ##          ##    ######    ##          ##\n" +
	"##############  ##  ##  ##  ##############        ##############  ##  ##  ##  ##############\n" +
	"                ##  ##                                            ##  ##                    \n" +
	"######  ##########  ##  ######      ##            ######  ##########  ##  ######      ##    \n" +
	"  ##  ##        ########  ##  ##      ####          ##  ##        ########  ##  ##      ####\n" +
	"##    ####  ##  ########  ######  ########        ##    ####  ##  ########  ######  ########\n" +
	"    ####  ##  ####    ######  ####    ##              ####  ##  ####    ######  ####    ##  \n" +
	"        ##  ##    ##  ##  ######                          ##  ##    ##  ##  ######          \n" +
	"                ##  ##      ####    ######                        ##  ##      ####    ######\n" +
	"##############  ##  ##  ##      ##  ######        ##############  ##  ##  ##      ##  ######\n" +
	"##          ##  ######      ######    ####        ##          ##  ######      ######    ####\n" +
	"##  ######  ##  ####    ##  ##        ####        ##  ######  ##  ####    ##  ##        ####\n" +
	"##  ######  ##    ######  ##  ##    ####          ##  ######  ##    ######  ##  ##    ####  \n" +
	"##  ######  ##  ########  ####  ##  ##  ##        ##  ######  ##  ########  ####  ##  ##  ##\n" +
	"##          ##  ##  ########    ##    ##          ##          ##  ##  ########    ##    ##  \n" +
	"##############  ########  ######      ####        ##############  ########  ######      ####\n"

func TestNewSAComparator(t *testing.T) {
	r1 := model.NewResult("r1", []byte{}, []model.ResultPoint{}, model.FormatQRCode)
	r2 := model.NewResult("r2", []byte{}, []model.ResultPoint{}, model.FormatQRCode)
	r3 := model.NewResult("r3", []byte{}, []model.ResultPoint{}, model.FormatQRCode)
	r1.PutMetadata(model.MetadataStructuredAppendSequence, (0<<4)+2)
	r2.PutMetadata(model.MetadataStructuredAppendSequence, (1<<4)+2)
	r3.PutMetadata(model.MetadataStructuredAppendSequence, (2<<4)+2)

	results := []*model.Result{r3, r1, r2}
	sort.Slice(results, newSAComparator(results))

	wants := []*model.Result{r1, r2, r3}
	if !reflect.DeepEqual(results, wants) {
		t.Fatalf("sorted results %v, wants %v", results, wants)
	}
}

func resultsContains(results []*model.Result, str string) bool {
	for _, r := range results {
		if r.GetText() == str {
			return true
		}
	}
	return false
}

func TestProcessStructuredAppend(t *testing.T) {
	sa1 := model.NewResult("SA1", []byte{}, []model.ResultPoint{}, model.FormatQRCode)
	sa2 := model.NewResult("SA2", []byte{}, []model.ResultPoint{}, model.FormatQRCode)
	sa3 := model.NewResult("SA3", []byte{}, []model.ResultPoint{}, model.FormatQRCode)
	nsa := model.NewResult("NotSA", []byte{}, []model.ResultPoint{}, model.FormatQRCode)
	sa1.PutMetadata(model.MetadataErrorCorrectionLevel, "L")
	sa2.PutMetadata(model.MetadataErrorCorrectionLevel, "L")
	sa3.PutMetadata(model.MetadataErrorCorrectionLevel, "L")
	nsa.PutMetadata(model.MetadataErrorCorrectionLevel, "L")

	expectedByteSegments := [][]byte{[]byte("ByteSegment")}
	sa2.PutMetadata(model.MetadataByteSegments, expectedByteSegments)
	nsa.PutMetadata(model.MetadataByteSegments, expectedByteSegments)

	results := processStructuredAppend([]*model.Result{sa3, sa1, nsa, sa2})
	if len(results) != 4 {
		t.Fatalf("processed results count=%v, wants %v", len(results), 4)
	}
	for _, str := range []string{"SA1", "SA2", "SA3", "NotSA"} {
		if !resultsContains(results, str) {
			t.Fatalf("results dose not contain \"%s\"", str)
		}
	}

	sa1.PutMetadata(model.MetadataStructuredAppendSequence, (0<<4)+2)
	sa2.PutMetadata(model.MetadataStructuredAppendSequence, (1<<4)+2)
	sa3.PutMetadata(model.MetadataStructuredAppendSequence, (2<<4)+2)
	results = processStructuredAppend([]*model.Result{sa3, sa1, nsa, sa2})
	if len(results) != 2 {
		t.Fatalf("processed results count=%v, wants %v", len(results), 2)
	}
	for _, str := range []string{"SA1SA2SA3", "NotSA"} {
		if !resultsContains(results, str) {
			t.Fatalf("results dose not contain \"%s\"", str)
		}
	}

	for _, r := range results {
		byteSetments, ok := r.GetResultMetadata()[model.MetadataByteSegments].([][]byte)
		if !ok {
			t.Fatalf("result(%v) must have BYTE_SEGMENTS metadata", r)
		}
		if !reflect.DeepEqual(byteSetments, expectedByteSegments) {
			t.Fatalf("result(%v) byteSegments = %v, want %v", r, byteSetments, expectedByteSegments)
		}
	}
}

func TestQRCodeMultiReader_DecodeMultiple(t *testing.T) {
	reader := NewMultiReader()

	bmp, _ := model.NewBitMatrix(1, 1)
	img := testkit.NewBinaryBitmapFromBitMatrix(bmp)
	_, e := reader.DecodeMultiple(img, nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("DecodeMultiple must be NotFoundException, %T", e)
	}

	bmp, _ = model.NewBitMatrix(10, 10)
	img = testkit.NewBinaryBitmapFromBitMatrix(bmp)
	_, e = reader.DecodeMultiple(img, nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("DecodeMultiple must be NotFoundException, %T", e)
	}

	bmp, _ = model.ParseStringToBitMatrix(multiQrStr, "##", "  ")
	img = testkit.NewBinaryBitmapFromBitMatrix(bmp)
	results, e := reader.DecodeMultiple(img, nil)
	if e != nil {
		t.Fatalf("DecodeMultiple returns error: %v", e)
	}
	if n := len(results); n != 2 {
		t.Fatalf("DecodeMultiple len(results) = %v, wants 2", n)
	}
	for i, r := range results {
		if r.GetText() != "hello\n" {
			t.Fatalf("DecodeMultiple results[%v] = \"%v\", wants \"hello\\n\"", i, r.GetText())
		}
	}

	bmp, _ = model.ParseStringToBitMatrix(multiQrStr, "##", "  ")
	bmp = testkit.MirrorBitMatrix(bmp)
	img = testkit.NewBinaryBitmapFromBitMatrix(bmp)
	results, e = reader.DecodeMultiple(img, nil)
	if e != nil {
		t.Fatalf("DecodeMultiple returns error: %v", e)
	}
	if n := len(results); n != 2 {
		t.Fatalf("DecodeMultiple len(results) = %v, wants 2", n)
	}
	for i, r := range results {
		if r.GetText() != "hello\n" {
			t.Fatalf("DecodeMultiple results[%v] = \"%v\", wants \"hello\\n\"", i, r.GetText())
		}
	}

	bmp, _ = model.ParseStringToBitMatrix(multiQrStr, "##", "  ")
	bmp.SetRegion(8, 8, 10, 10)
	img = testkit.NewBinaryBitmapFromBitMatrix(bmp)
	results, e = reader.DecodeMultiple(img, nil)
	if e != nil {
		t.Fatalf("DecodeMultiple returns error: %v", e)
	}
	if n := len(results); n != 1 {
		t.Fatalf("DecodeMultiple len(results) = %v, wants 1", n)
	}
	if txt := results[0].GetText(); txt != "hello\n" {
		t.Fatalf("DecodeMultiple results[0] = \"%v\", wants \"hello\\n\"", txt)
	}
}

func TestQRCodeMultiReader_DecodeMultipleWithoutHint(t *testing.T) {
	reader := NewMultiReader()

	testResults := []struct {
		file     string
		contents []string
	}{

		{"testdata/1.png", []string{
			"You get to CREATE OUR JOURNAL PROMPT FOR THE DAY!  Yay!  Way to go!  ",
			"You earned the class 5 EXTRA MINUTES OF RECESS!!  Fabulous!!  Way to go!!",
			"You earned the class a 5 MINUTE DANCE PARTY!!  Awesome!  Way to go!  Let's boogie!",
			"You get to SIT AT MRS. SIGMON'S DESK FOR A DAY!!  Awesome!!  Way to go!! Guess I better clean up! :)",
		}},

		{"testdata/sa.png", []string{
			"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ",
		}},
	}
	for _, test := range testResults {
		bmp := testkit.NewBinaryBitmapFromFile(test.file)
		results, e := reader.DecodeMultipleWithoutHint(bmp)
		if e != nil {
			t.Fatalf("DecodeMultiple returns error: %v", e)
		}
		if nr, ne := len(results), len(test.contents); nr != ne {
			t.Fatalf("len(results) = %v, wants %v", nr, ne)
		}
		for i, r := range results {
			if txt, expect := r.GetText(), test.contents[i]; txt != expect {
				t.Fatalf("results[%v] = \n\"%v\", wants \n\"%v\"", i, txt, expect)
			}
		}
	}
}

func TestMultiDetector_DetectMulti(t *testing.T) {
	hints := make(model.DecodeHints)

	img, _ := model.NewBitMatrix(10, 10)
	det := NewMultiDetector(img)
	_, e := det.DetectMulti(hints)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("DetectMulti must be NotFoundException: %T", e)
	}

	img, _ = model.ParseStringToBitMatrix(multiFinderQrStr, "##", "  ")
	det = NewMultiDetector(img)
	points := make([]model.ResultPoint, 0)
	hints[model.DecodeHintNeedResultPointCallback] = model.ResultPointCallback(
		func(p model.ResultPoint) {
			points = append(points, p)
		})
	results, e := det.DetectMulti(hints)
	if e != nil {
		t.Fatalf("DetectMulti returns error: %v", e)
	}

	testsPoints := []struct{ tlx, tly, blx, bly, trx, try float64 }{
		{3.5, 3.5, 3.5, 17.5, 17.5, 3.5},
		{28.5, 3.5, 28.5, 17.5, 42.5, 3.5},
		{28.5, 3.5, 28.5, 17.5, 42.5, 3.5},
		{28.5, 28.5, 28.5, 42.5, 42.5, 28.5},
	}
FORTESTPOINTS:
	for _, test := range testsPoints {
		for _, r := range results {
			ps := r.GetPoints()
			bl, tl, tr := ps[0], ps[1], ps[2]

			if bl.GetX() == test.blx && bl.GetY() == test.bly &&
				tl.GetX() == test.tlx && tl.GetY() == test.tly &&
				tr.GetX() == test.trx && tr.GetY() == test.try {
				continue FORTESTPOINTS
			}
		}

		t.Fatalf("result must contain: {(%v,%v), (%v,%v), (%v,%v)}",
			test.tlx, test.tly, test.blx, test.bly, test.trx, test.try)
	}

	testCallbacks := []struct{ x, y float64 }{
		{3.5, 3.5}, {3.5, 17.5}, {17.5, 3.5},
		{28.5, 3.5}, {28.5, 17.5}, {42.5, 3.5},
		{3.5, 28.5}, {3.5, 42.5}, {17.5, 28.5},
		{28.5, 28.5}, {28.5, 42.5}, {42.5, 28.5},
	}
FORTESTCALLBACKS:
	for _, test := range testCallbacks {
		for _, p := range points {
			if p.GetX() == test.x && p.GetY() == test.y {
				continue FORTESTCALLBACKS
			}
		}
		t.Fatalf("callbacked points must contain %v", test)
	}
}

var multiFinderQrStr = "" +
	"##############      ##  ##  ##############        ##############      ##  ##  ##############\n" +
	"##          ##          ##  ##          ##        ##          ##          ##  ##          ##\n" +
	"##  ######  ##  ##  ##      ##  ######  ##        ##  ######  ##  ##  ##      ##  ######  ##\n" +
	"##  ######  ##          ##  ##  ######  ##        ##  ######  ##          ##  ##  ######  ##\n" +
	"##  ######  ##    ##  ####  ##  ######  ##        ##  ######  ##    ##  ####  ##  ######  ##\n" +
	"##          ##    ######    ##          ##        ##          ##    ######    ##          ##\n" +
	"##############  ##  ##  ##  ##############        ##############  ##  ##  ##  ##############\n" +
	"                ##  ##                                            ##  ##                    \n" +
	"######  ##########  ##  ######      ##            ######  ##########  ##  ######      ##    \n" +
	"  ##  ##        ########  ##  ##      ####          ##  ##        ########  ##  ##      ####\n" +
	"##    ####  ##  ########  ######  ########        ##    ####  ##  ########  ######  ########\n" +
	"    ####  ##  ####    ######  ####    ##              ####  ##  ####    ######  ####    ##  \n" +
	"        ##  ##    ##  ##  ######                          ##  ##    ##  ##  ######          \n" +
	"                ##  ##      ####    ######                        ##  ##      ####    ######\n" +
	"##############  ##  ##  ##      ##  ######        ##############  ##  ##  ##      ##  ######\n" +
	"##          ##  ######      ######    ####        ##          ##  ######      ######    ####\n" +
	"##  ######  ##  ####    ##  ##        ####        ##  ######  ##  ####    ##  ##        ####\n" +
	"##  ######  ##    ######  ##  ##    ####          ##  ######  ##    ######  ##  ##    ####  \n" +
	"##  ######  ##  ########  ####  ##  ##  ##        ##  ######  ##  ########  ####  ##  ##  ##\n" +
	"##          ##  ##  ########    ##    ##          ##          ##  ##  ########    ##    ##  \n" +
	"##############  ########  ######      ####        ##############  ########  ######      ####\n" +
	"                                                                                            \n" +
	"                                                                                            \n" +
	"                                                                                            \n" +
	"                                                                                            \n" +
	"##############      ##  ##  ##############        ##############      ##  ##  ##############\n" +
	"##          ##          ##  ##          ##        ##          ##          ##  ##          ##\n" +
	"##  ######  ##  ##  ##      ##  ######  ##        ##  ######  ##  ##  ##      ##  ######  ##\n" +
	"##  ######  ##          ##  ##  ######  ##        ##  ######  ##          ##  ##  ######  ##\n" +
	"##  ######  ##    ##  ####  ##  ######  ##        ##  ######  ##    ##  ####  ##  ######  ##\n" +
	"##          ##    ######    ##          ##        ##          ##    ######    ##          ##\n" +
	"##############  ##  ##  ##  ##############        ##############  ##  ##  ##  ##############\n" +
	"                ##  ##                                            ##  ##                    \n" +
	"######  ##########  ##  ######      ##            ######  ##########  ##  ######      ##    \n" +
	"  ##  ##        ########  ##  ##      ####          ##  ##        ########  ##  ##      ####\n" +
	"##    ####  ##  ########  ######  ########        ##    ####  ##  ########  ######  ########\n" +
	"    ####  ##  ####    ######  ####    ##              ####  ##  ####    ######  ####    ##  \n" +
	"        ##  ##    ##  ##  ######                          ##  ##    ##  ##  ######          \n" +
	"                ##  ##      ####    ######                        ##  ##      ####    ######\n" +
	"##############  ##  ##  ##      ##  ######        ##############  ##  ##  ##      ##  ######\n" +
	"##          ##  ######      ######    ####        ##          ##  ######      ######    ####\n" +
	"##  ######  ##  ####    ##  ##        ####        ##  ######  ##  ####    ##  ##        ####\n" +
	"##  ######  ##    ######  ##  ##    ####          ##  ######  ##    ######  ##  ##    ####  \n" +
	"##  ######  ##  ########  ####  ##  ##  ##        ##  ######  ##  ########  ####  ##  ##  ##\n" +
	"##          ##  ##  ########    ##    ##          ##          ##  ##  ########    ##    ##  \n" +
	"##############  ########  ######      ####        ##############  ########  ######      ####\n"

func TestModuleSizeComparator(t *testing.T) {
	patterns := []*FinderPattern{NewFinderPattern1(1, 1, 5), NewFinderPattern1(1, 1, 3), NewFinderPattern1(1, 1, 1), NewFinderPattern1(1, 1, 4), NewFinderPattern1(1, 1, 2)}
	sort.Slice(patterns, ModuleSizeComparator(patterns))

	expects := []float64{5, 4, 3, 2, 1}
	for i := 0; i < 5; i++ {
		if ems := patterns[i].GetEstimatedModuleSize(); ems != expects[i] {
			t.Fatalf("patterns[%v].GetEstimatedModuleSize = %v, expected %v", i, ems, expects[i])
		}
	}
}

func injectPossibleCenters(finder *MultiFinderPatternFinder, patterns []*FinderPattern) {
	v := reflect.ValueOf(finder).Elem().FieldByName("possibleCenters")
	p := (*[]*FinderPattern)(unsafe.Pointer(v.UnsafeAddr()))
	*p = patterns
}

func compResultPoint(p model.ResultPoint, x, y float64) bool {
	return p.GetX() == x && p.GetY() == y
}

func TestMultiFinderPatternFinder_selectMultipleBestPatterns(t *testing.T) {

	finder := &MultiFinderPatternFinder{&FinderPatternFinder{}}
	injectPossibleCenters(finder, []*FinderPattern{NewFinderPattern1(0, 0, 1), NewFinderPattern1(0, 0, 2)})

	_, e := finder.selectMultipleBestPatterns()
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("selectMultipleBestPatterns must be NotFoundException, %T", e)
	}

	ptns := []*FinderPattern{NewFinderPattern1(10, 10, 10), NewFinderPattern1(50, 50, 11), NewFinderPattern1(10, 50, 12)}
	injectPossibleCenters(finder, ptns)

	r, e := finder.selectMultipleBestPatterns()
	if e != nil {
		t.Fatalf("selectMultipleBestPatterns returns error: %v", e)
	}
	if !reflect.DeepEqual(r, [][]*FinderPattern{ptns}) {
		t.Fatalf("bestPatterns = %v, expect %v", r, ptns)
	}

	injectPossibleCenters(finder, []*FinderPattern{NewFinderPattern1(100, 100, 5.59), NewFinderPattern1(100, 200, 5.58), NewFinderPattern1(200, 100, 15.57), NewFinderPattern1(200, 200, 15.56)})
	_, e = finder.selectMultipleBestPatterns()
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("selectMultipleBestPatterns must be NotFoundException, %T", e)
	}

	injectPossibleCenters(finder, []*FinderPattern{NewFinderPattern1(100, 100, 5.59), NewFinderPattern1(100, 130, 5.58), NewFinderPattern1(130, 100, 5.57), NewFinderPattern1(100, 200, 5.56), NewFinderPattern1(197, 75, 5.55), NewFinderPattern1(200, 100, 5.54), NewFinderPattern1(170, 10, 5.53)})

	r, e = finder.selectMultipleBestPatterns()
	if e != nil {
		t.Fatalf("selectMultipleBestPatterns returns error: %v", e)
	}
	if len(r) != 2 {
		t.Fatalf("patterns length = %v, expect 2", len(r))
	}
	bl1, tl1, tr1 := model.OrderBestPatterns(r[0][0], r[0][1], r[0][2])
	bl2, tl2, tr2 := model.OrderBestPatterns(r[1][0], r[1][1], r[1][2])
	if tl1.GetX() == 197 {
		bl1, tl1, tr1, bl2, tl2, tr2 = bl2, tl2, tr2, bl1, tl1, tr1
	}
	if p := bl1; !compResultPoint(p, 100, 200) {
		t.Fatalf("result[0] BottomLeft = (%v,%v), expect (100,200)", p.GetX(), p.GetY())
	}
	if p := tl1; !compResultPoint(p, 100, 100) {
		t.Fatalf("result[0] BottomLeft = (%v,%v), expect (100,100)", p.GetX(), p.GetY())
	}
	if p := tr1; !compResultPoint(p, 200, 100) {
		t.Fatalf("result[0] BottomLeft = (%v,%v), expect (200,100)", p.GetX(), p.GetY())
	}
	if p := bl2; !compResultPoint(p, 170, 10) {
		t.Fatalf("result[0] BottomLeft = (%v,%v), expect (170,10)", p.GetX(), p.GetY())
	}
	if p := tl2; !compResultPoint(p, 197, 75) {
		t.Fatalf("result[0] BottomLeft = (%v,%v), expect (197,75)", p.GetX(), p.GetY())
	}
	if p := tr2; !compResultPoint(p, 130, 100) {
		t.Fatalf("result[0] BottomLeft = (%v,%v), expect (130,100)", p.GetX(), p.GetY())
	}
}

func TestMultiFinderPatternFinder_FindMulti(t *testing.T) {
	img, _ := model.NewBitMatrix(100, 100)
	finder := NewMultiFinderPatternFinder(img, nil)
	_, e := finder.FindMulti(nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("FindMulti must be NotFoundException, %T", e)
	}

	img, _ = model.ParseStringToBitMatrix(multiFinderQrStr, "##", "  ")

	finder = NewMultiFinderPatternFinder(img, nil)

	hint := make(model.DecodeHints)
	hint[model.DecodeHintTryHarder] = true

	r, e := finder.FindMulti(hint)
	if e != nil {
		t.Fatalf("FindMulti returns error: %v", e)
	}

	testsPoints := []struct{ tlx, tly, blx, bly, trx, try float64 }{
		{3.5, 3.5, 3.5, 17.5, 17.5, 3.5},
		{28.5, 3.5, 28.5, 17.5, 42.5, 3.5},
		{28.5, 3.5, 28.5, 17.5, 42.5, 3.5},
		{28.5, 28.5, 28.5, 42.5, 42.5, 28.5},
	}
FORTESTPOINTS:
	for _, test := range testsPoints {
		for _, p := range r {
			if compResultPoint(p.GetTopLeft(), test.tlx, test.tly) &&
				compResultPoint(p.GetBottomLeft(), test.blx, test.bly) &&
				compResultPoint(p.GetTopRight(), test.trx, test.try) {
				continue FORTESTPOINTS
			}
		}
		t.Fatalf("result must contain: {(%v,%v), (%v,%v), (%v,%v)}",
			test.tlx, test.tly, test.blx, test.bly, test.trx, test.try)
	}
}

func TestQRCodeWriter_renderResult(t *testing.T) {
	code := NewCode()

	_, e := renderResult(code, 10, 10, 5)
	if e == nil {
		t.Fatalf("renderResult must be error")
	}

	code, _ = Encode("test", ECLevelM, nil)

	_, e = renderResult(code, 0, 1, -11)
	if e == nil {
		t.Fatalf("renderResult must be error")
	}

	matrix, e := renderResult(code, 60, 64, 4)
	if e != nil {
		t.Fatalf("renderResult returns error, %v", e)
	}
	if w, h := matrix.GetWidth(), matrix.GetHeight(); w != 60 || h != 64 {
		t.Fatalf("renderResult matrix size = %vx%v, expect 60x64", w, h)
	}
	expect := "" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                  X X X X X X X X X X X X X X             X X             X X X X X X X X X X X X X X                   \n" +
		"                  X X X X X X X X X X X X X X             X X             X X X X X X X X X X X X X X                   \n" +
		"                  X X                     X X     X X     X X     X X     X X                     X X                   \n" +
		"                  X X                     X X     X X     X X     X X     X X                     X X                   \n" +
		"                  X X     X X X X X X     X X                 X X         X X     X X X X X X     X X                   \n" +
		"                  X X     X X X X X X     X X                 X X         X X     X X X X X X     X X                   \n" +
		"                  X X     X X X X X X     X X         X X X X             X X     X X X X X X     X X                   \n" +
		"                  X X     X X X X X X     X X         X X X X             X X     X X X X X X     X X                   \n" +
		"                  X X     X X X X X X     X X     X X X X     X X X X     X X     X X X X X X     X X                   \n" +
		"                  X X     X X X X X X     X X     X X X X     X X X X     X X     X X X X X X     X X                   \n" +
		"                  X X                     X X         X X     X X         X X                     X X                   \n" +
		"                  X X                     X X         X X     X X         X X                     X X                   \n" +
		"                  X X X X X X X X X X X X X X     X X     X X     X X     X X X X X X X X X X X X X X                   \n" +
		"                  X X X X X X X X X X X X X X     X X     X X     X X     X X X X X X X X X X X X X X                   \n" +
		"                                                      X X X X                                                           \n" +
		"                                                      X X X X                                                           \n" +
		"                  X X     X X     X X     X X             X X     X X             X X         X X                       \n" +
		"                  X X     X X     X X     X X             X X     X X             X X         X X                       \n" +
		"                          X X X X X X X X     X X         X X X X     X X     X X             X X X X                   \n" +
		"                          X X X X X X X X     X X         X X X X     X X     X X             X X X X                   \n" +
		"                  X X     X X             X X X X X X X X X X X X     X X X X X X     X X X X X X X X                   \n" +
		"                  X X     X X             X X X X X X X X X X X X     X X X X X X     X X X X X X X X                   \n" +
		"                              X X X X X X         X X X X X X X X X X X X     X X X X         X X                       \n" +
		"                              X X X X X X         X X X X X X X X X X X X     X X X X         X X                       \n" +
		"                  X X     X X     X X     X X         X X X X X X     X X X X X X     X X     X X X X                   \n" +
		"                  X X     X X     X X     X X         X X X X X X     X X X X X X     X X     X X X X                   \n" +
		"                                                  X X                     X X         X X         X X                   \n" +
		"                                                  X X                     X X         X X         X X                   \n" +
		"                  X X X X X X X X X X X X X X         X X         X X             X X X X     X X X X                   \n" +
		"                  X X X X X X X X X X X X X X         X X         X X             X X X X     X X X X                   \n" +
		"                  X X                     X X             X X             X X                 X X                       \n" +
		"                  X X                     X X             X X             X X                 X X                       \n" +
		"                  X X     X X X X X X     X X     X X X X X X     X X     X X     X X X X     X X X X                   \n" +
		"                  X X     X X X X X X     X X     X X X X X X     X X     X X     X X X X     X X X X                   \n" +
		"                  X X     X X X X X X     X X             X X X X     X X     X X             X X                       \n" +
		"                  X X     X X X X X X     X X             X X X X     X X     X X             X X                       \n" +
		"                  X X     X X X X X X     X X     X X X X X X X X     X X X X X X         X X     X X                   \n" +
		"                  X X     X X X X X X     X X     X X X X X X X X     X X X X X X         X X     X X                   \n" +
		"                  X X                     X X             X X X X X X X X     X X X X X X     X X                       \n" +
		"                  X X                     X X             X X X X X X X X     X X X X X X     X X                       \n" +
		"                  X X X X X X X X X X X X X X     X X X X X X X X     X X X X X X         X X X X X X                   \n" +
		"                  X X X X X X X X X X X X X X     X X X X X X X X     X X X X X X         X X X X X X                   \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n" +
		"                                                                                                                        \n"
	if r := matrix.String(); r != expect {
		t.Fatalf("renderResult matrix:\n%v\nexpect:\n%v", r, expect)
	}
}

func TestQRCodeWriter_EncodeFailed(t *testing.T) {
	writer := NewWriter()
	var e error

	_, e = writer.EncodeWithoutHint("", model.FormatQRCode, 30, 30)
	if e == nil {
		t.Fatalf("Encode must be Error")
	}

	_, e = writer.EncodeWithoutHint("test", model.FormatAztec, 30, 30)
	if e == nil {
		t.Fatalf("Encode must be Error")
	}

	_, e = writer.EncodeWithoutHint("test", model.FormatQRCode, 30, -1)
	if e == nil {
		t.Fatalf("Encode must be Error")
	}

	hints := model.EncodeHints{model.EncodeHintCharacterSet: "ISO-8859-1"}
	_, e = writer.Encode("エラー", model.FormatQRCode, 30, 4, hints)
	if e == nil {
		t.Fatalf("Encode must be Error")
	}
}

func parseMatrix(matrix *model.BitMatrix) (*Version, *FormatInformation, error) {
	detected, e := NewDetector(matrix).Detect(nil)
	if e != nil {
		return nil, nil, e
	}
	parser, e := NewBitMatrixParser(detected.GetBits())
	if e != nil {
		return nil, nil, e
	}
	version, e := parser.ReadVersion()
	if e != nil {
		return nil, nil, e
	}
	format, e := parser.ReadFormatInformation()
	if e != nil {
		return nil, nil, e
	}

	return version, format, nil
}

func TestQRCodeWriter_EncodeWithECLevelHint(t *testing.T) {
	writer := NewWriter()
	formatQR := model.FormatQRCode
	var e error
	var matrix *model.BitMatrix

	hints := make(model.EncodeHints)

	hints[model.EncodeHintErrorCorrection] = 1
	_, e = writer.Encode("test", formatQR, 30, 2, hints)
	if e == nil {
		t.Fatalf("Encode must be Error")
	}

	hints[model.EncodeHintErrorCorrection] = "A"
	_, e = writer.Encode("test", formatQR, 30, 2, hints)
	if e == nil {
		t.Fatalf("Encode must be Error")
	}

	hints[model.EncodeHintErrorCorrection] = ECLevelM
	matrix, e = writer.Encode("test", formatQR, 30, 2, hints)
	if e != nil {
		t.Fatalf("Encode returns error, %v", e)
	}
	_, format, e := parseMatrix(matrix)
	if e != nil {
		t.Fatalf("Encode result cannot parse, %v", e)
	}
	if r := format.GetErrorCorrectionLevel(); r != ECLevelM {
		t.Fatalf("Encoder result ECLevel = %v, expect M\n", r)
	}

	hints[model.EncodeHintErrorCorrection] = "Q"
	matrix, e = writer.Encode("test", formatQR, 30, 2, hints)
	if e != nil {
		t.Fatalf("Encode returns error, %v", e)
	}
	_, format, e = parseMatrix(matrix)
	if e != nil {
		t.Fatalf("Encode result cannot parse, %v", e)
	}
	if r := format.GetErrorCorrectionLevel(); r != ECLevelQ {
		t.Fatalf("Encoder result ECLevel = %v, expect Q\n", r)
	}
}

func TestQRCodeWriter_EncodeWithMarginHint(t *testing.T) {
	writer := NewWriter()
	formatQR := model.FormatQRCode
	var e error
	var matrix *model.BitMatrix

	hints := make(model.EncodeHints)

	hints[model.EncodeHintMargin] = nil
	_, e = writer.Encode("test", formatQR, 10, 10, hints)
	if e == nil {
		t.Fatalf("Encode must be Error")
	}

	hints[model.EncodeHintMargin] = "a"
	_, e = writer.Encode("test", formatQR, 10, 10, hints)
	if e == nil {
		t.Fatalf("Encode must be Error")
	}

	hints[model.EncodeHintMargin] = 10
	matrix, e = writer.Encode("test", formatQR, 10, 60, hints)
	if e != nil {
		t.Fatalf("Encode returns error, %v", e)
	}
	version, _, e := parseMatrix(matrix)
	if e != nil {
		t.Fatalf("Encode result cannot parse, %v", e)
	}
	expect := version.GetDimensionForVersion() + 10*2
	if w, h := matrix.GetWidth(), matrix.GetHeight(); w != expect || h != 60 {
		t.Fatalf("Encode result size = %vx%v, expect %vx%v", w, h, expect, 60)
	}

	hints[model.EncodeHintMargin] = "20"
	matrix, e = writer.Encode("test", formatQR, 10, 60, hints)
	if e != nil {
		t.Fatalf("Encode returns error, %v", e)
	}
	version, _, e = parseMatrix(matrix)
	if e != nil {
		t.Fatalf("Encode result cannot parse, %v", e)
	}
	expect = version.GetDimensionForVersion() + 20*2
	if w, h := matrix.GetWidth(), matrix.GetHeight(); w != expect || h != expect {
		t.Fatalf("Encode result size = %vx%v, expect %vx%v", w, h, expect, expect)
	}
}

func TestEncoder_escapeGS1Alphanumeric(t *testing.T) {
	tests := []struct{ in, wants string }{
		{"", ""},
		{"ABC123", "ABC123"},
		{"ABC%DEF", "ABC%%DEF"},
		{"100%", "100%%"},
		{"%%", "%%%%"},
		{"A%B\x1dC", "A%%B%C"},
		{"\x1d\x1d", "%%"},
	}
	for _, test := range tests {
		if r := escapeGS1Alphanumeric(test.in); r != test.wants {
			t.Fatalf("escapeGS1Alphanumeric(%q) = %q, expect %q", test.in, r, test.wants)
		}
	}
}

func TestEncoder_chooseModeGS1(t *testing.T) {
	content := "01049123451234591597033130128\x1d10ABC123"
	if m := chooseMode(content, nil, false); m != ModeByte {
		t.Fatalf("chooseMode(%q, nil, false) = %v mode, expect %v mode", content, m, ModeByte)
	}
	if m := chooseMode(content, nil, true); m != ModeAlphanumeric {
		t.Fatalf("chooseMode(%q, nil, true) = %v mode, expect %v mode", content, m, ModeAlphanumeric)
	}
	content = "12345\x1d"
	if m := chooseMode(content, nil, true); m != ModeAlphanumeric {
		t.Fatalf("chooseMode(%q, nil, true) = %v mode, expect %v mode", content, m, ModeAlphanumeric)
	}
	content = "abc\x1d"
	if m := chooseMode(content, nil, true); m != ModeByte {
		t.Fatalf("chooseMode(%q, nil, true) = %v mode, expect %v mode", content, m, ModeByte)
	}
}

func TestEncoder_encodeGS1Alphanumeric(t *testing.T) {
	gs1 := model.EncodeHints{model.EncodeHintGS1Format: true}
	for _, content := range []string{
		"ABC%DEF",
		"100%",
		"%%",
		"AB%",
		"%A",
		"A%B\x1dC",
		"01049123451234591597033130128\x1d10ABC123",
	} {
		qr, e := Encode(content, ECLevelM, gs1)
		if e != nil {
			t.Fatalf("Encode(%q) returns error, %v", content, e)
		}
		if r := qr.GetMode(); r != ModeAlphanumeric {
			t.Fatalf("Encode(%q) mode = %v, expect %v", content, r, ModeAlphanumeric)
		}
		testDecode(t, qr, content)
	}

	// Byte mode carries '%' and GS verbatim: no escaping needed or applied.
	qr, e := Encode("abc%def\x1d", ECLevelM, gs1)
	if e != nil {
		t.Fatalf("Encode returns error, %v", e)
	}
	if r := qr.GetMode(); r != ModeByte {
		t.Fatalf("mode = %v, expect %v", r, ModeByte)
	}
	testDecode(t, qr, "abc%def\x1d")

	// Without GS1, '%' is an ordinary Alphanumeric character.
	qr, e = Encode("ABC%DEF", ECLevelM, nil)
	if e != nil {
		t.Fatalf("Encode returns error, %v", e)
	}
	if r := qr.GetMode(); r != ModeAlphanumeric {
		t.Fatalf("mode = %v, expect %v", r, ModeAlphanumeric)
	}
	testDecode(t, qr, "ABC%DEF")
}

var (
	_ model.ResultPoint = (*FinderPattern)(nil)
	_ model.ResultPoint = (*AlignmentPattern)(nil)
)

func TestFinderPattern_CombineEstimateInPlace(t *testing.T) {
	f := NewFinderPattern(10, 20, 4, 3)
	f2 := f.CombineEstimate(5, 8, 2)
	if f2 != f {
		t.Fatalf("CombineEstimate must return its receiver")
	}
	if f.GetX() != 9.5 || f.GetY() != 16.25 || f.GetEstimatedModuleSize() != 3.5 || f.GetCount() != 4 {
		t.Fatalf("combined pattern = (%v,%v,%v,%v), expect (9.5,16.25,3.5,4)",
			f.GetX(), f.GetY(), f.GetEstimatedModuleSize(), f.GetCount())
	}
	if !f.AboutEquals(3.5, 16.25, 9.5) {
		t.Fatalf("AboutEquals must use the combined coordinates")
	}
}

func TestAlignmentPattern_CombineEstimateInPlace(t *testing.T) {
	a := NewAlignmentPattern(10.5, 15.5, 1.0)
	a2 := a.CombineEstimate(12.0, 12.0, 2.5)
	if a2 != a {
		t.Fatalf("CombineEstimate must return its receiver")
	}
	if a.GetX() != 11.25 || a.GetY() != 13.75 || a.estimatedModuleSize != 1.75 {
		t.Fatalf("combined pattern = (%v,%v,%v), expect (11.25,13.75,1.75)", a.GetX(), a.GetY(), a.estimatedModuleSize)
	}
	if !a.AboutEquals(1.75, 13.75, 11.25) {
		t.Fatalf("AboutEquals must use the combined coordinates")
	}
}

func benchBlackMatrix(b *testing.B, file string) *model.BitMatrix {
	b.Helper()
	bmp := testkit.NewBinaryBitmapFromFile(file)
	matrix, e := bmp.GetBlackMatrix()
	if e != nil {
		b.Fatal(e)
	}
	return matrix
}

func BenchmarkDetector_Detect(b *testing.B) {
	for _, file := range []string{"testdata/1.png", "testdata/qrcode-1/13.png", "testdata/qrcode-2.jpg"} {
		b.Run(file, func(b *testing.B) {
			image := benchBlackMatrix(b, file)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, e := NewDetector(image).Detect(nil); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}

func BenchmarkQRCodeReader_Decode(b *testing.B) {
	for _, file := range []string{"testdata/1.png", "testdata/qrcode-1/13.png", "testdata/qrcode-2.jpg"} {
		b.Run(file, func(b *testing.B) {
			bmp := testkit.NewBinaryBitmapFromFile(file)
			reader := NewReader()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, e := reader.Decode(bmp, nil); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}

// findReferencePerPixel is the original per-pixel row scan of Find, kept as an oracle for the
// run-based implementation: both must produce bit-identical patterns in the same order.
func (f *FinderPatternFinder) findReferencePerPixel(hints model.DecodeHints) (*FinderPatternInfo, model.NotFoundException) {
	_, tryHarder := hints[model.DecodeHintTryHarder]
	maxI := f.image.GetHeight()
	maxJ := f.image.GetWidth()

	iSkip := (3 * maxI) / (4 * finderPatternFinderMaxModules)
	if iSkip < finderPatternFinderMinSkip || tryHarder {
		iSkip = finderPatternFinderMinSkip
	}

	done := false
	stateCount := make([]int, 5)
	for i := iSkip - 1; i < maxI && !done; i += iSkip {
		doClearCounts(stateCount)
		currentState := 0
		for j := 0; j < maxJ; j++ {
			if f.image.Get(j, i) {
				if (currentState & 1) == 1 {
					currentState++
				}
				stateCount[currentState]++
			} else {
				if (currentState & 1) == 0 {
					if currentState == 4 {
						if foundPatternCross(stateCount) {
							confirmed := f.HandlePossibleCenter(stateCount, i, j)
							if confirmed {
								iSkip = 2
								if f.hasSkipped {
									done = f.HaveMultiplyConfirmedCenters()
								} else {
									rowSkip := f.FindRowSkip()
									if rowSkip > stateCount[2] {
										i += rowSkip - stateCount[2] - iSkip
										j = maxJ - 1
									}
								}
							} else {
								doShiftCounts2(stateCount)
								currentState = 3
								continue
							}
							currentState = 0
							doClearCounts(stateCount)
						} else {
							doShiftCounts2(stateCount)
							currentState = 3
						}
					} else {
						currentState++
						stateCount[currentState]++
					}
				} else {
					stateCount[currentState]++
				}
			}
		}
		if foundPatternCross(stateCount) {
			confirmed := f.HandlePossibleCenter(stateCount, i, maxJ)
			if confirmed {
				iSkip = stateCount[0]
				if f.hasSkipped {
					done = f.HaveMultiplyConfirmedCenters()
				}
			}
		}
	}

	fps, e := f.SelectBestPatterns()
	if e != nil {
		return nil, e
	}

	bl, tl, tr := model.OrderBestPatterns(fps[0], fps[1], fps[2])
	return NewFinderPatternInfo(bl.(*FinderPattern), tl.(*FinderPattern), tr.(*FinderPattern)), nil
}

func sameFinderPattern(a, b *FinderPattern) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.GetX() == b.GetX() && a.GetY() == b.GetY() &&
		math.Float64bits(a.estimatedModuleSize) == math.Float64bits(b.estimatedModuleSize) && a.count == b.count
}

func checkFindMatchesReference(t *testing.T, image *model.BitMatrix, hints model.DecodeHints, label string) {
	t.Helper()
	reference := NewFinderPatternFinder(image, nil)
	want, wantErr := reference.findReferencePerPixel(hints)
	finder := NewFinderPatternFinder(image, nil)
	got, gotErr := finder.Find(hints)
	if (wantErr == nil) != (gotErr == nil) {
		t.Fatalf("%s: Find error = %v, reference error = %v", label, gotErr, wantErr)
	}
	if len(finder.possibleCenters) != len(reference.possibleCenters) {
		t.Fatalf("%s: possibleCenters count = %d, reference = %d", label, len(finder.possibleCenters), len(reference.possibleCenters))
	}
	for k := range reference.possibleCenters {
		if !sameFinderPattern(finder.possibleCenters[k], reference.possibleCenters[k]) {
			t.Fatalf("%s: possibleCenters[%d] = %v, reference = %v", label, k, finder.possibleCenters[k], reference.possibleCenters[k])
		}
	}
	if want != nil {
		if !sameFinderPattern(got.bottomLeft, want.bottomLeft) ||
			!sameFinderPattern(got.topLeft, want.topLeft) ||
			!sameFinderPattern(got.topRight, want.topRight) {
			t.Fatalf("%s: FinderPatternInfo differs from reference", label)
		}
	}
}

func TestFinderPatternFinder_FindMatchesPerPixelReference(t *testing.T) {
	tryHarder := model.DecodeHints{model.DecodeHintTryHarder: true}
	check := func(image *model.BitMatrix, label string) {
		t.Helper()
		checkFindMatchesReference(t, image, nil, label)
		checkFindMatchesReference(t, image, tryHarder, label+" (TRY_HARDER)")
	}

	for _, file := range []string{
		"testdata/1.png", "testdata/qrcode-1.jpg", "testdata/qrcode-2.jpg", "testdata/qrcode-1/13.png",
		"testdata/qrcode-6/15.png", "testdata/version1_mirrored.png",
	} {
		bmp := testkit.NewBinaryBitmapFromFile(file)
		image, e := bmp.GetBlackMatrix()
		if e != nil {
			t.Fatal(e)
		}
		check(image, file)
	}

	image, _ := model.ParseStringToBitMatrix(qrstr, "##", "  ")
	check(image, "qrstr")
	image, _ = model.NewBitMatrix(45, 45)
	makePattern(image, 13, 13, 1)
	makePattern(image, 35, 13, 1)
	makePattern(image, 13, 35, 1)
	makeAlignPattern(image, 32, 32)
	check(image, "synthetic 45x45")
	image, _ = model.NewBitMatrix(120, 120)
	makePattern3(image, 20, 20)
	makePattern3(image, 96, 21)
	makePattern3(image, 22, 97)
	makeAlignPattern3(image, 89, 88)
	check(image, "synthetic 120x120")

	rng := rand.New(rand.NewSource(20241221))
	for n := 0; n < 1500; n++ {
		w, h := 1+rng.Intn(140), 1+rng.Intn(140)
		image, _ = model.NewBitMatrix(w, h)
		switch rng.Intn(4) {
		case 0:
			for k := rng.Intn(w*h/4 + 1); k > 0; k-- {
				image.Set(rng.Intn(w), rng.Intn(h))
			}
		case 1:
			for y := 0; y < h; y++ {
				for x := 0; x < w; {
					run := 1 + rng.Intn(9)
					if rng.Intn(2) == 0 {
						for k := 0; k < run && x < w; k++ {
							image.Set(x, y)
							x++
						}
					} else {
						x += run
					}
				}
			}
		case 2:
			ms := 1 + rng.Intn(4)
			for k := rng.Intn(4); k >= 0; k-- {
				x, y, size := rng.Intn(w), rng.Intn(h), 7*ms
				if x+size >= w || y+size >= h {
					continue
				}
				image.SetRegion(x, y, size, size)
				for yy := y + ms; yy < y+size-ms; yy++ {
					for xx := x + ms; xx < x+size-ms; xx++ {
						image.Unset(xx, yy)
					}
				}
				image.SetRegion(x+2*ms, y+2*ms, 3*ms, 3*ms)
			}
		default:
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					if rng.Intn(3) == 0 {
						image.Set(x, y)
					}
				}
			}
		}
		check(image, fmt.Sprintf("random image #%d %dx%d", n, w, h))
	}
}
