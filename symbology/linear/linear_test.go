package linear

import (
	"fmt"
	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/symbology"
	"github.com/Iyhsy/barcodex/testkit"
	errors "golang.org/x/xerrors"
	"reflect"
	"testing"
)

func TestRecordPattern(t *testing.T) {
	row := model.NewBitArray(20)
	counters := make([]int, 4)

	e := RecordPattern(row, 20, counters)
	if e == nil {
		t.Fatalf("RecordPattern must be error")
	}

	row.Set(3)
	row.Set(4)
	row.Set(7)

	row.Set(11)
	row.Set(14)
	row.Set(18)

	e = RecordPattern(row, 1, counters)
	if e != nil {
		t.Fatalf("RecordPattern returns error, %v", e)
	}
	if !reflect.DeepEqual(counters, []int{2, 2, 2, 1}) {
		t.Fatalf("RecordPattern = %v, expect [2 2 2 1]", counters)
	}

	e = RecordPattern(row, 11, counters)
	if e != nil {
		t.Fatalf("RecordPattern returns error, %v", e)
	}
	if !reflect.DeepEqual(counters, []int{1, 2, 1, 3}) {
		t.Fatalf("RecordPattern = %v, expect [1 2 1 3]", counters)
	}
}

func TestRecordPatternInReverse(t *testing.T) {
	row := model.NewBitArray(30)
	counters := make([]int, 4)

	row.Set(0)

	row.Set(3)
	row.Set(4)
	row.Set(7)

	row.Set(11)
	row.Set(14)
	row.Set(18)

	e := RecordPatternInReverse(row, 3, counters)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("RecordPatternInReverse must be NotFoundException, %T", e)
	}

	e = RecordPatternInReverse(row, 8, counters)
	if e != nil {
		t.Fatalf("RecordPatternInReverse returns error, %v", e)
	}
	if !reflect.DeepEqual(counters, []int{2, 2, 2, 1}) {
		t.Fatalf("RecordPatternInReverse = %v, expect [2 2 2 1]", counters)
	}

	e = RecordPatternInReverse(row, 18, counters)
	if e != nil {
		t.Fatalf("RecordPatternInReverse returns error, %v", e)
	}
	if !reflect.DeepEqual(counters, []int{1, 2, 1, 3}) {
		t.Fatalf("RecordPatternInReverse = %v, expect [1 2 1 3]", counters)
	}
}

type testBitSource struct {
	model.LuminanceSourceBase
	bits string
}

func newTestBitSource(height int, bits string) model.LuminanceSource {
	return &testBitSource{
		model.LuminanceSourceBase{Width: len(bits), Height: height},
		bits,
	}
}

func (this *testBitSource) GetRow(y int, row []byte) ([]byte, error) {
	w := len(this.bits)
	if w <= 0 {
		return nil, errors.Errorf("GetRow error: width=%v", w)
	}

	if len(row) < w {
		row = make([]byte, w)
	}
	for i, b := range this.bits {
		if b == '1' {
			row[i] = 0
		} else {
			row[i] = 255
		}
	}
	return row, nil
}

func (this *testBitSource) GetMatrix() []byte {
	w := this.GetWidth()
	h := this.GetHeight()
	matrix := make([]byte, w*h)
	row, _ := this.GetRow(0, nil)
	for y := 0; y < h; y++ {
		copy(matrix[y*w:], row)
	}
	return matrix
}

func (this *testBitSource) Invert() model.LuminanceSource {
	return model.LuminanceSourceInvert(this)
}

func (this *testBitSource) String() string {
	return model.LuminanceSourceString(this)
}

func TestOneDReader_doDecode(t *testing.T) {
	src := newTestBitSource(1, "")
	bmp, _ := model.NewBinaryBitmap(model.NewGlobalHistgramBinarizer(src))

	reader := NewEAN8Reader().(*ean8Reader)

	_, e := reader.doDecode(bmp, nil)
	if e == nil {
		t.Fatalf("doDecode must be error")
	}

	src = newTestBitSource(1, "0000")
	bmp, _ = model.NewBinaryBitmap(model.NewGlobalHistgramBinarizer(src))
	_, e = reader.doDecode(bmp, nil)
	if e == nil {
		t.Fatalf("doDecode must be error")
	}

	points := make([]model.ResultPoint, 0)
	callback := func(p model.ResultPoint) { points = append(points, p) }
	hints := model.DecodeHints{
		model.DecodeHintTryHarder:               true,
		model.DecodeHintNeedResultPointCallback: model.ResultPointCallback(callback),
	}

	src = newTestBitSource(10,
		"000010101001110010001000010101110010101011000101011110110010010011001010000")
	bmp, _ = model.NewBinaryBitmap(model.NewGlobalHistgramBinarizer(src))
	r, e := reader.doDecode(bmp, hints)
	if e != nil {
		t.Fatalf("doDecode returns error, %v", e)
	}
	if txt := r.GetText(); txt != "12345670" {
		t.Fatalf("doDecode text = \"%v\", expect \"12345670\"", txt)
	}
	points = r.GetResultPoints()
	if x, y := points[0].GetX(), points[0].GetY(); x != 68.5 || y != 5 {
		t.Fatalf("doDecode resultpoint[0] = (%v,%v), expect (68.5,5)", x, y)
	}
	if x, y := points[1].GetX(), points[1].GetY(); x != 4.5 || y != 5 {
		t.Fatalf("doDecode resultpoint[0] = (%v,%v), expect (4.5,5)", x, y)
	}
}

func TestOneDReader_Reset(t *testing.T) {
	NewEAN8Reader().Reset()
}

type testUnrotatableBitSource struct {
	*testBitSource
}

func (*testUnrotatableBitSource) IsRotateSupported() bool {
	return true
}

func TestOneDReader_DecodeFail(t *testing.T) {
	reader := NewEAN8Reader()

	src := newTestBitSource(1, "")
	bmp, _ := model.NewBinaryBitmap(model.NewGlobalHistgramBinarizer(src))
	_, e := reader.DecodeWithoutHints(bmp)
	if e == nil {
		t.Fatalf("Decode must be error")
	}

	src = newTestBitSource(1, "01010")
	bmp, _ = model.NewBinaryBitmap(model.NewGlobalHistgramBinarizer(src))
	hints := model.DecodeHints{
		model.DecodeHintTryHarder: true,
	}
	_, e = reader.Decode(bmp, hints)
	if e == nil {
		t.Fatalf("Decode must be error")
	}

	src = &testUnrotatableBitSource{src.(*testBitSource)}
	bmp, _ = model.NewBinaryBitmap(model.NewGlobalHistgramBinarizer(src))
	_, e = reader.Decode(bmp, hints)
	if e == nil {
		t.Fatalf("Decode must be error")
	}
}

func TestMax(t *testing.T) {
	if r := max(-1, 1); r != 1 {
		t.Fatalf("max(-1, 1) = %v, expect 1", r)
	}
	if r := max(10, 9); r != 10 {
		t.Fatalf("max(10, 9) = %v, expect 10", r)
	}
}

func TestMin(t *testing.T) {
	if r := min(-1, 1); r != -1 {
		t.Fatalf("min(-1, 1) = %v, expect -1", r)
	}
	if r := min(10, 9); r != 9 {
		t.Fatalf("min(10, 9) = %v, expect 9", r)
	}
}

type dummyEncoder struct{}

func (dummyEncoder) getSupportedWriteFormats() model.BarcodeFormats {
	return model.BarcodeFormats{model.FormatUPCA}
}

func (e dummyEncoder) encode(contents string) ([]bool, error) {
	return e.encodeWithHints(contents, nil)
}

func (dummyEncoder) encodeWithHints(contents string, hints model.EncodeHints) ([]bool, error) {
	code := make([]bool, 0)
	for _, c := range contents {
		if c != '1' && c != '0' {
			return nil, errors.New("dummy encoder error")
		}
		code = append(code, c != '0')
	}
	return code, nil
}

func TestOnedWriter_renderResult(t *testing.T) {
	_, e := onedRenderResult([]bool{}, 0, 1, -3)
	if e == nil {
		t.Fatalf("renderResult must return error")
	}

	code := []bool{true, false, true, true, false, false, false, true}
	r, e := onedRenderResult(code, 5, 0, 4)
	if e != nil {
		t.Fatalf("renderResult returns error, %v", e)
	}
	if w, h := r.GetWidth(), r.GetHeight(); w != len(code)+4 || h != 1 {
		t.Fatalf("renderResult (%vx%v), expect (%vx%v)", w, h, len(code)+4, 1)
	}
	for i := 0; i < r.GetWidth(); i++ {
		if i < 2 || i >= r.GetWidth()-2 {
			if v := r.Get(i, 0); v != false {
				t.Fatalf("renderResult matrix[%v] = %v, expect %v", i, v, false)
			}
		} else {
			if v := r.Get(i, 0); v != code[i-2] {
				t.Fatalf("renderResult matrix[%v] = %v, expect %v", i, v, code[i-2])
			}
		}
	}
}

func TestOnedWriter_checkNumeric(t *testing.T) {
	e := onedCheckNumeric("1234567890")
	if e != nil {
		t.Fatalf("onedWriter_checkNumeric returns error, %v", e)
	}

	e = onedCheckNumeric("1234a56789")
	if e == nil {
		t.Fatalf("onedWriter_checkNumeric must be error")
	}
}

func TestOnedWriter_appendPattern(t *testing.T) {
	target := make([]bool, 10)

	numAdded := onedAppendPattern(target, 3, []int{1, 2, 3}, true)
	if numAdded != 1+2+3 {
		t.Fatalf("appendPattern numAdded = %v, expect %v", numAdded, 1+2+3)
	}
	expect := []bool{
		false, false, false, true, false, false, true, true, true, false,
	}
	if !reflect.DeepEqual(target, expect) {
		t.Fatalf("appendPattern target = %v, expect %v", target, expect)
	}
}

func TestOnedWriter_encode(t *testing.T) {
	writer := NewCodeWriter(dummyEncoder{})

	_, e := writer.EncodeWithoutHint("000", model.FormatEAN13, 10, 1)
	if e == nil {
		t.Fatalf("Encode must be error")
	}

	_, e = writer.EncodeWithoutHint("", model.FormatUPCA, 10, 1)
	if e == nil {
		t.Fatalf("Encode must be error")
	}

	_, e = writer.EncodeWithoutHint("10110001", model.FormatUPCA, -1, -1)
	if e == nil {
		t.Fatalf("Encode must be error")
	}

	_, e = writer.EncodeWithoutHint("a", model.FormatUPCA, 1, 1)
	if e == nil {
		t.Fatalf("Encode must be error")
	}

	hints := make(model.EncodeHints)
	hints[model.EncodeHintMargin] = 1.5
	_, e = writer.Encode("10110001", model.FormatUPCA, 1, 1, hints)
	if e == nil {
		t.Fatalf("Encode must be error")
	}

	hints[model.EncodeHintMargin] = "abc"
	_, e = writer.Encode("10110001", model.FormatUPCA, 1, 1, hints)
	if e == nil {
		t.Fatalf("Encode must be error")
	}

	hints[model.EncodeHintMargin] = "0"
	r, e := writer.Encode("10110001", model.FormatUPCA, 1, 2, hints)
	if e != nil {
		t.Fatalf("Encode returns error, %v", e)
	}
	if w, h := r.GetWidth(), r.GetHeight(); w != 8 || h != 2 {
		t.Fatalf("matrix = (%vx%v), expect (8x2)", w, h)
	}
	for i, b := range "10110001" {
		expect := b != '0'
		if v := r.Get(i, 0); v != expect {
			t.Fatalf("matrix[%v] = %v, expect %v", i, v, expect)
		}
	}

	hints[model.EncodeHintMargin] = 4
	r, e = writer.Encode("10110001", model.FormatUPCA, 1, 2, hints)
	if e != nil {
		t.Fatalf("Encode returns error, %v", e)
	}
	if w, h := r.GetWidth(), r.GetHeight(); w != 12 || h != 2 {
		t.Fatalf("matrix = (%vx%v), expect (12x2)", w, h)
	}
	for i, b := range "001011000100" {
		expect := b != '0'
		if v := r.Get(i, 0); v != expect {
			t.Fatalf("matrix[%v] = %v, expect %v", i, v, expect)
		}
	}
}

func testEncode(t testing.TB, writer symbology.Writer, format model.BarcodeFormat, contents, expect string) {
	t.Helper()
	r, e := writer.Encode(contents, format, 0, 5, nil)
	if e != nil {
		t.Fatalf("Encode(\"%v\") returns error: %v", contents, e)
	}
	if w := r.GetWidth(); w != len(expect) {
		t.Fatalf("Encode(\"%v\") width = %v, expect %v", contents, w, len(expect))
	}
	for i := range expect {
		if b, e := r.Get(i, 1), (expect[i] == '1'); b != e {
			t.Fatalf("Encode(\"%v\") [%v] = %v, expect %v", contents, i, b, e)
		}
	}
}

func TestMultiFormatUPCEANReader_DecodeRow(t *testing.T) {
	reader := NewMultiFormatUPCEANReader(nil).(*multiFormatUPCEANReader)

	row := model.NewBitArray(30)

	_, e := reader.DecodeRow(0, row, nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("error must be NotFoundException, %T, %+v", e, e)
	}

	row = testkit.NewBitArrayFromString("0000010100000000000000000")
	_, e = reader.DecodeRow(0, row, nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("error must be NotFoundException, %T, %+v", e, e)
	}

	row = testkit.NewBitArrayFromString(
		"000101001100100100110111101010001101100010101111010101000100100100011101001110010110011011011001010000")
	r, e := reader.DecodeRow(0, row, nil)
	if e != nil {
		t.Fatalf("DecodeRow returns error: %+v", e)
	}
	if txt, wants := r.GetText(), "0123456789012"; txt != wants {
		t.Fatalf("result text = \"%v\", wants \"%v\"", txt, wants)
	}
	if format, wants := r.GetBarcodeFormat(), model.FormatEAN13; format != wants {
		t.Fatalf("result format = %v, wants %v", format, wants)
	}

	hints := model.DecodeHints{
		model.DecodeHintPossibleFormats: []model.BarcodeFormat{
			model.FormatEAN13, model.FormatUPCA,
		},
	}
	r, e = reader.DecodeRow(0, row, hints)
	if e != nil {
		t.Fatalf("DecodeRow returns error: %+v", e)
	}
	if txt, wants := r.GetText(), "123456789012"; txt != wants {
		t.Fatalf("result text = \"%v\", wants \"%v\"", txt, wants)
	}
	if format, wants := r.GetBarcodeFormat(), model.FormatUPCA; format != wants {
		t.Fatalf("result format = %v, wants %v", format, wants)
	}
}

func TestMultiFormatUPCEANReader(t *testing.T) {
	hints := model.DecodeHints{
		model.DecodeHintPossibleFormats: []model.BarcodeFormat{
			model.FormatEAN13,
			model.FormatEAN8,
			model.FormatUPCA,
			model.FormatUPCE,
		},
	}
	reader := NewMultiFormatUPCEANReader(hints)

	tests := []struct {
		file   string
		text   string
		format model.BarcodeFormat
	}{
		{"testdata/ean13/1.png", "8413000065504", model.FormatEAN13},
		{"testdata/ean8/1.png", "48512343", model.FormatEAN8},
		{"testdata/upca/2.png", "036602301467", model.FormatUPCA},
		{"testdata/upce/1.png", "01234565", model.FormatUPCE},
	}
	for _, test := range tests {
		t.Run(test.file, func(t *testing.T) {
			img := testkit.NewBinaryBitmapFromFile(test.file)
			r, e := reader.Decode(img, hints)
			if e != nil {
				t.Fatalf("reader.Decode returns error: %+v", e)
			}
			if text := r.GetText(); text != test.text {
				t.Fatalf("result text = \"%v\", wants \"%v\"", text, test.text)
			}
			if format := r.GetBarcodeFormat(); format != test.format {
				t.Fatalf("result format = %v, wants %v", format, test.format)
			}
		})
	}
}

func TestCodabarReader_arrayContains(t *testing.T) {
	tests := []struct {
		key   byte
		wants bool
	}{
		{'A', true},
		{'B', true},
		{'C', true},
		{'D', true},
		{'0', false},
		{'9', false},
		{'-', false},
		{':', false},
		{'+', false},
	}
	for _, test := range tests {
		r := codabarArrayContains(codabarStartEndEncoding, test.key)
		if r != test.wants {
			t.Fatalf("arrayContains(%v) = %v, wants %v", test.key, r, test.wants)
		}
	}
}

func TestCodabarReader_toNarrowWidePattern(t *testing.T) {
	reader := NewCodaBarReader().(*codabarReader)
	reader.counters = []int{
		3, 3, 5, 6, 2, 5, 2,
		9, 1, 5, 1, 6, 3, 5,
		2, 1, 2, 1, 2, 1, 2,
		1, 2, 3,
	}
	reader.counterLength = len(reader.counters)

	tests := []struct {
		pos   int
		wants int
	}{
		{0, 16},
		{7, 5},
		{14, -1},
		{21, -1},
	}
	for _, test := range tests {
		r := reader.toNarrowWidePattern(test.pos)
		if r != test.wants {
			t.Fatalf("toNarrowWidePattern = %v, wants %v", r, test.wants)
		}
	}
}

func TestCodabarReader_setCounters(t *testing.T) {
	reader := NewCodaBarReader().(*codabarReader)
	e := reader.setCounters(testkit.NewBitArrayFromString("11111111111111111111"))
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("setCounters must be error, %T", e)
	}

	reader = NewCodaBarReader().(*codabarReader)
	e = reader.setCounters(testkit.NewBitArrayFromString("00001001110000100"))
	if e != nil {
		t.Fatalf("setCounters returns error: %v", e)
	}
	wants := []int{4, 1, 2, 3, 4, 1, 2}
	if !reflect.DeepEqual(reader.counters, wants) {
		t.Fatalf("counters = %v, wants %v", reader.counters, wants)
	}
}

func TestCodabarReader_findStartPattern(t *testing.T) {
	tests := []struct {
		label    string
		counters []int
		found    bool
		wants    int
	}{
		{
			"no pattern",
			[]int{1, 1, 1, 1, 1, 1, 1, 2, 2, 1, 1, 1, 1, 1},
			false, 0,
		},
		{
			"no quiet zone",
			[]int{1, 1, 1, 1, 1, 2, 2, 1, 2, 1, 1, 1, 1, 1},
			false, 0,
		},
		{
			"start A",
			[]int{1, 1, 5, 1, 1, 2, 2, 1, 2, 1, 1, 1, 1, 1},
			true, 3,
		},
		{
			"start B",
			[]int{1, 1, 1, 1, 5, 1, 2, 1, 2, 1, 1, 2, 1, 1},
			true, 5,
		},
		{
			"start C",
			[]int{5, 1, 1, 1, 2, 1, 2, 2, 1, 1, 1, 1, 1, 1},
			true, 1,
		},
		{
			"start D",
			[]int{5, 1, 1, 1, 2, 2, 2, 1, 1, 1, 1, 1, 1, 1},
			true, 1,
		},
		{
			"start 0",
			[]int{5, 1, 1, 1, 1, 1, 2, 2, 1, 1, 1, 1, 1, 1},
			false, 0,
		},
	}

	for _, test := range tests {
		reader := NewCodaBarReader().(*codabarReader)
		reader.counters = test.counters
		reader.counterLength = len(test.counters)

		r, e := reader.findStartPattern()
		if test.found {
			if e != nil {
				t.Fatalf("findStartPattern[%v] returns error: %v", test.label, e)
			}
			if r != test.wants {
				t.Fatalf("findStartPattern[%v] = %v, wants %v", test.label, r, test.wants)
			}
		} else {
			if _, ok := e.(model.NotFoundException); !ok {
				t.Fatalf("findStartPattern[%v] must be NotFoundException, %T", test.label, e)
			}
		}
	}
}

func TestCodabarReader_validatePattern(t *testing.T) {
	reader := NewCodaBarReader().(*codabarReader)

	reader.decodeRowResult = []byte{16, 1, 15}

	reader.counters = []int{
		10,
		1, 1, 2, 2, 1, 2, 1, 1,
		3, 1, 3, 1, 6, 2, 3, 1,
		1, 1, 2, 1, 2, 1, 2, 1,
	}
	reader.counterLength = len(reader.counters)
	e := reader.validatePattern(1)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("validatePattern must be NotFoundException, %T", e)
	}

	reader.counters = []int{
		10,
		1, 1, 2, 2, 1, 2, 1, 1,
		1, 1, 1, 1, 2, 2, 1, 1,
		1, 1, 2, 1, 2, 1, 2, 1,
	}
	reader.counterLength = len(reader.counters)
	e = reader.validatePattern(1)
	if e != nil {
		t.Fatalf("validatePattern returns error: %v", e)
	}
}

func TestCodabarReader_DecodeRow(t *testing.T) {
	reader := NewCodaBarReader().(*codabarReader)

	tests := []struct {
		label string
		row   string
	}{
		{"no white", "11111111111111111111"},
		{"no start", "00000101011001000000"},
		{"invalid pattern", "000001011001001010101010"},
		{"no quiet zone", "010110010010100100101101"},
		{"validate fail", "0000010110010010111011101111110011101001001011000001"},
		{"no end pattern", "000001011001001010101100100000"},
		{"start-end only", "0000010110010010101001100100000"},
	}
	for _, test := range tests {
		row := testkit.NewBitArrayFromString(test.row)
		_, e := reader.DecodeRow(10, row, nil)
		if _, ok := e.(model.NotFoundException); !ok {
			t.Fatalf("DecodeRow[%v] must be NotFoundException, %T", test.label, e)
		}
	}

	row := testkit.NewBitArrayFromString(
		"00000" + "10100110010" + "1100101010" + "1011001010" + "10110110110" + "10100100110" + "00000")
	points := []model.ResultPoint{model.NewResultPoint(5, 10), model.NewResultPoint(57, 10)}

	r, e := reader.DecodeRow(10, row, nil)
	if e != nil {
		t.Fatalf("DecodeRow returns error: %v", e)
	}
	if txt, wants := r.GetText(), "3$+"; txt != wants {
		t.Fatalf("text = \"%v\", wants \"%v\"", txt, wants)
	}
	if rps := r.GetResultPoints(); !reflect.DeepEqual(rps, points) {
		t.Fatalf("resultPoints = %v, wants %v", rps, points)
	}

	hints := model.DecodeHints{
		model.DecodeHintReturnCodabarStartEnd: true,
	}
	r, e = reader.DecodeRow(10, row, hints)
	if e != nil {
		t.Fatalf("DecodeRow returns error: %v", e)
	}
	if txt, wants := r.GetText(), "D3$+C"; txt != wants {
		t.Fatalf("text = \"%v\", wants \"%v\"", txt, wants)
	}
	if rps := r.GetResultPoints(); !reflect.DeepEqual(rps, points) {
		t.Fatalf("resultPoints = %v, wants %v", rps, points)
	}
}

func TestCodaBarReader(t *testing.T) {

	reader := NewCodaBarReader()
	tests := []struct {
		file     string
		wants    string
		metadata map[model.ResultMetadataType]interface{}
	}{
		{
			"testdata/codabar/01.png", "1234567890",
			map[model.ResultMetadataType]interface{}{
				model.MetadataSymbologyIdentifier: "]F0",
			},
		},
		{"testdata/codabar/02.png", "1234567890", nil},
		{"testdata/codabar/03.png", "294/586", nil},
		{"testdata/codabar/04.png", "123455", nil},
		{"testdata/codabar/09.png", "12345", nil},
		{"testdata/codabar/10.png", "123456", nil},
		{"testdata/codabar/11.png", "3419500", nil},
		{"testdata/codabar/12.png", "31117013206375", nil},
		{"testdata/codabar/13.png", "12345", nil},
		{"testdata/codabar/14.png", "31117013206375", nil},
		{"testdata/codabar/15.png", "123456789012", nil},
	}
	for _, test := range tests {
		testkit.TestFile(t, reader, test.file, test.wants, model.FormatCodabar, nil, test.metadata)
	}
}

func TestCodabarEncoder_encode(t *testing.T) {
	enc := codabarEncoder{}

	failtests := []string{
		"A123T",
		"E123B",
		"123*",
		"???",
	}
	for _, test := range failtests {
		_, e := enc.encode(test)
		if e == nil {
			t.Fatalf("encode(%v) must be error", test)
		}
	}
}

func TestCodabarWriter(t *testing.T) {
	writer := NewCodaBarWriter()

	tests := []struct {
		content string
		wants   string
	}{
		{
			"0",
			"00000" + "10110010010" + "1010100110" + "10110010010" + "0000",
		},
		{
			"T+N",
			"00000" + "10110010010" + "10110110110" + "10010010110" + "0000",
		},
		{
			"*-5$e",
			"00000" + "10100100110" + "1010011010" + "1101010010" + "1011001010" + "10100110010" + "0000",
		},
	}
	for _, test := range tests {
		testEncode(t, writer, model.FormatCodabar, test.content, test.wants)
	}
}

func TestCode128FindStartPattern(t *testing.T) {
	row := testkit.NewBitArrayFromString("00010000000110100100100100")
	_, e := code128FindStartPattern(row)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("code128FindStartPattern must be NotFoundException, %T", e)
	}

	row = testkit.NewBitArrayFromString("00010000011010000100100100100")
	r, e := code128FindStartPattern(row)
	if e != nil {
		t.Fatalf("code128FindStartPattern returns error: %v", e)
	}
	if r[0] != 9 {
		t.Fatalf("pattern start = %v, expect 9", r[0])
	}
	if r[1] != 20 {
		t.Fatalf("pattern end = %v, epxpect 20", r[1])
	}
	if r[2] != code128CODE_START_A {
		t.Fatalf("start code = %v, expect %v", r[2], code128CODE_CODE_A)
	}

	row = testkit.NewBitArrayFromString("0010000000000011110011000011000000001100111001111")
	r, e = code128FindStartPattern(row)
	if e != nil {
		t.Fatalf("code128FindStartPattern returns error: %v", e)
	}
	if r[0] != 14 {
		t.Fatalf("pattern start = %v, expect 14", r[0])
	}
	if r[1] != 36 {
		t.Fatalf("pattern end = %v, epxpect 36", r[1])
	}
	if r[2] != code128CODE_START_B {
		t.Fatalf("start code = %v, expect %v", r[2], code128CODE_CODE_B)
	}

	row = testkit.NewBitArrayFromString("011010011100100")
	r, e = code128FindStartPattern(row)
	if e != nil {
		t.Fatalf("code128FindStartPattern returns error: %v", e)
	}
	if r[0] != 1 {
		t.Fatalf("pattern start = %v, expect 1", r[0])
	}
	if r[1] != 12 {
		t.Fatalf("pattern end = %v, epxpect 12", r[1])
	}
	if r[2] != code128CODE_START_C {
		t.Fatalf("start code = %v, expect %v", r[2], code128CODE_CODE_C)
	}
}

func TestCode128DecodeCode(t *testing.T) {
	counters := make([]int, 6)

	row := testkit.NewBitArrayFromString("10101")
	_, e := code128DecodeCode(row, counters, 0)
	if e == nil {
		t.Fatalf("code128DecodeCode must be error")
	}

	row = testkit.NewBitArrayFromString("1010101")
	_, e = code128DecodeCode(row, counters, 0)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("code128DecodeCode must be NotFoundException, %T", e)
	}

	row = testkit.NewBitArrayFromString("110011011001")
	r, e := code128DecodeCode(row, counters, 0)
	if e != nil {
		t.Fatalf("code128DecodeCode returns error: %v", e)
	}
	if r != 1 {
		t.Fatalf("code128DecodeCode = %v, expect 1", r)
	}
}

func TestCode128Reader_DecodeRowFail(t *testing.T) {
	dec := NewCode128Reader().(*code128Reader)

	row := testkit.NewBitArrayFromString("00010000000110100100100100")
	_, e := dec.DecodeRow(10, row, nil)
	if e == nil {
		t.Fatalf("DecodeRow must be error")
	}

	row = testkit.NewBitArrayFromString("00010000011010000100101010101")
	_, e = dec.DecodeRow(10, row, nil)
	if e == nil {
		t.Fatalf("DecodeRow must be error")
	}

	row = testkit.NewBitArrayFromString("00010000011010010000110100001001")
	_, e = dec.DecodeRow(10, row, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("DecodeRow must be FormatException, %T", e)
	}

	row = testkit.NewBitArrayFromString("0000000" + "11010000100" +
		"1100011101011" + "000001")
	_, e = dec.DecodeRow(10, row, nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("DecodeRow must be NotFoundException, %T", e)
	}

	row = testkit.NewBitArrayFromString("0000000" + "11010000100" +
		"11001101100" +
		"1100011101011" + "00000001")
	_, e = dec.DecodeRow(10, row, nil)
	if _, ok := e.(model.ChecksumException); !ok {
		t.Fatalf("DecodeRow must be ChecksumException, %T", e)
	}

	row = testkit.NewBitArrayFromString("0000000" + "11010000100" +
		"1100011101011" + "00000001")
	_, e = dec.DecodeRow(10, row, nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("DecodeRow must be NotFoundException, %T", e)
	}
}

func TestCode128Reader_DecodeRowCodeA(t *testing.T) {
	dec := NewCode128Reader().(*code128Reader)
	hint := model.DecodeHints{
		model.DecodeHintAssumeGS1: true,
	}

	row := testkit.NewBitArrayFromString("0000000" + "11010000100" +
		"11110101110" + "11001101100" + "10000110010" +
		"11110101110" + "11110101000" + "10111100010" +
		"11101011110" + "11101011110" + "11001101100" + "10010110000" +
		"11101011110" + "11101011110" + "11001101100" +
		"11110100010" + "10010110000" +
		"10111101110" + "10010110000" + "11101011110" +
		"10111011110" + "11011001100" + "11101011110" +
		"10001111010" +
		"1100011101011" + "00000001")
	r, e := dec.DecodeRow(10, row, hint)
	expTxt := "]C1!\n\x1d\xa1\x81!aa00"
	expRaw := []byte{
		103, 102, 1, 74, 102, 97, 96, 101, 101, 1, 65, 101, 101, 1,
		98, 65, 100, 65, 101, 99, 0, 101, 79, 106,
	}
	if e != nil {
		t.Fatalf("DecodeRow returns error: %v", e)
	}
	if format := r.GetBarcodeFormat(); format != model.FormatCode128 {
		t.Fatalf("format = %v, expect %v", format, model.FormatCode128)
	}
	if txt := r.GetText(); txt != expTxt {
		t.Fatalf("text = \"%v\", expect \"%v\"", txt, expTxt)
	}
	if raw := r.GetRawBytes(); !reflect.DeepEqual(raw, expRaw) {
		t.Fatalf("rawBytes = %v, expect %v", raw, expRaw)
	}
	rps := r.GetResultPoints()
	if x, y := rps[0].GetX(), rps[0].GetY(); x != 12.5 || y != 10 {
		t.Fatalf("resultPoint[0] = (%v,%v), expect(12.5,10)", x, y)
	}
	rps = r.GetResultPoints()
	if x, y := rps[1].GetX(), rps[1].GetY(); x != 265.5 || y != 10 {
		t.Fatalf("resultPoint[0] = (%v,%v), expect(265.5,10)", x, y)
	}
}

func TestCode128Reader_DecodeRowSymbologyIdentifier(t *testing.T) {
	fmt.Println("====DecodeRowSymbologyIdentifier====")

	dec := NewCode128Reader().(*code128Reader)
	hint := model.DecodeHints{
		model.DecodeHintAssumeGS1: true,
	}

	tests := []struct {
		symbology string
		bits      string
	}{
		{
			"]C1", "0000000" + "11010000100" +
				"11110101110" +
				"11110101110" +
				"1100011101011" + "00000001",
		},
		{
			"]C2", "0000000" + "11010000100" +
				"10100011000" + "11110101110" +
				"11011000110" +
				"1100011101011" + "00000001",
		},
		{
			"]C4", "0000000" + "11010000100" +
				"10100011000" + "11110101000" +
				"11011100100" +
				"1100011101011" + "00000001",
		},
		{
			"]C1", "0000000" + "11010010000" +
				"11110101110" +
				"11011001100" +
				"1100011101011" + "00000001",
		},
		{
			"]C2", "0000000" + "11010010000" +
				"10100011000" + "11110101110" +
				"11000110110" +
				"1100011101011" + "00000001",
		},
		{
			"]C4", "0000000" + "11010010000" +
				"10100011000" + "11110101000" +
				"11001110100" +
				"1100011101011" + "00000001",
		},
		{
			"]C1", "0000000" + "11010011100" +
				"11110101110" +
				"11001101100" +
				"1100011101011" + "00000001",
		},
		{
			"]C2", "0000000" + "11010000100" +
				"10100011000" + "10111011110" + "11110101110" +
				"11001110100" +
				"1100011101011" + "00000001",
		},
	}
	for _, test := range tests {
		row := testkit.NewBitArrayFromString(test.bits)
		r, e := dec.DecodeRow(10, row, hint)
		if e != nil {
			t.Fatalf("DecodeRow (symbology=%v) error: %v", test.symbology, e)
		}
		symbology, ok := r.GetResultMetadata()[model.MetadataSymbologyIdentifier].(string)
		if !ok {
			t.Fatalf("DecodeRow (symbology=%v) metadata not contains SIMBOLOGY_IDENTIFIER", test.symbology)
		}
		if symbology != test.symbology {
			t.Fatalf(
				"DecodeRow (symbology=%v) metadata[SIMBOLOGY_IDENTIFIER] = %v, wants %v",
				test.symbology, symbology, test.symbology)
		}
	}
}

func TestCode128Reader_DecodeRowCodeB(t *testing.T) {
	dec := NewCode128Reader().(*code128Reader)
	hint := model.DecodeHints{
		model.DecodeHintAssumeGS1: true,
	}

	row := testkit.NewBitArrayFromString("0000000" + "11010010000" +
		"11110101110" + "11001101100" + "10010110000" +
		"11110101110" + "11110101000" + "10111100010" +
		"10111101110" + "10111101110" + "11001101100" +
		"10111101110" + "10111101110" + "11001101100" +
		"11110100010" + "10000110010" +
		"11101011110" + "10000110010" + "10111101110" +
		"10111011110" + "11011001100" + "10111101110" +
		"11001011100" +
		"1100011101011" + "00000001")
	r, e := dec.DecodeRow(10, row, hint)
	expTxt := "]C1!a\x1d\xa1!\n\n00"
	expRaw := []byte{
		104, 102, 1, 65, 102, 97, 96, 100, 100, 1, 100, 100, 1,
		98, 74, 101, 74, 100, 99, 0, 100, 19, 106,
	}
	if e != nil {
		t.Fatalf("DecodeRow returns error: %v", e)
	}
	if format := r.GetBarcodeFormat(); format != model.FormatCode128 {
		t.Fatalf("format = %v, expect %v", format, model.FormatCode128)
	}
	if txt := r.GetText(); txt != expTxt {
		t.Fatalf("text = \"%v\", expect \"%v\"", txt, expTxt)
	}
	if raw := r.GetRawBytes(); !reflect.DeepEqual(raw, expRaw) {
		t.Fatalf("rawBytes = %v, expect %v", raw, expRaw)
	}
	rps := r.GetResultPoints()
	if x, y := rps[0].GetX(), rps[0].GetY(); x != 12.5 || y != 10 {
		t.Fatalf("resultPoint[0] = (%v,%v), expect(12.5,10)", x, y)
	}
	rps = r.GetResultPoints()
	if x, y := rps[1].GetX(), rps[1].GetY(); x != 254.5 || y != 10 {
		t.Fatalf("resultPoint[0] = (%v,%v), expect(254.5,10)", x, y)
	}
}

func TestCode128Reader_DecodeRowCodeC(t *testing.T) {
	dec := NewCode128Reader().(*code128Reader)
	hint := model.DecodeHints{
		model.DecodeHintAssumeGS1: true,
	}

	row := testkit.NewBitArrayFromString("0000000" + "11010011100" +
		"11110101110" + "10111011110" + "11110101110" +
		"11101011110" + "10000110010" + "10111011110" +
		"10111101110" + "10010110000" + "10111011110" +
		"10110000100" +
		"1100011101011" + "00000001")
	r, e := dec.DecodeRow(10, row, hint)
	expTxt := "]C199\x1d\na"
	expRaw := []byte{
		105, 102, 99, 102, 101, 74, 99, 100, 65, 99, 70, 106,
	}
	if e != nil {
		t.Fatalf("DecodeRow returns error: %v", e)
	}
	if format := r.GetBarcodeFormat(); format != model.FormatCode128 {
		t.Fatalf("format = %v, expect %v", format, model.FormatCode128)
	}
	if txt := r.GetText(); txt != expTxt {
		t.Fatalf("text = \"%v\", expect \"%v\"", txt, expTxt)
	}
	if raw := r.GetRawBytes(); !reflect.DeepEqual(raw, expRaw) {
		t.Fatalf("rawBytes = %v, expect %v", raw, expRaw)
	}
	rps := r.GetResultPoints()
	if x, y := rps[0].GetX(), rps[0].GetY(); x != 12.5 || y != 10 {
		t.Fatalf("resultPoint[0] = (%v,%v), expect(12.5,10)", x, y)
	}
	rps = r.GetResultPoints()
	if x, y := rps[1].GetX(), rps[1].GetY(); x != 133.5 || y != 10 {
		t.Fatalf("resultPoint[0] = (%v,%v), expect(133.5,10)", x, y)
	}
}

func TestCode128Reader(t *testing.T) {
	reader := NewCode128Reader()
	format := model.FormatCode128
	harder := model.DecodeHints{
		model.DecodeHintTryHarder: true,
	}

	tests := []struct {
		file     string
		wants    string
		hints    model.DecodeHints
		metadata map[model.ResultMetadataType]interface{}
	}{

		{
			"testdata/code128/1.png", "168901", nil,
			map[model.ResultMetadataType]interface{}{
				model.MetadataSymbologyIdentifier: "]C1",
			},
		},
		{
			"testdata/code128/2.png", "Code 128", nil,
			map[model.ResultMetadataType]interface{}{
				model.MetadataSymbologyIdentifier: "]C0",
			},
		},

		{"testdata/code128/01.png", "005-3379497200006", nil, nil},
		{"testdata/code128/02.png", "005-3379497200006", nil, nil},
		{"testdata/code128/03.png", "005-3379497200006", nil, nil},
		{"testdata/code128/04.png", "005-3379497200006", nil, nil},
		{"testdata/code128/05.png", "15182881", nil, nil},
		{"testdata/code128/06.png", "15182881", nil, nil},
		{"testdata/code128/07.png", "15182881", nil, nil},
		{"testdata/code128/08.png", "15182881", nil, nil},
		{"testdata/code128/09.png", "CNK8181G2C", harder, nil},
		{"testdata/code128/10.png", "CNK8181G2C", nil, nil},
		{"testdata/code128/11.png", "CNK8181G2C", nil, nil},
		{"testdata/code128/12.png", "CNK8181G2C", harder, nil},
		{"testdata/code128/13.png", "1PEF224A4", nil, nil},
		{"testdata/code128/14.png", "1PEF224A4", nil, nil},
		{"testdata/code128/15.png", "1PEF224A4", nil, nil},
		{"testdata/code128/16.png", "1PEF224A4", nil, nil},
		{"testdata/code128/17.png", "FW727", nil, nil},
		{"testdata/code128/18.png", "FW727", nil, nil},
		{"testdata/code128/19.png", "FW727", nil, nil},
		{"testdata/code128/20.png", "FW727", nil, nil},
		{"testdata/code128/21.png", "005-3354174500018", nil, nil},
		{"testdata/code128/22.png", "005-3354174500018", nil, nil},
		{"testdata/code128/23.png", "005-3354174500018", nil, nil},
		{"testdata/code128/24.png", "005-3354174500018", nil, nil},
		{"testdata/code128/25.png", "31001171800000017989625355702636", nil, nil},
		{"testdata/code128/26.png", "31001171800000017989625355702636", nil, nil},
		{"testdata/code128/27.png", "31001171800000017989625355702636", nil, nil},
		{"testdata/code128/28.png", "31001171800000017989625355702636", nil, nil},
		{"testdata/code128/29.png", "42094043", nil, nil},

		{"testdata/code128/31.png", "42094043", nil, nil},
		{"testdata/code128/32.png", "42094043", nil, nil},
		{"testdata/code128/33.png", "30885909173823", nil, nil},
		{"testdata/code128/34.png", "30885909173823", nil, nil},
		{"testdata/code128/35.png", "30885909173823", nil, nil},
		{"testdata/code128/36.png", "30885909173823", nil, nil},
		{"testdata/code128/37.png", "FGGQ6D1", harder, nil},
		{"testdata/code128/38.png", "FGGQ6D1", nil, nil},
		{"testdata/code128/39.png", "FGGQ6D1", nil, nil},
		{"testdata/code128/40.png", "FGGQ6D1", nil, nil},
	}
	for _, test := range tests {
		testkit.TestFile(t, reader, test.file, test.wants, format, test.hints, test.metadata)
	}
}

func TestCode128CType_String(t *testing.T) {
	if s := code128CType_UNCODABLE.String(); s != "UNCODABLE" {
		t.Fatalf("code128CType_UNCODABLE string=\"%s\", expect \"UNCODABLE\"", s)
	}
	if s := code128CType_ONE_DIGIT.String(); s != "ONE_DIGIT" {
		t.Fatalf("code128CType_ONE_DIGIT string=\"%s\", expect \"ONE_DIGIT\"", s)
	}
	if s := code128CType_TWO_DIGITS.String(); s != "TWO_DIGITS" {
		t.Fatalf("code128CType_TWO_DIGITS string=\"%s\", expect \"TWO_DIGITS\"", s)
	}
	if s := code128CType_FNC_1.String(); s != "FNC_1" {
		t.Fatalf("code128CType_FNC_1 string=\"%s\", expect \"FNC_1\"", s)
	}
	if s := code128CType(-1).String(); s != "" {
		t.Fatalf("code128CType(-1) string=\"%s\", expect \"\"", s)
	}
}

func TestCode128FindCType(t *testing.T) {
	ctype := code128FindCType([]rune("abcd"), 4)
	if ctype != code128CType_UNCODABLE {
		t.Fatalf("code128FindCType = %v, expect %v", ctype, code128CType_UNCODABLE)
	}

	ctype = code128FindCType([]rune("\u00f1"), 0)
	if ctype != code128CType_FNC_1 {
		t.Fatalf("code128FindCType = %v, expect %v", ctype, code128CType_FNC_1)
	}

	ctype = code128FindCType([]rune("abc"), 0)
	if ctype != code128CType_UNCODABLE {
		t.Fatalf("code128FindCType = %v, expect %v", ctype, code128CType_UNCODABLE)
	}

	ctype = code128FindCType([]rune("abc0"), 3)
	if ctype != code128CType_ONE_DIGIT {
		t.Fatalf("code128FindCType = %v, expect %v", ctype, code128CType_ONE_DIGIT)
	}

	ctype = code128FindCType([]rune("abc0a"), 3)
	if ctype != code128CType_ONE_DIGIT {
		t.Fatalf("code128FindCType = %v, expect %v", ctype, code128CType_ONE_DIGIT)
	}

	ctype = code128FindCType([]rune("abc00"), 3)
	if ctype != code128CType_TWO_DIGITS {
		t.Fatalf("code128FindCType = %v, expect %v", ctype, code128CType_TWO_DIGITS)
	}
}

func TestCode128ChooseCode(t *testing.T) {
	r := code128ChooseCode([]rune("0a"), 0, code128CODE_CODE_A)
	expect := code128CODE_CODE_A
	if r != expect {
		t.Fatalf("chooseCode = %v, expect %v", r, expect)
	}

	r = code128ChooseCode([]rune("0a)"), 0, code128CODE_CODE_C)
	expect = code128CODE_CODE_B
	if r != expect {
		t.Fatalf("chooseCode = %v, expect %v", r, expect)
	}

	r = code128ChooseCode([]rune("\x00"), 0, code128CODE_CODE_B)
	expect = code128CODE_CODE_A
	if r != expect {
		t.Fatalf("chooseCode = %v, expect %v", r, expect)
	}

	r = code128ChooseCode([]rune("A"), 0, code128CODE_CODE_A)
	expect = code128CODE_CODE_A
	if r != expect {
		t.Fatalf("chooseCode = %v, expect %v", r, expect)
	}

	r = code128ChooseCode([]rune("A"), 0, code128CODE_CODE_C)
	expect = code128CODE_CODE_B
	if r != expect {
		t.Fatalf("chooseCode = %v, expect %v", r, expect)
	}

	r = code128ChooseCode([]rune("00"), 0, code128CODE_CODE_C)
	expect = code128CODE_CODE_C
	if r != expect {
		t.Fatalf("chooseCode = %v, expect %v", r, expect)
	}

	r = code128ChooseCode([]rune("\u00f1"), 0, code128CODE_CODE_A)
	expect = code128CODE_CODE_A
	if r != expect {
		t.Fatalf("chooseCode = %v, expect %v", r, expect)
	}

	r = code128ChooseCode([]rune("\u00f1"), 0, code128CODE_CODE_B)
	expect = code128CODE_CODE_B
	if r != expect {
		t.Fatalf("chooseCode = %v, expect %v", r, expect)
	}

	r = code128ChooseCode([]rune("012a"), 0, code128CODE_CODE_B)
	expect = code128CODE_CODE_B
	if r != expect {
		t.Fatalf("chooseCode = %v, expect %v", r, expect)
	}

	r = code128ChooseCode([]rune("01\u00f123"), 0, code128CODE_CODE_B)
	expect = code128CODE_CODE_C
	if r != expect {
		t.Fatalf("chooseCode = %v, expect %v", r, expect)
	}

	r = code128ChooseCode([]rune("01\u00f10a"), 0, code128CODE_CODE_B)
	expect = code128CODE_CODE_B
	if r != expect {
		t.Fatalf("chooseCode = %v, expect %v", r, expect)
	}

	r = code128ChooseCode([]rune("0123456a"), 0, code128CODE_CODE_B)
	expect = code128CODE_CODE_B
	if r != expect {
		t.Fatalf("chooseCode = %v, expect %v", r, expect)
	}

	r = code128ChooseCode([]rune("01234567a"), 0, code128CODE_CODE_B)
	expect = code128CODE_CODE_C
	if r != expect {
		t.Fatalf("chooseCode = %v, expect %v", r, expect)
	}

	r = code128ChooseCode([]rune("00"), 0, 0)
	expect = code128CODE_CODE_C
	if r != expect {
		t.Fatalf("chooseCode = %v, expect %v", r, expect)
	}

	r = code128ChooseCode([]rune("\u00f100"), 0, 0)
	expect = code128CODE_CODE_C
	if r != expect {
		t.Fatalf("chooseCode = %v, expect %v", r, expect)
	}

	r = code128ChooseCode([]rune("\u00f10a"), 0, 0)
	expect = code128CODE_CODE_B
	if r != expect {
		t.Fatalf("chooseCode = %v, expect %v", r, expect)
	}
}

func TestCode128Encoder_encode(t *testing.T) {
	enc := code128Encoder{}

	_, e := enc.encode("")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	_, e = enc.encode("012345678901234567890123456789012345678901234567890123456789012345678901234567890")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	_, e = enc.encode("\x80")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	r, e := enc.encode("\n\u00f1\u00f2\u00f3\u00f41\n")
	expect := []bool{
		true, true, false, true, false, false, false, false, true, false, false,
		true, false, false, false, false, true, true, false, false, true, false,
		true, true, true, true, false, true, false, true, true, true, false,
		true, true, true, true, false, true, false, true, false, false, false,
		true, false, true, true, true, true, false, false, false, true, false,
		true, true, true, false, true, false, true, true, true, true, false,
		true, false, false, true, true, true, false, false, true, true, false,
		true, false, false, false, false, true, true, false, false, true, false,
		true, true, false, false, true, true, true, false, false, true, false,
		true, true, false, false, false, true, true, true, false, true, false, true, true,
	}
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode = %v, expect %v", r, expect)
	}

	r, e = enc.encode("a\u00f1\u00f2\u00f3\u00f4a")
	expect = []bool{
		true, true, false, true, false, false, true, false, false, false, false,
		true, false, false, true, false, true, true, false, false, false, false,
		true, true, true, true, false, true, false, true, true, true, false,
		true, true, true, true, false, true, false, true, false, false, false,
		true, false, true, true, true, true, false, false, false, true, false,
		true, false, true, true, true, true, false, true, true, true, false,
		true, false, false, true, false, true, true, false, false, false, false,
		true, false, false, true, true, true, true, false, true, false, false,
		true, true, false, false, false, true, true, true, false, true, false, true, true,
	}
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode = %v, expect %v", r, expect)
	}

	r, e = enc.encode("00a\n")
	expect = []bool{
		true, true, false, true, false, false, true, true, true, false, false,
		true, true, false, true, true, false, false, true, true, false, false,
		true, false, true, true, true, true, false, true, true, true, false,
		true, false, false, true, false, true, true, false, false, false, false,
		true, true, true, false, true, false, true, true, true, true, false,
		true, false, false, false, false, true, true, false, false, true, false,
		true, false, false, false, true, true, false, false, false, true, false,
		true, true, false, false, false, true, true, true, false, true, false, true, true,
	}
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode = %v, expect %v", r, expect)
	}
}

func TestCode128Writer(t *testing.T) {
	writer := NewCode128Writer()
	format := model.FormatCode128

	testEncode(t, writer, format,
		"Code128-012345",
		"00000"+"11010010000"+
			"10001000110"+"10001111010"+"10000100110"+"10110010000"+
			"10011100110"+"11001110010"+"11101001100"+"10011011100"+
			"10111011110"+"11001101100"+"11101101110"+"10111011000"+
			"11011100010"+
			"1100011101011"+"00000")
}

func TestCode128WriterFnc3(t *testing.T) {
	enc := code128Encoder{}
	data := "\u00f3FOO"
	expect := []bool{
		true, true, false, true, false, false, true, false, false, false, false,
		true, false, true, true, true, true, false, false, false, true, false,
		true, false, false, false, true, true, false, false, false, true, false,
		true, false, false, false, true, true, true, false, true, true, false,
		true, false, false, false, true, true, true, false, true, true, false,
		true, true, false, true, true, true, true, false, true, true, false,
		true, true, false, false, false, true, true, true, false, true, false, true, true,
	}

	r, e := enc.encode(data)
	if e != nil {
		t.Fatalf("encode = %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode = %v, expect %v", r, expect)
	}
}

func TestCode128WriterForceCodeSetFailure(t *testing.T) {
	enc := code128Encoder{}

	tests := []struct {
		toEncode string
		codeset  string
	}{
		{"ASDFx0123", "A"},
		{"ASdf\00123", "B"},
		{"123a5678", "C"},
		{"123\u00f2a678", "C"},
		{"123456789", "C"},
		{"123456789", "D"},
	}
	for _, test := range tests {
		hints := model.EncodeHints{
			model.EncodeHintForceCodeSet: test.codeset,
		}
		_, e := enc.encodeWithHints(test.toEncode, hints)
		if e == nil {
			t.Fatalf("encode %q with force code %q must be error", test.toEncode, test.codeset)
		}
	}
}

func TestCode128WriterWithForceCodeSet(t *testing.T) {
	enc := code128Encoder{}

	tests := []struct {
		toEncode string
		codeset  string
		expected string
	}{
		{
			"AB123", "A",
			"11010000100" + "10100011000" + "10001011000" + "10011100110" + "11001110010" + "11001011100" + "11001000100" + "1100011101011",
		},
		{
			"1234", "B",
			"11010010000" + "10011100110" + "11001110010" + "11001011100" + "11001001110" + "11110010010" + "1100011101011",
		},
	}
	for _, test := range tests {
		hints := model.EncodeHints{
			model.EncodeHintForceCodeSet: test.codeset,
		}
		r, e := enc.encodeWithHints(test.toEncode, hints)
		if e != nil {
			t.Fatalf("encode(%q, %q): %v", test.toEncode, test.codeset, e)
		}
		if lr, le := len(r), len(test.expected); lr != le {
			t.Fatalf("encode(%q, %q): len(ret) = %v, wants %v", test.toEncode, test.codeset, lr, le)
		}
		for i := range r {
			ex := test.expected[i] == '1'
			if r[i] != ex {
				t.Fatalf("encode(%q, %q) [%v] = %v, wants %v", test.toEncode, test.codeset, i, r[i], ex)
			}
		}
	}
}

func TestCode39DecodeExtended(t *testing.T) {
	for _, str := range []string{"+0", "$0", "%0", "/0"} {
		_, e := code39DecodeExtended([]byte(str))
		if _, ok := e.(model.FormatException); !ok {
			t.Fatalf("code39DecodeExtended(\"%v\") must be FormatException, %T", str, e)
		}
	}

	str := "0+A$J/A/O/Z%A%F%K%P%U%V%W%X%Y%Z"
	expect := "0a\n!/:\x1b;[{\x00@`\x7f\x7f\x7f"
	r, e := code39DecodeExtended([]byte(str))
	if e != nil {
		t.Fatalf("code39DecodeExtended returns error: %v", e)
	}
	if r != expect {
		t.Fatalf("code39DecodeExtended = \"%v\", expect = \"%v\"", r, expect)
	}
}

func TestCode39PatternToChar(t *testing.T) {
	_, e := code39PatternToChar(0x30)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("code39PatternToChar must be NotFoundException, %T", e)
	}

	c, e := code39PatternToChar(0x94)
	if e != nil {
		t.Fatalf("code39PatternToChar returns error: %v", e)
	}
	if c != '*' {
		t.Fatalf("code39PatternToChar = '%c', expect '%c'", c, '*')
	}

	c, e = code39PatternToChar(0x0D0)
	if e != nil {
		t.Fatalf("code39PatternToChar returns error: %v", e)
	}
	if c != 'Z' {
		t.Fatalf("code39PatternToChar = '%c', expect '%c'", c, 'Z')
	}
}

func TestCode39ToNarrowWidePattern(t *testing.T) {

	counters := []int{1, 2, 2, 2, 2, 1, 1, 1, 1}
	r := code39ToNarrowWidePattern(counters)
	if r != -1 {
		t.Fatalf("code39ToNarrowWidePattern = %v expect -1", r)
	}

	counters = []int{4, 2, 2, 1, 1, 1, 1, 1, 1}
	r = code39ToNarrowWidePattern(counters)
	if r != -1 {
		t.Fatalf("code39ToNarrowWidePattern = %v expect -1", r)
	}

	counters = []int{3, 7, 3, 2, 6, 4, 6, 3, 3}
	r = code39ToNarrowWidePattern(counters)
	if r != code39AsteriskEncoding {
		t.Fatalf("code39ToNarrowWidePattern = %v, expect %v", r, code39AsteriskEncoding)
	}
}

func TestCode39FindAsteriskPattern(t *testing.T) {
	counters := make([]int, 9)

	src := testkit.NewBitArrayFromString("000110100000010110110110100000011111")
	_, _, e := code39FindAsteriskPattern(src, counters)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("code39FindAsteriskPattern must be NotFoundException, %T", e)
	}

	for i := range counters {
		counters[i] = 0
	}

	src = testkit.NewBitArrayFromString("0001101000000100101101101010100011111")
	l, r, e := code39FindAsteriskPattern(src, counters)
	if e != nil {
		t.Fatalf("code39FindAsteriskPattern returns error: %v", e)
	}
	if l != 13 || r != 25 {
		t.Fatalf("code39FindAsteriskPattern = %v-%v, expect 13-25", l, r)
	}
}

func TestCode39Reader_DecodeRow(t *testing.T) {
	dec := NewCode39Reader().(*code39Reader)

	src := testkit.NewBitArrayFromString("0000000")
	_, e := dec.DecodeRow(1, src, nil)
	if e == nil {
		t.Fatalf("DecodeRow must be error")
	}

	src = testkit.NewBitArrayFromString("000" + "1001011011010")
	_, e = dec.DecodeRow(1, src, nil)
	if e == nil {
		t.Fatalf("DecodeRow must be error")
	}

	src = testkit.NewBitArrayFromString("000" + "1001011011010" + "1010101010")
	_, e = dec.DecodeRow(1, src, nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("DecodeRow must be NotFoundException, %T", e)
	}

	src = testkit.NewBitArrayFromString("000" + "1001011011010" + "1101101101010")
	_, e = dec.DecodeRow(1, src, nil)
	if e == nil {
		t.Fatalf("DecodeRow must be error")
	}

	src = testkit.NewBitArrayFromString("000" + "1001011011010" + "1001011011010" + "001")
	_, e = dec.DecodeRow(1, src, nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("DecodeRow must be NotFoundException, %T", e)
	}

	src = testkit.NewBitArrayFromString("000" + "1001011011010" + "1001011011010" + "00")
	_, e = dec.DecodeRow(1, src, nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("DecodeRow must be NotFoundException, %T", e)
	}

	src = testkit.NewBitArrayFromString("000" + "1001011011010" + "1101010010110" + "1001011011010" + "000")
	r, e := dec.DecodeRow(1, src, nil)
	if e != nil {
		t.Fatalf("DecodeRow returns error: %v", e)
	}
	if txt := r.GetText(); txt != "A" {
		t.Fatalf("text = \"%v\", expect \"A\"", txt)
	}
	if format := r.GetBarcodeFormat(); format != model.FormatCode39 {
		t.Fatalf("format = %v, expect %v", format, model.FormatCode39)
	}
	rps := r.GetResultPoints()
	if x, y := rps[0].GetX(), rps[0].GetY(); x != 9 || y != 1 {
		t.Fatalf("ResultPoint[0] = (%v,%v), expect (9,1)", x, y)
	}
	if x, y := rps[1].GetX(), rps[1].GetY(); x != 35 || y != 1 {
		t.Fatalf("ResultPoint[0] = (%v,%v), expect (35,1)", x, y)
	}
}

func TestCode39Reader_DecodeRowWithExtendedModeCheckDigit(t *testing.T) {
	dec := NewCode39ReaderWithFlags(true, true).(*code39Reader)

	src := testkit.NewBitArrayFromString("000" + "1001011011010" +
		"1101010010110" + "1101010010110" + "1101010010110" +
		"1001011011010" + "000")
	_, e := dec.DecodeRow(1, src, nil)
	if _, ok := e.(model.ChecksumException); !ok {
		t.Fatalf("DecodeRow must be ChecksumException, %T", e)
	}

	src = testkit.NewBitArrayFromString("000" + "1001011011010" +
		"1001010010010" + "1010011011010" + "1001010010010" +
		"1001011011010" + "000")
	_, e = dec.DecodeRow(1, src, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("DecodeRow must be FormatException, %T", e)
	}

	expect := "1a@"
	src = testkit.NewBitArrayFromString("000" + "1001011011010" +
		"1101001010110" + "1001010010010" + "1101010010110" +
		"1010010010010" + "1001101010110" + "1001001001010" +
		"1001011011010" + "000")
	r, e := dec.DecodeRow(1, src, nil)
	if e != nil {
		t.Fatalf("DecodeRow returns error: %v", e)
	}
	if txt := r.GetText(); txt != expect {
		t.Fatalf("text = \"%v\", expect \"%v\"", txt, expect)
	}
}

func TestCode39Reader(t *testing.T) {

	format := model.FormatCode39

	reader := NewCode39Reader()
	tests := []struct {
		file     string
		wants    string
		metadata map[model.ResultMetadataType]interface{}
	}{
		{
			"testdata/code39/1-1.png", "TEST-SHEET",
			map[model.ResultMetadataType]interface{}{
				model.MetadataSymbologyIdentifier: "]A0",
			},
		},
		{"testdata/code39/1-2.png", " WWW.CITRONSOFT.COM ", nil},
		{"testdata/code39/1-3.png", "MOROVIA", nil},
		{"testdata/code39/1-4.png", "ABC123", nil},
		{"testdata/code39/01.png", "165627", nil},
		{"testdata/code39/02.png", "165627", nil},
		{"testdata/code39/03.png", "001EC947D49B", nil},
		{"testdata/code39/04.png", "001EC947D49B", nil},
		{"testdata/code39/05.png", "001EC947D49B", nil},
		{"testdata/code39/06.png", "165340", nil},
		{"testdata/code39/07.png", "165340", nil},
		{"testdata/code39/08.png", "165340", nil},
		{"testdata/code39/09.png", "165340", nil},
		{"testdata/code39/10.png", "001EC94767E0", nil},
		{"testdata/code39/11.png", "001EC94767E0", nil},
		{"testdata/code39/12.png", "001EC94767E0", nil},
		{"testdata/code39/13.png", "001EC94767E0", nil},
		{"testdata/code39/14.png", "404785", nil},
		{"testdata/code39/15.png", "404785", nil},
		{"testdata/code39/16.png", "404785", nil},
		{"testdata/code39/17.png", "404785", nil},
	}
	for _, test := range tests {
		testkit.TestFile(t, reader, test.file, test.wants, format, nil, test.metadata)
	}

	reader = NewCode39ReaderWithFlags(false, true)
	testkit.TestFile(t, reader, "testdata/code39/2-1.png", "Extended !?*#", format, nil, nil)
	testkit.TestFile(t, reader, "testdata/code39/2-2.png", "12ab", format, nil, nil)
}

func TestCode39ToIntArray(t *testing.T) {
	arr := make([]int, 9)
	code39ToIntArray(0x034, arr)
	expect := []int{1, 1, 1, 2, 2, 1, 2, 1, 1}
	if !reflect.DeepEqual(arr, expect) {
		t.Fatalf("code39ToIntArray = %v, expect %v", arr, expect)
	}
}

func TestCode39TryToConvertToExtendedMode(t *testing.T) {
	_, e := code39TryToConvertToExtendedMode("\x80")
	if e == nil {
		t.Fatalf("code39TryToConvertToExtendedMode must be error")
	}

	r, e := code39TryToConvertToExtendedMode("\x00 @`\n\x1b!:1;A[a{\x7f")
	expect := "%U %V%W$J%A/A/Z1%FA%K+A%P%T"
	if e != nil {
		t.Fatalf("code39TryToConvertToExtendedMode returns error: %v", e)
	}
	if r != expect {
		t.Fatalf("code39TryToConvertToExtendedMode = \"%v\", expect \"%v\"", r, expect)
	}
}

func TestCode39Encoder_encode(t *testing.T) {
	enc := code39Encoder{}

	_, e := enc.encode(
		"0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ-. $/+%0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ-.")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	_, e = enc.encode("\x80")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	_, e = enc.encode("@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@.")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	r, e := enc.encode("1!")
	expect := []bool{
		true, false, false, true, false, true, true, false, true, true, false, true, false,
		true, true, false, true, false, false, true, false, true, false, true, true, false,
		true, false, false, true, false, false, true, false, true, false, false, true, false,
		true, true, false, true, false, true, false, false, true, false, true, true, false,
		true, false, false, true, false, true, true, false, true, true, false, true,
	}
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("encoded: %v\nexpect: %v", r, expect)
	}
}

func TestCode39Writer(t *testing.T) {
	writer := NewCode39Writer()
	format := model.FormatCode39

	testEncode(t, writer, format,
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789",
		"000001001011011010110101001011010110100101101101101001010101011001011011010110010101"+
			"011011001010101010011011011010100110101011010011010101011001101011010101001101011010"+
			"100110110110101001010101101001101101011010010101101101001010101011001101101010110010"+
			"101101011001010101101100101100101010110100110101011011001101010101001011010110110010"+
			"110101010011011010101010011011010110100101011010110010101101101100101010101001101011"+
			"01101001101010101100110101010100101101101101001011010101100101101010010110110100000")
	testEncode(t, writer, format,
		"\u0000\u0001\u0002\u0003\u0004\u0005\u0006\u0007\b\t\n\u000b\f\r\u000e\u000f\u0010\u0011\u0012\u0013\u0014\u0015\u0016\u0017\u0018\u0019\u001a\u001b\u001c\u001d\u001e\u001f",
		"000001001011011010101001001001011001010101101001001001010110101001011010010010010101"+
			"011010010110100100100101011011010010101001001001010101011001011010010010010101101011"+
			"001010100100100101010110110010101001001001010101010011011010010010010101101010011010"+
			"100100100101010110100110101001001001010101011001101010010010010101101010100110100100"+
			"100101010110101001101001001001010110110101001010010010010101010110100110100100100101"+
			"011010110100101001001001010101101101001010010010010101010101100110100100100101011010"+
			"101100101001001001010101101011001010010010010101010110110010100100100101011001010101"+
			"101001001001010100110101011010010010010101100110101010100100100101010010110101101001"+
			"001001010110010110101010010010010101001101101010101001001001011010100101101010010010"+
			"010101101001011010100100100101101101001010101001001001010101100101101010010010010110"+
			"101100101010010110110100000")
}

func TestCode93CheckChecksums(t *testing.T) {
	s := []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZ0.")
	e := code93CheckChecksums(s)
	if _, ok := e.(model.ChecksumException); !ok {
		t.Fatalf("code93CheckChecksums must be ChecksumException, %T", e)
	}

	s = []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZ00")
	e = code93CheckChecksums(s)
	if e != nil {
		t.Fatalf("code93CheckChecksums returns error: %v", e)
	}
}

func TestCode93DecodeExtended(t *testing.T) {
	s := []byte("a")
	_, e := code93DecodeExtended(s)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("code39DecodeExtended must be FormatException, %T", e)
	}

	for _, s := range []string{"a0", "b0", "c0", "d0"} {
		_, e := code93DecodeExtended([]byte(s))
		if _, ok := e.(model.FormatException); !ok {
			t.Fatalf("code39DecodeExtended must be FormatException, %T", e)
		}
	}

	s = []byte("CdOdDdE93cAaJ$%/+ cZbAbFbKbPbTbUbVbWbXbYbZ")
	expect := "Code93!\n$%/+ :\x1b;[{\x7f\x00@`\x7f\x7f\x7f"
	r, e := code93DecodeExtended(s)
	if e != nil {
		t.Fatalf("code93DecodeExtended returns error: %v", e)
	}
	if r != expect {
		t.Fatalf("code93DecodeExtended = \"%v\", expect \"%v\"", r, expect)
	}
}

func TestCode93PatternToChar(t *testing.T) {
	_, e := code93PatternToChar(0x1ea)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("code93DecodeExtended must be NotFoundException, %T", e)
	}

	c, e := code93PatternToChar(0x114)
	if e != nil {
		t.Fatalf("code93PatternToChar returns error: %v", e)
	}
	if c != '0' {
		t.Fatalf("code93PatternToChar = '%c', expect '0'", c)
	}

	c, e = code93PatternToChar(0x15e)
	if e != nil {
		t.Fatalf("code93PatternToChar returns error: %v", e)
	}
	if c != '*' {
		t.Fatalf("code93PatternToChar = '%c', expect '*'", c)
	}
}

func TestCode93ToPattern(t *testing.T) {

	r := code93ToPattern([]int{1, 1, 1, 1, 1, 5})
	if r != -1 {
		t.Fatalf("code93ToPattern = %v, expect %v", r, -1)
	}

	r = code93ToPattern([]int{1, 1, 1, 1, 4, 1})
	if r != 0x15e {
		t.Fatalf("code93ToPattern = %v, expect %v", r, 0x15e)
	}

	r = code93ToPattern([]int{3, 9, 3, 3, 3, 6})
	if r != 0x114 {
		t.Fatalf("code93ToPattern = %v, expect %v", r, 0x114)
	}
}

func TestCode93Reader_findAsteriskPattern(t *testing.T) {
	dec := NewCode93Reader().(*code93Reader)

	row := testkit.NewBitArrayFromString("00001000101101101111111")
	_, _, e := dec.findAsteriskPattern(row)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("findAsteriskPattern must be NotFoundException, %T", e)
	}

	row = testkit.NewBitArrayFromString("000010001100110011111111001111111")
	l, r, e := dec.findAsteriskPattern(row)
	if e != nil {
		t.Fatalf("findAsteriskPattern returns error: %v", e)
	}
	if l != 8 || r != 26 {
		t.Fatalf("findAsteriskPattern = %v-%v, expect 8-26", l, r)
	}
}

func TestCode93Reader_DecodeRow(t *testing.T) {
	dec := NewCode93Reader().(*code93Reader)

	row := testkit.NewBitArrayFromString("00001010100000")
	_, e := dec.DecodeRow(1, row, nil)
	if e == nil {
		t.Fatalf("DecodeRow must be error")
	}

	row = testkit.NewBitArrayFromString("0001010111101000")
	_, e = dec.DecodeRow(1, row, nil)
	if e == nil {
		t.Fatalf("DecodeRow must be error")
	}

	row = testkit.NewBitArrayFromString("000101011110101011111010111")
	_, e = dec.DecodeRow(1, row, nil)
	if e == nil {
		t.Fatalf("DecodeRow must be error")
	}

	row = testkit.NewBitArrayFromString("000101011110101111010")
	_, e = dec.DecodeRow(1, row, nil)
	if e == nil {
		t.Fatalf("DecodeRow must be error")
	}

	row = testkit.NewBitArrayFromString("000101011110" + "100010100" + "101011110")
	_, e = dec.DecodeRow(1, row, nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("DecodeRow must be NotFoundException, %T", e)
	}

	row = testkit.NewBitArrayFromString("000101011110" + "100010100" + "101011110" + "1111")
	_, e = dec.DecodeRow(1, row, nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("DecodeRow must be NotFoundException, %T", e)
	}

	row = testkit.NewBitArrayFromString("000101011110" +
		"110100010" +
		"100010100" + "100010100" +
		"1010111101111")
	_, e = dec.DecodeRow(1, row, nil)
	if e == nil {
		t.Fatalf("DecodeRow must be error")
	}

	row = testkit.NewBitArrayFromString("000101011110" +
		"100100110" + "100010100" +
		"111001010" + "110110010" +
		"1010111101111")
	_, e = dec.DecodeRow(1, row, nil)
	if e == nil {
		t.Fatalf("DecodeRow must be error")
	}

	row = testkit.NewBitArrayFromString("000101011110" +
		"110100010" +
		"100110010" + "100101100" +
		"100110010" + "110010100" +
		"100110010" + "110010010" +
		"100001010" + "101000010" +
		"110101000" + "111010110" +
		"1010111101111")
	r, e := dec.DecodeRow(1, row, nil)
	if e != nil {
		t.Fatalf("DecodeRow returns error: %v", e)
	}
	if txt := r.GetText(); txt != "Code93" {
		t.Fatalf("text = \"%v\", expect \"Code93\"", txt)
	}
	if format := r.GetBarcodeFormat(); format != model.FormatCode93 {
		t.Fatalf("format = %v, expect %v", format, model.FormatCode93)
	}
	rps := r.GetResultPoints()
	if x, y := rps[0].GetX(), rps[0].GetY(); x != 7.5 || y != 1 {
		t.Fatalf("ResultPoint[0] = (%v,%v), expect (7.5,1)", x, y)
	}
	if x, y := rps[1].GetX(), rps[1].GetY(); x != 115.5 || y != 1 {
		t.Fatalf("ResultPoint[0] = (%v,%v), expect (115.5,1)", x, y)
	}
}

func TestCode93Reader(t *testing.T) {

	reader := NewCode93Reader()
	format := model.FormatCode93

	tests := []struct {
		file     string
		wants    string
		metadata map[model.ResultMetadataType]interface{}
	}{
		{
			"testdata/code93/1.png", "1234567890",
			map[model.ResultMetadataType]interface{}{
				model.MetadataSymbologyIdentifier: "]G0",
			},
		},
		{"testdata/code93/2.png", "CODE 93", nil},
		{"testdata/code93/3.png", "DATA", nil},
	}
	for _, test := range tests {
		testkit.TestFile(t, reader, test.file, test.wants, format, nil, test.metadata)
	}
}

func TestCode93AppendPattern(t *testing.T) {
	target := make([]bool, 18)
	pos := 0
	pos += code93AppendPattern(target, pos, code93AsteriskEncoding)
	pos += code93AppendPattern(target, pos, 0x1A8)
	expect := []bool{
		true, false, true, false, true, true, true, true, false,
		true, true, false, true, false, true, false, false, false,
	}
	if pos != 18 {
		t.Fatalf("pos = %v, expect 18", pos)
	}
	if !reflect.DeepEqual(target, expect) {
		t.Fatalf("target = %v, expect %v", target, expect)
	}
}

func TestCode93ComputeChecksumIndex(t *testing.T) {
	contents := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

	checksum := code93ComputeChecksumIndex(contents, 15)
	if checksum != 12 {
		t.Fatalf("checksum = %v, expect %v", checksum, 12)
	}
	checksum = code93ComputeChecksumIndex(contents, 20)
	if checksum != 0 {
		t.Fatalf("checksum = %v, expect %v", checksum, 0)
	}
}

func TestCode93ConvertToExtended(t *testing.T) {
	_, e := code93ConvertToExtended("\x80")
	if e == nil {
		t.Fatalf("code93ConvertToExtended must be error")
	}

	src := "\x00\x01\x1a\x1b\x1f $%+!,09:;@AZ[_`az{\x7f"
	expect := "bUaAaZbAbE $%+cAcL09cZbFbVAZbKbObWdAdZbPbT"
	r, e := code93ConvertToExtended(src)
	if e != nil {
		t.Fatalf("code93ConvertToExtended returns error: %v", e)
	}
	if r != expect {
		t.Fatalf("return = \"%v\", expect \"%v\"", r, expect)
	}
}

func TestCode93Encoder_encode(t *testing.T) {
	enc := code93Encoder{}

	_, e := enc.encode("\x80")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	_, e = enc.encode("@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@1")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	r, e := enc.encode("!A")
	if e != nil {
		t.Fatalf("encode returns error: %v", e)
	}

	expect := []bool{
		true, false, true, false, true, true, true, true, false,
		true, true, true, false, true, false, true, true, false,
		true, true, false, true, false, true, false, false, false,
		true, true, false, true, false, true, false, false, false,
		true, false, false, true, false, true, true, false, false,
		true, false, false, true, true, false, true, false, false,
		true, false, true, false, true, true, true, true, false,
		true,
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode = \n%v, expect \n%v", r, expect)
	}
}

func TestCode93Writer(t *testing.T) {
	writer := NewCode93Writer()
	format := model.FormatCode93

	testEncode(t, writer, format,
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789",
		"000001010111101101010001101001001101000101100101001100100101100010101011010001011001"+
			"001011000101001101001000110101010110001010011001010001101001011001000101101101101001"+
			"101100101101011001101001101100101101100110101011011001011001101001101101001110101000"+
			"101001010010001010001001010000101001010001001001001001000101010100001000100101000010"+
			"10100111010101000010101011110100000")
	testEncode(t, writer, format,
		"\x00\x01\x1a\x1b\x1f $%+!,09:;@AZ[_`az{\x7f",
		"00000"+"101011110"+
			"111011010"+"110010110"+"100100110"+"110101000"+
			"100100110"+"100111010"+"111011010"+"110101000"+
			"111011010"+"110010010"+"111010010"+"111001010"+
			"110101110"+"101110110"+"111010110"+"110101000"+
			"111010110"+"101011000"+"100010100"+"100001010"+
			"111010110"+"100111010"+"111011010"+"110001010"+
			"111011010"+"110011010"+"110101000"+"100111010"+
			"111011010"+"100011010"+"111011010"+"100101100"+
			"111011010"+"101101100"+"100110010"+"110101000"+
			"100110010"+"100111010"+"111011010"+"100010110"+
			"111011010"+"110100110"+
			"110100010"+"110101100"+
			"101011110"+"100000")
}

func TestITFReader_decodeDigit(t *testing.T) {
	tests := []struct {
		wants    int
		counters []int
	}{
		{0, []int{1, 1, 2, 2, 1}},
		{7, []int{1, 1, 1, 2, 2}},
		{9, []int{1, 3, 1, 3, 1}},
		{-1, []int{16, 16, 16, 39, 39}},
		{-1, []int{4, 4, 1, 4, 1}},
	}

	for _, test := range tests {
		r, e := itfDecodeDigit(test.counters)

		if test.wants < 0 {
			if _, ok := e.(model.NotFoundException); !ok {
				t.Fatalf("decodeDigit(%v) must NotFoundException, %T, %v", test.counters, e, r)
			}
		} else {
			if e != nil {
				t.Fatalf("decodeDigit(%v) returns error: %v", test.counters, e)
			}
			if r != test.wants {
				t.Fatalf("decodeDigit(%v) = %v, wants %v", test.counters, r, test.wants)
			}
		}
	}
}

func TestITFReader_findGuardPattern(t *testing.T) {
	row := testkit.NewBitArrayFromString("0000000000111111100000001100000011100")
	_, e := itfFindGuardPattern(row, 0, itfReader_START_PATTERN)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("findGuardPattern must be NotFoundException, %T", e)
	}

	row = testkit.NewBitArrayFromString("0000110011000111000010101000")
	r, e := itfFindGuardPattern(row, 0, itfReader_START_PATTERN)
	if e != nil {
		t.Fatalf("findGuardPattern returns error: %v", e)
	}
	wants := []int{4, 13}
	if !reflect.DeepEqual(r, wants) {
		t.Fatalf("findGuardPattern = %v, wants %v", r, wants)
	}

	r, e = itfFindGuardPattern(row, 13, itfReader_START_PATTERN)
	if e != nil {
		t.Fatalf("findGuardPattern returns error: %v", e)
	}
	wants = []int{20, 24}
	if !reflect.DeepEqual(r, wants) {
		t.Fatalf("findGuardPattern = %v, wants %v", r, wants)
	}
}

func TestITFReader_skipWhiteSpace(t *testing.T) {
	row := testkit.NewBitArrayFromString("0000000000")
	_, e := itfSkipWhiteSpace(row)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("skipWhiteSpace must NotFoundException, %T", e)
	}

	row = testkit.NewBitArrayFromString("0000000100")
	r, e := itfSkipWhiteSpace(row)
	if e != nil {
		t.Fatalf("skipWhiteSpace returns error: %v", e)
	}
	wants := 7
	if r != wants {
		t.Fatalf("skipWhiteSpace = %v, wants %v", r, wants)
	}
}

func TestITFReader_validateQuietZone(t *testing.T) {
	reader := NewITFReader().(*itfReader)

	tests := []struct {
		row    string
		narrow int
		start  int
		valid  bool
	}{
		{"10001111", 1, 4, false},
		{"11100000000000000000001111", 2, 22, false},
		{"11000000000000000000001111", 2, 22, true},
	}
	for _, test := range tests {
		row := testkit.NewBitArrayFromString(test.row)
		reader.narrowLineWidth = test.narrow
		e := reader.validateQuietZone(row, test.start)
		if test.valid {
			if e != nil {
				t.Fatalf("validateQuietZone returns error: %v", e)
			}
		} else {
			if _, ok := e.(model.NotFoundException); !ok {
				t.Fatalf("validateQuietZone must NotFoundException: %T", e)
			}
		}
	}
}

func TestITFReader_decodeEnd(t *testing.T) {
	reader := NewITFReader().(*itfReader)

	tests := []struct {
		row    string
		narrow int
		wants  []int
	}{
		{"00000000", 1, nil},
		{"00001111", 1, nil},
		{"0110001111001100010", 2, nil},
		{"0110001111001100000", 2, []int{6, 14}},
		{"0110001111111001100000", 2, []int{6, 17}},
	}
	for _, test := range tests {
		reader.narrowLineWidth = test.narrow
		row := testkit.NewBitArrayFromString(test.row)
		r, e := reader.decodeEnd(row)
		if test.wants == nil {
			if _, ok := e.(model.NotFoundException); !ok {
				t.Fatalf("decodeEnd(%v) must NotFoundException, %T", test.row, e)
			}
		} else {
			if e != nil {
				t.Fatalf("decodeEnd(%v) returns error: %v", test.row, e)
			}
			if !reflect.DeepEqual(r, test.wants) {
				t.Fatalf("decodeEnd(%v) = %v, wants %v", test.row, r, test.wants)
			}
		}
		for i, b := range test.row {
			if row.Get(i) != (b == '1') {
				t.Fatalf("row bits = \"%v\", wants \"%v\"", row.String(), test.row)
			}
		}
	}
}

func TestITFReader_decodeStart(t *testing.T) {
	reader := NewITFReader().(*itfReader)

	tests := []struct {
		row    string
		wants  []int
		narrow int
	}{
		{"000000", nil, 0},
		{"001100", nil, 0},
		{"01000000110011001111", nil, 0},
		{"0000010101111", []int{5, 9}, 1},
		{"00000000110011001111", []int{8, 16}, 2},
	}
	for _, test := range tests {
		row := testkit.NewBitArrayFromString(test.row)
		r, e := reader.decodeStart(row)
		if test.wants == nil {
			if _, ok := e.(model.NotFoundException); !ok {
				t.Fatalf("decodeStart(%v) must NotFoundException, %T", test.row, e)
			}
		} else {
			if e != nil {
				t.Fatalf("decodeStart(%v) returns error: %v", test.row, e)
			}
			if !reflect.DeepEqual(r, test.wants) {
				t.Fatalf("decodeStart(%v) = %v, wants %v", test.row, r, test.wants)
			}
			if reader.narrowLineWidth != test.narrow {
				t.Fatalf("narrowLineWidth = %v, wants %v", reader.narrowLineWidth, test.narrow)
			}
		}
	}
}

func TestITFReader_decodeMiddle(t *testing.T) {
	reader := NewITFReader().(*itfReader)

	tests := []struct {
		row    string
		start  int
		end    int
		narrow int
		wants  []byte
	}{
		{"001010101010", 6, 13, 1, nil},
		{"001010101010101011010", 6, 13, 1, nil},
		{"00101010101011011011010", 6, 18, 1, nil},
		{"0010101001011011010011010", 6, 20, 1, []byte{'0', '1'}},
		{"0010101001100101011010010110010110110100", 6, 34, 1, []byte{'2', '3', '4', '5'}},
	}
	for _, test := range tests {
		buf := []byte{}
		row := testkit.NewBitArrayFromString(test.row)
		reader.narrowLineWidth = test.narrow
		r, e := reader.decodeMiddle(row, test.start, test.end, buf)

		if test.wants == nil {
			if _, ok := e.(model.NotFoundException); !ok {
				t.Fatalf("decodeMiddle(%v) must NotFoundException, %T", test.row, e)
			}
		} else {
			if e != nil {
				t.Fatalf("decodeMiddle(%v) returns error: %v", test.row, e)
			}
			if !reflect.DeepEqual(r, test.wants) {
				t.Fatalf("decodeMiddle(%v) = %v, wants %v", test.row, r, test.wants)
			}
		}
	}
}

func TestITFReader_DecodeRow(t *testing.T) {
	reader := NewITFReader().(*itfReader)

	failtests := []string{
		"00000000",
		"00001010111100",
		"00001010101010101011010000",
	}
	for _, str := range failtests {
		row := testkit.NewBitArrayFromString(str)
		_, e := reader.DecodeRow(10, row, nil)
		if _, ok := e.(model.NotFoundException); !ok {
			t.Fatalf("DecodeRow(%v) must NotFoundException, %T", str, e)
		}
	}

	hint := make(model.DecodeHints)
	hint[model.DecodeHintAllowedLengths] = []int{2, 4, 6}

	rowstr := "000010101011011010010011010000"
	wants := "67"
	start := float64(8)
	end := float64(22)
	row := testkit.NewBitArrayFromString(rowstr)

	_, e := reader.DecodeRow(10, row, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("DecodeRow must FormatException, %T", e)
	}

	r, e := reader.DecodeRow(10, row, hint)
	if e != nil {
		t.Fatalf("DecodeRow returns error: %v", e)
	}
	if txt := r.GetText(); txt != wants {
		t.Fatalf("DecodeRow = \"%v\", wants \"%v\"", txt, wants)
	}
	pts := r.GetResultPoints()
	if x, y := pts[0].GetX(), pts[0].GetY(); x != start || y != 10 {
		t.Fatalf("start point = (%v,%v), wants (%v,%v)", x, y, start, 10)
	}
	if x, y := pts[1].GetX(), pts[1].GetY(); x != end || y != 10 {
		t.Fatalf("end point = (%v,%v), wants (%v,%v)", x, y, end, 10)
	}

	rowstr = "00001010100101101101001001100101011010010110010110101101101001001101001011001011010000"
	wants = "0123456789"
	start = float64(8)
	end = float64(78)
	row = testkit.NewBitArrayFromString(rowstr)

	r, e = reader.DecodeRow(10, row, hint)
	if e != nil {
		t.Fatalf("DecodeRow returns error: %v", e)
	}
	if txt := r.GetText(); txt != wants {
		t.Fatalf("DecodeRow = \"%v\", wants \"%v\"", txt, wants)
	}
	pts = r.GetResultPoints()
	if x, y := pts[0].GetX(), pts[0].GetY(); x != start || y != 10 {
		t.Fatalf("start point = (%v,%v), wants (%v,%v)", x, y, start, 10)
	}
	if x, y := pts[1].GetX(), pts[1].GetY(); x != end || y != 10 {
		t.Fatalf("end point = (%v,%v), wants (%v,%v)", x, y, end, 10)
	}
}

func TestITFReader(t *testing.T) {
	reader := NewITFReader()

	tests := []struct {
		file     string
		wants    string
		metadata map[model.ResultMetadataType]interface{}
	}{
		{
			"testdata/itf/1.png", "30712345000010",
			map[model.ResultMetadataType]interface{}{
				model.MetadataSymbologyIdentifier: "]I0",
			},
		},
		{"testdata/itf/2.png", "00012345678905", nil},
		{"testdata/itf/3.png", "0053611912", nil},
		{"testdata/itf/5.png", "0829220875", nil},
		{"testdata/itf/6.png", "0829220874", nil},
		{"testdata/itf/7.png", "0817605453", nil},
		{"testdata/itf/8.png", "0829220874", nil},
		{"testdata/itf/9.png", "0053611912", nil},
		{"testdata/itf/10.png", "0053611912", nil},
		{"testdata/itf/13.png", "0829220875", nil},
		{"testdata/itf/14.png", "0829220875", nil},
		{"testdata/itf/15.png", "0829220875", nil},
		{"testdata/itf/16.png", "0829220874", nil},
		{"testdata/itf/17.png", "3018108390", nil},
	}
	for _, test := range tests {
		testkit.TestFile(t, reader, test.file, test.wants, model.FormatITF, nil, test.metadata)
	}
}

func TestITFEncoder_encode(t *testing.T) {
	enc := itfEncoder{}

	failtests := []string{
		"012",
		"0123456789012345678901234567890123456789012345678901234567890123456789012345678901",
		"abcdef",
	}
	for _, test := range failtests {
		_, e := enc.encode(test)
		if e == nil {
			t.Fatalf("encode(%v) must be error", test)
		}
	}
}

func TestITFWriter(t *testing.T) {
	writer := NewITFWriter()

	tests := []struct {
		content string
		wants   string
	}{
		{
			"0123456789",
			"000001010" +
				"100010111011101000100011100010101110100010111000101110101110111010001000111010001011100010" +
				"1110100000",
		},
		{
			"01234567890123456789012345678901234567890123456789012345678901234567890123456789",
			"000001010" +
				"100010111011101000100011100010101110100010111000101110101110111010001000111010001011100010" +
				"100010111011101000100011100010101110100010111000101110101110111010001000111010001011100010" +
				"100010111011101000100011100010101110100010111000101110101110111010001000111010001011100010" +
				"100010111011101000100011100010101110100010111000101110101110111010001000111010001011100010" +
				"100010111011101000100011100010101110100010111000101110101110111010001000111010001011100010" +
				"100010111011101000100011100010101110100010111000101110101110111010001000111010001011100010" +
				"100010111011101000100011100010101110100010111000101110101110111010001000111010001011100010" +
				"100010111011101000100011100010101110100010111000101110101110111010001000111010001011100010" +
				"1110100000",
		},
	}
	for _, test := range tests {
		testEncode(t, writer, model.FormatITF, test.content, test.wants)
	}
}

func TestAbstractRSSReader(t *testing.T) {
	rdr := NewAbstractRSSReader()

	if l, wants := len(rdr.GetDecodeFinderCounters()), 4; l != wants {
		t.Fatalf("len(decodeFinderCounters) = %v, wants %v", l, wants)
	}
	if l, wants := len(rdr.GetDataCharacterCounters()), 8; l != wants {
		t.Fatalf("len(dataCharacterCounters) = %v, wants %v", l, wants)
	}
	if l, wants := len(rdr.GetOddRoundingErrors()), 4; l != wants {
		t.Fatalf("len(oddRoundingErrors) = %v, wants %v", l, wants)
	}
	if l, wants := len(rdr.GetEvenRoundingErrors()), 4; l != wants {
		t.Fatalf("len(evenRoundingErrors) = %v, wants %v", l, wants)
	}
	if l, wants := len(rdr.GetOddCounts()), 4; l != wants {
		t.Fatalf("len(oddCounts) = %v, wants %v", l, wants)
	}
	if l, wants := len(rdr.GetEvenCounts()), 4; l != wants {
		t.Fatalf("len(evenCounts) = %v, wants %v", l, wants)
	}
}

func TestRSSReader_parseFinderValue(t *testing.T) {
	counters := []int{10, 10, 10, 10}
	_, e := rssParseFinderValue(counters, rss14_FINDER_PATTERNS)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("parseFinderValue must NotFoundException: %T", e)
	}

	tests := []struct {
		counters []int
		wants    int
	}{
		{[]int{10, 25, 7, 3}, 0},
		{[]int{7, 16, 20, 3}, 5},
	}
	for _, test := range tests {
		r, e := rssParseFinderValue(test.counters, rss14_FINDER_PATTERNS)
		if e != nil {
			t.Fatalf("parseFinderValue(%v) returns error: %v", test, e)
		}
		if r != test.wants {
			t.Fatalf("parseFinderValue(%v) = %v, wants %v", test, r, test.wants)
		}
	}
}

func TestRSSReader_increment_decrement(t *testing.T) {
	array := []int{1, 2, 3, 4}

	rssIncrement(array, []float64{1.5, 1.8, 0.3, 0.9})
	wants := []int{1, 3, 3, 4}
	if !reflect.DeepEqual(array, wants) {
		t.Fatalf("increment result = %v, wants %v", array, wants)
	}

	rssIncrement(array, []float64{1.5, 1.5, 1.5, 1.5})
	wants = []int{2, 3, 3, 4}
	if !reflect.DeepEqual(array, wants) {
		t.Fatalf("increment result = %v, wants %v", array, wants)
	}

	rssDecrement(array, []float64{1.5, 1.5, 1.5, 1.5})
	wants = []int{1, 3, 3, 4}
	if !reflect.DeepEqual(array, wants) {
		t.Fatalf("increment result = %v, wants %v", array, wants)
	}

	rssDecrement(array, []float64{1.5, 0.8, 0.2, 1.8})
	wants = []int{1, 3, 2, 4}
	if !reflect.DeepEqual(array, wants) {
		t.Fatalf("increment result = %v, wants %v", array, wants)
	}
}

func TestRSSReader_isFinderPattern(t *testing.T) {

	counters := []int{3, 6, 1, 2}
	if rssIsFinderPattern(counters) {
		t.Fatalf("isFinderPattern = true, wants false")
	}

	counters = []int{13, 13, 1, 1}
	if rssIsFinderPattern(counters) {
		t.Fatalf("isFinderPattern = true, wants false")
	}

	counters = []int{11, 1, 2, 1}
	if rssIsFinderPattern(counters) {
		t.Fatalf("isFinderPattern = true, wants false")
	}

	counters = []int{8, 2, 1, 1}
	if !rssIsFinderPattern(counters) {
		t.Fatalf("isFinderPattern = false, wants true")
	}

}

func TestDataCharacter(t *testing.T) {
	d := NewDataCharacter(60, 5000)

	if r, wants := d.GetValue(), 60; r != wants {
		t.Fatalf("GetValue() = %v, wants %v", r, wants)
	}
	if r, wants := d.GetChecksumPortion(), 5000; r != wants {
		t.Fatalf("GetChecksumPortion() = %v, wants %v", r, wants)
	}
	if r, wants := d.String(), "60(5000)"; r != wants {
		t.Fatalf("String() = %v, wants %v", r, wants)
	}
	if r, wants := d.HashCode(), 60^5000; r != wants {
		t.Fatalf("HashCode() = %v, wants %v", r, wants)
	}

	tests := []struct {
		data  interface{}
		wants bool
	}{
		{NewDataCharacter(60, 5000), true},
		{NewDataCharacter(60, 19572), false},
		{NewDataCharacter(97250, 5000), false},
		{NewDataCharacter(97250, 19572), false},
		{struct{}{}, false},
	}
	for _, test := range tests {
		if r := d.Equals(test.data); r != test.wants {
			t.Fatalf("Equals(%v) = %v, wants %v", test.data, r, test.wants)
		}
	}
}

func TestFinderPattern(t *testing.T) {
	fp := NewFinderPattern(2, []int{178, 247}, 178, 247, 154)

	if r, wants := fp.GetValue(), 2; r != wants {
		t.Fatalf("GetValue() = %v, wants %v", r, wants)
	}
	if r, wants := fp.GetStartEnd(), []int{178, 247}; !reflect.DeepEqual(r, wants) {
		t.Fatalf("GetValue() = %v, wants %v", r, wants)
	}
	rp := fp.GetResultPoints()
	if r, wants := len(rp), 2; r != wants {
		t.Fatalf("GetResultPoints length = %v, wants %v", r, wants)
	}
	if x, y, wx, wy := rp[0].GetX(), rp[0].GetY(), float64(178), float64(154); x != wx || y != wy {
		t.Fatalf("resultPoints[0] = (%v,%v), wants (%v,%v)", x, y, wx, wy)
	}
	if x, y, wx, wy := rp[1].GetX(), rp[1].GetY(), float64(247), float64(154); x != wx || y != wy {
		t.Fatalf("resultPoints[1] = (%v,%v), wants (%v,%v)", x, y, wx, wy)
	}
	if r, wants := fp.HashCode(), 2; r != wants {
		t.Fatalf("HashCode() = %v, wants %v", r, wants)
	}

	tests := []struct {
		rp    interface{}
		wants bool
	}{
		{NewFinderPattern(5, []int{170, 240}, 457, 387, 154), false},
		{NewFinderPattern(2, []int{170, 240}, 457, 387, 154), true},
		{struct{}{}, false},
	}
	for _, test := range tests {
		if r := fp.Equals(test.rp); r != test.wants {
			t.Fatalf("Equals(%v) = %v, wants %v", test.rp, r, test.wants)
		}
	}
}

func TestPair(t *testing.T) {
	fp := NewFinderPattern(2, []int{178, 247}, 178, 247, 154)
	p := NewPair(60, 5000, fp)

	if r := p.GetFinderPattern(); r != fp {
		t.Fatalf("GetFinderPattern() = %v, wants %v", r, fp)
	}

	if r := p.GetCount(); r != 0 {
		t.Fatalf("GetCount() = %v, wants 0", r)
	}
	p.IncrementCount()
	p.IncrementCount()
	if r := p.GetCount(); r != 2 {
		t.Fatalf("GetCount() = %v, wants 2", r)
	}

}

func TestRSS14Reader_addOrTally(t *testing.T) {
	reader := NewRSS14Reader().(*rss14Reader)
	pairs := []*Pair{}

	pairs = reader.addOrTally(pairs, nil)
	if l := len(pairs); l != 0 {
		t.Fatalf("addOrTally length = %v, wants 0", l)
	}

	p1 := NewPair(60, 5000, NewFinderPattern(2, []int{178, 247}, 178, 247, 154))
	p2 := NewPair(97250, 19572, NewFinderPattern(5, []int{178, 247}, 178, 247, 154))
	p3 := NewPair(60, 5000, NewFinderPattern(2, []int{178, 247}, 178, 247, 154))

	pairs = reader.addOrTally(pairs, p1)
	if l := len(pairs); l != 1 {
		t.Fatalf("addOrTally length = %v, wants 1", l)
	}
	if pairs[0] != p1 {
		t.Fatalf("addOrTally [0] = %v, wants %v", pairs[0], p1)
	}
	if c := pairs[0].GetCount(); c != 0 {
		t.Fatalf("addOrTally [0].GetCount = %v, wants 0", c)
	}

	pairs = reader.addOrTally(pairs, p2)
	if l := len(pairs); l != 2 {
		t.Fatalf("addOrTally length = %v, wants 2", l)
	}
	if pairs[0] != p1 {
		t.Fatalf("addOrTally [0] = %v, wants %v", pairs[0], p1)
	}
	if pairs[1] != p2 {
		t.Fatalf("addOrTally [1] = %v, wants %v", pairs[1], p2)
	}

	pairs = reader.addOrTally(pairs, p3)
	if l := len(pairs); l != 2 {
		t.Fatalf("addOrTally length = %v, wants 2", l)
	}
	if c := pairs[0].GetCount(); c != 1 {
		t.Fatalf("addOrTally [0].GetCount = %v, wants 1", c)
	}
}

func TestRSS14Reader_findFinderPattern(t *testing.T) {
	reader := NewRSS14Reader().(*rss14Reader)

	tests := []struct {
		row   string
		right bool
		wants []int
	}{
		{"00011000", false, nil},
		{"00100011100000001011", false, []int{6, 18}},
		{"00100000111111101000", true, []int{3, 17}},
	}

	for _, test := range tests {
		row := testkit.NewBitArrayFromString(test.row)
		r, e := reader.findFinderPattern(row, test.right)

		if test.wants == nil {
			if _, ok := e.(model.NotFoundException); !ok {
				t.Fatalf("findFinderPattern(%v,%v) must NotFoundException, %T", test.row, test.right, e)
			}
			continue
		}

		if !reflect.DeepEqual(r, test.wants) {
			t.Fatalf("findFinderPattern(%v,%v) = %v, wants %v", test.row, test.right, r, test.wants)
		}
	}
}

func TestRSS14Reader_parseFoundFinderPattern(t *testing.T) {
	reader := NewRSS14Reader().(*rss14Reader)

	tests := []struct {
		row   string
		right bool
		wants *FinderPattern
	}{
		{"0101111100000101", false, nil},
		{"00100011100000001011", false, NewFinderPattern(2, []int{3, 18}, 3, 18, 0)},
		{"0010000011111110100000000", true, NewFinderPattern(7, []int{2, 17}, 22, 7, 0)},
	}

	for _, test := range tests {
		row := testkit.NewBitArrayFromString(test.row)
		startEnd, e := reader.findFinderPattern(row, test.right)
		if e != nil {
			t.Fatalf("findFinderPattern(%v) error: %v", test.row, e)
		}

		r, e := reader.parseFoundFinderPattern(row, 0, test.right, startEnd)
		if test.wants == nil {
			if _, ok := e.(model.NotFoundException); !ok {
				t.Fatalf("parseFoundFinderPattern(%v) must NotFoundException: %T", test.row, e)
			}
			continue
		}

		if !reflect.DeepEqual(*r, *test.wants) {
			t.Fatalf("parseFoundFinderPattern(%v) = %v, wants %v", test.row, r, test.wants)
		}
	}
}

func TestRSS14Reader_adjustOddEvenCounts(t *testing.T) {
	reader := NewRSS14Reader().(*rss14Reader)

	tests := []struct {
		outside    bool
		oddCounts  []int
		oddErrors  []float64
		oddWants   []int
		evenCounts []int
		evenErrors []float64
		evenWants  []int
	}{
		{
			false,
			[]int{2, 2, 2, 1}, []float64{0, 0, 0, 0}, nil,
			[]int{2, 2, 1, 1}, []float64{0, 0, 0, 0}, nil,
		},
		{
			false,
			[]int{1, 1, 1, 1}, []float64{0, 0, 0, 0}, nil,
			[]int{3, 3, 3, 3}, []float64{0, 0, 0, 0}, nil,
		},
		{
			false,
			[]int{3, 3, 3, 4}, []float64{0, 0, 0, 0}, nil,
			[]int{1, 1, 1, 0}, []float64{0, 0, 0, 0}, nil,
		},
		{
			true,
			[]int{3, 3, 3, 5}, []float64{0.3, 0.1, 0, -0.1}, []int{3, 3, 3, 4},
			[]int{1, 1, 0, 0}, []float64{0, -0.1, 0.2, 0.1}, []int{1, 1, 1, 0},
		},
		{
			true,
			[]int{1, 1, 0, 0}, []float64{0, -0.1, 0.2, 0.1}, []int{1, 1, 1, 0},
			[]int{3, 3, 3, 5}, []float64{0.3, 0.1, 0, -0.1}, []int{3, 3, 3, 4},
		},
		{
			false,
			[]int{2, 2, 2, 2}, []float64{0.2, 0.4, -0.2, 0}, []int{2, 2, 1, 2},
			[]int{2, 2, 2, 2}, []float64{0, 0, 0, 0}, []int{2, 2, 2, 2},
		},
		{
			true,
			[]int{2, 2, 2, 2}, []float64{0, 0, 0, 0}, []int{2, 2, 2, 2},
			[]int{2, 2, 2, 3}, []float64{0.2, 0.4, -0.2, 0}, []int{2, 2, 1, 3},
		},
		{
			false,
			[]int{2, 2, 1, 1}, []float64{0.2, 0.4, -0.2, 0}, []int{2, 3, 1, 1},
			[]int{2, 2, 2, 2}, []float64{0, 0, 0, 0}, []int{2, 2, 2, 2},
		},
		{
			true,
			[]int{2, 2, 1, 1}, []float64{0, 0, 0, 0}, []int{2, 2, 1, 1},
			[]int{2, 2, 2, 3}, []float64{0.2, 0.4, -0.2, 0}, []int{2, 3, 2, 3},
		},
		{
			false,
			[]int{2, 2, 2, 2}, []float64{-0.1, 0, 0.1, 0.2}, []int{1, 2, 2, 2},
			[]int{2, 2, 2, 1}, []float64{0.2, 0.4, -0.2, 0}, []int{2, 3, 2, 1},
		},
		{
			false,
			[]int{2, 2, 1, 1}, []float64{-0.1, 0, 0.1, 0.2}, []int{2, 2, 1, 2},
			[]int{2, 2, 2, 3}, []float64{0.2, 0.4, -0.2, 0}, []int{2, 2, 1, 3},
		},
	}

	for i, test := range tests {
		reader.oddCounts = test.oddCounts
		reader.evenCounts = test.evenCounts
		reader.oddRoundingErrors = test.oddErrors
		reader.evenRoundingErrors = test.evenErrors
		numModules := 15
		if test.outside {
			numModules = 16
		}

		e := reader.adjustOddEvenCounts(test.outside, numModules)

		if test.oddWants == nil && test.evenWants == nil {
			if _, ok := e.(model.NotFoundException); !ok {
				t.Fatalf("adjustOddEvenCounts[%v] must NotFoundException, %T", i, e)
			}
			continue
		}
		if e != nil {
			t.Fatalf("adjustOddEvenCounts[%v] error: %v", i, e)
		}
		if !reflect.DeepEqual(reader.oddCounts, test.oddWants) {
			t.Fatalf("adjustOddEvenCounts[%v] odd: %v, wants %v", i, reader.oddCounts, test.oddWants)
		}
		if !reflect.DeepEqual(reader.evenCounts, test.evenWants) {
			t.Fatalf("adjustOddEvenCounts[%v] even: %v, wants %v", i, reader.evenCounts, test.evenWants)
		}
	}
}

func TestRSS14Reader_decodeDataCharacter(t *testing.T) {
	reader := NewRSS14Reader().(*rss14Reader)

	row := testkit.NewBitArrayFromString("00001" + "000111111110010" + "1000000000100001")
	pattern := NewFinderPattern(0, []int{5, 20}, 5, 20, 0)
	_, e := reader.decodeDataCharacter(row, pattern, false)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("decodeDataCharacter must NotFoundException: %T", e)
	}

	row = testkit.NewBitArrayFromString(
		"10100111110010111" + "000111111110010" + "1110100010011101")
	pattern = NewFinderPattern(0, []int{17, 32}, 17, 32, 0)

	r, e := reader.decodeDataCharacter(row, pattern, true)
	if e != nil {
		t.Fatalf("decodeDataCharacter error: %v", e)
	}
	if v, wants := r.GetValue(), 2315; v != wants {
		t.Fatalf("decodeDataCharacter(outside) value = %v, wants %v", v, wants)
	}
	if c, wants := r.GetChecksumPortion(), 7852; c != wants {
		t.Fatalf("decodeDataCharacter(outside) checksumPotion = %v, wants %v", c, wants)
	}

	r, e = reader.decodeDataCharacter(row, pattern, false)
	if e != nil {
		t.Fatalf("decodeDataCharacter error: %v", e)
	}
	if v, wants := r.GetValue(), 842; v != wants {
		t.Fatalf("decodeDataCharacter(inside) value = %v, wants %v", v, wants)
	}
	if c, wants := r.GetChecksumPortion(), 7831; c != wants {
		t.Fatalf("decodeDataCharacter(inside) checksumPotion = %v, wants %v", c, wants)
	}
}

func TestRSS14Reader_decodePair(t *testing.T) {
	reader := NewRSS14Reader().(*rss14Reader)

	row := testkit.NewBitArrayFromString("00011000")
	if p := reader.decodePair(row, false, 0, nil); p != nil {
		t.Fatalf("decodePair must be nil, %v", p)
	}

	row = testkit.NewBitArrayFromString("0101111100000101")
	if p := reader.decodePair(row, false, 0, nil); p != nil {
		t.Fatalf("decodePair must be nil, %v", p)
	}

	row = testkit.NewBitArrayFromString("" +
		"01011101111111111" + "000111111110010" + "1001100110011001")
	if p := reader.decodePair(row, false, 0, nil); p != nil {
		t.Fatalf("decodePair must be nil, %v", p)
	}

	row = testkit.NewBitArrayFromString(
		"10011001100110011" + "000111111110010" + "1000000000100001")
	if p := reader.decodePair(row, false, 0, nil); p != nil {
		t.Fatalf("decodePair must be nil, %v", p)
	}

	rps := make([]model.ResultPoint, 0)
	hints := model.DecodeHints{
		model.DecodeHintNeedResultPointCallback: model.ResultPointCallback(
			func(rp model.ResultPoint) {
				rps = append(rps, rp)
			}),
	}

	row = testkit.NewBitArrayFromString("" +
		"01" +
		"0001010111000111" +
		"011100000000010" +
		"111010001001110" +
		"101101111001100" +
		"101111100000111" +
		"0010011101110111" +
		"010")

	p := reader.decodePair(row, false, 0, hints)
	if p == nil {
		t.Fatalf("decodePair(left) = nil")
	}
	if v, wants := p.GetValue(), 2733309; v != wants {
		t.Fatalf("left value = %v, wants %v", v, wants)
	}
	if l, wants := len(rps), 1; l != wants {
		t.Fatalf("len(rps) = %v, wants %v", l, wants)
	}
	if x, y, wx, wy := rps[0].GetX(), rps[0].GetY(), 25.0, 0.0; x != wx || y != wy {
		t.Fatalf("rps[0] = (%v,%v), wants (%v,%v)", x, y, wx, wy)
	}

	row.Reverse()
	p = reader.decodePair(row, true, 0, hints)
	if p == nil {
		t.Fatalf("decodePair(right) = nil")
	}
	if v, wants := p.GetValue(), 1170097; v != wants {
		t.Fatalf("right value = %v, wants %v", v, wants)
	}
	if l, wants := len(rps), 2; l != wants {
		t.Fatalf("len(rps) = %v, wants %v", l, wants)
	}
	if x, y, wx, wy := rps[1].GetX(), rps[1].GetY(), 70.0, 0.0; x != wx || y != wy {
		t.Fatalf("rps[0] = (%v,%v), wants (%v,%v)", x, y, wx, wy)
	}
}

func TestCheckChecksum(t *testing.T) {
	left := NewPair(2733309, 40924, NewFinderPattern(8, []int{18, 33}, 18, 33, 0))
	right := NewPair(1170097, 32656, NewFinderPattern(1, []int{19, 34}, 77, 62, 0))

	if !checkChecksum(left, right) {
		t.Fatalf("checkChecksum must true")
	}

	left.checksumPortion++
	if checkChecksum(left, right) {
		t.Fatalf("checkChecksum must false")
	}

	left.checksumPortion--
	right.checksumPortion++
	if checkChecksum(left, right) {
		t.Fatalf("checkChecksum must false")
	}

	right.checksumPortion--
	left.finderPattern.value = 2
	if checkChecksum(left, right) {
		t.Fatalf("checkChecksum must false")
	}

	left.finderPattern.value = 8
	right.finderPattern.value = 2
	if checkChecksum(left, right) {
		t.Fatalf("checkChecksum must false")
	}
}

func TestConstructResult(t *testing.T) {

	left := NewPair(27210, 39476, NewFinderPattern(5, []int{1, 3}, 13, 17, 10))
	right := NewPair(2923880, 30676, NewFinderPattern(0, []int{5, 7}, 31, 37, 20))

	result := constructResult(left, right)

	if f, wants := result.GetBarcodeFormat(), model.FormatRSS14; f != wants {
		t.Fatalf("result format = %v, wants %v", f, wants)
	}
	if txt, wants := result.GetText(), "01234567890500"; txt != wants {
		t.Fatalf("result text = \"%v\", wants \"%v\"", txt, wants)
	}
	expectPoints := []model.ResultPoint{
		model.NewResultPoint(13, 10),
		model.NewResultPoint(17, 10),
		model.NewResultPoint(31, 20),
		model.NewResultPoint(37, 20),
	}
	if l, wants := len(result.GetResultPoints()), 4; l != wants {
		t.Fatalf("len(ResultPoints) = %v, wants %v", l, wants)
	}
CHECKRESULTPOINTS:
	for _, ep := range expectPoints {
		ex := ep.GetX()
		ey := ep.GetY()
		for _, rp := range result.GetResultPoints() {
			if x, y := rp.GetX(), rp.GetY(); x == ex && y == ey {
				continue CHECKRESULTPOINTS
			}
		}
		t.Fatalf("ResultPoint must contains %v", ep)
	}
}

func TestRSS14Reader_DecodeRow(t *testing.T) {

	rowstr := "01" +
		"0100010001000001" +
		"001111100000010" +
		"111011100111010" +
		"111100110110100" +
		"101100000000111" +
		"0001101001100111" +
		"01"

	reader := NewRSS14Reader().(*rss14Reader)

	row := testkit.NewBitArrayFromString(rowstr[:50])
	_, e := reader.DecodeRow(0, row, nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("DecodeRow must NotFoundException, %T", e)
	}

	row = testkit.NewBitArrayFromString(rowstr)
	reader.DecodeRow(0, row, nil)
	reader.DecodeRow(0, row, nil)

	row = testkit.NewBitArrayFromString(rowstr[30:])
	r, e := reader.DecodeRow(2, row, nil)
	if e != nil {
		t.Fatalf("DecodeRow error: %v", e)
	}
	if txt, wants := r.GetText(), "01234567890500"; txt != wants {
		t.Fatalf("DecodeRow = \"%v\", wants \"%v\"", txt, wants)
	}

	reader.Reset()
	if left := reader.possibleLeftPairs; len(left) != 0 {
		t.Fatalf("Reset() failed: left=%v", left)
	}
	if right := reader.possibleRightPairs; len(right) != 0 {
		t.Fatalf("Reset() failed: right=%v", right)
	}

	_, e = reader.DecodeRow(0, row, nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("DecodeRow must NotFoundException, %T", e)
	}
}

func TestRSS14Reader(t *testing.T) {

	reader := NewRSS14Reader()
	format := model.FormatRSS14
	harder := model.DecodeHints{
		model.DecodeHintTryHarder: true,
	}

	tests := []struct {
		file     string
		wants    string
		hints    model.DecodeHints
		metadata map[model.ResultMetadataType]interface{}
	}{

		{
			"testdata/1_1.png", "04412345678909", nil,
			map[model.ResultMetadataType]interface{}{
				model.MetadataSymbologyIdentifier: "]e0",
			},
		},
		{"testdata/1_2.png", "00821935106427", nil, nil},
		{"testdata/1_3.png", "00075678164125", nil, nil},
		{"testdata/1_4.png", "20012345678909", nil, nil},
		{"testdata/1_5.png", "00034567890125", nil, nil},
		{"testdata/1_6.png", "00012345678905", nil, nil},

		{"testdata/2_6.png", "02001234567893", harder, nil},
		{"testdata/2_7.png", "02001234567893", nil, nil},
		{"testdata/2_8.png", "02001234567893", nil, nil},
		{"testdata/2_13.png", "02001234567893", nil, nil},
		{"testdata/2_14.png", "02001234567893", harder, nil},
		{"testdata/2_20.png", "00012345678905", harder, nil},
		{"testdata/2_23.png", "00012345678905", harder, nil},
		{"testdata/2_24.png", "00012345678905", harder, nil},
	}
	for _, test := range tests {
		testkit.TestFile(t, reader, test.file, test.wants, format, test.hints, test.metadata)
		reader.Reset()
	}
}

func TestCombines(t *testing.T) {
	tests := []struct {
		n     int
		r     int
		wants int
	}{
		{1, 1, 1},
		{5, 5, 1},
		{5, 2, 10},
		{5, 3, 10},
		{10, 3, 120},
		{10, 4, 210},
		{10, 5, 252},
		{10, 6, 210},
	}
	for _, test := range tests {
		c := combins(test.n, test.r)
		if c != test.wants {
			t.Fatalf("combins(%v, %v) = %v, wants %v", test.n, test.r, c, test.wants)
		}
	}
}

func TestRSSUtils_getRSSvalue(t *testing.T) {
	tests := []struct {
		widths   []int
		maxWidth int
		noNarrow bool
		wants    int
	}{
		{[]int{2, 3, 4, 3}, 8, false, 60},
		{[]int{1, 1, 1, 1}, 1, true, 0},
		{[]int{1, 2, 5, 1}, 6, true, 10},
		{[]int{2, 2, 1, 1}, 3, false, 8},
		{[]int{1, 3, 1, 1}, 3, false, 5},
		{[]int{2, 3, 1, 4}, 6, true, 33},
		{[]int{1, 2, 1, 1}, 2, true, 2},
		{[]int{1, 1, 2, 8}, 8, false, 0},
	}
	for _, test := range tests {
		r := getRSSValue(test.widths, test.maxWidth, test.noNarrow)
		if r != test.wants {
			t.Fatalf("getRSSValue(%v) = %v", test, r)
		}
	}
}

func TestUPCEANReader_findStartGuardPattern(t *testing.T) {
	row := model.NewBitArray(10)

	_, e := upceanFindStartGuardPattern(row)
	if e == nil {
		t.Fatalf("findStartGuardPattern must be error")
	}

	row.Set(3)
	row.Set(5)
	startRange, e := upceanFindStartGuardPattern(row)
	if e != nil {
		t.Fatalf("findStartGuardPattern returns error, %v", e)
	}
	if !reflect.DeepEqual(startRange, []int{3, 6}) {
		t.Fatalf("findStartGuardPattern = %v, expect [3 6]", startRange)
	}
}

func TestUPCEANReader_checkChecksum(t *testing.T) {
	r, e := upceanCheckChecksum("")
	if e != nil {
		t.Fatalf("checkChecksum(\"\") returns error, %v", e)
	}
	if r != false {
		t.Fatalf("checkChecksum(\"\") =%v, expect false", r)
	}

	_, e = upceanCheckChecksum("01234567890a3")
	if e == nil {
		t.Fatalf("checkChecksum(\"01234567890a3\") must be error")
	}

	_, e = upceanCheckChecksum("0123456789a03")
	if e == nil {
		t.Fatalf("checkChecksum(\"01234567890a3\") must be error")
	}

	r, e = upceanCheckChecksum("0123456789012")
	if e != nil {
		t.Fatalf("checkChecksum(\"0123456789012\") returns error, %v", e)
	}
	if r != true {
		t.Fatalf("checkChecksum(\"0123456789012\") must be true")
	}

	r, e = upceanCheckChecksum("0123456789013")
	if e != nil {
		t.Fatalf("checkChecksum(\"0123456789013\") returns error, %v", e)
	}
	if r != false {
		t.Fatalf("checkChecksum(\"0123456789013\") must be false")
	}
}

func TestUPCEANReader_decodeEnd(t *testing.T) {
	row := model.NewBitArray(10)
	row.Set(2)
	row.Set(5)
	row.Set(7)

	_, e := upceanDecodeEnd(row, 7)
	if e == nil {
		t.Fatalf("decodeEnd must be error")
	}

	endRange, e := upceanDecodeEnd(row, 4)
	if e != nil {
		t.Fatalf("decodeEnd returns error, %v", e)
	}
	if !reflect.DeepEqual(endRange, []int{5, 8}) {
		t.Fatalf("decodeEnd = %v, expect [5 8]", endRange)
	}
}

func TestUPCEANReader_findGuardPattern(t *testing.T) {
	pattern := []int{1, 3, 2, 1}
	row := model.NewBitArray(20)

	row.Set(1)
	row.Set(3)
	row.Set(4)
	row.Set(5)
	row.Set(6)
	row.Set(10)
	prange, e := upceanFindGuardPattern(row, 0, true, pattern)
	if e != nil {
		t.Fatalf("findGuardPattern returns error, %v", e)
	}
	if !reflect.DeepEqual(prange, []int{2, 11}) {
		t.Fatalf("findGuardPattern = %v, expect [2 11]", prange)
	}
}

func TestUPCEANReader_decodeDigit(t *testing.T) {
	row := model.NewBitArray(10)
	counters := make([]int, 4)

	_, e := upceanDecodeDigit(row, counters, 0, upceanLPatterns)
	if e == nil {
		t.Fatalf("decodeDigit must be error")
	}

	row.Set(1)
	row.Set(9)
	_, e = upceanDecodeDigit(row, counters, 0, upceanLPatterns)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("decodeDigit must be NotFoundException, %T", e)
	}

	row.Set(5)
	row.Set(6)
	i, e := upceanDecodeDigit(row, counters, 0, upceanLPatterns)
	if e != nil {
		t.Fatalf("decodeDigit returns error, %v", e)
	}
	if i != 4 {
		t.Fatalf("decodeDigit = %v, expect 4", i)
	}
}

type testMiddleDecoder struct {
	*upceanReader
	data  []byte
	ean13 bool
}

func newTestMiddleDecoder(data []byte, ean13 bool) *testMiddleDecoder {
	this := &testMiddleDecoder{
		data:  data,
		ean13: ean13,
	}
	this.upceanReader = newUPCEANReader(this)
	return this
}

func (t *testMiddleDecoder) decodeMiddle(row *model.BitArray, startRange []int, result []byte) (int, []byte, error) {
	if len(t.data) == 0 {
		return 0, result, model.NewFormatException()
	}
	result = append(result, t.data...)
	return startRange[1] + len(t.data), result, nil
}

func (t *testMiddleDecoder) getBarcodeFormat() model.BarcodeFormat {
	if t.ean13 {
		return model.FormatEAN13
	}
	return model.FormatEAN8
}

func (this *testMiddleDecoder) decodeEnd(row *model.BitArray, endStart int) ([]int, error) {
	return upceanDecodeEnd(row, endStart)
}

func (this *testMiddleDecoder) checkChecksum(s string) (bool, error) {
	return upceanCheckChecksum(s)
}

func TestUPCEANReader_DecodeRow(t *testing.T) {

	row := model.NewBitArray(13)
	reader := newTestMiddleDecoder([]byte{}, false)
	_, e := reader.DecodeRow(5, row, nil)
	if e == nil {
		t.Fatalf("DecodeRow must be error")
	}

	row.Set(3)
	row.Set(5)
	_, e = reader.DecodeRow(5, row, nil)
	if e == nil {
		t.Fatalf("DecodeRow must be error")
	}

	data := []byte{'0', '1', '2'}
	reader = newTestMiddleDecoder(data, false)
	_, e = reader.DecodeRow(5, row, nil)
	if e == nil {
		t.Fatalf("DecodeRow must be error")
	}

	row.Set(9)
	row.Set(11)
	_, e = reader.DecodeRow(5, row, nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("DecodeRow must be NotFoundException, %T", e)
	}

	row = model.NewBitArray(25)
	row.Set(3)
	row.Set(5)
	row.Set(9)
	row.Set(11)
	row.Set(13)
	_, e = reader.DecodeRow(5, row, nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("DecodeRow must be NotFoundException, %T", e)
	}

	row.Flip(13)
	_, e = reader.DecodeRow(5, row, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("DecodeRow must be FormatException, %T", e)
	}

	data = []byte("a1234567")
	reader = newTestMiddleDecoder(data, false)
	row.Set(15)
	row.Set(17)
	_, e = reader.DecodeRow(5, row, nil)
	if e == nil {
		t.Fatalf("DecodeRow must be error")
	}

	data = []byte("01234567")
	reader = newTestMiddleDecoder(data, false)
	_, e = reader.DecodeRow(5, row, nil)
	if _, ok := e.(model.ChecksumException); !ok {
		t.Fatalf("DecodeRow must be ChecksumException, %T", e)
	}

	data = []byte("01234565")
	reader = newTestMiddleDecoder(data, false)
	result, e := reader.DecodeRow(5, row, nil)
	if e != nil {
		t.Fatalf("DecodeRow returns error, %v", e)
	}
	if str := result.GetText(); str != "01234565" {
		t.Fatalf("result text = \"%v\", expect \"01234565\"", str)
	}
	rps := result.GetResultPoints()
	if x, y := rps[0].GetX(), rps[0].GetY(); x != 4.5 || y != 5 {
		t.Fatalf("result point[0] = (%v, %v), expect (4.5, 5)", x, y)
	}
	if x, y := rps[1].GetX(), rps[1].GetY(); x != 16.5 || y != 5 {
		t.Fatalf("result point[1] = (%v, %v), expect (16.5, 5)", x, y)
	}
	if format := result.GetBarcodeFormat(); format != model.FormatEAN8 {
		t.Fatalf("result format = %v, expect EAN_8", format)
	}
}

func TestUPCEANReader_DecodeRowWithResultPointCallback(t *testing.T) {
	row := model.NewBitArray(25)
	row.Set(3)
	row.Set(5)
	row.Set(15)
	row.Set(17)
	data := []byte("01234565")
	reader := newTestMiddleDecoder(data, false)

	points := make([]model.ResultPoint, 0)
	callback := model.ResultPointCallback(func(p model.ResultPoint) {
		points = append(points, p)
	})

	hints := make(model.DecodeHints)
	hints[model.DecodeHintNeedResultPointCallback] = callback
	_, e := reader.DecodeRow(7, row, hints)
	if e != nil {
		t.Fatalf("DecodeRow returns error, %v", e)
	}

	if len(points) != 3 {
		t.Fatalf("callbacked points count = %v, expect 3", len(points))
	}
	if x, y := points[0].GetX(), points[0].GetY(); x != 4.5 || y != 7 {
		t.Fatalf("result point[0] = (%v, %v), expect (4.5, 7)", x, y)
	}
	if x, y := points[1].GetX(), points[1].GetY(); x != 14 || y != 7 {
		t.Fatalf("result point[1] = (%v, %v), expect (14, 7)", x, y)
	}
	if x, y := points[2].GetX(), points[2].GetY(); x != 16.5 || y != 7 {
		t.Fatalf("result point[2] = (%v, %v), expect (16.5, 7)", x, y)
	}
}

func TestUPCEANReader_DecodeRowWithExtension(t *testing.T) {
	row := model.NewBitArray(55)
	row.Set(3)
	row.Set(5)
	row.Set(15)
	row.Set(17)

	row.Set(31)
	row.Set(33)
	row.Set(34)
	row.Set(37)
	row.Set(38)
	row.Set(41)
	row.Set(43)
	row.Set(46)
	row.Set(49)
	row.Set(50)

	data := []byte("01234565")
	reader := newTestMiddleDecoder(data, false)

	hints := make(model.DecodeHints)
	hints[model.DecodeHintAllowedEANExtensions] = []int{5}
	_, e := reader.DecodeRow(7, row, hints)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("DecodeRow must be NotFoundException, %T", e)
	}

	hints[model.DecodeHintAllowedEANExtensions] = []int{2, 5}
	result, e := reader.DecodeRow(7, row, hints)
	if e != nil {
		t.Fatalf("DecodeRow returns error, %v", e)
	}
	meta := result.GetResultMetadata()
	ext, ok := meta[model.MetadataUPCEANExtension]
	if !ok {
		t.Fatalf("metadata must have key UPC_EAN_EXTENSION")
	}
	if s := ext.(string); s != "12" {
		t.Fatalf("metadata[UPC_EAN_EXTENSION] = \"%v\", expect \"12\"", s)
	}
	issue, ok := meta[model.MetadataIssueNumber]
	if !ok {
		t.Fatalf("metadata must have key ISSUE_NUMBER")
	}
	if i := issue.(int); i != 12 {
		t.Fatalf("metadata[UPC_EAN_EXTENSION] = %v, expect 12", i)
	}
}

func TestUPCEANReader_DecodeRowEAN13(t *testing.T) {
	row := model.NewBitArray(36)
	row.Set(3)
	row.Set(5)
	row.Set(29)
	row.Set(31)

	data := []byte("0123456789012")
	reader := newTestMiddleDecoder(data, true)
	result, e := reader.DecodeRow(7, row, nil)
	if e != nil {
		t.Fatalf("DecodeRow returns error, %v", e)
	}
	meta := result.GetResultMetadata()
	country, ok := meta[model.MetadataPossibleCountry]
	if !ok {
		t.Fatalf("metadata must have key POSSIBLE_COUNTRY")
	}
	if country != "US/CA" {
		t.Fatalf("metadata[POSSIBLE_COUNTRY] = %v, expect US/CA", country)
	}
}

func testEan13Reader_determineFirstDigit(t testing.TB, p int, expect byte) {
	t.Helper()
	d, e := ean13DetermineFirstDigit(p)
	if e != nil {
		t.Fatalf("determineFirstDigit(%v) returns errror, %v", p, e)
	}
	if d != expect {
		t.Fatalf("determineFirstDigit(%v) = %v, expect %v", p, d, expect)
	}
}

func TestEan13Reader_determineFirstDigit(t *testing.T) {
	testEan13Reader_determineFirstDigit(t, 0x00, 0)
	testEan13Reader_determineFirstDigit(t, 0x0b, 1)
	testEan13Reader_determineFirstDigit(t, 0x0d, 2)
	testEan13Reader_determineFirstDigit(t, 0x0e, 3)
	testEan13Reader_determineFirstDigit(t, 0x13, 4)
	testEan13Reader_determineFirstDigit(t, 0x19, 5)
	testEan13Reader_determineFirstDigit(t, 0x1c, 6)
	testEan13Reader_determineFirstDigit(t, 0x15, 7)
	testEan13Reader_determineFirstDigit(t, 0x16, 8)
	testEan13Reader_determineFirstDigit(t, 0x1a, 9)

	_, e := ean13DetermineFirstDigit(0x01)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("determineFirstDigit(0x01) must be NotFoundException, %T", e)
	}
}

func TestEan13Reader_getBarcodeFormat(t *testing.T) {
	r := &ean13Reader{}
	f := r.getBarcodeFormat()
	if f != model.FormatEAN13 {
		t.Fatalf("getBarcodeFormat = %v, expect EAN_13", f)
	}
}

func TestEan13Reader_decodeMiddle(t *testing.T) {
	r := &ean13Reader{decodeMiddleCounters: make([]int, 4)}
	result := make([]byte, 13)
	row := model.NewBitArray(120)
	startRange := []int{3, 6}

	_, _, e := r.decodeMiddle(row, startRange, result[:0])
	if e == nil {
		t.Fatalf("decodeMiddle must be error")
	}

	row.Set(8)
	row.Set(11)
	row.Set(12)

	row.Set(14)
	row.Set(15)
	row.Set(16)
	row.Set(17)
	row.Set(19)

	row.Set(22)
	row.Set(23)
	row.Set(24)
	row.Set(26)

	row.Set(28)
	row.Set(29)
	row.Set(33)

	row.Set(38)
	row.Set(40)

	row.Set(42)
	row.Set(43)
	row.Set(44)
	row.Set(46)
	row.Set(47)
	_, _, e = r.decodeMiddle(row, startRange, result[:0])
	if e == nil {
		t.Fatalf("decodeMiddle must be error")
	}

	row.Flip(42)
	row.Flip(44)
	row.Flip(46)
	_, _, e = r.decodeMiddle(row, startRange, result[:0])
	if e == nil {
		t.Fatalf("decodeMiddle must be error")
	}

	row.Set(49)
	row.Set(51)
	row.Set(53)
	_, _, e = r.decodeMiddle(row, startRange, result[:0])
	if e == nil {
		t.Fatalf("decodeMiddle must be error")
	}

	row.Set(56)

	row.Set(60)
	row.Set(61)
	row.Set(62)
	row.Set(64)

	row.Set(67)
	row.Set(68)
	row.Set(69)
	row.Set(72)

	row.Set(74)
	row.Set(75)
	row.Set(78)
	row.Set(79)

	row.Set(81)
	row.Set(82)
	row.Set(84)
	row.Set(85)

	row.Set(88)
	row.Set(93)

	row.Set(95)

	offset, result, e := r.decodeMiddle(row, startRange, result[:0])
	if e != nil {
		t.Fatalf("decodeMiddle retuns error, %v", e)
	}
	if offset != 95 {
		t.Fatalf("decodeMiddle offset = %v, expect 95", offset)
	}
	if s := string(result); s != "1234567890123" {
		t.Fatalf("decodeMiddle result = \"%v\", expect \"1234567890123\"", s)
	}
}

func TestEan13Reader(t *testing.T) {

	reader := NewEAN13Reader()
	format := model.FormatEAN13
	harder := model.DecodeHints{
		model.DecodeHintTryHarder: true,
	}

	tests := []struct {
		file     string
		wants    string
		hints    model.DecodeHints
		metadata map[model.ResultMetadataType]interface{}
	}{
		{
			"testdata/ean13/1.png", "8413000065504", nil,
			map[model.ResultMetadataType]interface{}{
				model.MetadataSymbologyIdentifier: "]E0",
			},
		},
		{"testdata/ean13/2.png", "8480010092271", nil, nil},
		{"testdata/ean13/3.png", "8480000823274", nil, nil},
		{"testdata/ean13/4.png", "5449000039231", nil, nil},
		{"testdata/ean13/5.png", "8410054010412", nil, nil},
		{"testdata/ean13/6.png", "8480010045062", nil, nil},
		{"testdata/ean13/7.png", "9788430532674", nil, nil},
		{"testdata/ean13/8.png", "8480017507990", nil, nil},
		{"testdata/ean13/9.png", "3166298099809", nil, nil},
		{"testdata/ean13/10.png", "8480010001136", nil, nil},
		{"testdata/ean13/12.png", "5201815331227", nil, nil},
		{"testdata/ean13/13.png", "8413600298517", nil, nil},
		{"testdata/ean13/14.png", "3560070169443", nil, nil},
		{"testdata/ean13/15.png", "4045787034318", nil, nil},
		{"testdata/ean13/18.png", "3086126100326", nil, nil},
		{"testdata/ean13/19.png", "4820024790635", nil, nil},
		{"testdata/ean13/20.png", "4000539017100", harder, nil},
		{"testdata/ean13/21.png", "7622200008018", nil, nil},
		{"testdata/ean13/22.png", "5603667020517", nil, nil},
		{"testdata/ean13/23.png", "7622400791949", nil, nil},
		{"testdata/ean13/24.png", "5709262942503", nil, nil},
		{"testdata/ean13/25.png", "9780140013993", nil, nil},
		{"testdata/ean13/26.png", "4901780188352", nil, nil},
		{"testdata/ean13/28.png", "9771699057002", nil, nil},
		{"testdata/ean13/29.png", "4007817327098", nil, nil},
		{"testdata/ean13/30.png", "5025121072311", nil, nil},
		{"testdata/ean13/31.png", "9780393058673", nil, nil},
		{"testdata/ean13/32.png", "9780393058673", nil, nil},
		{"testdata/ean13/33.png", "9781558604971", nil, nil},

		{"testdata/ean13/35.png", "5030159003930", harder, nil},

		{"testdata/ean13/37.png", "5000213002834", harder, nil},
		{"testdata/ean13/38.png", "9780201752847", harder, nil},
	}
	for _, test := range tests {
		testkit.TestFile(t, reader, test.file, test.wants, format, test.hints, test.metadata)
	}
}

func TestEan13ReaderWithExtension(t *testing.T) {

	hints := model.DecodeHints{
		model.DecodeHintAllowedEANExtensions: []int{2, 5},
	}

	reader := NewEAN13Reader()
	bmp := testkit.NewBinaryBitmapFromFile("testdata/ean13/ean13-1.png")
	result, e := reader.Decode(bmp, hints)
	if e != nil {
		t.Fatalf("read file failed, %v", e)
	}

	expect := "9780201310054"
	if txt := result.GetText(); txt != expect {
		t.Fatalf("result = \"%v\", expect \"%v\"", txt, expect)
	}

	meta := result.GetResultMetadata()
	ext, ok := meta[model.MetadataUPCEANExtension]
	if !ok {
		t.Fatalf("metadata must contain key UPC_EAN_EXTENSION")
	}
	if ext != "54999" {
		t.Fatalf("metadata[UPC_EAN_EXTENSION] = \"%v\", expect \"54999\"", ext)
	}
	price, ok := meta[model.MetadataSuggestedPrice]
	if !ok {
		t.Fatalf("metadata must contain key SUGGESTED_PRICE")
	}
	if price != "$49.99" {
		t.Fatalf("metadata[SUGGESTED_PRICE] = \"%v\", expect \"$49.99\"", price)
	}
}

func TestEan8Reader_getBarcodeFormat(t *testing.T) {
	reader := NewEAN8Reader().(*ean8Reader)
	f := reader.getBarcodeFormat()
	if f != model.FormatEAN8 {
		t.Fatalf("getBarcodeFormat = %v, expect EAN_8", f)
	}
}

func TestEan8Reader_decodeMiddle(t *testing.T) {
	reader := NewEAN8Reader().(*ean8Reader)
	result := make([]byte, 0, 8)
	row := model.NewBitArray(70)
	startRange := []int{3, 6}

	_, _, e := reader.decodeMiddle(row, startRange, result[:0])
	if e == nil {
		t.Fatalf("decodeMiddle must be error")
	}

	row.Set(8)
	row.Set(9)
	row.Set(12)

	row.Set(15)
	row.Set(18)
	row.Set(19)

	row.Set(21)
	row.Set(22)
	row.Set(23)
	row.Set(24)
	row.Set(26)

	row.Set(28)
	row.Set(32)
	row.Set(33)
	_, _, e = reader.decodeMiddle(row, startRange, result[:0])
	if e == nil {
		t.Fatalf("decodeMiddle must be error")
	}

	row.Set(35)
	row.Set(37)
	row.Set(39)
	_, _, e = reader.decodeMiddle(row, startRange, result[:0])
	if e == nil {
		t.Fatalf("decodeMiddle must be error")
	}

	row.Set(42)
	row.Set(43)
	row.Set(44)

	row.Set(46)
	row.Set(48)

	row.Set(53)
	row.Set(57)

	row.Set(60)
	row.Set(63)

	row.Set(67)
	offset, result, e := reader.decodeMiddle(row, startRange, result[:0])
	if e != nil {
		t.Fatalf("decodeMiddle returns error, %v", e)
	}
	if offset != 67 {
		t.Fatalf("decodeMiddle offset = %v, expect 67", offset)
	}
	if s := string(result); s != "12345678" {
		t.Fatalf("decodeMiddle result = \"%v\", expect \"12345678\"", s)
	}
}

func TestEAN8Reader(t *testing.T) {

	reader := NewEAN8Reader()
	format := model.FormatEAN8

	tests := []struct {
		file     string
		wants    string
		metadata map[model.ResultMetadataType]interface{}
	}{
		{
			"testdata/ean8/1.png", "48512343",
			map[model.ResultMetadataType]interface{}{
				model.MetadataSymbologyIdentifier: "]E4",
			},
		},
		{"testdata/ean8/2.png", "12345670", nil},
		{"testdata/ean8/3.png", "12345670", nil},
		{"testdata/ean8/4.png", "67678983", nil},
		{"testdata/ean8/5.png", "80674313", nil},
		{"testdata/ean8/6.png", "59001270", nil},
		{"testdata/ean8/7.png", "50487066", nil},
		{"testdata/ean8/8.png", "55123457", nil},
	}
	for _, test := range tests {
		testkit.TestFile(t, reader, test.file, test.wants, format, nil, test.metadata)
	}
}

func TestUPCAReader_DecodeRow(t *testing.T) {
	reader := NewUPCAReader().(*upcAReader)
	row := model.NewBitArray(105)

	_, e := reader.DecodeRow(10, row, nil)
	if e == nil {
		t.Fatalf("DecodeRow must be error")
	}

	for i, b := range "00010100100110111101001110101100010000101001000101010100100011101001110010110011011011001001000101000" {
		if b == '1' {
			row.Set(i)
		}
	}

	_, e = reader.DecodeRow(10, row, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("DecodeRow must be FormatException, %T", e)
	}

	for i, b := range "000101001100100100110111101010001101100010101111010101000100100100011101001110010110011011011001010000" {
		if b == '1' {
			row.Set(i)
		} else if row.Get(i) {
			row.Flip(i)
		}
	}

	result, e := reader.DecodeRow(10, row, nil)
	if e != nil {
		t.Fatalf("DecodeRow returns error, %v", e)
	}
	if format := result.GetBarcodeFormat(); format != model.FormatUPCA {
		t.Fatalf("DecodeRow format = %v, expect UPC_A", format)
	}
	if text := result.GetText(); text != "123456789012" {
		t.Fatalf("DecodeRow text = \"%v\",  expect \"123456789012\"", text)
	}
}

func TestUPCAReader_DecodeWithoutHint(t *testing.T) {
	bmp := testkit.NewBinaryBitmapFromFile("testdata/upca/2.png")

	result, e := NewUPCAReader().DecodeWithoutHints(bmp)
	if e != nil {
		t.Fatalf("DecodeWithoutHints returns error, %v", e)
	}
	if format := result.GetBarcodeFormat(); format != model.FormatUPCA {
		t.Fatalf("DecodeWithoutHints format = %v, expect UPC_A", format)
	}
	if text := result.GetText(); text != "036602301467" {
		t.Fatalf("DecodeWithoutHints text = \"%v\",  expect \"036602301467\"", text)
	}
}

func TestUPCAReader(t *testing.T) {

	reader := NewUPCAReader()
	format := model.FormatUPCA
	harder := model.DecodeHints{
		model.DecodeHintTryHarder: true,
	}

	bmp := testkit.NewBinaryBitmapFromFile("testdata/upca/1.png")
	_, e := reader.Decode(bmp, harder)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("Decode \"testdata/upca/1.png\" must be NotFoundException, %T", e)
	}

	tests := []struct {
		file   string
		wants  string
		harder model.DecodeHints
	}{
		{"testdata/upca/2.png", "036602301467", nil},
		{"testdata/upca/3.png", "070097025088", harder},

		{"testdata/upca/5.png", "070097025088", nil},
		{"testdata/upca/8.png", "071831007995", nil},
		{"testdata/upca/9.png", "071831007995", nil},
		{"testdata/upca/10.png", "027011006951", nil},
		{"testdata/upca/11.png", "027011006951", nil},
		{"testdata/upca/12.png", "781735802045", harder},
		{"testdata/upca/13.png", "781735802045", nil},
		{"testdata/upca/16.png", "456314319671", nil},
		{"testdata/upca/17.png", "434704791429", nil},
		{"testdata/upca/18.png", "024543136538", harder},

		{"testdata/upca/21.png", "752919460009", nil},
		{"testdata/upca/27.png", "606949762520", nil},
		{"testdata/upca/28.png", "061869053712", nil},
		{"testdata/upca/29.png", "619659023935", nil},
		{"testdata/upca/35.png", "045496442736", nil},
	}
	for _, test := range tests {
		testkit.TestFile(t, reader, test.file, test.wants, format, test.harder, nil)
	}
}

func TestUpcAReader_getBarcodeFormat(t *testing.T) {
	reader := NewUPCAReader().(*upcAReader)
	wants := model.FormatUPCA
	if f := reader.getBarcodeFormat(); f != wants {
		t.Fatalf("getBarcodeFormat() = %v, wants =%v", f, wants)
	}
}

func TestUPCEReader_decodeMiddle(t *testing.T) {
	reader := &upcEReader{
		decodeMiddleCounters: make([]int, 4),
	}
	result := make([]byte, 4)
	startRange := []int{3, 6}

	row := model.NewBitArray(60)

	_, _, e := reader.decodeMiddle(row, startRange, result[:0])
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("decodeMiddle must be NotFoundException, %T", e)
	}

	row.Set(7)
	row.Set(8)
	row.Set(11)
	row.Set(12)

	row.Set(15)
	row.Set(16)
	row.Set(18)
	row.Set(19)

	row.Set(21)
	row.Set(22)
	row.Set(23)
	row.Set(24)
	row.Set(26)

	row.Set(29)
	row.Set(30)
	row.Set(31)
	row.Set(33)

	row.Set(35)
	row.Set(36)
	row.Set(40)

	row.Set(42)
	row.Set(47)

	_, _, e = reader.decodeMiddle(row, startRange, result[:0])
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("decodeMiddle must be NotFoundException, %T", e)
	}

	row.Flip(43)
	row.Flip(44)
	row.Flip(45)

	offset, result, e := reader.decodeMiddle(row, startRange, result[:0])
	if e != nil {
		t.Fatalf("decodeMiddle returns error, %v", e)
	}
	if offset != 48 {
		t.Fatalf("decodeMiddle offset = %v, expect 48", offset)
	}
	if str := string(result); str != "01234531" {
		t.Fatalf("decodeMiddle result = \"%v\", expect \"01234531\"", str)
	}
}

func testConvertUPCEtoUPCA(t testing.TB, upce, expect string) {
	t.Helper()
	upca := convertUPCEtoUPCA(upce)
	if upca != expect {
		t.Fatalf("UPCEtoUPCE: %s => %s, expect %s", upce, upca, expect)
	}
}

func TestConvertUPCEtoUPCA(t *testing.T) {
	testConvertUPCEtoUPCA(t, "0123450", "01200000345")
	testConvertUPCEtoUPCA(t, "0123451", "01210000345")
	testConvertUPCEtoUPCA(t, "0123452", "01220000345")
	testConvertUPCEtoUPCA(t, "0123453", "01230000045")
	testConvertUPCEtoUPCA(t, "0123454", "01234000005")
	testConvertUPCEtoUPCA(t, "0123459", "01234500009")
	testConvertUPCEtoUPCA(t, "01234531", "012300000451")
}

func TestUPCEReader(t *testing.T) {

	reader := NewUPCEReader()
	format := model.FormatUPCE

	tests := []struct {
		file  string
		wants string
	}{
		{"testdata/upce/1.png", "01234565"},
		{"testdata/upce/2.png", "00123457"},
		{"testdata/upce/4.png", "01234531"},
	}
	for _, test := range tests {
		testkit.TestFile(t, reader, test.file, test.wants, format, nil, nil)
	}
}

func TestUPCEANExtensionSupport_decodeRowFail(t *testing.T) {
	row := model.NewBitArray(20)

	s := NewUPCEANExtensionSupport()
	_, e := s.decodeRow(10, row, 1)
	if e == nil {
		t.Fatalf("decodeRow must return error")
	}

	row.Set(10)
	row.Set(12)
	row.Set(13)
	s = NewUPCEANExtensionSupport()
	_, e = s.decodeRow(10, row, 1)
	if e == nil {
		t.Fatalf("decodeRow must return error")
	}
}

func TestUPCEANExtensionSupport_decodeRowTwoSupport(t *testing.T) {
	row := model.NewBitArray(30)

	row.Set(1)
	row.Set(3)
	row.Set(4)
	row.Set(7)
	row.Set(8)
	row.Set(11)
	row.Set(13)
	row.Set(16)
	row.Set(19)
	row.Set(20)

	s := NewUPCEANExtensionSupport()
	result, e := s.decodeRow(5, row, 0)
	if e != nil {
		t.Fatalf("decodeRow returns error, %v", e)
	}
	if txt := result.GetText(); txt != "12" {
		t.Fatalf("result text = \"%v\", expect \"12\"", txt)
	}
	if format := result.GetBarcodeFormat(); format != model.FormatUPCEANExtension {
		t.Fatalf("result format = %v, expect UPC_EAN_EXTENSION", format)
	}
	meta := result.GetResultMetadata()
	num, ok := meta[model.MetadataIssueNumber]
	if !ok {
		t.Fatalf("result metadata must contain key ISSUE_NUMBER, %v", meta)
	}
	if num != 12 {
		t.Fatalf("result metadata[ISSUE_NUMBER] = %v, expect 12", num)
	}
	points := result.GetResultPoints()
	if len(points) != 2 {
		t.Fatalf("result points length = %v, expect 2", len(points))
	}
	if x, y := points[0].GetX(), points[0].GetY(); x != 3 || y != 5 {
		t.Fatalf("result point start = (%v,%v), expect (3,5)", x, y)
	}
	if x, y := points[1].GetX(), points[1].GetY(); x != 21 || y != 5 {
		t.Fatalf("result point end = (%v,%v), expect (21,5)", x, y)
	}
}

func TestUPCEANExtensionSupport_decodeRowFiveSupport(t *testing.T) {
	row := model.NewBitArray(50)
	row.Set(1)
	row.Set(3)
	row.Set(4)

	row.Set(6)
	row.Set(7)
	row.Set(11)
	row.Set(13)

	row.Set(15)
	row.Set(17)
	row.Set(18)
	row.Set(19)
	row.Set(20)
	row.Set(22)

	row.Set(25)
	row.Set(29)
	row.Set(31)

	row.Set(33)
	row.Set(34)
	row.Set(36)
	row.Set(37)
	row.Set(38)
	row.Set(40)

	row.Set(43)
	row.Set(45)
	row.Set(46)
	row.Set(47)

	s := NewUPCEANExtensionSupport()
	result, e := s.decodeRow(7, row, 0)
	if e != nil {
		t.Fatalf("decodeRow return error, %v", e)
	}
	if txt := result.GetText(); txt != "56789" {
		t.Fatalf("decodeRow text = \"%v\", expect \"56789\"", txt)
	}
	if format := result.GetBarcodeFormat(); format != model.FormatUPCEANExtension {
		t.Fatalf("result format = %v, expect UPC_EAN_EXTENSION", format)
	}
	meta := result.GetResultMetadata()
	price, ok := meta[model.MetadataSuggestedPrice]
	if !ok {
		t.Fatalf("metadata must contain key SUGGESTED_PRICE")
	}
	if price != "$67.89" {
		t.Fatalf("metadata[SUGGESTED_PRICE] = %v, expect $67.89", price)
	}
	points := result.GetResultPoints()
	if len(points) != 2 {
		t.Fatalf("result points length = %v, expect 2", len(points))
	}
	if x, y := points[0].GetX(), points[0].GetY(); x != 3 || y != 7 {
		t.Fatalf("result point start = (%v,%v), expect (3,7)", x, y)
	}
	if x, y := points[1].GetX(), points[1].GetY(); x != 48 || y != 7 {
		t.Fatalf("result point end = (%v,%v), expect (48,7)", x, y)
	}
}

func TestUPCEANExtension2Support_ParseExtensionString(t *testing.T) {
	e2s := NewUPCEANExtension2Support()

	if r := e2s.parseExtensionString(""); r != nil {
		t.Fatalf("parseExtensionString(\"\") = %v, expect nil", r)
	}

	if r := e2s.parseExtensionString("ab"); r != nil {
		t.Fatalf("parseExtensionString(\"ab\") = %v, expect nil", r)
	}

	r := e2s.parseExtensionString("01")
	n, ok := r[model.MetadataIssueNumber]
	if !ok {
		t.Fatalf("parseExtensionString(\"01\") must contain key ISSUE_NUMBER, %v", r)
	}
	if n != 1 {
		t.Fatalf("parseExtensionString(\"01\") issue number = %v, expect 1", n)
	}
}

func TestUPCEANExtension2Support_decodeMiddle(t *testing.T) {
	row := model.NewBitArray(30)

	row.Set(1)
	row.Set(3)
	row.Set(4)
	startRange := []int{1, 5}

	e2s := NewUPCEANExtension2Support()
	_, e := e2s.decodeMiddle(row, startRange)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("decodeMiddle must be NotFoundException, %T", e)
	}

	row.Set(8)
	row.Set(9)
	row.Set(11)
	e2s = NewUPCEANExtension2Support()
	_, e = e2s.decodeMiddle(row, startRange)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("decodeMiddle must be NotFoundException, %T", e)
	}

	row.Set(13)

	row.Set(15)
	row.Set(16)
	row.Set(19)
	row.Set(20)
	e2s = NewUPCEANExtension2Support()
	offset, e := e2s.decodeMiddle(row, startRange)
	if e != nil {
		t.Fatalf("decodeMiddle returns error, %v", e)
	}
	if offset != 21 {
		t.Fatalf("decodeMiddle offset = %v, expect 21", offset)
	}
	if s := string(e2s.decodeRowStringBuffer); s != "01" {
		t.Fatalf("decodeMiddle string = \"%v\", expect \"01\"", s)
	}

	row.Flip(15)
	row.Flip(17)
	row.Flip(19)
	e2s = NewUPCEANExtension2Support()
	_, e = e2s.decodeMiddle(row, startRange)
	if _, ok := e.(model.ReaderException); !ok {
		t.Fatalf("decodeMiddle must be ReaderException, %T", e)
	}
}

func TestUPCEANExtension2Support_decodeRow(t *testing.T) {
	row := model.NewBitArray(30)
	startRange := []int{1, 5}

	e2s := NewUPCEANExtension2Support()
	_, e := e2s.decodeRow(10, row, startRange)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("decodeRow must be NotFoundException, %T", e)
	}

	row.Set(1)
	row.Set(3)
	row.Set(4)
	row.Set(7)
	row.Set(8)
	row.Set(11)
	row.Set(13)
	row.Set(16)
	row.Set(19)
	row.Set(20)

	e2s = NewUPCEANExtension2Support()
	result, e := e2s.decodeRow(10, row, startRange)
	if e != nil {
		t.Fatalf("decodeRow returns error, %v", e)
	}
	if txt := result.GetText(); txt != "12" {
		t.Fatalf("result text = \"%v\", expect \"12\"", txt)
	}
	if format := result.GetBarcodeFormat(); format != model.FormatUPCEANExtension {
		t.Fatalf("result format = %v, expect UPC_EAN_EXTENSION", format)
	}
	meta := result.GetResultMetadata()
	num, ok := meta[model.MetadataIssueNumber]
	if !ok {
		t.Fatalf("result metadata must contain key ISSUE_NUMBER, %v", meta)
	}
	if num != 12 {
		t.Fatalf("result metadata[ISSUE_NUMBER] = %v, expect 12", num)
	}
	points := result.GetResultPoints()
	if len(points) != 2 {
		t.Fatalf("result points length = %v, expect 2", len(points))
	}
	if x, y := points[0].GetX(), points[0].GetY(); x != 3 || y != 10 {
		t.Fatalf("result point start = (%v,%v), expect (3,10)", x, y)
	}
	if x, y := points[1].GetX(), points[1].GetY(); x != 21 || y != 10 {
		t.Fatalf("result point end = (%v,%v), expect (21,10)", x, y)
	}
}

func testUPCEANExtension5Support_parseExtension5String(t testing.TB, raw, expect string) {
	t.Helper()
	e5s := NewUPCEANExtension5Support()
	str := e5s.parseExtension5String(raw)
	if str != expect {
		t.Fatalf("parseExtension5String(%s) = \"%v\", expect \"%v\"", raw, str, expect)
	}
}

func TestUPCEANExtension5Support_parseExtension5String(t *testing.T) {
	testUPCEANExtension5Support_parseExtension5String(t, "01203", "£12.03")
	testUPCEANExtension5Support_parseExtension5String(t, "50789", "$7.89")

	testUPCEANExtension5Support_parseExtension5String(t, "90000", "")
	testUPCEANExtension5Support_parseExtension5String(t, "99991", "0.00")
	testUPCEANExtension5Support_parseExtension5String(t, "99990", "Used")

	testUPCEANExtension5Support_parseExtension5String(t, "90123", "1.23")
	testUPCEANExtension5Support_parseExtension5String(t, "40123", "1.23")

	testUPCEANExtension5Support_parseExtension5String(t, "4----", "")
}

func TestUPCEANExtension5Support_parseExtensionString(t *testing.T) {
	e5s := NewUPCEANExtension5Support()

	meta := e5s.parseExtensionString("")
	if meta != nil {
		t.Fatalf("parseExtensionString(\"\") = %v, expect nil", meta)
	}

	meta = e5s.parseExtensionString("90000")
	if meta != nil {
		t.Fatalf("parseExtensionString(\"\") = %v, expect nil", meta)
	}

	meta = e5s.parseExtensionString("01234")
	price, ok := meta[model.MetadataSuggestedPrice]
	if !ok {
		t.Fatalf("metadata must contain key SUGGESTED_PRICE, %v", meta)
	}
	if price != "£12.34" {
		t.Fatalf("metadata[SUGGESTED_PRICE] = \"%v\", expect \"£12.34\"", price)
	}
}

func TestUPCEANExtension5Support_determineCheckDigit(t *testing.T) {
	e5s := NewUPCEANExtension5Support()

	_, e := e5s.determineCheckDigit(0)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("determineCheckDigit(0) must be NotFoundException, %T", e)
	}

	for expect, pattern := range []int{0x18, 0x14, 0x12, 0x11, 0x0C, 0x06, 0x03, 0x0A, 0x09, 0x05} {
		digit, e := e5s.determineCheckDigit(pattern)
		if e != nil {
			t.Fatalf("determineCheckDigit(%v) returns error, %v", pattern, e)
		}
		if digit != expect {
			t.Fatalf("determineCheckDigit(%v) = %v, expect %v", pattern, digit, expect)
		}
	}
}

func testUPCEANExtension5Support_extensionChecksum(t testing.TB, str string, expect int) {
	t.Helper()
	e5s := NewUPCEANExtension5Support()
	sum := e5s.extensionChecksum(str)
	if sum != expect {
		t.Fatalf("extensionChecksum(%v) = %v, expect %v", str, sum, expect)
	}
}

func TestUPCEANExtension5Support_extensionChecksum(t *testing.T) {
	testUPCEANExtension5Support_extensionChecksum(t, "00000", 0)
	testUPCEANExtension5Support_extensionChecksum(t, "12345", 1)
	testUPCEANExtension5Support_extensionChecksum(t, "67890", 6)
	testUPCEANExtension5Support_extensionChecksum(t, "99999", 3)
	testUPCEANExtension5Support_extensionChecksum(t, "56789", 9)
}

func TestUPCEANExtension5Support_decodeMiddle(t *testing.T) {
	row := model.NewBitArray(50)

	row.Set(1)
	row.Set(3)
	row.Set(4)
	startRange := []int{1, 5}

	e5s := NewUPCEANExtension5Support()
	_, e := e5s.decodeMiddle(row, startRange)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("decodeMiddle must be NotFoundException, %T", e)
	}

	row.Set(6)
	row.Set(7)
	row.Set(10)
	row.Set(11)

	e5s = NewUPCEANExtension5Support()
	_, e = e5s.decodeMiddle(row, startRange)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("decodeMiddle must be NotFoundException, %T", e)
	}

	row.Set(13)

	row.Set(16)
	row.Set(19)
	row.Set(20)
	row.Set(22)

	row.Set(24)
	row.Set(29)
	row.Set(31)

	row.Set(33)
	row.Set(37)
	row.Set(38)
	row.Set(40)

	row.Set(42)
	row.Set(43)
	row.Set(47)

	e5s = NewUPCEANExtension5Support()
	offset, e := e5s.decodeMiddle(row, startRange)
	if e != nil {
		t.Fatalf("decodeMiddle returns error, %v", e)
	}
	if offset != 48 {
		t.Fatalf("decodeMiddle offset = %v, expect 48", offset)
	}
	if str := string(e5s.decodeRowStringBuffer); str != "12345" {
		t.Fatalf("decodeMiddle string = \"%v\", expect \"12345\"", str)
	}

	row.Flip(6)
	row.Flip(8)
	row.Flip(10)
	e5s = NewUPCEANExtension5Support()
	_, e = e5s.decodeMiddle(row, startRange)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("decodeMiddle must be NotFoundException, %T", e)
	}

	row.Flip(44)
	e5s = NewUPCEANExtension5Support()
	_, e = e5s.decodeMiddle(row, startRange)
	if _, ok := e.(model.ReaderException); !ok {
		t.Fatalf("decodeMiddle must be ReaderException, %T", e)
	}
}

func TestUPCEANExtension5Support_decodeRow(t *testing.T) {
	row := model.NewBitArray(50)
	row.Set(1)
	row.Set(3)
	row.Set(4)
	startRange := []int{1, 5}

	e5s := NewUPCEANExtension5Support()
	_, e := e5s.decodeRow(10, row, startRange)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("decodeRow must be NotFoundException, %T", e)
	}

	row.Set(6)
	row.Set(7)
	row.Set(11)
	row.Set(13)

	row.Set(15)
	row.Set(17)
	row.Set(18)
	row.Set(19)
	row.Set(20)
	row.Set(22)

	row.Set(25)
	row.Set(29)
	row.Set(31)

	row.Set(33)
	row.Set(34)
	row.Set(36)
	row.Set(37)
	row.Set(38)
	row.Set(40)

	row.Set(43)
	row.Set(45)
	row.Set(46)
	row.Set(47)

	e5s = NewUPCEANExtension5Support()
	result, e := e5s.decodeRow(10, row, startRange)
	if e != nil {
		t.Fatalf("decodeRow return error, %v", e)
	}
	if txt := result.GetText(); txt != "56789" {
		t.Fatalf("decodeRow text = \"%v\", expect \"56789\"", txt)
	}
	if format := result.GetBarcodeFormat(); format != model.FormatUPCEANExtension {
		t.Fatalf("result format = %v, expect UPC_EAN_EXTENSION", format)
	}
	meta := result.GetResultMetadata()
	price, ok := meta[model.MetadataSuggestedPrice]
	if !ok {
		t.Fatalf("metadata must contain key SUGGESTED_PRICE")
	}
	if price != "$67.89" {
		t.Fatalf("metadata[SUGGESTED_PRICE] = %v, expect $67.89", price)
	}
	points := result.GetResultPoints()
	if len(points) != 2 {
		t.Fatalf("result points length = %v, expect 2", len(points))
	}
	if x, y := points[0].GetX(), points[0].GetY(); x != 3 || y != 10 {
		t.Fatalf("result point start = (%v,%v), expect (3,10)", x, y)
	}
	if x, y := points[1].GetX(), points[1].GetY(); x != 48 || y != 10 {
		t.Fatalf("result point end = (%v,%v), expect (48,10)", x, y)
	}
}

func testLookupCountryIdentifier(t testing.TB, productCode, expect string) {
	t.Helper()
	r := eanManufacturerOrgSupportLookupCountryIdentifier(productCode)
	if r != expect {
		t.Fatalf("eanManufacturerOrgSupportList(%v) = \"%v\", expect \"%v\"", productCode, r, expect)
	}
}

func TestLookupCountryIdentifier(t *testing.T) {
	testLookupCountryIdentifier(t, "10", "")
	testLookupCountryIdentifier(t, "abcd", "")
	testLookupCountryIdentifier(t, "0001234", "US/CA")
	testLookupCountryIdentifier(t, "0191234", "US/CA")
	testLookupCountryIdentifier(t, "0201234", "")
	testLookupCountryIdentifier(t, "0291234", "")
	testLookupCountryIdentifier(t, "0301234", "US")
	testLookupCountryIdentifier(t, "0391234", "US")
	testLookupCountryIdentifier(t, "0401234", "")
	testLookupCountryIdentifier(t, "0591234", "")
	testLookupCountryIdentifier(t, "0601234", "US/CA")
	testLookupCountryIdentifier(t, "1391234", "US/CA")
	testLookupCountryIdentifier(t, "1401234", "")
	testLookupCountryIdentifier(t, "3101234", "FR")
	testLookupCountryIdentifier(t, "3801234", "BG")
	testLookupCountryIdentifier(t, "3831234", "SI")
	testLookupCountryIdentifier(t, "3851234", "HR")
	testLookupCountryIdentifier(t, "3871234", "BA")
	testLookupCountryIdentifier(t, "4201234", "DE")
	testLookupCountryIdentifier(t, "4551234", "JP")
	testLookupCountryIdentifier(t, "4651234", "RU")
	testLookupCountryIdentifier(t, "4711234", "TW")
	testLookupCountryIdentifier(t, "4741234", "EE")
	testLookupCountryIdentifier(t, "4751234", "LV")
	testLookupCountryIdentifier(t, "4761234", "AZ")
	testLookupCountryIdentifier(t, "4771234", "LT")
	testLookupCountryIdentifier(t, "4781234", "UZ")
	testLookupCountryIdentifier(t, "4791234", "LK")
	testLookupCountryIdentifier(t, "4801234", "PH")
	testLookupCountryIdentifier(t, "4811234", "BY")
	testLookupCountryIdentifier(t, "4821234", "UA")
	testLookupCountryIdentifier(t, "4841234", "MD")
	testLookupCountryIdentifier(t, "4851234", "AM")
	testLookupCountryIdentifier(t, "4861234", "GE")
	testLookupCountryIdentifier(t, "4871234", "KZ")
	testLookupCountryIdentifier(t, "4891234", "HK")
	testLookupCountryIdentifier(t, "4901234", "JP")
	testLookupCountryIdentifier(t, "5001234", "GB")
	testLookupCountryIdentifier(t, "5201234", "GR")
	testLookupCountryIdentifier(t, "5281234", "LB")
	testLookupCountryIdentifier(t, "5291234", "CY")
	testLookupCountryIdentifier(t, "5311234", "MK")
	testLookupCountryIdentifier(t, "5351234", "MT")
	testLookupCountryIdentifier(t, "5391234", "IE")
	testLookupCountryIdentifier(t, "5401234", "BE/LU")
	testLookupCountryIdentifier(t, "5601234", "PT")
	testLookupCountryIdentifier(t, "5691234", "IS")
	testLookupCountryIdentifier(t, "5701234", "DK")
	testLookupCountryIdentifier(t, "5901234", "PL")
	testLookupCountryIdentifier(t, "5941234", "RO")
	testLookupCountryIdentifier(t, "5991234", "HU")
	testLookupCountryIdentifier(t, "6001234", "ZA")
	testLookupCountryIdentifier(t, "6031234", "GH")
	testLookupCountryIdentifier(t, "6081234", "BH")
	testLookupCountryIdentifier(t, "6091234", "MU")
	testLookupCountryIdentifier(t, "6111234", "MA")
	testLookupCountryIdentifier(t, "6131234", "DZ")
	testLookupCountryIdentifier(t, "6161234", "KE")
	testLookupCountryIdentifier(t, "6181234", "CI")
	testLookupCountryIdentifier(t, "6191234", "TN")
	testLookupCountryIdentifier(t, "6211234", "SY")
	testLookupCountryIdentifier(t, "6221234", "EG")
	testLookupCountryIdentifier(t, "6241234", "LY")
	testLookupCountryIdentifier(t, "6251234", "JO")
	testLookupCountryIdentifier(t, "6261234", "IR")
	testLookupCountryIdentifier(t, "6271234", "KW")
	testLookupCountryIdentifier(t, "6281234", "SA")
	testLookupCountryIdentifier(t, "6291234", "AE")
	testLookupCountryIdentifier(t, "6401234", "FI")
	testLookupCountryIdentifier(t, "6901234", "CN")
	testLookupCountryIdentifier(t, "7001234", "NO")
	testLookupCountryIdentifier(t, "7291234", "IL")
	testLookupCountryIdentifier(t, "7301234", "SE")
	testLookupCountryIdentifier(t, "7401234", "GT")
	testLookupCountryIdentifier(t, "7411234", "SV")
	testLookupCountryIdentifier(t, "7421234", "HN")
	testLookupCountryIdentifier(t, "7431234", "NI")
	testLookupCountryIdentifier(t, "7441234", "CR")
	testLookupCountryIdentifier(t, "7451234", "PA")
	testLookupCountryIdentifier(t, "7461234", "DO")
	testLookupCountryIdentifier(t, "7501234", "MX")
	testLookupCountryIdentifier(t, "7541234", "CA")
	testLookupCountryIdentifier(t, "7591234", "VE")
	testLookupCountryIdentifier(t, "7601234", "CH")
	testLookupCountryIdentifier(t, "7701234", "CO")
	testLookupCountryIdentifier(t, "7731234", "UY")
	testLookupCountryIdentifier(t, "7751234", "PE")
	testLookupCountryIdentifier(t, "7771234", "BO")
	testLookupCountryIdentifier(t, "7791234", "AR")
	testLookupCountryIdentifier(t, "7801234", "CL")
	testLookupCountryIdentifier(t, "7841234", "PY")
	testLookupCountryIdentifier(t, "7851234", "PE")
	testLookupCountryIdentifier(t, "7861234", "EC")
	testLookupCountryIdentifier(t, "7891234", "BR")
	testLookupCountryIdentifier(t, "8001234", "IT")
	testLookupCountryIdentifier(t, "8401234", "ES")
	testLookupCountryIdentifier(t, "8501234", "CU")
	testLookupCountryIdentifier(t, "8581234", "SK")
	testLookupCountryIdentifier(t, "8591234", "CZ")
	testLookupCountryIdentifier(t, "8601234", "YU")
	testLookupCountryIdentifier(t, "8651234", "MN")
	testLookupCountryIdentifier(t, "8671234", "KP")
	testLookupCountryIdentifier(t, "8681234", "TR")
	testLookupCountryIdentifier(t, "8701234", "NL")
	testLookupCountryIdentifier(t, "8801234", "KR")
	testLookupCountryIdentifier(t, "8851234", "TH")
	testLookupCountryIdentifier(t, "8881234", "SG")
	testLookupCountryIdentifier(t, "8901234", "IN")
	testLookupCountryIdentifier(t, "8931234", "VN")
	testLookupCountryIdentifier(t, "8961234", "PK")
	testLookupCountryIdentifier(t, "8991234", "ID")
	testLookupCountryIdentifier(t, "9001234", "AT")
	testLookupCountryIdentifier(t, "9301234", "AU")
	testLookupCountryIdentifier(t, "9401234", "AZ")
	testLookupCountryIdentifier(t, "9551234", "MY")
	testLookupCountryIdentifier(t, "9581234", "MO")
}

func TestNewUPCEANWriter(t *testing.T) {
	writer := NewUPCEANWriter(dummyEncoder{})
	if writer.defaultMargin != 18 {
		t.Fatalf("defaultMargine = %v, expect 18", writer.defaultMargin)
	}
}

func TestEAN13Writer_encode(t *testing.T) {
	enc := ean13Encoder{}

	_, e := enc.encode("")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	_, e = enc.encode("12345678901a")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	_, e = enc.encode("12345678901ab")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	_, e = enc.encode("1234567890123")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	expect := []bool{
		true, false, true,

		false, false, true, false, false, true, true,
		false, true, true, true, true, false, true,
		false, false, true, true, true, false, true,
		false, true, true, false, false, false, true,
		false, false, false, false, true, false, true,
		false, false, true, false, false, false, true,
		false, true, false, true, false,
		true, false, false, true, false, false, false,
		true, true, true, false, true, false, false,

		true, true, true, false, false, true, false,
		true, true, false, false, true, true, false,

		true, true, false, true, true, false, false,
		true, false, false, true, false, false, false,
		true, false, true,
	}

	r, e := enc.encode("123456789012")
	if e != nil {
		t.Fatalf("encode must be error")
	}
	if !reflect.DeepEqual(r, expect) {
		for i := range r {
			if r[i] != expect[i] {
				t.Fatalf("differ %v, %v", i, r[i])
			}
		}

		t.Fatalf("encode:\n%v\nexpect:\n%v", r, expect)
	}

	r, e = enc.encode("1234567890128")
	if e != nil {
		t.Fatalf("encode must be error")
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode:\n%v\nexpect:\n%v", r, expect)
	}
}

func TestEAN13Writer(t *testing.T) {
	writer := NewEAN13Writer()

	if _, e := writer.Encode("5901234123abc", model.FormatEAN13, 0, 0, nil); e == nil {
		t.Fatalf("Encode must be error")
	}

	expect, _ := model.ParseStringToBitMatrix(""+
		"         # #  #  ## #### #  ### # ##   #    # #  #   # # # #  #   ### #  ###  # ##  ## ## ##  #  #   # #         \n"+
		"         # #  #  ## #### #  ### # ##   #    # #  #   # # # #  #   ### #  ###  # ##  ## ## ##  #  #   # #         \n",
		"#", " ")

	matrix, e := writer.Encode("123456789012", model.FormatEAN13, 1, 2, nil)
	if e != nil {
		t.Fatalf("Encode returns error, %v", e)
	}

	width := matrix.GetWidth()
	height := matrix.GetHeight()
	if w, h := expect.GetWidth(), expect.GetHeight(); width != w || height != h {
		t.Fatalf("Encode matrix = %vx%v, expect %vx%v", width, height, w, h)
	}

	for j := 0; j < height; j++ {
		for i := 0; i < width; i++ {
			if m, e := matrix.Get(i, j), expect.Get(i, j); m != e {
				t.Fatalf("Encode matrix[%v,%v] = %v, expect %v", i, j, m, e)
			}
		}
	}
}

func TestEAN8Writer_encode(t *testing.T) {
	enc := ean8Encoder{}

	_, e := enc.encode("")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	_, e = enc.encode("123456a")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	_, e = enc.encode("123456ab")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	_, e = enc.encode("12345678")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	expect := []bool{
		true, false, true,
		false, false, true, true, false, false, true,
		false, false, true, false, false, true, true,
		false, true, true, true, true, false, true,
		false, true, false, false, false, true, true,
		false, true, false, true, false,
		true, false, false, true, true, true, false,
		true, false, true, false, false, false, false,
		true, false, false, false, true, false, false,
		true, true, true, false, false, true, false,
		true, false, true,
	}

	r, e := enc.encode("1234567")
	if e != nil {
		t.Fatalf("encode returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode:\n%v\nexpect:\n%v", r, expect)
	}

	r, e = enc.encode("12345670")
	if e != nil {
		t.Fatalf("encode returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode:\n%v\nexpect:\n%v", r, expect)
	}
}

func TestEAN8Writer(t *testing.T) {
	writer := NewEAN8Writer()

	if _, e := writer.Encode("96385abc", model.FormatEAN8, 0, 0, nil); e == nil {
		t.Fatalf("Encode must be error")
	}

	expect, _ := model.ParseStringToBitMatrix(""+
		"         # #  ##  #  #  ## #### # #   ## # # #  ### # #    #   #  ###  # # #         \n"+
		"         # #  ##  #  #  ## #### # #   ## # # #  ### # #    #   #  ###  # # #         \n"+
		"         # #  ##  #  #  ## #### # #   ## # # #  ### # #    #   #  ###  # # #         \n",
		"#", " ")

	matrix, e := writer.Encode("1234567", model.FormatEAN8, 1, 3, nil)
	if e != nil {
		t.Fatalf("Encode returns error, %v", e)
	}

	width := matrix.GetWidth()
	height := matrix.GetHeight()
	if w, h := expect.GetWidth(), expect.GetHeight(); width != w || height != h {
		t.Fatalf("Encode matrix = %vx%v, expect %vx%v", width, height, w, h)
	}

	for j := 0; j < height; j++ {
		for i := 0; i < width; i++ {
			if m, e := matrix.Get(i, j), expect.Get(i, j); m != e {
				t.Fatalf("Encode matrix[%v,%v] = %v, expect %v", i, j, m, e)
			}
		}
	}
}

func TestUPCAWriter(t *testing.T) {
	writer := NewUPCAWriter()

	_, e := writer.EncodeWithoutHint("123456789012", model.FormatEAN13, 1, 1)
	if e == nil {
		t.Fatalf("Encode must be error")
	}

	expect, _ := model.ParseStringToBitMatrix(""+
		"         # #  ##  #  #  ## #### # #   ## ##   # # #### # # #   #  #  #   ### #  ###  # ##  ## ## ##  # #         \n"+
		"         # #  ##  #  #  ## #### # #   ## ##   # # #### # # #   #  #  #   ### #  ###  # ##  ## ## ##  # #         \n",
		"#", " ")

	matrix, e := writer.Encode("12345678901", model.FormatUPCA, 1, 2, nil)
	if e != nil {
		t.Fatalf("Encode returns error, %v", e)
	}

	width := matrix.GetWidth()
	height := matrix.GetHeight()
	if w, h := expect.GetWidth(), expect.GetHeight(); width != w || height != h {
		t.Fatalf("Encode matrix = %vx%v, expect %vx%v", width, height, w, h)
	}

	for j := 0; j < height; j++ {
		for i := 0; i < width; i++ {
			if m, e := matrix.Get(i, j), expect.Get(i, j); m != e {
				t.Fatalf("Encode matrix[%v,%v] = %v, expect %v", i, j, m, e)
			}
		}
	}
}

func TestUPCEWriterReaderRoundTrip(t *testing.T) {
	writer := NewUPCEWriter()
	hints := model.DecodeHints{
		model.DecodeHintPossibleFormats: []model.BarcodeFormat{
			model.FormatEAN13, model.FormatEAN8, model.FormatUPCA, model.FormatUPCE,
		},
	}
	for _, width := range []int{0, 60, 61, 120, 121, 200, 250, 300, 600} {
		matrix, err := writer.Encode("01234565", model.FormatUPCE, width, 20, nil)
		if err != nil {
			t.Fatalf("width %d: Encode: %v", width, err)
		}
		bmp := testkit.NewBinaryBitmapFromBitMatrix(matrix)
		result, err := NewMultiFormatUPCEANReader(hints).Decode(bmp, hints)
		if err != nil {
			t.Fatalf("width %d: Decode: %v", width, err)
		}
		if result.GetText() != "01234565" || result.GetBarcodeFormat() != model.FormatUPCE {
			t.Fatalf("width %d: result = %q %v", width, result.GetText(), result.GetBarcodeFormat())
		}
	}
}

func TestUPCEWriter_encode(t *testing.T) {
	enc := upcEEncoder{}

	_, e := enc.encode("")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	_, e = enc.encode("123456a")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	_, e = enc.encode("123456ab")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	_, e = enc.encode("12345678")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	_, e = enc.encode("2345678")
	if e == nil {
		t.Fatalf("encode must be error")
	}

	expect := []bool{
		true, false, true,
		false, false, true, false, false, true, true,
		false, true, true, true, true, false, true,
		false, true, false, false, false, true, true,
		false, true, true, true, false, false, true,
		false, false, false, false, true, false, true,
		false, false, true, false, false, false, true,
		false, true, false, true, false, true,
	}

	r, e := enc.encode("1234567")
	if e != nil {
		t.Fatalf("encode returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode:\n%v\nexpect:\n%v", r, expect)
	}

	r, e = enc.encode("12345670")
	if e != nil {
		t.Fatalf("encode returns error, %v", e)
	}
	if !reflect.DeepEqual(r, expect) {
		t.Fatalf("encode:\n%v\nexpect:\n%v", r, expect)
	}
}

func TestUPCEWriter(t *testing.T) {
	writer := NewUPCEWriter()

	if _, e := writer.Encode("05096abc", model.FormatUPCE, 0, 0, nil); e == nil {
		t.Fatalf("Encode must be error")
	}

	expect, _ := model.ParseStringToBitMatrix(""+
		"         # #  #  ## #### # #   ## ###  #    # #  #   # # # #         \n"+
		"         # #  #  ## #### # #   ## ###  #    # #  #   # # # #         \n"+
		"         # #  #  ## #### # #   ## ###  #    # #  #   # # # #         \n",
		"#", " ")

	matrix, e := writer.Encode("1234567", model.FormatUPCE, 1, 3, nil)
	if e != nil {
		t.Fatalf("Encode returns error, %v", e)
	}

	width := matrix.GetWidth()
	height := matrix.GetHeight()
	if w, h := expect.GetWidth(), expect.GetHeight(); width != w || height != h {
		t.Fatalf("Encode matrix = %vx%v, expect %vx%v", width, height, w, h)
	}

	for j := 0; j < height; j++ {
		for i := 0; i < width; i++ {
			if m, e := matrix.Get(i, j), expect.Get(i, j); m != e {
				t.Fatalf("Encode matrix[%v,%v] = %v, expect %v", i, j, m, e)
			}
		}
	}
}
