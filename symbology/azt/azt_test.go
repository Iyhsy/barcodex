package azt

import (
	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/testkit"
	"reflect"
	"testing"
)

func TestDecoder_Decode(t *testing.T) {
	dec := NewDecoder()

	bmp, _ := model.ParseStringToBitMatrix(""+
		"    ##    ##  ####        ##  \n"+
		"  ######    ##  ######      ##\n"+
		"    ####        ##  ##  ##    \n"+
		"##########################    \n"+
		"####  ##              ##      \n"+
		"    ####  ##########  ##  ##  \n"+
		"  ##  ##  ##      ##  ##      \n"+
		"  ######  ##  ##  ##  ########\n"+
		"  ######  ##      ##  ##      \n"+
		"  ######  ##########  ####    \n"+
		"    ####              ######  \n"+
		"##    ####################  ##\n"+
		"##        ##    ##  ##        \n"+
		"####      ######  ##  ##    ##\n"+
		"########    ####  ####  ##  ##\n",
		"##", "  ")
	bmp = testkit.ExpandBitMatrix(bmp, 3)
	ddata, _ := NewDetector(bmp).Detect(false)

	r, e := dec.Decode(ddata)
	if e != nil {
		t.Fatalf("Decode error: %v", e)
	}
	wants := "Histórico"
	if r.GetText() != wants {
		t.Fatalf("Decode = %q, wants %q", r.GetText(), wants)
	}

	bmp = ddata.GetBits()
	bmp.SetRegion(0, 0, 15, 3)
	_, e = dec.Decode(ddata)
	if e == nil {
		t.Fatalf("Decode must be error")
	}

	bmp, _ = model.ParseStringToBitMatrix(""+
		"    ####      ##  ##  ##  ####\n"+
		"            ##            ##  \n"+
		"    ####            ##  ######\n"+
		"  ########################    \n"+
		"      ##              ##    ##\n"+
		"    ####  ##########  ##  ####\n"+
		"  ##  ##  ##      ##  ####    \n"+
		"####  ##  ##  ##  ##  ##      \n"+
		"####  ##  ##      ##  ########\n"+
		"##    ##  ##########  ######  \n"+
		"  ######              ##    ##\n"+
		"      ######################  \n"+
		"  ##          ####        ##  \n"+
		"      ####        ##  ##  ####\n"+
		"##  ##      ######  ####    ##\n",
		"##", "  ")
	bmp = testkit.ExpandBitMatrix(bmp, 3)
	ddata, _ = NewDetector(bmp).Detect(false)
	_, e = dec.Decode(ddata)
	if e == nil {
		t.Fatalf("Decode must be error")
	}

	bmp, _ = model.ParseStringToBitMatrix(""+
		"                                                                              \n"+
		"  ##############  ######    ##  ####  ####  ##    ####  ########    ######    \n"+
		"  ##    ####    ####      ######        ##        ######  ##    ##  ##    ##  \n"+
		"  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  \n"+
		"        ##    ##  ##  ####        ##        ##    ##        ##  ##      ##    \n"+
		"      ##    ####    ####    ######    ##  ######  ##  ####      ##    ##  ##  \n"+
		"  ##    ####  ##          ##  ####  ##  ########    ##        ######      ##  \n"+
		"      ##    ##########  ##  ##  ##    ##  ##        ##    ####  ##    ##  ##  \n"+
		"    ##  ####      ##  ######    ####    ######      ######  ########          \n"+
		"  ##  ####  ########    ######      ######  ##  ######  ########  ########    \n"+
		"    ##  ##  ########  ##    ##          ######  ####  ##    ####  ####        \n"+
		"      ########  ####    ##########    ##########  ##  ####  ##      ####  ##  \n"+
		"          ##          ######    ##              ##  ######        ####    ##  \n"+
		"  ##  ######  ##  ####################################    ##  ##  ##########  \n"+
		"  ##    ####      ##      ##                      ##  ####  ####    ##        \n"+
		"    ####      ####  ##    ##  ##################  ##  ########  ####  ##  ##  \n"+
		"  ##        ##      ##    ##  ##              ##  ##  ##        ####    ##    \n"+
		"      ##  ##  ########  ####  ##  ##########  ##  ####  ####  ##  ######  ##  \n"+
		"  ####        ######  ##  ##  ##  ##      ##  ##  ##      ##      ##      ##  \n"+
		"  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  \n"+
		"  ##                  ######  ##  ##      ##  ##  ##  ##  ##        ##        \n"+
		"  ##  ##########  ##      ##  ##  ##########  ##  ####  ####  ##  ##  ##      \n"+
		"            ##  ##      ####  ##              ##  ######                ##    \n"+
		"    ######  ##    ####  ####  ##################  ##      ####    ######  ##  \n"+
		"              ####  ##    ##                      ##        ##########  ##    \n"+
		"  ##  ##  ##  ####    ##  ############################  ##      ####  ##      \n"+
		"  ##      ##  ########        ####      ####  ##      ######      ##      ##  \n"+
		"  ##  ##    ##  ##    ####  ####  ############      ####################      \n"+
		"    ##  ##########  ######        ##    ####    ####  ####  ##  ##  ##    ##  \n"+
		"    ####      ##  ##  ######  ####    ##      ####    ##  ####  ####  ##  ##  \n"+
		"  ##      ##  ##  ##  ####  ##  ######    ##    ####    ##  ####  ##    ####  \n"+
		"  ##############  ##  ########  ####  ####  ##########    ##      ##  ####    \n"+
		"          ######    ##  ##    ######    ##    ##    ##        ##    ##  ####  \n"+
		"    ####      ######    ####    ##########  ####    ##  ##  ####    ########  \n"+
		"  ##        ##        ####  ##  ##      ##  ######        ##      ####  ##    \n"+
		"  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  ##  \n"+
		"    ##    ######        ##      ######        ####    ####    ##  ##    ####  \n"+
		"  ########  ####    ##  ##  ####  ##  ##  ######  ##########  ##  ######  ##  \n"+
		"                                                                              \n",
		"##", "  ")
	bmp = testkit.ExpandBitMatrix(bmp, 3)
	ddata, e = NewDetector(bmp).Detect(false)
	r, e = dec.Decode(ddata)
	if e != nil {
		t.Fatalf("Decode error: %v", e)
	}
	wants = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	if txt := r.GetText(); txt != wants {
		t.Fatalf("Decode = %q, wants %q", txt, wants)
	}
}

func strToBools(s string) []bool {
	r := make([]bool, len(s))
	for i, c := range s {
		r[i] = c == '1'
	}
	return r
}

func TestDecoder_HighLevelDecode(t *testing.T) {
	dec := NewDecoder()
	bits := strToBools("00010" + "11100" + "11011" + "11110" + "1101")
	r, e := dec.HighLevelDecode(bits)
	if e != nil {
		t.Fatalf("HighLevelDecode error: %v", e)
	}
	wants := "Az."
	if r != wants {
		t.Fatalf("HighLevelDecode = %q, wants %q", r, wants)
	}

	bits = strToBools("" +
		"00000" + "00000" + "000" + "11110" + "0011" + "0010" + "0011" + "0100" + "0101" +
		"0000" + "00000" + "000" + "0101" + "1001" + "0110" + "0100")
	r, e = dec.HighLevelDecode(bits)
	if e != nil {
		t.Fatalf("HighLevelDecode error: %v", e)
	}
	wants = "\x1d10123\x1d3742"
	if r != wants {
		t.Fatalf("HighLevelDecode = %q, wants %q", r, wants)
	}
}

func TestDecoder_getEncodedData(t *testing.T) {
	dec := NewDecoder()

	bits := strToBools("" +
		"00000" + "00000" + "000" +
		"00010" + "11100" + "11011" + "11110" + "1101" + "1110" +
		"00000" + "00000" + "010" + "0100" + "1000" +
		"11111" + "00000" + "00000001001" +
		"11100101" + "10101111" + "10111111" +
		"11100101" + "10001111" + "10111000" +
		"11110000" + "10011111" + "10001101" + "10100011" +
		"11101001" + "10000101" + "10010010" +
		"11110000" + "10011111" + "10001101" + "10110110" +
		"11100011" + "10000011" + "10010100" +
		"11100011" + "10000010" + "10110110" +
		"11110000" + "10011111" + "10001101" + "10010101" +
		"11100011" + "10000011" + "10010011" +
		"11100011" + "10000011" + "10111100" +
		"11100011" + "10000011" + "10101011" +
		"11110000" + "10011111" + "10001101" + "10111010" +
		"")
	r, e := dec.getEncodedData(bits)
	wants := "\035Az.寿司🍣酒🍶ピザ🍕ビール🍺"
	if e != nil {
		t.Fatalf("getEncodedData error: %v", e)
	}
	if r != wants {
		t.Fatalf("result = %q, wants %q", r, wants)
	}

	bits = strToBools("00000" + "00000" + "111")
	_, e = dec.getEncodedData(bits)
	if e == nil {
		t.Fatalf("getEncodedData(FLG(7)) must be error")
	}

	bits = strToBools("00000" + "00000" + "001" + "0001")
	_, e = dec.getEncodedData(bits)
	if e == nil {
		t.Fatalf("getEncodeData(FLG(1),1) must be error")
	}

	bits = strToBools("00000" + "00000" + "011" + "1011" + "0010" + "0010")
	_, e = dec.getEncodedData(bits)
	if e == nil {
		t.Fatalf("getEncodeData(FLG(3),100) must be error")
	}

	bits = strToBools("00010" + "11111" + "00")
	r, e = dec.getEncodedData(bits)
	if e != nil {
		t.Fatalf("getEncodedData error: %v", e)
	}
	if r != "A" {
		t.Fatalf("result = %q, wants %q", r, "A")
	}

	bits = strToBools("00010" + "11111" + "00000" + "00")
	r, e = dec.getEncodedData(bits)
	if e != nil {
		t.Fatalf("getEncodedData error: %v", e)
	}
	if r != "A" {
		t.Fatalf("result = %q, wants %q", r, "A")
	}

	bits = strToBools("00010" + "11111" + "00001" + "00")
	r, e = dec.getEncodedData(bits)
	if e != nil {
		t.Fatalf("getEncodedData error: %v", e)
	}
	if r != "A" {
		t.Fatalf("result = %q, wants %q", r, "A")
	}

	bits = strToBools("00010" + "00")
	r, e = dec.getEncodedData(bits)
	if e != nil {
		t.Fatalf("getEncodedData error: %v", e)
	}
	if r != "A" {
		t.Fatalf("result = %q, wants %q", r, "A")
	}

	bits = strToBools("00010" + "00000" + "00000" + "00")
	r, e = dec.getEncodedData(bits)
	if e != nil {
		t.Fatalf("getEncodedData error: %v", e)
	}
	if r != "A" {
		t.Fatalf("result = %q, wants %q", r, "A")
	}

	bits = strToBools("00010" + "00000" + "00000" + "100" + "00")
	r, e = dec.getEncodedData(bits)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("truncated FLG(4) must be FormatException, got %T (result %q)", e, r)
	}
}

func TestGetTable(t *testing.T) {
	tests := []struct {
		t     byte
		wants Table
	}{
		{'L', TableLOWER},
		{'P', TablePUNCT},
		{'M', TableMIXED},
		{'D', TableDIGIT},
		{'B', TableBINARY},
		{'U', TableUPPER},
		{'-', TableUPPER},
	}
	for _, test := range tests {
		r := getTable(test.t)
		if r != test.wants {
			t.Fatalf("getTable(%v) = %v, wants %v", test.t, r, test.wants)
		}
	}
}

func TestGetCharacter(t *testing.T) {
	tests := []struct {
		table Table
		code  int
		wants string
	}{
		{TableUPPER, 0, "CTRL_PS"},
		{TableUPPER, 5, "D"},
		{TableLOWER, 10, "i"},
		{TableMIXED, 3, "\002"},
		{TableMIXED, 20, "@"},
		{TablePUNCT, 0, "FLG(n)"},
		{TablePUNCT, 2, "\r\n"},
		{TableDIGIT, 11, "9"},
	}
	for _, test := range tests {
		r, e := getCharacter(test.table, test.code)
		if e != nil {
			t.Fatalf("getCharacter(%v, %v) error: %v", test.table, test.code, e)
		}
		if r != test.wants {
			t.Fatalf("getCharacter(%v, %v) = %v, wants %v", test.table, test.code, r, test.wants)
		}
	}

	_, e := getCharacter(Table(100), 0)
	if e == nil {
		t.Fatalf("getCharacter(Table(100)) must be error")
	}

	_, e = getCharacter(TableDIGIT, len(digitTable))
	if e == nil {
		t.Fatalf("getCharacter(TableDIGIT, %v) must be error", len(digitTable))
	}
}

func TestDecoder_correctBits(t *testing.T) {
	dec := NewDecoder()

	dec.ddata = NewDetectorResult(nil, nil, true, 100, 24)
	_, e := dec.correctBits([]bool{})
	if e == nil {
		t.Fatalf("correctBits({}) must be error")
	}

	dec.ddata = NewDetectorResult(nil, nil, true, 11, 1)
	bits := []bool{
		false, false, false, true, false, false, true, true, true, true, false, false, false, true, false, true,
		false, true, false, true, false, false, true, false, true, false, true, true, true, true, true, false,
		true, false, false, false, false, true, true, true, true, true, false, false, true, true, true, false,
		false, true, true, false, true, false, true, false, false, false, true, false, false, true, false, false,
		false, false, true, true, false, false, false, true, false, false, false, false, false, false, false, true,
		true, false, false, false, false, false, false, true, false, true, true, true, true, false, false, true,
		true, false, false, false, false, true, true, true,
	}
	bits[0] = !bits[0]
	bits[16] = !bits[16]
	bits[32] = !bits[32]
	bits[48] = !bits[48]
	bits[64] = !bits[64]
	bits[80] = !bits[80]
	bits[96] = !bits[96]
	_, e = dec.correctBits(bits)
	if e == nil {
		t.Fatalf("correctBits({...}) must be error")
	}

	dec.ddata = NewDetectorResult(nil, nil, false, 150, 9)
	_, e = dec.correctBits(make([]bool, 2304))
	if e == nil {
		t.Fatalf("correctBits({false...}) must be error")
	}

	dec.ddata = NewDetectorResult(nil, nil, true, 11, 1)
	bits[0] = !bits[0]

	bits[64] = !bits[64]
	bits[80] = !bits[80]
	bits[96] = !bits[96]
	r, e := dec.correctBits(bits)
	if e != nil {
		t.Fatalf("correctBits({...}) error: %v", e)
	}
	if l := len(r.correctBits); l != 65 {
		t.Fatalf("correctBits length = %v, wants 65", l)
	}
	if l := r.ecLevel; l != 35 {
		t.Fatalf("ecLevel = %v, wants 35", l)
	}
}

func TestConvertBoolArrayToByteArray(t *testing.T) {
	bools := []bool{
		true, false, false, true, true, true, false, true,
		false, true, false, false, true, false, false, false,
		true, true, false, true, false,
	}
	wants := []byte{0b10011101, 0b01001000, 0b11010000}
	bytes := convertBoolArrayToByteArray(bools)

	if !reflect.DeepEqual(bytes, wants) {
		t.Fatalf("convertBoolArrayToByteArray = %v, wants %v", bytes, wants)
	}
}

func TestTotalBitsInLayer(t *testing.T) {
	tests := []struct {
		layers  int
		compact bool
		wants   int
	}{
		{2, false, 288},
		{3, false, 480},
		{2, true, 240},
		{3, true, 408},
	}

	for _, test := range tests {
		r := totalBitsInLayer(test.layers, test.compact)
		if r != test.wants {
			t.Fatalf("totalBitsInLayer(%v,%v) = %v, wants %v", test.layers, test.compact, r, test.wants)
		}
	}
}

func TestAztecReader_Decode(t *testing.T) {
	d := NewReader()
	d.Reset()

	img, _ := model.NewBitMatrix(1, 1)
	bmp := testkit.NewBinaryBitmapFromBitMatrix(img)
	r, e := d.DecodeWithoutHints(bmp)
	if e == nil {
		t.Fatalf("Decode must be error")
	}

	img, _ = model.ParseStringToBitMatrix(""+
		"                                  \n"+
		"                                  \n"+
		"      ######          ##  ##      \n"+
		"      ######################      \n"+
		"        ##              ##        \n"+
		"        ##  ##########  ##        \n"+
		"        ##  ##      ##  ##        \n"+
		"        ##  ##  ##  ##  ##        \n"+
		"        ##  ##      ##  ##        \n"+
		"        ##  ##########  ##        \n"+
		"        ##              ##        \n"+
		"        ####################      \n"+
		"                    ##            \n"+
		"                                  \n"+
		"                                  \n",
		"##", "  ")
	bmp = testkit.NewBinaryBitmapFromBitMatrix(testkit.ExpandBitMatrix(img, 3))
	_, e = d.Decode(bmp, nil)
	if _, ok := e.(model.NotFoundException); !ok {
		t.Fatalf("Decode must return NotFoundException: %+v", e)
	}

	img, _ = model.ParseStringToBitMatrix(""+
		"    ####      ##  ##  ##  ####\n"+
		"            ##            ##  \n"+
		"    ####            ##  ######\n"+
		"  ########################    \n"+
		"      ##              ##    ##\n"+
		"    ####  ##########  ##  ####\n"+
		"  ##  ##  ##      ##  ####    \n"+
		"####  ##  ##  ##  ##  ##      \n"+
		"####  ##  ##      ##  ########\n"+
		"##    ##  ##########  ######  \n"+
		"  ######              ##    ##\n"+
		"      ######################  \n"+
		"  ##          ####        ##  \n"+
		"      ####        ##  ##  ####\n"+
		"##  ##      ######  ####    ##\n",
		"##", "  ")
	bmp = testkit.NewBinaryBitmapFromBitMatrix(testkit.ExpandBitMatrix(img, 3))
	_, e = d.Decode(bmp, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must return FormatException: %+v", e)
	}

	img = testkit.MirrorBitMatrix(img)
	bmp = testkit.NewBinaryBitmapFromBitMatrix(testkit.ExpandBitMatrix(img, 3))
	_, e = d.Decode(bmp, nil)
	if _, ok := e.(model.FormatException); !ok {
		t.Fatalf("Decode must return FormatException: %+v", e)
	}

	img, _ = model.ParseStringToBitMatrix(""+
		"                                  \n"+
		"      ##    ##  ####        ##    \n"+
		"    ######    ##  ######      ##  \n"+
		"      ####        ##  ##  ##      \n"+
		"  ##########################      \n"+
		"  ####  ##              ##        \n"+
		"      ####  ##########  ##  ##    \n"+
		"    ##  ##  ##      ##  ##        \n"+
		"    ######  ##  ##  ##  ########  \n"+
		"    ######  ##      ##  ##        \n"+
		"    ######  ##########  ####      \n"+
		"      ####              ######    \n"+
		"  ##    ####################  ##  \n"+
		"  ##        ##    ##  ##          \n"+
		"  ####      ######  ##  ##    ##  \n"+
		"  ########    ####  ####  ##  ##  \n"+
		"                                  \n",
		"##", "  ")
	bmp = testkit.NewBinaryBitmapFromBitMatrix(testkit.ExpandBitMatrix(img, 3))

	points := make([]model.ResultPoint, 0)
	hints := make(model.DecodeHints)
	hints[model.DecodeHintNeedResultPointCallback] = model.ResultPointCallback(
		func(point model.ResultPoint) {
			points = append(points, point)
		})

	r, e = d.Decode(bmp, hints)
	if e != nil {
		t.Fatalf("Decode error: %+v", e)
	}
	if txt, wants := r.GetText(), "Histórico"; txt != wants {
		t.Fatalf("GetText: %v, wants %v", txt, wants)
	}
	if bs, wants := r.GetRawBytes(), []byte{79, 21, 74, 252, 62, 115, 81, 33, 128}; !reflect.DeepEqual(bs, wants) {
		t.Fatalf("GetRawBytes: %v, wants %v", bs, wants)
	}
	if num, wants := r.GetNumBits(), 65; num != wants {
		t.Fatalf("GetNumBits: %v, wants %v", num, wants)
	}
	if format, wants := r.GetBarcodeFormat(), model.FormatAztec; format != wants {
		t.Fatalf("GetBarcodeFormat: %v, wants %v", format, wants)
	}
	pswants := []model.ResultPoint{
		model.NewResultPoint(47.5, 2.5), model.NewResultPoint(47.5, 47.5),
		model.NewResultPoint(2.5, 47.5), model.NewResultPoint(2.5, 2.5),
	}
	if ps := r.GetResultPoints(); !reflect.DeepEqual(ps, pswants) {
		t.Fatalf("GetResultPoint(): %v, wants %v", ps, pswants)
	}
	if !reflect.DeepEqual(points, pswants) {
		t.Fatalf("ResultPointCallback: %v, wants %v", points, pswants)
	}
	metadata := r.GetResultMetadata()
	if ecl, wants := metadata[model.MetadataErrorCorrectionLevel], "35%"; ecl != wants {
		t.Fatalf("Metadata[ERROR_CORRECTION_LEVEL]: %v, wants %v", ecl, wants)
	}
	if si, wants := metadata[model.MetadataSymbologyIdentifier], "]z0"; si != wants {
		t.Fatalf("Metadata[SYMBOLOGY_IDENTIFIER]: %v, wants %v", si, wants)
	}
}

func TestAztecReader_Decode_Blackbox(t *testing.T) {
	reader := NewReader()
	format := model.FormatAztec

	tests := []struct {
		file  string
		wants string
	}{

		{"testdata/aztec-1/7.png", "Code 2D!"},
		{"testdata/aztec-1/Historico.png", "Histórico"},
		{"testdata/aztec-1/HistoricoLong.png", "Históóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóóórico"},
		{"testdata/aztec-1/abc-19x19C.png", "abcdefghijklmnopqrstuvwxyz"},
		{"testdata/aztec-1/abc-37x37.png", "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"},
		{"testdata/aztec-1/dlusbs.png", "3333h3i3jITIT"},
		{"testdata/aztec-1/hello.png", "hello"},
		{"testdata/aztec-1/lorem-075x075.png", "In ut magna vel mauris malesuada dictum. Nulla ullamcorper metus quis diam cursus facilisis. Sed mollis quam id justo rutrum sagittis. Donec laoreet rutrum est, nec convallis mauris condimentum sit amet. Phasellus gravida, justo et congue auctor, nisi ipsum viverra erat, eget hendrerit felis turpis nec lorem. Nulla ultrices, elit pellentesque aliquet laoreet, justo erat pulvinar nisi, id elementum sapien dolor et diam. Donec ac nunc sodales elit placerat eleifend. Sed ornare luctus ornare. Vestibulum vehicula, massa at pharetra fringilla, risus justo faucibus erat, nec porttitor nibh tellus sed est. Ut justo diam, lobortis eu tristique ac, p"},
		{"testdata/aztec-1/lorem-105x105.png", "In ut magna vel mauris malesuada dictum. Nulla ullamcorper metus quis diam cursus facilisis. Sed mollis quam id justo rutrum sagittis. Donec laoreet rutrum est, nec convallis mauris condimentum sit amet. Phasellus gravida, justo et congue auctor, nisi ipsum viverra erat, eget hendrerit felis turpis nec lorem. Nulla ultrices, elit pellentesque aliquet laoreet, justo erat pulvinar nisi, id elementum sapien dolor et diam. Donec ac nunc sodales elit placerat eleifend. Sed ornare luctus ornare. Vestibulum vehicula, massa at pharetra fringilla, risus justo faucibus erat, nec porttitor nibh tellus sed est. Ut justo diam, lobortis eu tristique ac, p.In ut magna vel mauris malesuada dictum. Nulla ullamcorper metus quis diam cursus facilisis. Sed mollis quam id justo rutrum sagittis. Donec laoreet rutrum est, nec convallis mauris condimentum sit amet. Phasellus gravida, justo et congue auctor, nisi ipsum viverra erat, eget hendrerit felis turpis nec lorem. Nulla ultrices, elit pellentesque aliquet laoreet, justo erat pulvinar nisi, id elementum sapien dolor et diam. Donec ac nunc sodales elit placerat eleifend. Sed ornare luctus ornare. Vestibulum vehicula, massa at pharetra fringilla, risus justo faucibus erat, nec porttitor nibh tellus sed est. Ut justo diam, lobortis eu tristique ac, p"},
		{"testdata/aztec-1/lorem-131x131.png", "In ut magna vel mauris malesuada dictum. Nulla ullamcorper metus quis diam cursus facilisis. Sed mollis quam id justo rutrum sagittis. Donec laoreet rutrum est, nec convallis mauris condimentum sit amet. Phasellus gravida, justo et congue auctor, nisi ipsum viverra erat, eget hendrerit felis turpis nec lorem. Nulla ultrices, elit pellentesque aliquet laoreet, justo erat pulvinar nisi, id elementum sapien dolor et diam. Donec ac nunc sodales elit placerat eleifend. Sed ornare luctus ornare. Vestibulum vehicula, massa at pharetra fringilla, risus justo faucibus erat, nec porttitor nibh tellus sed est. Ut justo diam, lobortis eu tristique ac, p.In ut magna vel mauris malesuada dictum. Nulla ullamcorper metus quis diam cursus facilisis. Sed mollis quam id justo rutrum sagittis. Donec laoreet rutrum est, nec convallis mauris condimentum sit amet. Phasellus gravida, justo et congue auctor, nisi ipsum viverra erat, eget hendrerit felis turpis nec lorem. Nulla ultrices, elit pellentesque aliquet laoreet, justo erat pulvinar nisi, id elementum sapien dolor et diam. Donec ac nunc sodales elit placerat eleifend. Sed ornare luctus ornare. Vestibulum vehicula, massa at pharetra fringilla, risus justo faucibus erat, nec porttitor nibh tellus sed est. Ut justo diam, lobortis eu tristique ac, p. In ut magna vel mauris malesuada dictum. Nulla ullamcorper metus quis diam cursus facilisis. Sed mollis quam id justo rutrum sagittis. Donec laoreet rutrum est, nec convallis mauris condimentum sit amet. Phasellus gravida, justo et congue auctor, nisi ipsum viverra erat, eget hendrerit felis turpis nec lorem. Nulla ultrices, elit pellentesque aliquet laoreet, justo erat pulvinar nisi, id elementum sapien dolor et diam. Donec ac nunc sodales elit placerat eleifend. Sed ornare luctus ornare. Vestibulum vehicula, massa at pharetra fringilla, risus justo faucibus erat, nec porttitor nibh tellus sed est. Ut justo diam, lobortis eu tristique ac, p.In ut magna vel mauris malesuada dictum. Nulla ullamcorper metus quis diam cursus facilisis. Sed mollis quam id justo rutrum sagittis. Donec laoreet rutrum est, nec convallis mauris condimentum sit amet. Phasellus gravida, justo et congue auctor, nisi ipsum viverra erat, eget hendrerit felis turpis nec lorem. Nulla ultrices, elit pellentesque aliquet laoreet, justo erat pulvinar nisi, id elementum sapien dolor et diam. Donec ac nunc sodales elit placerat eleifend. Sed ornare luctus ornare. Vestibulum vehicula, massa at pharetra fringilla, risus justo faucibus erat, nec porttitor nibh tellus sed est. Ut justo diam, lobortis eu tris. In ut magna vel mauris malesuada dictum. Nulla ullamcorper metus quis diam cursus facilisis. Sed mollis quam id justo rutrum sagittis. Donec laoreet rutrum est, nec convallis mauris condimentum sit amet. Phasellus gravida, justo e."},
		{"testdata/aztec-1/lorem-151x151.png", "In ut magna vel mauris malesuada dictum. Nulla ullamcorper metus quis diam cursus facilisis. Sed mollis quam id justo rutrum sagittis. Donec laoreet rutrum est, nec convallis mauris condimentum sit amet. Phasellus gravida, justo et congue auctor, nisi ipsum viverra erat, eget hendrerit felis turpis nec lorem. Nulla ultrices, elit pellentesque aliquet laoreet, justo erat pulvinar nisi, id elementum sapien dolor et diam. Donec ac nunc sodales elit placerat eleifend. Sed ornare luctus ornare. Vestibulum vehicula, massa at pharetra fringilla, risus justo faucibus erat, nec porttitor nibh tellus sed est. Ut justo diam, lobortis eu tristique ac, p.In ut magna vel mauris malesuada dictum. Nulla ullamcorper metus quis diam cursus facilisis. Sed mollis quam id justo rutrum sagittis. Donec laoreet rutrum est, nec convallis mauris condimentum sit amet. Phasellus gravida, justo et congue auctor, nisi ipsum viverra erat, eget hendrerit felis turpis nec lorem. Nulla ultrices, elit pellentesque aliquet laoreet, justo erat pulvinar nisi, id elementum sapien dolor et diam. Donec ac nunc sodales elit placerat eleifend. Sed ornare luctus ornare. Vestibulum vehicula, massa at pharetra fringilla, risus justo faucibus erat, nec porttitor nibh tellus sed est. Ut justo diam, lobortis eu tristique ac, p. In ut magna vel mauris malesuada dictum. Nulla ullamcorper metus quis diam cursus facilisis. Sed mollis quam id justo rutrum sagittis. Donec laoreet rutrum est, nec convallis mauris condimentum sit amet. Phasellus gravida, justo et congue auctor, nisi ipsum viverra erat, eget hendrerit felis turpis nec lorem. Nulla ultrices, elit pellentesque aliquet laoreet, justo erat pulvinar nisi, id elementum sapien dolor et diam. Donec ac nunc sodales elit placerat eleifend. Sed ornare luctus ornare. Vestibulum vehicula, massa at pharetra fringilla, risus justo faucibus erat, nec porttitor nibh tellus sed est. Ut justo diam, lobortis eu tristique ac, p.In ut magna vel mauris malesuada dictum. Nulla ullamcorper metus quis diam cursus facilisis. Sed mollis quam id justo rutrum sagittis. Donec laoreet rutrum est, nec convallis mauris condimentum sit amet. Phasellus gravida, justo et congue auctor, nisi ipsum viverra erat, eget hendrerit felis turpis nec lorem. Nulla ultrices, elit pellentesque aliquet laoreet, justo erat pulvinar nisi, id elementum sapien dolor et diam. Donec ac nunc sodales elit placerat eleifend. Sed ornare luctus ornare. Vestibulum vehicula, massa at pharetra fringilla, risus justo faucibus erat, nec porttitor nibh tellus sed est. Ut justo diam, lobortis eu tris. In ut magna vel mauris malesuada dictum. Nulla ullamcorper metus quis diam cursus facilisis. Sed mollis quam id justo rutrum sagittis. Donec laoreet rutrum est, nec convallis mauris condimentum sit amet. Phasellus gravida, justo et congue auctor, nisi ipsum viverra erat, eget hendrerit felis turpis nec lorem."},
		{"testdata/aztec-1/tableShifts.png", "AhUUDgdy672;..:8KjHH776JHHn3g. 8lm/%22Nn873R2897ks4JKDJ9JJaza2323!::;09UJRrhDQSKJDKdSJSdskjdslkEdjseze:ze"},
		{"testdata/aztec-1/tag.png", "Ceci est un tag."},
		{"testdata/aztec-1/texte.png", "Ceci est un texte!"},

		{"testdata/aztec-2/01.png", "This is a real world Aztec barcode test."},
		{"testdata/aztec-2/02.png", "This is a real world Aztec barcode test."},

		{"testdata/aztec-2/05.png", "This is a real world Aztec barcode test."},
	}

	for _, test := range tests {
		testkit.TestFile(t, reader, test.file, test.wants, format, nil, nil)
	}
}

func writeFrame(img *model.BitMatrix, x, y, w, h, l int) {
	img.SetRegion(x, y, w, l)
	img.SetRegion(x, y, l, h)
	img.SetRegion(x+w-l, y, l, h)
	img.SetRegion(x, y+h-l, w, l)
}

func TestDetector_Detect(t *testing.T) {
	img, _ := model.NewBitMatrix(60, 60)
	det := NewDetector(img)

	_, e := det.DetectNoMirror()
	if e == nil {
		t.Fatalf("Detect must be error")
	}

	img, _ = model.ParseStringToBitMatrix(""+
		"                                  \n"+
		"                                  \n"+
		"      ######          ##  ##      \n"+
		"      ######################      \n"+
		"        ##              ##        \n"+
		"        ##  ##########  ##        \n"+
		"        ##  ##      ##  ##        \n"+
		"        ##  ##  ##  ##  ##        \n"+
		"        ##  ##      ##  ##        \n"+
		"        ##  ##########  ##        \n"+
		"        ##              ##        \n"+
		"        ####################      \n"+
		"                    ##            \n"+
		"                                  \n"+
		"                                  \n",
		"##", "  ")
	det = NewDetector(testkit.ExpandBitMatrix(img, 3))
	_, e = det.Detect(false)
	if e == nil {
		t.Fatalf("Detect must be error")
	}

	img, _ = model.ParseStringToBitMatrix(""+
		"                                  \n"+
		"                                  \n"+
		"      ######    ########  ##      \n"+
		"      ######################      \n"+
		"      ####              ####      \n"+
		"      ####  ##########  ####      \n"+
		"        ##  ##      ##  ####      \n"+
		"        ##  ##  ##  ##  ##        \n"+
		"      ####  ##      ##  ##        \n"+
		"      ####  ##########  ####      \n"+
		"      ####              ####      \n"+
		"        ####################      \n"+
		"          ######  ######          \n"+
		"                                  \n"+
		"                                  \n",
		"##", "  ")
	det = NewDetector(testkit.ExpandBitMatrix(img, 3))
	_, e = det.Detect(false)
	if e == nil {
		t.Fatalf("Detect must be error")
	}

	img, _ = model.ParseStringToBitMatrix(""+
		"    ##    ##  ####        ##  \n"+
		"  ######    ##  ######      ##\n"+
		"    ####        ##  ##  ##    \n"+
		"##########################    \n"+
		"####  ##              ##      \n"+
		"    ####  ##########  ##  ##  \n"+
		"  ##  ##  ##      ##  ##      \n"+
		"  ######  ##  ##  ##  ########\n"+
		"  ######  ##      ##  ##      \n"+
		"  ######  ##########  ####    \n"+
		"    ####              ######  \n"+
		"##    ####################  ##\n"+
		"##        ##    ##  ##        \n"+
		"####      ######  ##  ##    ##\n"+
		"########    ####  ####  ##  ##\n",
		"##", "  ")
	det = NewDetector(testkit.ExpandBitMatrix(img, 3))
	r, e := det.Detect(false)
	if e != nil {
		t.Fatalf("detect error: %v", e)
	}
	if l := r.GetNbLayers(); l != 1 {
		t.Fatalf("NbLayers = %v, wants 1", l)
	}
	if n := r.GetNbDatablocks(); n != 11 {
		t.Fatalf("NbDatablocks = %v, wants 11", n)
	}
	if c := r.IsCompact(); !c {
		t.Fatalf("IsCompact = %v, wants true", c)
	}
	if b := r.GetBits(); !reflect.DeepEqual(b, img) {
		t.Fatalf("detected img:\n%v\nwants:\n%v", b, img)
	}

	det = NewDetector(testkit.ExpandBitMatrix(testkit.MirrorBitMatrix(img), 3))
	r, e = det.Detect(true)
	if e != nil {
		t.Fatalf("detect error: %v", e)
	}
	if l := r.GetNbLayers(); l != 1 {
		t.Fatalf("NbLayers = %v, wants 1", l)
	}
	if n := r.GetNbDatablocks(); n != 11 {
		t.Fatalf("NbDatablocks = %v, wants 11", n)
	}
	if c := r.IsCompact(); !c {
		t.Fatalf("IsCompact = %v, wants true", c)
	}
	if b := r.GetBits(); !reflect.DeepEqual(b, img) {
		t.Fatalf("detected img:\n%v\nwants:\n%v", b, img)
	}

	img, _ = model.ParseStringToBitMatrix(""+
		"          ####  ##    ##  ##    ######\n"+
		"      ####        ##    ##            \n"+
		"##  ####                        ####  \n"+
		"  ##################################  \n"+
		"####  ##                      ##    ##\n"+
		"    ####  ##################  ##    ##\n"+
		"##  ####  ##              ##  ####    \n"+
		"      ##  ##  ##########  ##  ##  ##  \n"+
		"    ####  ##  ##      ##  ##  ##  ####\n"+
		"  ##  ##  ##  ##  ##  ##  ##  ##  ##  \n"+
		"  ##  ##  ##  ##      ##  ##  ####    \n"+
		"##  ####  ##  ##########  ##  ######  \n"+
		"##    ##  ##              ##  ##  ####\n"+
		"  ##  ##  ##################  ####    \n"+
		"##  ####                      ##    ##\n"+
		"####  ############################    \n"+
		"####    ##          ####  ####        \n"+
		"        ####  ######    ####  ##      \n"+
		"    ####  ####              ##########\n",
		"##", "  ")
	det = NewDetector(testkit.ExpandBitMatrix(img, 3))
	r, e = det.Detect(false)
	if e != nil {
		t.Fatalf("detect error: %v", e)
	}
	if l := r.GetNbLayers(); l != 1 {
		t.Fatalf("NbLayers = %v, wants 1", l)
	}
	if n := r.GetNbDatablocks(); n != 10 {
		t.Fatalf("NbDatablocks = %v, wants 10", n)
	}
	if c := r.IsCompact(); c {
		t.Fatalf("IsCompact = %v, wants false", c)
	}
	if b := r.GetBits(); !reflect.DeepEqual(b, img) {
		t.Fatalf("detected img:\n%v\nwants:\n%v", b, img)
	}
}

func TestDetector_extractParameters(t *testing.T) {
	img, _ := model.NewBitMatrix(60, 60)
	det := NewDetector(img)

	e := det.extractParameters([]model.ResultPoint{
		model.NewResultPoint(0, 0), model.NewResultPoint(0, 0),
		model.NewResultPoint(0, 0), model.NewResultPoint(80, 80),
	})
	if e == nil {
		t.Fatalf("extractParameters must be error")
	}

	writeFrame(img, 18, 18, 27, 27, 3)
	det.compact = true
	det.nbCenterLayers = 5
	points := []model.ResultPoint{
		model.NewResultPoint(46, 16),
		model.NewResultPoint(46, 46),
		model.NewResultPoint(16, 46),
		model.NewResultPoint(16, 16),
	}

	e = det.extractParameters(points)
	if e == nil {
		t.Fatalf("extractParameters must be error")
	}

	img.SetRegion(42, 15, 6, 6)
	img.SetRegion(42, 45, 6, 3)
	img.SetRegion(18, 45, 3, 3)

	img.SetRegion(45, 21, 3, 3)
	img.SetRegion(45, 24, 3, 3)
	img.SetRegion(45, 39, 3, 3)
	img.SetRegion(15, 36, 3, 3)
	e = det.extractParameters(points)
	if e == nil {
		t.Fatalf("extractParameters must be error")
	}

	img.SetRegion(45, 30, 3, 9)
	img.SetRegion(33, 45, 9, 3)
	img.SetRegion(21, 45, 6, 3)
	img.SetRegion(15, 33, 3, 9)
	img.SetRegion(15, 21, 3, 9)
	img.SetRegion(21, 15, 9, 3)
	img.SetRegion(36, 15, 6, 3)
	e = det.extractParameters(points)
	if e != nil {
		t.Fatalf("extractParameters error: %v", e)
	}
	if det.nbLayers != 3 {
		t.Fatalf("nbLayers = %v, wants 3", det.nbLayers)
	}
	if det.nbDataBlocks != 32 {
		t.Fatalf("nbDataBlocks = %v, wants 32", det.nbDataBlocks)
	}
	if det.shift != 0 {
		t.Fatalf("shift = %v, wants 0", det.shift)
	}

	writeFrame(img, 12, 12, 39, 39, 3)
	img.SetRegion(9, 9, 6, 6)
	img.SetRegion(51, 9, 3, 6)
	img.SetRegion(51, 48, 3, 3)
	img.SetRegion(18, 9, 3, 3)
	img.SetRegion(42, 9, 3, 3)
	img.SetRegion(51, 18, 3, 3)
	img.SetRegion(51, 24, 3, 3)
	img.SetRegion(51, 33, 3, 3)
	img.SetRegion(51, 45, 3, 3)
	img.SetRegion(42, 51, 6, 3)
	img.SetRegion(18, 51, 3, 3)
	img.SetRegion(9, 45, 3, 3)
	img.SetRegion(9, 33, 3, 3)
	img.SetRegion(9, 27, 3, 3)
	img.SetRegion(9, 18, 3, 3)
	det.compact = false
	det.nbCenterLayers = 7
	points = []model.ResultPoint{
		model.NewResultPoint(52, 10),
		model.NewResultPoint(52, 52),
		model.NewResultPoint(10, 52),
		model.NewResultPoint(10, 10),
	}
	e = det.extractParameters(points)
	if e != nil {
		t.Fatalf("extractParameters error: %v", e)
	}
	if det.nbLayers != 9 {
		t.Fatalf("nbLayers = %v, wants 9", det.nbLayers)
	}
	if det.nbDataBlocks != 150 {
		t.Fatalf("nbDataBlocks = %v, wants 150", det.nbDataBlocks)
	}
	if det.shift != 3 {
		t.Fatalf("shift = %v, wants 3", det.shift)
	}

}

func TestDetector_getBullsEyeCorners(t *testing.T) {
	img, _ := model.NewBitMatrix(60, 60)
	det := NewDetector(img)
	_, e := det.getBullsEyeCorners(newPoint(25, 25))
	if e == nil {
		t.Fatalf("getBullsEyeCorners must be error")
	}

	img.SetRegion(30, 30, 3, 3)
	writeFrame(img, 24, 24, 15, 15, 3)
	writeFrame(img, 18, 18, 27, 27, 3)
	writeFrame(img, 12, 12, 39, 39, 3)

	img.SetRegion(9, 9, 6, 6)
	img.SetRegion(51, 9, 3, 6)
	img.SetRegion(51, 48, 3, 3)
	ps, e := det.getBullsEyeCorners(newPoint(31, 31))
	if e != nil {
		t.Fatalf("getBullsEyeCorners error: %v", e)
	}
	if det.nbCenterLayers != 7 {
		t.Fatalf("nbCenterLayers = %v, wants 7", det.nbCenterLayers)
	}
	if det.compact {
		t.Fatalf("compact must false")
	}
	wants := []model.ResultPoint{
		model.NewResultPoint(52, 10),
		model.NewResultPoint(52, 52),
		model.NewResultPoint(10, 52),
		model.NewResultPoint(10, 10),
	}
	if !reflect.DeepEqual(ps, wants) {
		t.Fatalf("corners: %v, wants %v", ps, wants)
	}

	img.SetRegion(15, 15, 6, 6)
	img.SetRegion(45, 15, 3, 6)
	img.SetRegion(45, 42, 3, 3)
	ps, e = det.getBullsEyeCorners(newPoint(31, 31))
	if e != nil {
		t.Fatalf("getBullsEyeCorners error: %v", e)
	}
	if det.nbCenterLayers != 5 {
		t.Fatalf("nbCenterLayers = %v, wants 5", det.nbCenterLayers)
	}
	if !det.compact {
		t.Fatalf("compact must true")
	}
	wants = []model.ResultPoint{
		model.NewResultPoint(46, 16),
		model.NewResultPoint(46, 46),
		model.NewResultPoint(16, 46),
		model.NewResultPoint(16, 16),
	}
	if !reflect.DeepEqual(ps, wants) {
		t.Fatalf("corners: %v, wants %v", ps, wants)
	}
}

func TestDetector_getMatrixCenter(t *testing.T) {
	img, _ := model.NewBitMatrix(60, 60)
	det := NewDetector(img)

	p := det.getMatrixCenter()
	ex, ey := 30, 30
	if p.x != ex || p.y != ey {
		t.Fatalf("getMatrixCenter = %v, wants <%v, %v>", p, ex, ey)
	}

	writeFrame(img, 10, 10, 30, 30, 3)
	p = det.getMatrixCenter()
	ex, ey = 25, 25
	if p.x != ex || p.y != ey {
		t.Fatalf("getMatrixCenter = %v, wants <%v, %v>", p, ex, ey)
	}
}

func TestDetector_sampleLine(t *testing.T) {
	img, _ := model.ParseStringToBitMatrix("## ### ####  ##  ", "#", " ")
	e := 0b1101110111100110

	det := NewDetector(img)

	p1 := model.NewResultPoint(0, 0)
	p2 := model.NewResultPoint(16, 0)

	r := det.sampleLine(p1, p2, 16)

	if r != e {
		t.Fatalf("sampleLine = %v, wants %v", r, e)
	}
}

func TestDetector_isWhiteOrBlackRectangle(t *testing.T) {
	img, _ := model.NewBitMatrix(25, 25)
	img.SetRegion(0, 0, 15, 10)
	img.SetRegion(5, 10, 10, 5)
	det := NewDetector(img)

	tests := []struct {
		p1, p2, p3, p4 Point
		wants          bool
	}{

		{newPoint(20, 0), newPoint(20, 15), newPoint(0, 15), newPoint(0, 0), false},
		{newPoint(15, 0), newPoint(15, 20), newPoint(0, 20), newPoint(0, 0), false},
		{newPoint(15, 0), newPoint(15, 15), newPoint(0, 15), newPoint(0, 0), false},
		{newPoint(17, 0), newPoint(17, 15), newPoint(1, 15), newPoint(1, 0), false},
		{newPoint(12, 0), newPoint(12, 12), newPoint(0, 12), newPoint(0, 0), true},
	}

	for _, test := range tests {
		r := det.isWhiteOrBlackRectangle(test.p1, test.p2, test.p3, test.p4)
		if r != test.wants {
			t.Fatalf("isWhiteOrBlackRectangle(%v,%v,%v,%v) = %v, wants %v",
				test.p1, test.p2, test.p3, test.p4, r, test.wants)
		}
	}
}

func TestMinMax(t *testing.T) {
	a, b, e := 1, 2, 1
	if r := min(a, b); r != e {
		t.Fatalf("min(%v,%v) = %v, wants %v", a, b, r, e)
	}
	a, b, e = 2, 1, 1
	if r := min(a, b); r != e {
		t.Fatalf("min(%v,%v) = %v, wants %v", a, b, r, e)
	}
	a, b, e = 1, 2, 2
	if r := max(a, b); r != e {
		t.Fatalf("max(%v,%v) = %v, wants %v", a, b, r, e)
	}
	a, b, e = 2, 1, 2
	if r := max(a, b); r != e {
		t.Fatalf("max(%v,%v) = %v, wants %v", a, b, r, e)
	}
}

func TestDetector_getColor(t *testing.T) {
	img, _ := model.ParseStringToBitMatrix(""+
		"################            \n"+
		"###############             \n"+
		"###############             \n"+
		"###############             \n"+
		"###########                 \n"+
		"###########                 \n"+
		"                            \n",
		"#", " ")
	det := NewDetector(img)

	tests := []struct {
		x1, y1, x2, y2 int
		wants          int
	}{
		{0, 0, 0, 0, 0},
		{0, 0, 13, 5, 1},
		{0, 0, 14, 5, 0},
		{15, 0, 26, 5, -1},
	}

	for _, test := range tests {
		p1 := newPoint(test.x1, test.y1)
		p2 := newPoint(test.x2, test.y2)
		r := det.getColor(p1, p2)
		if r != test.wants {
			t.Fatalf("getColor(%v,%v) = %v, wants %v", p1, p2, r, test.wants)
		}
	}
}

func TestDetector_getFirstDifferent(t *testing.T) {
	img, _ := model.ParseStringToBitMatrix(""+
		"          \n"+
		" ##### #  \n"+
		" ##### #  \n"+
		" ##### #  \n"+
		" ##### #  \n"+
		" #######  \n"+
		"       #  \n"+
		" #######  \n"+
		"          \n"+
		"          \n",
		"#", " ")
	det := NewDetector(img)

	p := det.getFirstDifferent(newPoint(1, 1), true, 1, 1)
	ex, ey := 7, 7
	if p.x != ex || p.y != ey {
		t.Fatalf("getFirstDifferent(1,1) = {%v,%v}, wants {%v,%v}", p.x, p.y, ex, ey)
	}
	p = det.getFirstDifferent(newPoint(2, 2), true, 2, 2)
	ex, ey = 4, 4
	if p.x != ex || p.y != ey {
		t.Fatalf("getFirstDifferent(2,2) = {%v,%v}, wants {%v,%v}", p.x, p.y, ex, ey)
	}
}

func TestExpandSquare(t *testing.T) {
	ps := []model.ResultPoint{
		model.NewResultPoint(10, -10),
		model.NewResultPoint(10, 10),
		model.NewResultPoint(-10, 10),
		model.NewResultPoint(-10, -10),
	}

	rps := expandSquare(ps, 2, 3)

	ratio := 1.5

	for i := range rps {
		rx, ry := rps[i].GetX(), rps[i].GetY()
		ex, ey := ps[i].GetX()*ratio, ps[i].GetY()*ratio

		if rx != ex || ry != ey {
			t.Fatalf("point[%v] = {%v, %v}, wants {%v, %v}", i, rx, ry, ex, ey)
		}
	}
}

func TestDetector_isValidPoint(t *testing.T) {
	img, _ := model.NewBitMatrix(10, 10)
	det := NewDetector(img)

	tests := []struct {
		x, y   float64
		expect bool
	}{
		{-1, 0, false},
		{0, -1, false},
		{0, 0, true},
		{9.4, 9.4, true},
		{9.5, 9.5, false},
	}

	for _, test := range tests {
		p := model.NewResultPoint(test.x, test.y)
		r := det.isValidPoint(p)
		if r != test.expect {
			t.Fatalf("Detecotr.isValidPoint({%v,%v}) = %v, wants %v", test.x, test.y, r, test.expect)
		}
	}
}

func TestPoint(t *testing.T) {
	p := newPoint(3, 5)
	s := p.String()
	e := "<3 5>"
	if s != e {
		t.Fatalf("Point(3,5).String() = %q, expect %q", s, e)
	}
}
