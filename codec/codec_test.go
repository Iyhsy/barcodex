package codec

import (
	"fmt"
	"github.com/Iyhsy/barcodex/model"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/ianaindex"
	"golang.org/x/text/encoding/unicode"
	errors "golang.org/x/xerrors"
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

const (
	DECODER_TEST_ITERATIONS = 10
)

func TestBitSource(t *testing.T) {
	b := NewBitSource([]byte{0xde, 0xad, 0xbe, 0xaf})

	if _, e := b.ReadBits(0); e == nil {
		t.Fatalf("ReadBits(0) must be error")
	}
	if _, e := b.ReadBits(33); e == nil {
		t.Fatalf("ReadBits(33) must be error")
	}

	r, e := b.ReadBits(4)
	if e != nil {
		t.Fatalf("ReadBits(4) returns error, %v", e)
	}
	if r != 0xd {
		t.Fatalf("ReadBits(4) returns 0x%02x, expect 0x0d", r)
	}
	if r := b.GetBitOffset(); r != 4 {
		t.Fatalf("GetBitOffset = %v, expect 4", r)
	}

	r, e = b.ReadBits(16)
	if e != nil {
		t.Fatalf("ReadBits(16) returns error, %v", e)
	}
	if r != 0xeadb {
		t.Fatalf("ReadBits(16) returns 0x%04x, expect 0xeadb", r)
	}
	if r := b.GetBitOffset(); r != 4 {
		t.Fatalf("GetBitOffset = %v, expect 4", r)
	}
	if r := b.GetByteOffset(); r != 2 {
		t.Fatalf("GetByteOffset = %v, expect 2", r)
	}

	r, e = b.ReadBits(3)
	if e != nil {
		t.Fatalf("ReadBits(3) returns error, %v", e)
	}
	if r != 7 {
		t.Fatalf("ReadBits(3) returns 0x%02x, expect 0x07", r)
	}
	if r := b.GetBitOffset(); r != 7 {
		t.Fatalf("GetBitOffset = %v, expect 7", r)
	}
	if r := b.GetByteOffset(); r != 2 {
		t.Fatalf("GetByteOffset = %v, expect 3", r)
	}
	if r := b.Available(); r != 9 {
		t.Fatalf("Available = %v, expect 9", r)
	}

	if _, e := b.ReadBits(10); e == nil {
		t.Fatalf("ReadBits(10) must be error")
	}
}

func TestCharacterSetECI(t *testing.T) {
	_, e := GetCharacterSetECIByValue(-1)
	if e == nil {
		t.Fatalf("GetCharacterSetECIByValue(-1) must be error")
	}
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("GetCharacterSetECIByValue(-1) must be FormatException, %T", e)
	}

	_, e = GetCharacterSetECIByValue(900)
	if e == nil {
		t.Fatalf("GetCharacterSetECIByValue(900) must be error")
	}
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("GetCharacterSetECIByValue(900) must be FormatException, %T", e)
	}

	c, e := GetCharacterSetECIByValue(0)
	if e != nil {
		t.Fatalf("GetCharacterSetECIByValue(0) returns error, %v", e)
	}
	if c == nil {
		t.Fatalf("GetCharacterSetECIByValue(0) returns nil without error")
	}
	if r := c.GetValue(); r != 0 {
		t.Fatalf("GetCharacterSetECIByValue(0) value = %v, expect 0", r)
	}

	c, e = GetCharacterSetECIByValue(3)
	if e != nil {
		t.Fatalf("GetCharacterSetECIByValue(3) returns error, %v", e)
	}
	if c == nil {
		t.Fatalf("GetCharacterSetECIByValue(3) returns nil without error")
	}
	if r := c.GetValue(); r != 1 {
		t.Fatalf("GetCharacterSetECIByValue(3) value = %v, expect 1", r)
	}

	c, e = GetCharacterSetECIByValue(899)
	if e == nil {
		t.Fatalf("GetCharacterSetECIByValue(899) must be error")
	}
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("GetCharacterSetECIByValue(899) must be FormatException, %T", e)
	}
	if c != nil {
		t.Fatalf("GetCharacterSetECIByValue(899) must return nil")
	}

	c, ok := GetCharacterSetECIByName("ISO-8859-1")
	if !ok || c == nil {
		t.Fatalf("GetCharacterSetECIByName(ISO-8859-1) returns nil")
	}
	if r := c.GetValue(); r != 1 {
		t.Fatalf("GetCharacterSetECIByValue(ISO-8859-1) value = %v, expect 1", r)
	}

	c, ok = GetCharacterSetECIByName("UTF-16BE")
	if !ok || c == nil {
		t.Fatalf("GetCharacterSetECIByName(UTF-16BE) returns nil")
	}
	if r := c.GetValue(); r != 25 {
		t.Fatalf("GetCharacterSetECIByValue(UTF-16E) value = %v, expect 25", r)
	}

	c, ok = GetCharacterSetECIByName("UnicodeBig")
	if !ok || c == nil {
		t.Fatalf("GetCharacterSetECIByName(UnicodeBig) returns nil")
	}
	if r := c.GetValue(); r != 25 {
		t.Fatalf("GetCharacterSetECIByValue(UnicodeBig) value = %v, expect 25", r)
	}

	c, ok = GetCharacterSetECIByName("UTF-8")
	if !ok || c == nil {
		t.Fatalf("GetCharacterSetECIByName(UTF-8) returns nil")
	}
	if r := c.GetValue(); r != 26 {
		t.Fatalf("GetCharacterSetECIByValue(UTF-8) value = %v, expect 26", r)
	}

	c, ok = GetCharacterSetECIByName("")
	if ok || c != nil {
		t.Fatalf("GetCharacterSetECIByName(\"\") must be nil")
	}

	_, ok = GetCharacterSetECI(nil)
	if ok {
		t.Fatalf("GetCharacterSetECI(nil) must be not ok")
	}

	c, ok = GetCharacterSetECI(unicode.UTF8)
	if !ok || c == nil {
		t.Fatalf("GetCharacterSetECI(UTF8) failed")
	}
	if r := c.GetValue(); r != 26 {
		t.Fatalf("GetCharacterSetECI(UTF-8) value = %v, expect 26", r)
	}
}

func TestCharasetECIName(t *testing.T) {
	if n := ECICp437.Name(); n != "Cp437" {
		t.Fatalf("invalid Cp437 name, %v", n)
	}
	if n := ECIISO88591.Name(); n != "ISO-8859-1" {
		t.Fatalf("invalid ISO-8859-1 name, %v", n)
	}
	if n := ECIISO88592.Name(); n != "ISO-8859-2" {
		t.Fatalf("invalid ISO-8859-2 name, %v", n)
	}
	if n := ECIISO88593.Name(); n != "ISO-8859-3" {
		t.Fatalf("invalid ISO-8859-3 name, %v", n)
	}
	if n := ECIISO88594.Name(); n != "ISO-8859-4" {
		t.Fatalf("invalid ISO-8859-4 name, %v", n)
	}
	if n := ECIISO88595.Name(); n != "ISO-8859-5" {
		t.Fatalf("invalid ISO-8859-5 name, %v", n)
	}

	if n := ECIISO88597.Name(); n != "ISO-8859-7" {
		t.Fatalf("invalid ISO-8859-7 name, %v", n)
	}

	if n := ECIISO88599.Name(); n != "ISO-8859-9" {
		t.Fatalf("invalid ISO-8859-9 name, %v", n)
	}

	if n := ECIISO885913.Name(); n != "ISO-8859-13" {
		t.Fatalf("invalid ISO-8859-13 name, %v", n)
	}

	if n := ECIISO885915.Name(); n != "ISO-8859-15" {
		t.Fatalf("invalid ISO-8859-15 name, %v", n)
	}
	if n := ECIISO885916.Name(); n != "ISO-8859-16" {
		t.Fatalf("invalid ISO-8859-16 name, %v", n)
	}
	if n := ECISJIS.Name(); n != "Shift_JIS" {
		t.Fatalf("invalid Shift_JIS name, %v", n)
	}
	if n := ECICp1250.Name(); n != "windows-1250" {
		t.Fatalf("invalid windows-1250 name, %v", n)
	}
	if n := ECICp1251.Name(); n != "windows-1251" {
		t.Fatalf("invalid windows-1251 name, %v", n)
	}
	if n := ECICp1252.Name(); n != "windows-1252" {
		t.Fatalf("invalid windows-1252 name, %v", n)
	}
	if n := ECICp1256.Name(); n != "windows-1256" {
		t.Fatalf("invalid windows-1256 name, %v", n)
	}
	if n := ECIUnicodeBigUnmarked.Name(); n != "UTF-16BE" {
		t.Fatalf("invalid UTF-16BE name, %v", n)
	}
	if n := ECIUTF8.Name(); n != "UTF-8" {
		t.Fatalf("invalid UTF-8 name, %v", n)
	}
	if n := ECIASCII.Name(); n != "ASCII" {
		t.Fatalf("invalid ASCII name, %v", n)
	}
	if n := ECIBig5.Name(); n != "Big5" {
		t.Fatalf("invalid Big5 name, %v", n)
	}
	if n := ECIGB18030.Name(); n != "GB18030" {
		t.Fatalf("invalid GB18030 name, %v", n)
	}
	if n := ECIEUCKR.Name(); n != "EUC-KR" {
		t.Fatalf("invalid EUC-KR name, %v", n)
	}
}

func TestCharacterSetECI_GetEncoderDecoder(t *testing.T) {
	for _, charsetECI := range valueToECI {
		name := charsetECI.Name()
		enc, e := ianaindex.IANA.Encoding(name)
		if name == "ASCII" {
			continue
		}
		if e != nil {
			t.Fatalf("IANA.Encoding(%s) returns error, %v", name, e)
		}
		if enc.NewEncoder() == nil {
			t.Fatalf("%s encoder is nil", name)
		}
		if enc.NewDecoder() == nil {
			t.Fatalf("%s encoder is nil", name)
		}
	}
}

func TestGessEncodingWithHint(t *testing.T) {
	hints := model.DecodeHints{}

	hints[model.DecodeHintCharacterSet] = unicode.UTF8
	wants := unicode.UTF8
	guessedCharset, err := GuessCharset([]byte{0x21}, hints)
	if err != nil {
		t.Fatalf("GuessCharset error: %v", err)
	}
	if guessedCharset != wants {
		t.Fatalf("guessedCharset is %v, wants %v", guessedCharset, wants)
	}

	hints[model.DecodeHintCharacterSet] = "ASCII"
	wants, _ = ianaindex.IANA.Encoding("US-ASCII")
	guessedCharset, err = GuessCharset([]byte{0x21}, hints)
	if err != nil {
		t.Fatalf("GuessCharset error: %v", err)
	}
	if guessedCharset != wants {
		t.Fatalf("guessedCharset is %v, wants %v", guessedCharset, wants)
	}

	hints[model.DecodeHintCharacterSet] = "ISO-2022-JP"
	guessedName, err := GuessEncoding([]byte{0x21}, hints)
	if err != nil {
		t.Fatalf("GuessCharset error: %v", err)
	}
	if guessedName != "ISO-2022-JP" {
		t.Fatalf("guessedCharset is %v, wants %v", guessedCharset, "ISO-2022-JP")
	}

	hints[model.DecodeHintCharacterSet] = "Dummy"
	guessedName, err = GuessEncoding([]byte{0x21}, hints)
	if err == nil {
		t.Fatalf("GuessEncoding must be error: name=%v", guessedName)
	}
}

func doTest(t testing.TB, bytes []byte, charset encoding.Encoding, encoding string) {
	t.Helper()
	guessedCharset, err := GuessCharset(bytes, nil)
	if err != nil {
		t.Fatalf("GuessCharset error: %v", err)
	}
	guessedName, err := GuessEncoding(bytes, nil)
	if err != nil {
		t.Fatalf("GuessEncoding error: %v", err)
	}
	if guessedCharset != charset {
		t.Fatalf("guessedCharset is %v, expect %v", guessedCharset, charset)
	}
	if guessedName != encoding {
		t.Fatalf("guessedName is %v, expect %v", guessedName, encoding)
	}
}

func TestShortShiftJIS1(t *testing.T) {

	doTest(t, []byte{0x8b, 0xe0, 0x8b, 0x9b}, ShiftJISCharset, "SJIS")
}

func TestShortISO985911(t *testing.T) {

	doTest(t, []byte{0x62, 0xe5, 0x64}, charmap.ISO8859_1, "ISO8859_1")
}

func TestMixedShiftJIS1(t *testing.T) {

	doTest(t, []byte{0x48, 0x65, 0x6c, 0x6c, 0x6f, 0x20, 0x8b, 0xe0, 0x21}, ShiftJISCharset, "SJIS")
}

func TestSJIS(t *testing.T) {

	doTest(t, []byte{0xb6, 0xc0, 0xb6, 0xC5}, ShiftJISCharset, "SJIS")

	doTest(t, []byte{0xe7, 0xae, 0xe7, 0xa7}, ShiftJISCharset, "SJIS")
}

func TestLatin1(t *testing.T) {

	doTest(t, []byte{0x57, 0x65, 0x69, 0xdf}, charmap.ISO8859_1, "ISO8859_1")

	doTest(t, []byte{0x66, 0x72, 0xe6}, charmap.ISO8859_1, "ISO8859_1")
}

func TestUTF8(t *testing.T) {

	doTest(t, []byte{0xF0, 0x9F, 0x8D, 0xA3, 0xC3, 0x97, 0xF0, 0x9F, 0x8D, 0xBA}, unicode.UTF8, "UTF8")
}

func TestUTF16withBOM(t *testing.T) {

	doTest(t, []byte{0xfe, 0xff, 0x8c, 0x03, 0x53, 0x8b, 0x67, 0xdc},
		unicode.UTF16(unicode.BigEndian, unicode.UseBOM), "UTF-16")

	doTest(t, []byte{0xff, 0xfe, 0x03, 0x8c, 0x8b, 0x53, 0xdc, 0x67},
		unicode.UTF16(unicode.LittleEndian, unicode.UseBOM), "UTF-16")
}

func TestUnknown(t *testing.T) {
	guessed, _ := GuessCharset([]byte{0xe1, 0xff, 0xff, 0xf8, 0x81}, nil)
	wants := PlatformDefaultEncoding
	if guessed != wants {
		t.Fatalf("guessedEncoding is %v, expect %v", guessed, wants)
	}
}

func TestGridSampler_GetSetInstance(t *testing.T) {
	original := GetGridSampler()
	defer SetGridSampler(original)
	dummySampler := dummyGridSampler{}

	SetGridSampler(dummySampler)

	if s := GetGridSampler(); s != dummySampler {
		t.Fatalf("sampler is not DummyGridSampler")
	}
}

func TestGridSampler_checkAndNudgePoints(t *testing.T) {
	image, _ := model.NewBitMatrix(10, 10)
	var points []float64
	var e error

	points = []float64{-2, 0}
	e = CheckAndNudgePoints(image, points)
	if e == nil {
		t.Fatalf("return must be error")
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("return must be NotFoundException, %v", reflect.TypeOf(e))
	}

	points = []float64{11, 0}
	e = CheckAndNudgePoints(image, points)
	if e == nil {
		t.Fatalf("return must be error")
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("return must be NotFoundException, %v", reflect.TypeOf(e))
	}

	points = []float64{0, -2}
	e = CheckAndNudgePoints(image, points)
	if e == nil {
		t.Fatalf("return must be error")
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("return must be NotFoundException, %v", reflect.TypeOf(e))
	}

	points = []float64{0, 11}
	e = CheckAndNudgePoints(image, points)
	if e == nil {
		t.Fatalf("return must be error")
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("return must be NotFoundException, %v", reflect.TypeOf(e))
	}

	points = []float64{0, 0, -2, 0}
	e = CheckAndNudgePoints(image, points)
	if e == nil {
		t.Fatalf("return must be error")
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("return must be NotFoundException, %v", reflect.TypeOf(e))
	}

	points = []float64{0, 0, 11, 0}
	e = CheckAndNudgePoints(image, points)
	if e == nil {
		t.Fatalf("return must be error")
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("return must be NotFoundException, %v", reflect.TypeOf(e))
	}

	points = []float64{0, 0, 0, -2}
	e = CheckAndNudgePoints(image, points)
	if e == nil {
		t.Fatalf("return must be error")
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("return must be NotFoundException, %v", reflect.TypeOf(e))
	}

	points = []float64{0, 0, 0, 11}
	e = CheckAndNudgePoints(image, points)
	if e == nil {
		t.Fatalf("return must be error")
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("return must be NotFoundException, %v", reflect.TypeOf(e))
	}

	points = []float64{-1, -1, 10, 10, 0, 0, -1, -1, 10, 10}
	e = CheckAndNudgePoints(image, points)
	if e != nil {
		t.Fatalf("return must not be error")
	}
}

type dummyGridSampler struct{}

func (s dummyGridSampler) SampleGrid(image *model.BitMatrix, dimensionX, dimensionY int,
	p1ToX, p1ToY, p2ToX, p2ToY, p3ToX, p3ToY, p4ToX, p4ToY float64,
	p1FromX, p1FromY, p2FromX, p2FromY, p3FromX, p3FromY, p4FromX, p4FromY float64) (*model.BitMatrix, error) {
	return nil, errors.New("dummy sampler")
}

func (s dummyGridSampler) SampleGridWithTransform(image *model.BitMatrix,
	dimensionX, dimensionY int, transform *PerspectiveTransform) (*model.BitMatrix, error) {
	return nil, errors.New("dummy sampler")
}

func TestDefaultGridSampler_SampleGrid(t *testing.T) {
	var e error
	s := NewDefaultGridSampler()
	image, _ := model.NewBitMatrix(300, 300)

	_, e = s.SampleGrid(image, 0, 10,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0)
	if e == nil {
		t.Fatalf("SampleGrid must be error")
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("error must be NotFoundException, %v", reflect.TypeOf(e))
	}

	_, e = s.SampleGrid(image, 10, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0)
	if e == nil {
		t.Fatalf("SampleGrid must be error")
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("error must be NotFoundException, %v", reflect.TypeOf(e))
	}

	_, e = s.SampleGrid(image, 3, 3,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0)
	if e == nil {
		t.Fatalf("SampleGrid must be error")
	}
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("error must be NotFoundException, %v", reflect.TypeOf(e))
	}

	image.SetRegion(10, 10, 20, 30)
	bits, e := s.SampleGrid(image, 30, 30,
		1, 0, 0, 1, 0, 0, 1, 1,
		1, 0, 0, 1, 0, 0, 1, 1)
	if e != nil {
		t.Fatalf("SampleGrid returns error, %v", e)
	}
	if !bits.Get(25, 25) {
		t.Fatalf("sampling failed: bits[25,25] = false")
	}
}

func TestPerspectiveTransform_QuadrilateralToQuadrilateral(t *testing.T) {
	p := QuadrilateralToQuadrilateral(
		3, 2, 7, 5, 2, 5, 3, 7,
		2, 3, 5, 7, 3, 2, 7, 5)

	expect := PerspectiveTransform{
		-10.500000, -1.000000, 3.500000,
		-18.000000, 4.000000, 1.000000,
		-1.500000, 2.000000, -14.500000,
	}
	if *p != expect {
		t.Fatalf("result is %v, expect %v", *p, expect)
	}
}

func TestPerspectiveTransform_TransformPoints(t *testing.T) {
	p := SquareToQuadrilateral(3, 2, 4, 5, 3, 4, 5, 2)
	points := []float64{1, 2, 5, 2}
	expect := []float64{2.5, 3.5, 3.3, 3.5}
	p.TransformPoints(points)
	if !reflect.DeepEqual(points, expect) {
		t.Fatalf("points is %v, expect %v", points, expect)
	}
}

func TestPerspectiveTransform_TransformPointsXY(t *testing.T) {
	p := SquareToQuadrilateral(3, 2, 4, 5, 3, 4, 5, 2)
	xs := []float64{1, 2, 5, 2}
	ys := []float64{2, 2, 2, 4}
	expectx := []float64{2.500000, 3.000000, 3.300000, 2.600000}
	expecty := []float64{3.500000, 3.500000, 3.500000, 3.200000}
	p.TransformPointsXY(xs, ys)
	if !reflect.DeepEqual(xs, expectx) {
		t.Fatalf("xValues is %v, expect %v", xs, expectx)
	}
	if !reflect.DeepEqual(ys, expecty) {
		t.Fatalf("yValues is %v, expect %v", ys, expecty)
	}
}

func TestPerspectiveTransform_SquareToQuadrilateral(t *testing.T) {
	p := SquareToQuadrilateral(2, 3, 5, 7, 7, 5, 3, 2)
	expect := PerspectiveTransform{
		0.500000, 1.000000, 2.000000,
		0.500000, -1.000000, 3.000000,
		-0.500000, 0.000000, 1.000000,
	}
	if *p != expect {
		t.Fatalf("result is %v, expect %v", *p, expect)
	}

	p = SquareToQuadrilateral(1, 5, 2, 4, 3, 5, 2, 6)
	expect = PerspectiveTransform{
		1.000000, 1.000000, 1.000000,
		-1.000000, 1.000000, 5.000000,
		0.000000, 0.000000, 1.000000,
	}
	if *p != expect {
		t.Fatalf("result is %v, expect %v", *p, expect)
	}
}

func TestPerspectiveTransform_QuadrilateralToSquare(t *testing.T) {
	p := QuadrilateralToSquare(2, 3, 5, 7, 3, 2, 7, 5)
	expect := PerspectiveTransform{
		-1.000000, 2.500000, -5.500000,
		-2.000000, 1.500000, -0.500000,
		-3.500000, 3.500000, 0.000000,
	}
	if *p != expect {
		t.Fatalf("result is %v, expect %v", *p, expect)
	}
}

func testRound(t testing.TB, d float64, e int) {
	t.Helper()
	if r := Round(d); r != e {
		t.Fatalf("Round(%f) = %d, expect %d", d, r, e)
	}
}

func TestMathUtils_Round(t *testing.T) {
	testRound(t, 5.5, 6)
	testRound(t, 10.4, 10)
	testRound(t, -1.5, -2)
	testRound(t, -0.4, 0)
}

func testDistanceFloat(t testing.TB, aX, aY, bX, bY, e float64) {
	t.Helper()
	if r := DistanceFloat(aX, aY, bX, bY); r != e {
		t.Fatalf("Distance(%f, %f, %f, %f) = %f, expect %f", aX, aY, bX, bY, r, e)
	}
}

func TestMathUtils_DistanceFloat(t *testing.T) {

	testDistanceFloat(t, 0, 0, 3, 4, 5)
	testDistanceFloat(t, 1, 0, -2, 4, 5)
	testDistanceFloat(t, 1, 1, -2, -3, 5)
}

func testDistanceInt(t testing.TB, aX, aY, bX, bY int, e float64) {
	t.Helper()
	if r := DistanceInt(aX, aY, bX, bY); r != e {
		t.Fatalf("Distance(%d, %d, %d, %d) = %f, expect %f", aX, aY, bX, bY, r, e)
	}
}

func TestMathUtils_DistanceInt(t *testing.T) {
	testDistanceInt(t, 0, 0, 3, 4, 5)
	testDistanceInt(t, 1, 0, -2, 4, 5)
	testDistanceInt(t, 1, 1, -2, -3, 5)
}

func testSum(t testing.TB, arr []int, e int) {
	t.Helper()
	if r := Sum(arr); r != e {
		t.Fatalf("Sum(%v) = %d, expect %d", arr, r, e)
	}
}

func TestMathUtils_Sum(t *testing.T) {
	testSum(t, []int{}, 0)
	testSum(t, []int{1, 2, 3, 4}, 10)
	testSum(t, []int{1, 2, -3}, 0)
}

func TestNewWhiteRectangleDetector(t *testing.T) {
	img, _ := model.NewBitMatrix(20, 20)

	_, e := NewWhiteRectangleDetector(img, 10, 3, 3)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("NewWhiteRectangleDetector must be NotFoundException, %T", e)
	}

	detector, e := NewWhiteRectangleDetectorFromImage(img)
	if e != nil {
		t.Fatalf("NewWhiteRectangleDetectorFromImage returns error, %v", e)
	}
	if detector.image != img {
		t.Fatalf("image != img, %p, %p", detector.image, img)
	}
	if detector.width != 20 || detector.height != 20 {
		t.Fatalf("width,height = %v,%v, expect 20, 20", detector.width, detector.height)
	}
	if detector.leftInit != 5 || detector.rightInit != 15 || detector.upInit != 5 || detector.downInit != 15 {
		t.Fatalf("init = %v,%v,%v,%v, expect 5,15,5,15",
			detector.leftInit, detector.rightInit, detector.upInit, detector.downInit)
	}
}

func TestWhiterectangledetector_getBlackPointOnSegment(t *testing.T) {
	img, _ := model.NewBitMatrix(20, 20)
	img.Set(10, 10)
	detector, _ := NewWhiteRectangleDetectorFromImage(img)

	p := detector.getBlackPointOnSegment(5, 8, 15, 12)
	if p == nil {
		t.Fatalf("getBlackPointOnSegment returns nil")
	}
	if x, y := p.GetX(), p.GetY(); x != 10 || y != 10 {
		t.Fatalf("getBlackPointOnSegment = %v,%v, expect 10,10", x, y)
	}

	p = detector.getBlackPointOnSegment(5, 8, 15, 10)
	if p != nil {
		t.Fatalf("getBlackPointOnSegment must be nil, %v", p)
	}
}

func TestWhiterectangledetector_centerEdges(t *testing.T) {
	img, _ := model.NewBitMatrix(25, 25)
	decoder, _ := NewWhiteRectangleDetectorFromImage(img)

	t0 := model.NewResultPoint(15, 3)
	z0 := model.NewResultPoint(3, 5)
	x0 := model.NewResultPoint(20, 10)
	y0 := model.NewResultPoint(5, 20)

	edges := decoder.centerEdges(y0, z0, x0, t0)

	if p := edges[0]; p.GetX() != 14 || p.GetY() != 4 {
		t.Fatalf("edges[0] = (%v,%v), expect (14,4)", p.GetX(), p.GetY())
	}
	if p := edges[1]; p.GetX() != 4 || p.GetY() != 6 {
		t.Fatalf("edges[1] = (%v,%v), expect (4,6)", p.GetX(), p.GetY())
	}
	if p := edges[2]; p.GetX() != 19 || p.GetY() != 9 {
		t.Fatalf("edges[2] = (%v,%v), expect (19,9)", p.GetX(), p.GetY())
	}
	if p := edges[3]; p.GetX() != 6 || p.GetY() != 19 {
		t.Fatalf("edges[3] = (%v,%v), expect (6,19)", p.GetX(), p.GetY())
	}

	t0 = model.NewResultPoint(5, 3)
	z0 = model.NewResultPoint(3, 15)
	x0 = model.NewResultPoint(20, 5)
	y0 = model.NewResultPoint(15, 20)

	edges = decoder.centerEdges(y0, z0, x0, t0)

	if p := edges[0]; p.GetX() != 6 || p.GetY() != 4 {
		t.Fatalf("edges[0] = (%v,%v), expect (6,4)", p.GetX(), p.GetY())
	}
	if p := edges[1]; p.GetX() != 4 || p.GetY() != 14 {
		t.Fatalf("edges[1] = (%v,%v), expect (4,14)", p.GetX(), p.GetY())
	}
	if p := edges[2]; p.GetX() != 19 || p.GetY() != 6 {
		t.Fatalf("edges[2] = (%v,%v), expect (19,6)", p.GetX(), p.GetY())
	}
	if p := edges[3]; p.GetX() != 14 || p.GetY() != 19 {
		t.Fatalf("edges[3] = (%v,%v), expect (14,19)", p.GetX(), p.GetY())
	}
}

func TestWhiterectangledetector_containsBlackPoint(t *testing.T) {
	img, _ := model.NewBitMatrix(20, 20)
	img.Set(10, 10)
	detector, _ := NewWhiteRectangleDetectorFromImage(img)

	if !detector.containsBlackPoint(5, 15, 10, true) {
		t.Fatalf("containsBlackPoint(5, 15, 10, true) must be true")
	}

	if !detector.containsBlackPoint(5, 15, 10, false) {
		t.Fatalf("containsBlackPoint(5, 15, 10, false) must be true")
	}

	if detector.containsBlackPoint(5, 15, 5, true) {
		t.Fatalf("containsBlackPoint(5, 15, 5, true) must be false")
	}
}

func TestWhiterectangledetector_Detect(t *testing.T) {
	img, _ := model.NewBitMatrix(20, 20)
	detector, _ := NewWhiteRectangleDetectorFromImage(img)

	_, e := detector.Detect()
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("Detect must be NotFoundException, %T", e)
	}

	img.Set(18, 10)

	_, e = detector.Detect()
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("Detect must be NotFoundException, %T", e)
	}

	img.Set(14, 18)

	_, e = detector.Detect()
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("Detect must be NotFoundException, %T", e)
	}

	img.Set(3, 15)

	_, e = detector.Detect()
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("Detect must be NotFoundException, %T", e)
	}

	img.Set(8, 3)

	points, e := detector.Detect()
	if e != nil {
		t.Fatalf("Detect returns error, %v", e)
	}

	if p := points[0]; p.GetX() != 9 || p.GetY() != 4 {
		t.Fatalf("Detect points[0] = (%v,%v), expect (9,4)", p.GetX(), p.GetY())
	}

	if p := points[1]; p.GetX() != 4 || p.GetY() != 14 {
		t.Fatalf("Detect points[1] = (%v,%v), expect (4,14)", p.GetX(), p.GetY())
	}

	if p := points[2]; p.GetX() != 17 || p.GetY() != 11 {
		t.Fatalf("Detect points[2] = (%v,%v), expect (17,11)", p.GetX(), p.GetY())
	}

	if p := points[3]; p.GetX() != 13 || p.GetY() != 17 {
		t.Fatalf("Detect points[3] = (%v,%v), expect (13,17)", p.GetX(), p.GetY())
	}
}

func TestWhiterectangledetector_DetectFail(t *testing.T) {
	img, _ := model.NewBitMatrix(20, 20)
	detector, _ := NewWhiteRectangleDetectorFromImage(img)

	img.Set(5, 5)
	img.Set(15, 15)

	_, e := detector.Detect()
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("Detect must be NotFoundException, %T", e)
	}

	img.Set(7, 12)

	_, e = detector.Detect()
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("Detect must be NotFoundException, %T", e)
	}

	img.Clear()
	img.Set(5, 15)
	img.Set(15, 5)

	_, e = detector.Detect()
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("Detect must be NotFoundException, %T", e)
	}

	img.Set(6, 6)
	_, e = detector.Detect()
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("Detect must be NotFoundException, %T", e)
	}
}

func TestNewGenericGF(t *testing.T) {
	g := NewGenericGF(0x011D, 256, 0)

	if g.GetZero() == nil {
		t.Fatalf("GetZero() returns nil")
	}
	if g.GetOne() == nil {
		t.Fatalf("GetOne() returns nil")
	}
	if r := g.GetSize(); r != 256 {
		t.Fatalf("GetSize() = %v, expect 256", r)
	}
	if r := g.GetGeneratorBase(); r != 0 {
		t.Fatalf("GetGeneratorBase() = %v, expect 0", r)
	}
	if s := g.String(); s != "GF(0x11d,256)" {
		t.Fatalf("String() = %v, expect \"GF(0x11d,256)\"", s)
	}
}

func TestGenericGF_BuildMonomial(t *testing.T) {
	g := NewGenericGF(0x011D, 256, 0)

	if _, e := g.BuildMonomial(-1, 0); e == nil {
		t.Fatalf("BuildMonomial(-1, 0) must be error")
	}

	r, e := g.BuildMonomial(0, 0)
	if e != nil {
		t.Fatalf("BuildMonomial returns error, %v", e)
	}
	if !r.IsZero() {
		t.Fatalf("BuildMonomial returns non zero GenericGFPoly, %v", r)
	}

	degree := 2
	coefficient := 5
	r, e = g.BuildMonomial(degree, coefficient)
	if e != nil {
		t.Fatalf("BuildMonomial returns error, %v", e)
	}
	c := r.GetCoefficients()
	if len(c) <= degree {
		t.Fatalf("coefficients length not enough, %v", len(c))
	}
	if c[0] != coefficient {
		t.Fatalf("coefficients[0] = %v, expect %v", c[0], coefficient)
	}
}

func TestGenericGF_addOrSubtract(t *testing.T) {

	if r := gfAddOrSubtract(12, 10); r != 6 {
		t.Fatalf("addOrSubtract(12, 10) = %v, expect 6", r)
	}
}

func testGenericGF_Exp(t testing.TB, g *GenericGF, a, expect int) {
	t.Helper()
	if r := g.Exp(a); r != expect {
		t.Fatalf("Exp(%v) = %v, expect %v", a, r, expect)
	}
}

func TestGenericGF_Exp(t *testing.T) {
	g := NewGenericGF(0x011D, 256, 0)
	testGenericGF_Exp(t, g, 0, 1)
	testGenericGF_Exp(t, g, 1, 2)
	testGenericGF_Exp(t, g, 7, 128)
	testGenericGF_Exp(t, g, 8, 29)
	testGenericGF_Exp(t, g, 128, 133)
	testGenericGF_Exp(t, g, 255, 1)
}

func testGenericGF_Log(t testing.TB, g *GenericGF, a, expect int) {
	t.Helper()
	r, e := g.Log(a)
	if e != nil {
		t.Fatalf("Log(%v) returns error, %v", a, e)
	}
	if r != expect {
		t.Fatalf("Log(%v) = %v, expect %v", a, r, expect)
	}
}

func TestGenericGF_Log(t *testing.T) {
	g := NewGenericGF(0x011D, 256, 0)
	if _, e := g.Log(0); e == nil {
		t.Fatalf("Log(0) must be error")
	}
	testGenericGF_Log(t, g, 1, 0)
	testGenericGF_Log(t, g, 10, 51)
	testGenericGF_Log(t, g, 90, 19)
	testGenericGF_Log(t, g, 128, 7)
	testGenericGF_Log(t, g, 170, 151)
	testGenericGF_Log(t, g, 255, 175)
}

func testGenericGF_Inverse(t testing.TB, g *GenericGF, a, expect int) {
	t.Helper()
	r, e := g.Inverse(a)
	if e != nil {
		t.Fatalf("Inverse(%v) returns error, %v", a, e)
	}
	if r != expect {
		t.Fatalf("Inverse(%v) = %v, expect %v", a, r, expect)
	}
}

func TestGenericGF_Inverse(t *testing.T) {
	g := NewGenericGF(0x011D, 256, 0)
	if _, e := g.Inverse(0); e == nil {
		t.Fatalf("Inverse(0) must be error")
	}
	testGenericGF_Inverse(t, g, 1, 1)
	testGenericGF_Inverse(t, g, 5, 167)
	testGenericGF_Inverse(t, g, 50, 111)
	testGenericGF_Inverse(t, g, 120, 219)
	testGenericGF_Inverse(t, g, 255, 253)
}

func testGenericGF_Multiply(t testing.TB, g *GenericGF, a, b, expect int) {
	t.Helper()
	r := g.Multiply(a, b)
	if r != expect {
		t.Fatalf("Multiply(%v, %v) = %v, expect %v", a, b, r, expect)
	}
}

func TestGenericGF_Multiply(t *testing.T) {
	g := NewGenericGF(0x011D, 256, 0)
	testGenericGF_Multiply(t, g, 0, 1, 0)
	testGenericGF_Multiply(t, g, 1, 0, 0)
	testGenericGF_Multiply(t, g, 1, 1, 1)
	testGenericGF_Multiply(t, g, 5, 3, 15)
	testGenericGF_Multiply(t, g, 20, 128, 210)
	testGenericGF_Multiply(t, g, 120, 50, 152)
	testGenericGF_Multiply(t, g, 255, 255, 226)
}

func TestNewGenericGFPoly(t *testing.T) {
	gf := GFQRCodeField256

	if _, e := NewGenericGFPoly(gf, []int{}); e == nil {
		t.Fatalf("NewGenericGFPoly must be error")
	}

	coefficients := []int{0, 0, 0}
	p, e := NewGenericGFPoly(gf, coefficients)
	if e != nil {
		t.Fatalf("NewGenericGFPoly returns error, %v", e)
	}
	if len(p.coefficients) != 1 || p.coefficients[0] != 0 {
		t.Fatalf("coefficients is %v, expect %v", p.coefficients, coefficients)
	}
	if !p.IsZero() {
		t.Fatalf("IsZero() must be true")
	}

	coefficients = []int{0, 1, 2}
	p, e = NewGenericGFPoly(gf, coefficients)
	if e != nil {
		t.Fatalf("NewGenericGFPoly returns error, %v", e)
	}
	if !reflect.DeepEqual(p.GetCoefficients(), coefficients[1:]) {
		t.Fatalf("coefficients is %v, expect %v", p.GetCoefficients(), coefficients[1:])
	}

	coefficients = []int{1, 2, 3}
	p, e = NewGenericGFPoly(gf, coefficients)
	if e != nil {
		t.Fatalf("NewGenericGFPoly returns error, %v", e)
	}
	if !reflect.DeepEqual(p.GetCoefficients(), coefficients) {
		t.Fatalf("coefficients is %v, expect %v", p.GetCoefficients(), coefficients)
	}

	if r := p.GetDegree(); r != 2 {
		t.Fatalf("GetDegree = %v, expect 2", r)
	}
	if r := p.GetCoefficient(0); r != 3 {
		t.Fatalf("GetCoefficient(0) = %v, expect 3", r)
	}
	if r := p.GetCoefficient(1); r != 2 {
		t.Fatalf("GetCoefficient(1) = %v, expect 2", r)
	}
	if r := p.GetCoefficient(2); r != 1 {
		t.Fatalf("GetCoefficient(2) = %v, expect 1", r)
	}
}

func testGenericGFPoly_EvaluateAt(t testing.TB, p *GenericGFPoly, a, expect int) {
	t.Helper()
	if r := p.EvaluateAt(a); r != expect {
		t.Fatalf("EvaluateAt(%v) = %v, expect %v", a, r, expect)
	}
}

func TestGenericGFPoly_EvaluateAt(t *testing.T) {
	gf := GFQRCodeField256
	coefficients := []int{2, 3, 5}
	p, _ := NewGenericGFPoly(gf, coefficients)

	testGenericGFPoly_EvaluateAt(t, p, 0, 5)
	testGenericGFPoly_EvaluateAt(t, p, 1, 4)
	testGenericGFPoly_EvaluateAt(t, p, 2, 11)
	testGenericGFPoly_EvaluateAt(t, p, 3, 10)
	testGenericGFPoly_EvaluateAt(t, p, 120, 88)
	testGenericGFPoly_EvaluateAt(t, p, 255, 192)
}

func testGenericGFPoly_AddOrSubtract(t testing.TB, p, other *GenericGFPoly, expect []int) {
	t.Helper()
	r, e := p.AddOrSubtract(other)
	if e != nil {
		t.Fatalf("AddOrSubtract returns error, %v", e)
	}
	if r.field != p.field {
		t.Fatalf("AddOrSubtract returns different GF, %v, expect %v", r.field, p.field)
	}
	if !reflect.DeepEqual(r.coefficients, expect) {
		t.Fatalf("AddOrSubtract coefficients = '%v', expect '%v'", r.coefficients, expect)
	}
}

func TestGenericGFPoly_AddOrSubtract(t *testing.T) {
	gf := GFQRCodeField256

	p, _ := NewGenericGFPoly(gf, []int{0})
	other, _ := NewGenericGFPoly(GFAztecParam, []int{1, 2, 3})
	if _, e := p.AddOrSubtract(other); e == nil {
		t.Fatalf("AddOrSubtract must be error")
	}

	other, _ = NewGenericGFPoly(gf, []int{1, 2, 3})
	testGenericGFPoly_AddOrSubtract(t, p, other, other.coefficients)

	p, _ = NewGenericGFPoly(gf, []int{1, 2, 3})
	other, _ = NewGenericGFPoly(gf, []int{0})
	testGenericGFPoly_AddOrSubtract(t, p, other, p.coefficients)

	other, _ = NewGenericGFPoly(gf, []int{3, 5, 7})
	testGenericGFPoly_AddOrSubtract(t, p, other, []int{2, 7, 4})

	other, _ = NewGenericGFPoly(gf, []int{3, 5})
	testGenericGFPoly_AddOrSubtract(t, p, other, []int{1, 1, 6})
}

func testGenericGFPoly_Multiply(t testing.TB, p, o *GenericGFPoly, expect []int) {
	t.Helper()
	r, e := p.Multiply(o)
	if e != nil {
		t.Fatalf("Multiply(%v) returns error, %v", o, e)
	}
	if r.field != p.field {
		t.Fatalf("Multiply(%v) returns different GF, %v, expect %v", o, r.field, p.field)
	}
	if !reflect.DeepEqual(r.coefficients, expect) {
		t.Fatalf("Multiply(%v) coefficients = '%v', expect '%v'", o, r.coefficients, expect)
	}
}

func TestGenericGFPoly_Multiply(t *testing.T) {
	gf := GFQRCodeField256

	p, _ := NewGenericGFPoly(gf, []int{0})
	o, _ := NewGenericGFPoly(GFAztecParam, []int{1, 2, 3})
	if _, e := p.Multiply(o); e == nil {
		t.Fatalf("Multiply(%v) must be error", o)
	}

	o, _ = NewGenericGFPoly(gf, []int{1, 2, 3})
	testGenericGFPoly_Multiply(t, p, o, []int{0})

	p, _ = NewGenericGFPoly(gf, []int{1, 2, 3})
	o, _ = NewGenericGFPoly(gf, []int{0})
	testGenericGFPoly_Multiply(t, p, o, []int{0})

	p, _ = NewGenericGFPoly(gf, []int{1, 2, 3})
	o, _ = NewGenericGFPoly(gf, []int{7, 11})
	testGenericGFPoly_Multiply(t, p, o, []int{7, 5, 31, 29})
}

func testGenericGFPoly_MultiplyBy(t testing.TB, p *GenericGFPoly, s int, expect []int) {
	t.Helper()
	r := p.MultiplyBy(s)
	if r.field != p.field {
		t.Fatalf("MultiplyBy returns different GF, %v, expect %v", r.field, p.field)
	}
	if !reflect.DeepEqual(r.coefficients, expect) {
		t.Fatalf("MultiplyBy(%v) coefficients = '%v', expect '%v'", s, r.coefficients, expect)
	}
}

func TestGenericGFPoly_MultiplyBy(t *testing.T) {
	gf := GFQRCodeField256
	p, _ := NewGenericGFPoly(gf, []int{2, 3, 5, 7})

	testGenericGFPoly_MultiplyBy(t, p, 0, []int{0})
	testGenericGFPoly_MultiplyBy(t, p, 1, []int{2, 3, 5, 7})
	testGenericGFPoly_MultiplyBy(t, p, 3, []int{6, 5, 15, 9})
}

func testGenericGFPoly_MultiplyMonomial(t testing.TB, p *GenericGFPoly, d, c int, expect []int) {
	t.Helper()
	r, e := p.MultiplyByMonomial(d, c)
	if e != nil {
		t.Fatalf("MultiplyByMonomial(%v,%v) returns error, %v", d, c, e)
	}
	if r.field != p.field {
		t.Fatalf("MultiplyByMonomial(%v,%v) returns different GF, %v, expect %v", d, c, r.field, p.field)
	}
	if !reflect.DeepEqual(r.coefficients, expect) {
		t.Fatalf("MultiplyByMonomial(%v,%v) coefficients = '%v', expect '%v'", d, c, r.coefficients, expect)
	}
}

func TestGenericGFPoly_MultiplyByMonomial(t *testing.T) {
	gf := GFQRCodeField256
	p, _ := NewGenericGFPoly(gf, []int{3, 5, 7})

	if _, e := p.MultiplyByMonomial(-1, 3); e == nil {
		t.Fatalf("MultiplyByMonomial(-1, 3) must be error")
	}
	testGenericGFPoly_MultiplyMonomial(t, p, 1, 0, []int{0})
	testGenericGFPoly_MultiplyMonomial(t, p, 0, 1, []int{3, 5, 7})
	testGenericGFPoly_MultiplyMonomial(t, p, 0, 3, []int{5, 15, 9})
	testGenericGFPoly_MultiplyMonomial(t, p, 1, 1, []int{3, 5, 7, 0})
	testGenericGFPoly_MultiplyMonomial(t, p, 1, 3, []int{5, 15, 9, 0})
	testGenericGFPoly_MultiplyMonomial(t, p, 3, 5, []int{15, 17, 27, 0, 0, 0})
}

func testGenericGFPoly_Divide(t testing.TB, p, o *GenericGFPoly, expquot, exprem []int) {
	t.Helper()
	quot, rem, e := p.Divide(o)
	if e != nil {
		t.Fatalf("Divide(%v) returns error, %v", o, e)
	}
	if quot == nil || rem == nil {
		t.Fatalf("Divide(%v) returns nil, %v, %v", o, quot, rem)
	}
	if quot.field != p.field {
		t.Fatalf("Divide(%v) quotient has different GF, %v", o, quot.field)
	}
	if rem.field != p.field {
		t.Fatalf("Divide(%v) remainder has different GF, %v", o, rem.field)
	}
	if !reflect.DeepEqual(quot.coefficients, expquot) {
		t.Fatalf("Divide(%v) quotient coefficients = '%v', expect '%v'", o, quot.coefficients, expquot)
	}
	if !reflect.DeepEqual(rem.coefficients, exprem) {
		t.Fatalf("Divide(%v) reminder coefficients = '%v', expect '%v'", o, rem.coefficients, exprem)
	}
}

func TestGenericGFPoly_Divide(t *testing.T) {
	gf := GFQRCodeField256
	p, _ := NewGenericGFPoly(gf, []int{11, 7, 5, 0, 3})
	o, _ := NewGenericGFPoly(GFAztecParam, []int{1, 2, 3})

	if _, _, e := p.Divide(o); e == nil {
		t.Fatalf("Divide by different field must be error")
	}

	o, _ = NewGenericGFPoly(gf, []int{0})
	if _, _, e := p.Divide(o); e == nil {
		t.Fatalf("Divide by 0 must be error")
	}

	testGenericGFPoly_Divide(t, p, p, []int{1}, []int{0})

	o, _ = NewGenericGFPoly(gf, []int{1, 0, 0, 0, 0, 0})
	testGenericGFPoly_Divide(t, p, o, []int{0}, p.coefficients)

	o, _ = NewGenericGFPoly(gf, []int{3, 2, 1})
	testGenericGFPoly_Divide(t, p, o, []int{242, 161, 147}, []int{154, 144})
}

func TestGenericGFPoly_String(t *testing.T) {
	gf := GFQRCodeField256

	if s := gf.GetZero().String(); s != "0" {
		t.Fatalf("string of zero must be \"0\", %s", s)
	}

	p, _ := NewGenericGFPoly(gf, []int{3, 0, -2, 1, 1})
	expect := "a^25x^4 - ax^2 + x + 1"
	if s := p.String(); s != expect {
		t.Fatalf("string is %s, expect %s", s, expect)
	}

	p, _ = NewGenericGFPoly(gf, []int{-1})
	expect = "-1"
	if s := p.String(); s != expect {
		t.Fatalf("string is %s, expect %s", s, expect)
	}

	p, _ = NewGenericGFPoly(gf, []int{3})
	expect = "a^25"
	if s := p.String(); s != expect {
		t.Fatalf("string is %s, expect %s", s, expect)
	}
}

func corrupt(received []int, howMany int, random *rand.Rand, max int) {
	corrupted := make(map[int]bool, howMany)
	for i := 0; i < howMany; i++ {
		location := int(random.Int31n(int32(len(received))))
		value := int(random.Int31n(int32(max)))
		if corrupted[location] || received[location] == value {
			i--
			continue
		}
		corrupted[location] = true
		received[location] = value
	}
}

func getPseudoRandom() *rand.Rand {
	return rand.New(rand.NewSource(0xdeadbeef))
}

func testDecoder(t testing.TB, field *GenericGF, dataWords, ecWords []int) {
	t.Helper()
	decoder := NewReedSolomonDecoder(field)
	message := make([]int, len(dataWords)+len(ecWords))
	maxErrors := len(ecWords) / 2
	random := getPseudoRandom()
	iterations := DECODER_TEST_ITERATIONS
	if field.GetSize() > 256 {
		iterations = 1
	}
	for j := 0; j < iterations; j++ {
		for i := 0; i < len(ecWords); i++ {
			if i > 10 && i < len(ecWords)/2-10 {

				i += len(ecWords) / 10
			}
			copy(message, dataWords)
			copy(message[len(dataWords):], ecWords)
			corrupt(message, i, random, field.GetSize())

			e := decoder.Decode(message, len(ecWords))
			if _, ok := e.(ReedSolomonException); ok {

				if i <= maxErrors {
					t.Fatalf("Decode in %v (%v,%v) failed at %v errors: %v",
						field, len(dataWords), len(ecWords), i, e)
				}
				break
			} else if e != nil {
				t.Fatalf("Decode in %v (%v,%v) failed at %v errors: %v",
					field, len(dataWords), len(ecWords), i, e)
			}
			if i < maxErrors {
				if !reflect.DeepEqual(message[:len(dataWords)], dataWords) {
					t.Fatalf("Decode in %v (%v,%v) failed at %v errors",
						field, len(dataWords), len(ecWords), i)
				}
			}
		}
	}
}

func TestDataMatrix(t *testing.T) {
	testDecoder(t, GFDataMatrixField256,
		[]int{142, 164, 186}, []int{114, 25, 5, 88, 102})
	testDecoder(t, GFDataMatrixField256, []int{
		0x69, 0x75, 0x75, 0x71, 0x3B, 0x30, 0x30, 0x64,
		0x70, 0x65, 0x66, 0x2F, 0x68, 0x70, 0x70, 0x68,
		0x6D, 0x66, 0x2F, 0x64, 0x70, 0x6E, 0x30, 0x71,
		0x30, 0x7B, 0x79, 0x6A, 0x6F, 0x68, 0x30, 0x81,
		0xF0, 0x88, 0x1F, 0xB5},
		[]int{
			0x1C, 0x64, 0xEE, 0xEB, 0xD0, 0x1D, 0x00, 0x03,
			0xF0, 0x1C, 0xF1, 0xD0, 0x6D, 0x00, 0x98, 0xDA,
			0x80, 0x88, 0xBE, 0xFF, 0xB7, 0xFA, 0xA9, 0x95})
}

func TestQRCode(t *testing.T) {
	testDecoder(t, GFQRCodeField256, []int{
		0x10, 0x20, 0x0C, 0x56, 0x61, 0x80, 0xEC, 0x11,
		0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11},
		[]int{
			0xA5, 0x24, 0xD4, 0xC1, 0xED, 0x36, 0xC7, 0x87,
			0x2C, 0x55})
	testDecoder(t, GFQRCodeField256, []int{
		0x72, 0x67, 0x2F, 0x77, 0x69, 0x6B, 0x69, 0x2F,
		0x4D, 0x61, 0x69, 0x6E, 0x5F, 0x50, 0x61, 0x67,
		0x65, 0x3B, 0x3B, 0x00, 0xEC, 0x11, 0xEC, 0x11,
		0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11},
		[]int{
			0xD8, 0xB8, 0xEF, 0x14, 0xEC, 0xD0, 0xCC, 0x85,
			0x73, 0x40, 0x0B, 0xB5, 0x5A, 0xB8, 0x8B, 0x2E,
			0x08, 0x62})
}

func TestAztec(t *testing.T) {

	testDecoder(t, GFAztecParam,
		[]int{0x5, 0x6}, []int{0x3, 0x2, 0xB, 0xB, 0x7})
	testDecoder(t, GFAztecParam,
		[]int{0x0, 0x0, 0x0, 0x9}, []int{0xA, 0xD, 0x8, 0x6, 0x5, 0x6})
	testDecoder(t, GFAztecParam,
		[]int{0x2, 0x8, 0x8, 0x7}, []int{0xE, 0xC, 0xA, 0x9, 0x6, 0x8})
	testDecoder(t, GFAztecData6, []int{
		0x9, 0x32, 0x1, 0x29, 0x2F, 0x2, 0x27, 0x25, 0x1, 0x1B},
		[]int{
			0x2C, 0x2, 0xD, 0xD, 0xA, 0x16, 0x28, 0x9, 0x22, 0xA, 0x14})
	testDecoder(t, GFAztecData8, []int{
		0xE0, 0x86, 0x42, 0x98, 0xE8, 0x4A, 0x96, 0xC6,
		0xB9, 0xF0, 0x8C, 0xA7, 0x4A, 0xDA, 0xF8, 0xCE,
		0xB7, 0xDE, 0x88, 0x64, 0x29, 0x8E, 0x84, 0xA9,
		0x6C, 0x6B, 0x9F, 0x08, 0xCA, 0x74, 0xAD, 0xAF,
		0x8C, 0xEB, 0x7C, 0x10, 0xC8, 0x53, 0x1D, 0x09,
		0x52, 0xD8, 0xD7, 0x3E, 0x11, 0x94, 0xE9, 0x5B,
		0x5F, 0x19, 0xD6, 0xFB, 0xD1, 0x0C, 0x85, 0x31,
		0xD0, 0x95, 0x2D, 0x8D, 0x73, 0xE1, 0x19, 0x4E,
		0x95, 0xB5, 0xF1, 0x9D, 0x6F},
		[]int{
			0x31, 0xD7, 0x04, 0x46, 0xB2, 0xC1, 0x06, 0x94,
			0x17, 0xE5, 0x0C, 0x2B, 0xA3, 0x99, 0x15, 0x7F,
			0x16, 0x3C, 0x66, 0xBA, 0x33, 0xD9, 0xE8, 0x87,
			0x86, 0xBB, 0x4B, 0x15, 0x4E, 0x4A, 0xDE, 0xD4,
			0xED, 0xA1, 0xF8, 0x47, 0x2A, 0x50, 0xA6, 0xBC,
			0x53, 0x7D, 0x29, 0xFE, 0x06, 0x49, 0xF3, 0x73,
			0x9F, 0xC1, 0x75})
	testDecoder(t, GFAztecData10, []int{
		0x15C, 0x1E1, 0x2D5, 0x02E, 0x048, 0x1E2, 0x037, 0x0CD,
		0x02E, 0x056, 0x26A, 0x281, 0x1C2, 0x1A6, 0x296, 0x045,
		0x041, 0x0AA, 0x095, 0x2CE, 0x003, 0x38F, 0x2CD, 0x1A2,
		0x036, 0x1AD, 0x04E, 0x090, 0x271, 0x0D3, 0x02E, 0x0D5,
		0x2D4, 0x032, 0x2CA, 0x281, 0x0AA, 0x04E, 0x024, 0x2D3,
		0x296, 0x281, 0x0E2, 0x08A, 0x1AA, 0x28A, 0x280, 0x07C,
		0x286, 0x0A1, 0x1D0, 0x1AD, 0x154, 0x032, 0x2C2, 0x1C1,
		0x145, 0x02B, 0x2D4, 0x2B0, 0x033, 0x2D5, 0x276, 0x1C1,
		0x282, 0x10A, 0x2B5, 0x154, 0x003, 0x385, 0x20F, 0x0C4,
		0x02D, 0x050, 0x266, 0x0D5, 0x033, 0x2D5, 0x276, 0x1C1,
		0x0D4, 0x2A0, 0x08F, 0x0C4, 0x024, 0x20F, 0x2E2, 0x1AD,
		0x154, 0x02E, 0x056, 0x26A, 0x281, 0x090, 0x1E5, 0x14E,
		0x0CF, 0x2B6, 0x1C1, 0x28A, 0x2A1, 0x04E, 0x0D5, 0x003,
		0x391, 0x122, 0x286, 0x1AD, 0x2D4, 0x028, 0x262, 0x2EA,
		0x0A2, 0x004, 0x176, 0x295, 0x201, 0x0D5, 0x024, 0x20F,
		0x116, 0x0C1, 0x056, 0x095, 0x213, 0x004, 0x1EA, 0x28A,
		0x02A, 0x234, 0x2CE, 0x037, 0x157, 0x0D3, 0x262, 0x026,
		0x262, 0x2A0, 0x086, 0x106, 0x2A1, 0x126, 0x1E5, 0x266,
		0x26A, 0x2A1, 0x0E6, 0x1AA, 0x281, 0x2B6, 0x271, 0x154,
		0x02F, 0x0C4, 0x02D, 0x213, 0x0CE, 0x003, 0x38F, 0x2CD,
		0x1A2, 0x036, 0x1B5, 0x26A, 0x086, 0x280, 0x086, 0x1AA,
		0x2A1, 0x226, 0x1AD, 0x0CF, 0x2A6, 0x292, 0x2C6, 0x022,
		0x1AA, 0x256, 0x0D5, 0x02D, 0x050, 0x266, 0x0D5, 0x004,
		0x176, 0x295, 0x201, 0x0D3, 0x055, 0x031, 0x2CD, 0x2EA,
		0x1E2, 0x261, 0x1EA, 0x28A, 0x004, 0x145, 0x026, 0x1A6,
		0x1C6, 0x1F5, 0x2CE, 0x034, 0x051, 0x146, 0x1E1, 0x0B0,
		0x1B0, 0x261, 0x0D5, 0x025, 0x142, 0x1C0, 0x07C, 0x0B0,
		0x1E6, 0x081, 0x044, 0x02F, 0x2CF, 0x081, 0x290, 0x0A2,
		0x1A6, 0x281, 0x0CD, 0x155, 0x031, 0x1A2, 0x086, 0x262,
		0x2A1, 0x0CD, 0x0CA, 0x0E6, 0x1E5, 0x003, 0x394, 0x0C5,
		0x030, 0x26F, 0x053, 0x0C1, 0x1B6, 0x095, 0x2D4, 0x030,
		0x26F, 0x053, 0x0C0, 0x07C, 0x2E6, 0x295, 0x143, 0x2CD,
		0x2CE, 0x037, 0x0C9, 0x144, 0x2CD, 0x040, 0x08E, 0x054,
		0x282, 0x022, 0x2A1, 0x229, 0x053, 0x0D5, 0x262, 0x027,
		0x26A, 0x1E8, 0x14D, 0x1A2, 0x004, 0x26A, 0x296, 0x281,
		0x176, 0x295, 0x201, 0x0E2, 0x2C4, 0x143, 0x2D4, 0x026,
		0x262, 0x2A0, 0x08F, 0x0C4, 0x031, 0x213, 0x2B5, 0x155,
		0x213, 0x02F, 0x143, 0x121, 0x2A6, 0x1AD, 0x2D4, 0x034,
		0x0C5, 0x026, 0x295, 0x003, 0x396, 0x2A1, 0x176, 0x295,
		0x201, 0x0AA, 0x04E, 0x004, 0x1B0, 0x070, 0x275, 0x154,
		0x026, 0x2C1, 0x2B3, 0x154, 0x2AA, 0x256, 0x0C1, 0x044,
		0x004, 0x23F},
		[]int{
			0x379, 0x099, 0x348, 0x010, 0x090, 0x196, 0x09C, 0x1FF,
			0x1B0, 0x32D, 0x244, 0x0DE, 0x201, 0x386, 0x163, 0x11F,
			0x39B, 0x344, 0x3FE, 0x02F, 0x188, 0x113, 0x3D9, 0x102,
			0x04A, 0x2E1, 0x1D1, 0x18E, 0x077, 0x262, 0x241, 0x20D,
			0x1B8, 0x11D, 0x0D0, 0x0A5, 0x29C, 0x24D, 0x3E7, 0x006,
			0x2D0, 0x1B7, 0x337, 0x178, 0x0F1, 0x1E0, 0x00B, 0x01E,
			0x0DA, 0x1C6, 0x2D9, 0x00D, 0x28B, 0x34A, 0x252, 0x27A,
			0x057, 0x0CA, 0x2C2, 0x2E4, 0x3A6, 0x0E3, 0x22B, 0x307,
			0x174, 0x292, 0x10C, 0x1ED, 0x2FD, 0x2D4, 0x0A7, 0x051,
			0x34F, 0x07A, 0x1D5, 0x01D, 0x22E, 0x2C2, 0x1DF, 0x08F,
			0x105, 0x3FE, 0x286, 0x2A2, 0x3B1, 0x131, 0x285, 0x362,
			0x315, 0x13C, 0x0F9, 0x1A2, 0x28D, 0x246, 0x1B3, 0x12C,
			0x2AD, 0x0F8, 0x222, 0x0EC, 0x39F, 0x358, 0x014, 0x229,
			0x0C8, 0x360, 0x1C2, 0x031, 0x098, 0x041, 0x3E4, 0x046,
			0x332, 0x318, 0x2E3, 0x24E, 0x3E2, 0x1E1, 0x0BE, 0x239,
			0x306, 0x3A5, 0x352, 0x351, 0x275, 0x0ED, 0x045, 0x229,
			0x0BF, 0x05D, 0x253, 0x1BE, 0x02E, 0x35A, 0x0E4, 0x2E9,
			0x17A, 0x166, 0x03C, 0x007})
	testDecoder(t, GFAztecData12, []int{
		0x571, 0xE1B, 0x542, 0xE12, 0x1E2, 0x0DC, 0xCD0, 0xB85,
		0x69A, 0xA81, 0x709, 0xA6A, 0x584, 0x510, 0x4AA, 0x256,
		0xCE0, 0x0F8, 0xFB3, 0x5A2, 0x0D9, 0xAD1, 0x389, 0x09C,
		0x4D3, 0x0B8, 0xD5B, 0x503, 0x2B2, 0xA81, 0x2A8, 0x4E0,
		0x92D, 0x3A5, 0xA81, 0x388, 0x8A6, 0xAA8, 0xAA0, 0x07C,
		0xA18, 0xA17, 0x41A, 0xD55, 0x032, 0xB09, 0xC15, 0x142,
		0xBB5, 0x2B0, 0x0CE, 0xD59, 0xD9C, 0x1A0, 0x90A, 0xAD5,
		0x540, 0x0F8, 0x583, 0xCC4, 0x0B4, 0x509, 0x98D, 0x50C,
		0xED5, 0x9D9, 0xC13, 0x52A, 0x023, 0xCC4, 0x092, 0x0FB,
		0x89A, 0xD55, 0x02E, 0x15A, 0x6AA, 0x049, 0x079, 0x54E,
		0x33E, 0xB67, 0x068, 0xAA8, 0x44E, 0x354, 0x03E, 0x452,
		0x2A1, 0x9AD, 0xB50, 0x289, 0x8AE, 0xA28, 0x804, 0x5DA,
		0x958, 0x04D, 0x509, 0x20F, 0x458, 0xC11, 0x589, 0x584,
		0xC04, 0x7AA, 0x8A0, 0xAA3, 0x4B3, 0x837, 0x55C, 0xD39,
		0x882, 0x698, 0xAA0, 0x219, 0x06A, 0x852, 0x679, 0x666,
		0x9AA, 0xA13, 0x99A, 0xAA0, 0x6B6, 0x9C5, 0x540, 0xBCC,
		0x40B, 0x613, 0x338, 0x03E, 0x3EC, 0xD68, 0x836, 0x6D6,
		0x6A2, 0x1A8, 0x021, 0x9AA, 0xA86, 0x266, 0xB4C, 0xFA9,
		0xA92, 0xB18, 0x226, 0xAA5, 0x635, 0x42D, 0x142, 0x663,
		0x540, 0x45D, 0xA95, 0x804, 0xD31, 0x543, 0x1B3, 0x6EA,
		0x78A, 0x617, 0xAA8, 0xA01, 0x145, 0x099, 0xA67, 0x19F,
		0x5B3, 0x834, 0x145, 0x467, 0x84B, 0x06C, 0x261, 0x354,
		0x255, 0x09C, 0x01F, 0x0B0, 0x798, 0x811, 0x102, 0xFB3,
		0xC81, 0xA40, 0xA26, 0x9A8, 0x133, 0x555, 0x0C5, 0xA22,
		0x1A6, 0x2A8, 0x4CD, 0x328, 0xE67, 0x940, 0x3E5, 0x0C5,
		0x0C2, 0x6F1, 0x4CC, 0x16D, 0x895, 0xB50, 0x309, 0xBC5,
		0x330, 0x07C, 0xB9A, 0x955, 0x0EC, 0xDB3, 0x837, 0x325,
		0x44B, 0x344, 0x023, 0x854, 0xA08, 0x22A, 0x862, 0x914,
		0xCD5, 0x988, 0x279, 0xA9E, 0x853, 0x5A2, 0x012, 0x6AA,
		0x5A8, 0x15D, 0xA95, 0x804, 0xE2B, 0x114, 0x3B5, 0x026,
		0x98A, 0xA02, 0x3CC, 0x40C, 0x613, 0xAD5, 0x558, 0x4C2,
		0xF50, 0xD21, 0xA99, 0xADB, 0x503, 0x431, 0x426, 0xA54,
		0x03E, 0x5AA, 0x15D, 0xA95, 0x804, 0xAA1, 0x380, 0x46C,
		0x070, 0x9D5, 0x540, 0x9AC, 0x1AC, 0xD54, 0xAAA, 0x563,
		0x044, 0x401, 0x220, 0x9F1, 0x4F0, 0xDAA, 0x170, 0x90F,
		0x106, 0xE66, 0x85C, 0x2B4, 0xD54, 0x0B8, 0x4D3, 0x52C,
		0x228, 0x825, 0x512, 0xB67, 0x007, 0xC7D, 0x9AD, 0x106,
		0xCD6, 0x89C, 0x484, 0xE26, 0x985, 0xC6A, 0xDA8, 0x195,
		0x954, 0x095, 0x427, 0x049, 0x69D, 0x2D4, 0x09C, 0x445,
		0x355, 0x455, 0x003, 0xE50, 0xC50, 0xBA0, 0xD6A, 0xA81,
		0x958, 0x4E0, 0xA8A, 0x15D, 0xA95, 0x806, 0x76A, 0xCEC,
		0xE0D, 0x048, 0x556, 0xAAA, 0x007, 0xC2C, 0x1E6, 0x205,
		0xA28, 0x4CC, 0x6A8, 0x676, 0xACE, 0xCE0, 0x9A9, 0x501,
		0x1E6, 0x204, 0x907, 0xDC4, 0xD6A, 0xA81, 0x70A, 0xD35,
		0x502, 0x483, 0xCAA, 0x719, 0xF5B, 0x383, 0x455, 0x422,
		0x71A, 0xA01, 0xF22, 0x915, 0x0CD, 0x6DA, 0x814, 0x4C5,
		0x751, 0x440, 0x22E, 0xD4A, 0xC02, 0x6A8, 0x490, 0x7A2,
		0xC60, 0x8AC, 0x4AC, 0x260, 0x23D, 0x545, 0x055, 0x1A5,
		0x9C1, 0xBAA, 0xE69, 0xCC4, 0x134, 0xC55, 0x010, 0xC83,
		0x542, 0x933, 0xCB3, 0x34D, 0x550, 0x9CC, 0xD55, 0x035,
		0xB4E, 0x2AA, 0x05E, 0x620, 0x5B0, 0x999, 0xC01, 0xF1F,
		0x66B, 0x441, 0xB36, 0xB35, 0x10D, 0x401, 0x0CD, 0x554,
		0x313, 0x35A, 0x67D, 0x4D4, 0x958, 0xC11, 0x355, 0x2B1,
		0xAA1, 0x68A, 0x133, 0x1AA, 0x022, 0xED4, 0xAC0, 0x269,
		0x8AA, 0x18D, 0x9B7, 0x53C, 0x530, 0xBD5, 0x450, 0x08A,
		0x284, 0xCD3, 0x38C, 0xFAD, 0x9C1, 0xA0A, 0x2A3, 0x3C2,
		0x583, 0x613, 0x09A, 0xA12, 0xA84, 0xE00, 0xF85, 0x83C,
		0xC40, 0x888, 0x17D, 0x9E4, 0x0D2, 0x051, 0x34D, 0x409,
		0x9AA, 0xA86, 0x2D1, 0x10D, 0x315, 0x426, 0x699, 0x473,
		0x3CA, 0x01F, 0x286, 0x286, 0x137, 0x8A6, 0x60B, 0x6C4,
		0xADA, 0x818, 0x4DE, 0x299, 0x803, 0xE5C, 0xD4A, 0xA87,
		0x66D, 0x9C1, 0xB99, 0x2A2, 0x59A, 0x201, 0x1C2, 0xA50,
		0x411, 0x543, 0x148, 0xA66, 0xACC, 0x413, 0xCD4, 0xF42,
		0x9AD, 0x100, 0x935, 0x52D, 0x40A, 0xED4, 0xAC0, 0x271,
		0x588, 0xA1D, 0xA81, 0x34C, 0x550, 0x11E, 0x620, 0x630,
		0x9D6, 0xAAA, 0xC26, 0x17A, 0x869, 0x0D4, 0xCD6, 0xDA8,
		0x1A1, 0x8A1, 0x352, 0xA01, 0xF2D, 0x50A, 0xED4, 0xAC0,
		0x255, 0x09C, 0x023, 0x603, 0x84E, 0xAAA, 0x04D, 0x60D,
		0x66A, 0xA55, 0x52B, 0x182, 0x220, 0x091, 0x00F, 0x8A7,
		0x86D, 0x50B, 0x848, 0x788, 0x373, 0x342, 0xE15, 0xA6A,
		0xA05, 0xC26, 0x9A9, 0x611, 0x441, 0x2A8, 0x95B, 0x380,
		0x3E3, 0xECD, 0x688, 0x366, 0xB44, 0xE24, 0x271, 0x34C,
		0x2E3, 0x56D, 0x40C, 0xACA, 0xA04, 0xAA1, 0x382, 0x4B4,
		0xE96, 0xA04, 0xE22, 0x29A, 0xAA2, 0xA80, 0x1F2, 0x862,
		0x85D, 0x06B, 0x554, 0x0CA, 0xC27, 0x054, 0x50A, 0xED4,
		0xAC0, 0x33B, 0x567, 0x670, 0x682, 0x42A, 0xB55, 0x500,
		0x3E1, 0x60F, 0x310, 0x2D1, 0x426, 0x635, 0x433, 0xB56,
		0x767, 0x04D, 0x4A8, 0x08F, 0x310, 0x248, 0x3EE, 0x26B,
		0x554, 0x0B8, 0x569, 0xAA8, 0x124, 0x1E5, 0x538, 0xCFA,
		0xD9C, 0x1A2, 0xAA1, 0x138, 0xD50, 0x0F9, 0x148, 0xA86,
		0x6B6, 0xD40, 0xA26, 0x2BA, 0x8A2, 0x011, 0x76A, 0x560,
		0x135, 0x424, 0x83D, 0x163, 0x045, 0x625, 0x613, 0x011,
		0xEAA, 0x282, 0xA8D, 0x2CE, 0x0DD, 0x573, 0x4E6, 0x209,
		0xA62, 0xA80, 0x864, 0x1AA, 0x149, 0x9E5, 0x99A, 0x6AA,
		0x84E, 0x66A, 0xA81, 0xADA, 0x715, 0x502, 0xF31, 0x02D,
		0x84C, 0xCE0, 0x0F8, 0xFB3, 0x5A2, 0x0D9, 0xB59, 0xA88,
		0x6A0, 0x086, 0x6AA, 0xA18, 0x99A, 0xD33, 0xEA6, 0xA4A,
		0xC60, 0x89A, 0xA95, 0x8D5, 0x0B4, 0x509, 0x98D, 0x501,
		0x176, 0xA56, 0x013, 0x4C5, 0x50C, 0x6CD, 0xBA9, 0xE29,
		0x85E, 0xAA2, 0x804, 0x514, 0x266, 0x99C, 0x67D, 0x6CE,
		0x0D0, 0x515, 0x19E, 0x12C, 0x1B0, 0x984, 0xD50, 0x954,
		0x270, 0x07C, 0x2C1, 0xE62, 0x044, 0x40B, 0xECF, 0x206,
		0x902, 0x89A, 0x6A0, 0x4CD, 0x554, 0x316, 0x888, 0x698,
		0xAA1, 0x334, 0xCA3, 0x99E, 0x500, 0xF94, 0x314, 0x309,
		0xBC5, 0x330, 0x5B6, 0x256, 0xD40, 0xC26, 0xF14, 0xCC0,
		0x1F2, 0xE6A, 0x554, 0x3B3, 0x6CE, 0x0DC, 0xC95, 0x12C,
		0xD10, 0x08E, 0x152, 0x820, 0x8AA, 0x18A, 0x453, 0x356,
		0x620, 0x9E6, 0xA7A, 0x14D, 0x688, 0x049, 0xAA9, 0x6A0,
		0x576, 0xA56, 0x013, 0x8AC, 0x450, 0xED4, 0x09A, 0x62A,
		0x808, 0xF31, 0x031, 0x84E, 0xB55, 0x561, 0x30B, 0xD43,
		0x486, 0xA66, 0xB6D, 0x40D, 0x0C5, 0x09A, 0x950, 0x0F9,
		0x6A8, 0x576, 0xA56, 0x012, 0xA84, 0xE01, 0x1B0, 0x1C2,
		0x755, 0x502, 0x6B0, 0x6B3, 0x552, 0xAA9, 0x58C, 0x111,
		0x004, 0x882, 0x7C5, 0x3C3, 0x6A8, 0x5C2, 0x43C, 0x41B,
		0x99A, 0x170, 0xAD3, 0x550, 0x2E1, 0x34D, 0x4B0, 0x8A2,
		0x095, 0x44A, 0xD9C, 0x01F, 0x1F6, 0x6B4, 0x41B, 0x35A,
		0x271, 0x213, 0x89A, 0x617, 0x1AB, 0x6A0, 0x656, 0x550,
		0x255, 0x09C, 0x125, 0xA74, 0xB50, 0x271, 0x114, 0xD55,
		0x154, 0x00F, 0x943, 0x142, 0xE83, 0x5AA, 0xA06, 0x561,
		0x382, 0xA28, 0x576, 0xA56, 0x019, 0xDAB, 0x3B3, 0x834,
		0x121, 0x55A, 0xAA8, 0x01F, 0x0B0, 0x798, 0x816, 0x8A1,
		0x331, 0xAA1, 0x9DA, 0xB3B, 0x382, 0x6A5, 0x404, 0x798,
		0x812, 0x41F, 0x713, 0x5AA, 0xA05, 0xC2B, 0x4D5, 0x409,
		0x20F, 0x2A9, 0xC67, 0xD6C, 0xE0D, 0x155, 0x089, 0xC6A,
		0x807, 0xC8A, 0x454, 0x335, 0xB6A, 0x051, 0x315, 0xD45,
		0x100, 0x8BB, 0x52B, 0x009, 0xAA1, 0x241, 0xE8B, 0x182,
		0x2B1, 0x2B0, 0x980, 0x8F5, 0x514, 0x154, 0x696, 0x706,
		0xEAB, 0x9A7, 0x310, 0x4D3, 0x154, 0x043, 0x20D, 0x50A,
		0x4CF, 0x2CC, 0xD35, 0x542, 0x733, 0x554, 0x0D6, 0xD38,
		0xAA8, 0x179, 0x881, 0x6C2, 0x667, 0x007, 0xC7D, 0x9AD,
		0x106, 0xCDA, 0xCD4, 0x435, 0x004, 0x335, 0x550, 0xC4C,
		0xD69, 0x9F5, 0x352, 0x563, 0x044, 0xD54, 0xAC6, 0xA85,
		0xA28, 0x4CC, 0x6A8, 0x08B, 0xB52, 0xB00, 0x9A6, 0x2A8,
		0x636, 0x6DD, 0x4F1, 0x4C2, 0xF55, 0x140, 0x228, 0xA13,
		0x34C, 0xE33, 0xEB6, 0x706, 0x828, 0xA8C, 0xF09, 0x60D,
		0x84C, 0x26A, 0x84A, 0xA13, 0x803, 0xE16, 0x0F3, 0x102,
		0x220, 0x5F6, 0x790, 0x348, 0x144, 0xD35, 0x026, 0x6AA,
		0xA18, 0xB44, 0x434, 0xC55, 0x099, 0xA65, 0x1CC, 0xF28,
		0x07C, 0xA18, 0xA18, 0x4DE, 0x299, 0x82D, 0xB12, 0xB6A,
		0x061, 0x378, 0xA66, 0x00F, 0x973, 0x52A, 0xA1D, 0x9B6,
		0x706, 0xE64, 0xA89, 0x668, 0x804, 0x70A, 0x941, 0x045,
		0x50C, 0x522, 0x99A, 0xB31, 0x04F, 0x353, 0xD0A, 0x6B4,
		0x402, 0x4D5, 0x4B5, 0x02B, 0xB52, 0xB00, 0x9C5, 0x622,
		0x876, 0xA04, 0xD31, 0x540, 0x479, 0x881, 0x8C2, 0x75A,
		0xAAB, 0x098, 0x5EA, 0x1A4, 0x353, 0x35B, 0x6A0, 0x686,
		0x284, 0xD4A, 0x807, 0xCB5, 0x42B, 0xB52, 0xB00, 0x954,
		0x270, 0x08D, 0x80E, 0x13A, 0xAA8, 0x135, 0x835, 0x9AA,
		0x801, 0xF14, 0xF0D, 0xAA1, 0x709, 0x0F1, 0x06E, 0x668,
		0x5C2, 0xB4D, 0x540, 0xB84, 0xD35, 0x2C2, 0x288, 0x255,
		0x12B, 0x670, 0x07C, 0x7D9, 0xAD1, 0x06C, 0xD68, 0x9C4,
		0x84E, 0x269, 0x85C, 0x6AD, 0xA81, 0x959, 0x540, 0x954,
		0x270, 0x496, 0x9D2, 0xD40, 0x9C4, 0x453, 0x554, 0x550,
		0x03E, 0x50C, 0x50B, 0xA0D, 0x6AA, 0x819, 0x584, 0xE0A,
		0x8A1, 0x5DA, 0x958, 0x067, 0x6AC, 0xECE, 0x0D0, 0x485,
		0x56A, 0xAA0, 0x07C, 0x2C1, 0xE62, 0x05A, 0x284, 0xCC6,
		0xA86, 0x76A, 0xCEC, 0xE09, 0xA95, 0x011, 0xE62, 0x049,
		0x07D, 0xC4D, 0x6AA, 0x817, 0x0AD, 0x355, 0x024, 0x83C,
		0xAA7, 0x19F, 0x5B3, 0x834, 0x554, 0x227, 0x1AA, 0x01F,
		0x229, 0x150, 0xCD6, 0xDA8, 0x144, 0xC57, 0x514, 0x402,
		0x2ED, 0x4AC, 0x026, 0xA84, 0x907, 0xA2C, 0x608, 0xAC4,
		0xAC2, 0x602, 0x3D5, 0x450, 0x551, 0xA59, 0xC1B, 0xAAE,
		0x69C, 0xC41, 0x34C, 0x550, 0x10C, 0x835, 0x429, 0x33C,
		0xB33, 0x4D5, 0x509, 0xCCD, 0x550, 0x35B, 0x4E2, 0xAA0,
		0x5E6, 0x205, 0xB09, 0x99C, 0x09F},
		[]int{
			0xD54, 0x221, 0x154, 0x7CD, 0xBF3, 0x112, 0x89B, 0xC5E,
			0x9CD, 0x07E, 0xFB6, 0x78F, 0x7FA, 0x16F, 0x377, 0x4B4,
			0x62D, 0x475, 0xBC2, 0x861, 0xB72, 0x9D0, 0x76A, 0x5A1,
			0x22A, 0xF74, 0xDBA, 0x8B1, 0x139, 0xDCD, 0x012, 0x293,
			0x705, 0xA34, 0xDD5, 0x3D2, 0x7F8, 0x0A6, 0x89A, 0x346,
			0xCE0, 0x690, 0x40E, 0xFF3, 0xC4D, 0x97F, 0x9C9, 0x016,
			0x73A, 0x923, 0xBCE, 0xFA9, 0xE6A, 0xB92, 0x02A, 0x07C,
			0x04B, 0x8D5, 0x753, 0x42E, 0x67E, 0x87C, 0xEE6, 0xD7D,
			0x2BF, 0xFB2, 0xFF8, 0x42F, 0x4CB, 0x214, 0x779, 0x02D,
			0x606, 0xA02, 0x08A, 0xD4F, 0xB87, 0xDDF, 0xC49, 0xB51,
			0x0E9, 0xF89, 0xAEF, 0xC92, 0x383, 0x98D, 0x367, 0xBD3,
			0xA55, 0x148, 0x9DB, 0x913, 0xC79, 0x6FF, 0x387, 0x6EA,
			0x7FA, 0xC1B, 0x12D, 0x303, 0xBCA, 0x503, 0x0FB, 0xB14,
			0x0D4, 0xAD1, 0xAFC, 0x9DD, 0x404, 0x145, 0x6E5, 0x8ED,
			0xF94, 0xD72, 0x645, 0xA21, 0x1A8, 0xABF, 0xC03, 0x91E,
			0xD53, 0x48C, 0x471, 0x4E4, 0x408, 0x33C, 0x5DF, 0x73D,
			0xA2A, 0x454, 0xD77, 0xC48, 0x2F5, 0x96A, 0x9CF, 0x047,
			0x611, 0xE92, 0xC2F, 0xA98, 0x56D, 0x919, 0x615, 0x535,
			0x67A, 0x8C1, 0x2E2, 0xBC4, 0xBE8, 0x328, 0x04F, 0x257,
			0x3F9, 0xFA5, 0x477, 0x12E, 0x94B, 0x116, 0xEF7, 0x65F,
			0x6B3, 0x915, 0xC64, 0x9AF, 0xB6C, 0x6A2, 0x50D, 0xEA3,
			0x26E, 0xC23, 0x817, 0xA42, 0x71A, 0x9DD, 0xDA8, 0x84D,
			0x3F3, 0x85B, 0xB00, 0x1FC, 0xB0A, 0xC2F, 0x00C, 0x095,
			0xC58, 0x0E3, 0x807, 0x962, 0xC4B, 0x29A, 0x6FC, 0x958,
			0xD29, 0x59E, 0xB14, 0x95A, 0xEDE, 0xF3D, 0xFB8, 0x0E5,
			0x348, 0x2E7, 0x38E, 0x56A, 0x410, 0x3B1, 0x4B0, 0x793,
			0xAB7, 0x0BC, 0x648, 0x719, 0xE3E, 0xFB4, 0x3B4, 0xE5C,
			0x950, 0xD2A, 0x50B, 0x76F, 0x8D2, 0x3C7, 0xECC, 0x87C,
			0x53A, 0xBA7, 0x4C3, 0x148, 0x437, 0x820, 0xECD, 0x660,
			0x095, 0x2F4, 0x661, 0x6A4, 0xB74, 0x5F3, 0x1D2, 0x7EC,
			0x8E2, 0xA40, 0xA6F, 0xFC3, 0x3BE, 0x1E9, 0x52C, 0x233,
			0x173, 0x4EF, 0xA7C, 0x40B, 0x14C, 0x88D, 0xF30, 0x8D9,
			0xBDB, 0x0A6, 0x940, 0xD46, 0xB2B, 0x03E, 0x46A, 0x641,
			0xF08, 0xAFF, 0x496, 0x68A, 0x7A4, 0x0BA, 0xD43, 0x515,
			0xB26, 0xD8F, 0x05C, 0xD6E, 0xA2C, 0xF25, 0x628, 0x4E5,
			0x81D, 0xA2A, 0x1FF, 0x302, 0xFBD, 0x6D9, 0x711, 0xD8B,
			0xE5C, 0x5CF, 0x42E, 0x008, 0x863, 0xB6F, 0x1E1, 0x3DA,
			0xACE, 0x82B, 0x2DB, 0x7EB, 0xC15, 0x79F, 0xA79, 0xDAF,
			0x00D, 0x2F6, 0x0CE, 0x370, 0x7E8, 0x9E6, 0x89F, 0xAE9,
			0x175, 0xA95, 0x06B, 0x9DF, 0xAFF, 0x45B, 0x823, 0xAA4,
			0xC79, 0x773, 0x886, 0x854, 0x0A5, 0x6D1, 0xE55, 0xEBB,
			0x518, 0xE50, 0xF8F, 0x8CC, 0x834, 0x388, 0xCD2, 0xFC1,
			0xA55, 0x1F8, 0xD1F, 0xE08, 0xF93, 0x362, 0xA22, 0x9FA,
			0xCE5, 0x3C3, 0xDD4, 0xC53, 0xB94, 0xAD0, 0x6EB, 0x68D,
			0x660, 0x8FC, 0xBCD, 0x914, 0x16F, 0x4C0, 0x134, 0xE1A,
			0x76F, 0x9CB, 0x660, 0xEA0, 0x320, 0x15A, 0xCE3, 0x7E8,
			0x03E, 0xB9A, 0xC90, 0xA14, 0x256, 0x1A8, 0x639, 0x7C6,
			0xA59, 0xA65, 0x956, 0x9E4, 0x592, 0x6A9, 0xCFF, 0x4DC,
			0xAA3, 0xD2A, 0xFDE, 0xA87, 0xBF5, 0x9F0, 0xC32, 0x94F,
			0x675, 0x9A6, 0x369, 0x648, 0x289, 0x823, 0x498, 0x574,
			0x8D1, 0xA13, 0xD1A, 0xBB5, 0xA19, 0x7F7, 0x775, 0x138,
			0x949, 0xA4C, 0xE36, 0x126, 0xC85, 0xE05, 0xFEE, 0x962,
			0x36D, 0x08D, 0xC76, 0x1E1, 0x1EC, 0x8D7, 0x231, 0xB68,
			0x03C, 0x1DE, 0x7DF, 0x2B1, 0x09D, 0xC81, 0xDA4, 0x8F7,
			0x6B9, 0x947, 0x9B0})
}

func TestDecodeEmptyWords(t *testing.T) {
	decoder := NewReedSolomonDecoder(GFQRCodeField256)
	e := decoder.Decode([]int{}, 0)
	if e == nil {
		t.Fatalf("Decode({}, 0) must be error")
	}
}

func TestDecoderFindErrorMagnitudes(t *testing.T) {
	field := GFQRCodeField256
	decoder := NewReedSolomonDecoder(field)
	evaluator, _ := NewGenericGFPoly(field, []int{1, 0})

	r, e := decoder.findErrorMagnitudes(evaluator, []int{0})
	if e == nil {
		t.Fatalf("findErrorMagnitudes({1,0}, {0}) must be error")
	}

	r, e = decoder.findErrorMagnitudes(evaluator, []int{1, 1})
	if e == nil {
		t.Fatalf("findErrorMagnitudes({1,0}, {1,1}) must be error")
	}

	evaluator, _ = NewGenericGFPoly(field, []int{1})
	r, e = decoder.findErrorMagnitudes(evaluator, []int{1})
	if e != nil {
		t.Fatalf("findErrorMagnitudes({1}, {1}) returns error, %v", e)
	}
	if !reflect.DeepEqual(r, []int{1}) {
		t.Fatalf("findErrorMagnitudes({1}, {1}) returns %v, expect [1]", r)
	}
}

func TestDecoderRunEuclideanAlgorithm(t *testing.T) {
	field := GFQRCodeField256
	decoder := NewReedSolomonDecoder(field)

	a, _ := NewGenericGFPoly(field, []int{0})
	b, _ := NewGenericGFPoly(field, []int{0})
	_, _, e := decoder.runEuclideanAlgorithm(a, b, 0)
	if _, ok := e.(ReedSolomonException); !ok {
		t.Fatalf("runEuclideanAlgorithm({0}, {0}, 0) must be ReedSolomonException, (%T) %v", e, e)
	}

	a, _ = NewGenericGFPoly(field, []int{1})
	b, _ = NewGenericGFPoly(field, []int{1, 1})
	_, _, e = decoder.runEuclideanAlgorithm(a, b, 0)
	if e == nil {
		t.Fatalf("runEuclideanAlgorithm({1}, {1,1}, 0) must be error")
	}

	a, _ = NewGenericGFPoly(field, []int{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0})
	b, _ = NewGenericGFPoly(field, []int{1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0})
	_, _, e = decoder.runEuclideanAlgorithm(a, b, 10)
	if e == nil {
		t.Fatalf("runEuclideanAlgorithm must be error")
	}

	a, _ = NewGenericGFPoly(field, []int{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0})
	b, _ = NewGenericGFPoly(field, []int{64, 22, 155, 100, 246, 170, 23, 104, 214, 161})
	sigma, omega, e := decoder.runEuclideanAlgorithm(a, b, 10)
	if e != nil {
		t.Fatalf("runEuclideanAlgorithm returns error, %v", e)
	}
	expect := []int{234, 1}
	if !reflect.DeepEqual(sigma.coefficients, expect) {
		t.Fatalf("runEuclideanAlgorithm sigma = %v, expect %v", sigma.coefficients, expect)
	}
	expect = []int{161}
	if !reflect.DeepEqual(omega.coefficients, expect) {
		t.Fatalf("runEuclideanAlgorithm sigma = %v, expect %v", omega.coefficients, expect)
	}
}

func TestReedSolomonEncoder_buildGenerator(t *testing.T) {
	field := GFQRCodeField256
	enc := NewReedSolomonEncoder(field)

	d := 20
	expect := []int{
		1, 152, 185, 240, 5, 111, 99, 6, 220, 112, 150,
		69, 36, 187, 22, 228, 198, 121, 121, 165, 174,
	}
	r := enc.buildGenerator(d)
	if r.field != field {
		t.Fatalf("buildGenerator(%d) field is %v, expect %v", d, r.field, field)
	}
	if !reflect.DeepEqual(r.coefficients, expect) {
		t.Fatalf("buildGenerator(%d) coefficients = %v, expect %v", 2, r.coefficients, expect)
	}

	d = 2
	expect = []int{1, 3, 2}
	r = enc.buildGenerator(d)
	if r.field != field {
		t.Fatalf("buildGenerator(%d) field is %v, expect %v", d, r.field, field)
	}
	if !reflect.DeepEqual(r.coefficients, expect) {
		t.Fatalf("buildGenerator(%d) coefficients = %v, expect %v", 2, r.coefficients, expect)
	}
}

func TestReedSolomonEncoder_Encode(t *testing.T) {
	enc := NewReedSolomonEncoder(GFQRCodeField256)
	var e error

	e = enc.Encode([]int{1, 2, 3}, 0)
	if e == nil {
		t.Fatalf("Encode must be error")
	}

	e = enc.Encode([]int{1, 2, 3}, 3)
	if e == nil {
		t.Fatalf("Encode must be error")
	}

	toEncode := []int{0, 0, 0, 0, 0, 0}
	expect := []int{0, 0, 0, 0, 0, 0}
	e = enc.Encode(toEncode, 5)
	if e != nil {
		t.Fatalf("Encode returns error, %v", e)
	}
	if !reflect.DeepEqual(toEncode, expect) {
		t.Fatalf("Encode result %v, expect %v", toEncode, expect)
	}

	toEncode = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 0, 0, 0, 0, 0}
	expect = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 52, 151, 95, 170, 87}
	e = enc.Encode(toEncode, 5)
	if e != nil {
		t.Fatalf("Encode returns error, %v", e)
	}
	if !reflect.DeepEqual(toEncode, expect) {
		t.Fatalf("Encode result %v, expect %v", toEncode, expect)
	}
}

func testReedSolomonExceptionType(t testing.TB, e error) {
	t.Helper()
	var rse ReedSolomonException
	if !errors.As(e, &rse) {
		t.Fatalf("Type must be ReedSolomonException")
	}
	var re model.ReaderException
	if errors.As(e, &re) {
		t.Fatalf("Type must not be RederException")
	}

	if _, ok := e.(ReedSolomonException); !ok {
		t.Fatalf("Type must be ReedSolomonException")
	}
	if _, ok := e.(model.ReaderException); ok {
		t.Fatalf("Type must no be ReaderException")
	}

	rse.reedSolomonException()
}

func TestNewReedSolomonException(t *testing.T) {
	var e error = NewReedSolomonException("test error")

	testReedSolomonExceptionType(t, e)

	wants := "ReedSolomonException: test error"
	if s := e.Error(); s != wants {
		t.Fatalf("e.Error = \"%s\", wants \"%s\"", s, wants)
	}

	s := fmt.Sprintf("%+v", e)
	cases := []string{
		"test error",
		"codec.TestNewReedSolomonException",
		"codec/codec_test.go:",
	}
	for _, c := range cases {
		if strings.Index(s, c) < 0 {
			t.Fatalf("error message must contains \"%s\"\n", c)
		}
	}
}

func testError() error {
	return errors.New("test error")
}

func TestWrapReedSolomonException(t *testing.T) {
	testerr := testError()
	e := WrapReedSolomonException(testerr)

	if !errors.Is(e, testerr) {
		t.Fatalf("err is not testerr")
	}

	s := fmt.Sprintf("%+v", e)
	cases := []string{
		"test error",
		"codec.TestWrapReedSolomonException",
		"codec/codec_test.go:",
		"codec.testError",
		"codec/codec_test.go:",
	}
	for _, c := range cases {
		if strings.Index(s, c) < 0 {
			t.Fatalf("error message must contains \"%s\"\n", c)
		}
	}

	wants := "ReedSolomonException: test error"
	if msg := e.Error(); msg != wants {
		t.Fatalf("e.Error() = \"%s\", wants \"%s\"", msg, wants)
	}
	e = WrapReedSolomonException(e)
	if msg := e.Error(); msg != wants {
		t.Fatalf("e.Error() = \"%s\", wants \"%s\"", msg, wants)
	}
}

func TestNewDecoderResult(t *testing.T) {
	rawBytes := make([]byte, 3)
	text := "teststring"
	byteSegments := make([][]byte, 5)
	ecLevel := "H"
	dr := NewDecoderResult(rawBytes, text, byteSegments, ecLevel)

	if !reflect.DeepEqual(dr.GetRawBytes(), rawBytes) {
		t.Fatalf("GetRawBytes() and rawBytes different")
	}
	if r := dr.GetNumBits(); r != 24 {
		t.Fatalf("numBits = %v, expect 24", r)
	}
	dr.SetNumBits(20)
	if r := dr.GetNumBits(); r != 20 {
		t.Fatalf("numBits = %v, expect 20", r)
	}
	if r := dr.GetText(); r != text {
		t.Fatalf("GetText() = %v, expect %v", r, text)
	}
	if !reflect.DeepEqual(dr.GetByteSegments(), byteSegments) {
		t.Fatalf("GetByteSegments() and byteSegments different")
	}
	if r := dr.GetECLevel(); r != ecLevel {
		t.Fatalf("GetECLevel() = %v, expect %v", r, ecLevel)
	}
	dr.SetErrorsCorrected(10)
	if r := dr.GetErrorsCorrected(); r != 10 {
		t.Fatalf("GetErrorsCorrected() = %v, expect %v", r, 10)
	}
	dr.SetErasures(15)
	if r := dr.GetErasures(); r != 15 {
		t.Fatalf("GetErasures() = %v, expect %v", r, 15)
	}
	other := struct{ num int }{25}
	dr.SetOther(other)
	if r := dr.GetOther(); r != other {
		t.Fatalf("GetErasures() = %v, expect %v", r, other)
	}
	if dr.HasStructuredAppend() {
		t.Fatalf("HasStructuredAppend() must be false")
	}
	dr.structuredAppendParity = 0
	dr.structuredAppendSequenceNumber = -1
	if dr.HasStructuredAppend() {
		t.Fatalf("HasStructuredAppend() must be false")
	}
	dr.structuredAppendParity = -1
	dr.structuredAppendSequenceNumber = 0
	if dr.HasStructuredAppend() {
		t.Fatalf("HasStructuredAppend() must be false")
	}
	dr.structuredAppendParity = 0
	dr.structuredAppendSequenceNumber = 0
	if !dr.HasStructuredAppend() {
		t.Fatalf("HasStructuredAppend() must be true")
	}
	dr.structuredAppendParity = 1
	dr.structuredAppendSequenceNumber = 2
	if !dr.HasStructuredAppend() {
		t.Fatalf("HasStructuredAppend() must be true")
	}
	if r := dr.GetStructuredAppendParity(); r != 1 {
		t.Fatalf("GetStructuredAppendParity() = %v, expect %v", r, 1)
	}
	if r := dr.GetStructuredAppendSequenceNumber(); r != 2 {
		t.Fatalf("GetStructuredAppendSequenceNumber() = %v, expect %v", r, 2)
	}

	dr.symbologyModifier = 1
	if r := dr.GetSymbologyModifier(); r != 1 {
		t.Fatalf("GetSymbologyModifier() = %v, expect %v", r, 1)
	}
}

func TestNewDecoderResultWithSymbologyModifier(t *testing.T) {
	symbologyModifier := 3
	dr := NewDecoderResultWithSymbologyModifier([]byte{}, "", [][]byte{}, "L", symbologyModifier)
	if r := dr.GetSymbologyModifier(); r != symbologyModifier {
		t.Fatalf("New WithSymbologyModifier GetSymbologyModifier() = %v, expect %v", r, symbologyModifier)
	}
}

func TestNewDecoderResultWithSA(t *testing.T) {
	saSeqNum := 4
	saParity := 2
	dr := NewDecoderResultWithSA([]byte{}, "", [][]byte{}, "L", saSeqNum, saParity)
	if r := dr.GetStructuredAppendSequenceNumber(); r != saSeqNum {
		t.Fatalf("New WithSA GetStructuredAppendSequenceNumber() = %v, expect %v", r, saSeqNum)
	}
	if r := dr.GetStructuredAppendParity(); r != saParity {
		t.Fatalf("New WithSA GetStructuredAppendParity() = %v, expect %v", r, saParity)
	}
}

func TestDetectorResult(t *testing.T) {
	bits, _ := model.NewBitMatrix(10, 10)
	points := make([]model.ResultPoint, 5)

	dr := NewDetectorResult(bits, points)

	if dr == nil {
		t.Fatalf("NewDetectorResult returns nil")
	}

	if r := dr.GetBits(); r != bits {
		t.Fatalf("GetBits returns %p, expect %p", r, bits)
	}

	p := dr.GetPoints()
	if len(p) != len(points) {
		t.Fatalf("GetPoints slice length is %v, expect %v", len(p), len(points))
	}
	if &p[0] != &points[0] {
		t.Fatalf("GetPoints slice top address is %p, expect %p", &p[0], &points[0])
	}

}

const miscorrectionMsg = "ReedSolomonException: Miscorrection: syndromes non-zero after correction"

// Injecting t+1..2t errors must either raise or, by the inherent limit of
// bounded-distance decoding, land on a different *valid* codeword. Decode must
// never return a word with non-zero syndromes; the post-correction check turns
// such miscorrections into ReedSolomonExceptions.
//
// Random >t error patterns in GF(256) blocks essentially never get past the
// Chien search (the locator degree does not match its root count), so the check
// is only reached in practice for small-field, short-block codes such as the
// Aztec parameter field; those parameters are where the test requires it to fire.
func TestReedSolomonDecoder_RejectsMiscorrection(t *testing.T) {
	cases := []struct {
		name             string
		field            *GenericGF
		dataLen, ecLen   int
		requireCaught    bool
		requireValidMisc bool
	}{
		{"QRCodeField256", GFQRCodeField256, 20, 10, false, false},
		{"AztecParam-twoS5", GFAztecParam, 2, 5, true, false},
		{"AztecParam-twoS4", GFAztecParam, 2, 4, true, true},
	}
	const trials = 3000
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			encoder := NewReedSolomonEncoder(c.field)
			decoder := NewReedSolomonDecoder(c.field)
			random := getPseudoRandom()
			tMax := c.ecLen / 2
			caught, otherFailures, validMiscorrections := 0, 0, 0
			for trial := 0; trial < trials; trial++ {
				original := make([]int, c.dataLen+c.ecLen)
				for i := 0; i < c.dataLen; i++ {
					original[i] = random.Intn(c.field.GetSize())
				}
				if err := encoder.Encode(original, c.ecLen); err != nil {
					t.Fatalf("Encode: %v", err)
				}

				numErrors := tMax + 1 + random.Intn(tMax)
				received := append([]int(nil), original...)
				corrupt(received, numErrors, random, c.field.GetSize())

				err := decoder.Decode(received, c.ecLen)
				switch {
				case err == nil:
					if !decoder.hasZeroSyndromes(received, c.ecLen) {
						t.Fatalf("trial %d: Decode accepted a word with non-zero syndromes after %d errors", trial, numErrors)
					}
					if reflect.DeepEqual(received, original) {
						t.Fatalf("trial %d: Decode corrected %d errors, impossible for a t=%d decoder", trial, numErrors, tMax)
					}
					validMiscorrections++
				case err.Error() == miscorrectionMsg:
					caught++
				default:
					otherFailures++
				}
			}
			t.Logf("trials=%d rejected-by-syndrome-check=%d rejected-earlier=%d miscorrected-to-valid-codeword=%d",
				trials, caught, otherFailures, validMiscorrections)
			if c.requireCaught && caught == 0 {
				t.Fatalf("post-correction syndrome check never fired in %d trials", trials)
			}
			if c.requireValidMisc && validMiscorrections == 0 {
				t.Fatalf("expected some >t error patterns to miscorrect onto another valid codeword in %d trials", trials)
			}
		})
	}
}

func TestReedSolomonDecoder_hasZeroSyndromes(t *testing.T) {
	field := GFQRCodeField256
	decoder := NewReedSolomonDecoder(field)
	encoder := NewReedSolomonEncoder(field)
	random := getPseudoRandom()

	word := make([]int, 30)
	for i := 0; i < 20; i++ {
		word[i] = random.Intn(field.GetSize())
	}
	if err := encoder.Encode(word, 10); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if !decoder.hasZeroSyndromes(word, 10) {
		t.Fatalf("a valid codeword must have zero syndromes")
	}
	word[random.Intn(len(word))] ^= 1 + random.Intn(field.GetSize()-1)
	if decoder.hasZeroSyndromes(word, 10) {
		t.Fatalf("a single flipped symbol must produce a non-zero syndrome")
	}

	// Odd twoS and a small field with generatorBase 1.
	aztec := append([]int{0x5, 0x6}, 0x3, 0x2, 0xB, 0xB, 0x7)
	if !NewReedSolomonDecoder(GFAztecParam).hasZeroSyndromes(aztec, 5) {
		t.Fatalf("Aztec param codeword must have zero syndromes")
	}

	// The inlined Horner loop must agree with GenericGFPoly.EvaluateAt.
	for trial := 0; trial < 2000; trial++ {
		word := make([]int, 1+random.Intn(40))
		for i := range word {
			word[i] = random.Intn(field.GetSize())
		}
		poly, _ := NewGenericGFPoly(field, word)
		want := true
		for i := 0; i < 10; i++ {
			if poly.EvaluateAt(field.Exp(i+field.GetGeneratorBase())) != 0 {
				want = false
				break
			}
		}
		if got := decoder.hasZeroSyndromes(word, 10); got != want {
			t.Fatalf("trial %d: hasZeroSyndromes(%v) = %v, EvaluateAt says %v", trial, word, got, want)
		}
	}
}
