package decode_test

import (
	"bytes"
	"context"
	"errors"
	"github.com/Iyhsy/barcodex/middleware"
	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/service/decode"
	"github.com/Iyhsy/barcodex/service/encode"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func bitmapFromMatrix(m *model.BitMatrix) *model.BinaryBitmap {
	w, h := m.GetWidth(), m.GetHeight()
	pixels := make([]int, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if m.Get(x, y) {
				pixels[y*w+x] = 0
			} else {
				pixels[y*w+x] = 0xFFFFFF
			}
		}
	}
	src := model.NewRGBLuminanceSource(w, h, pixels)
	bmp, _ := model.NewBinaryBitmap(model.NewHybridBinarizer(src))
	return bmp
}

func blankBitmap(t *testing.T) *model.BinaryBitmap {
	t.Helper()
	m, err := model.NewBitMatrix(48, 48)
	if err != nil {
		t.Fatalf("NewBitMatrix: %v", err)
	}
	return bitmapFromMatrix(m)
}

func encodeBitmap(t *testing.T, format model.BarcodeFormat, content string, width, height int) *model.BinaryBitmap {
	t.Helper()
	matrix, err := encode.NewEncoder().Encode(context.Background(), encode.EncodeParams{
		Content: content,
		Format:  format,
		Width:   width,
		Height:  height,
	})
	if err != nil {
		t.Fatalf("Encode(%v): %v", format, err)
	}
	return bitmapFromMatrix(matrix)
}

func TestDefaultRegistry(t *testing.T) {
	r := decode.DefaultRegistry()
	decoders := []model.BarcodeFormat{
		model.FormatQRCode, model.FormatDataMatrix, model.FormatAztec,
		model.FormatEAN13, model.FormatEAN8, model.FormatUPCA, model.FormatUPCE,
		model.FormatCodabar, model.FormatCode39, model.FormatCode93, model.FormatCode128,
		model.FormatITF, model.FormatRSS14,
	}
	for _, f := range decoders {
		if !r.HasDecoder(f) {
			t.Fatalf("missing decoder for %v", f)
		}
	}
	if r.HasDecoder(model.FormatPDF417) {
		t.Fatalf("unexpected decoder for PDF417")
	}
}

func TestWithFormatsRestrictsCandidates(t *testing.T) {
	ctx := context.Background()
	bmp := encodeBitmap(t, model.FormatCode128, "hello-128", 0, 60)
	dec := decode.NewDecoder(decode.WithFormats(model.FormatQRCode))
	_, err := dec.Decode(ctx, bmp, nil)
	if _, ok := err.(model.NotFoundException); !ok {
		t.Fatalf("err = %v, want NotFoundException", err)
	}
}

func TestCustomRegistry(t *testing.T) {
	r := decode.NewRegistry()
	want := model.NewResult("custom", nil, nil, model.FormatMaxiCode)
	calls := 0
	r.RegisterDecoder(model.FormatMaxiCode, func(ctx context.Context, src *model.BinaryBitmap, hints model.DecodeHints) (*model.Result, error) {
		calls++
		return want, nil
	})
	dec := decode.NewDecoder(decode.WithRegistry(r))
	hints := model.DecodeHints{
		model.DecodeHintPossibleFormats: []model.BarcodeFormat{model.FormatMaxiCode},
	}
	result, err := dec.Decode(context.Background(), blankBitmap(t), hints)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if calls != 1 || result != want {
		t.Fatalf("calls = %d, result = %v", calls, result)
	}
}

func TestNoDecoderRegistered(t *testing.T) {
	dec := decode.NewDecoder(decode.WithRegistry(decode.NewRegistry()))
	_, err := dec.Decode(context.Background(), blankBitmap(t), nil)
	if _, ok := err.(model.NotFoundException); !ok {
		t.Fatalf("err = %v, want NotFoundException", err)
	}
}

func TestNilBitmap(t *testing.T) {
	dec := decode.NewDecoder()
	_, err := dec.Decode(context.Background(), nil, nil)
	if got := model.FailureOf(err); got == nil || got.Code != model.FailureInvalid {
		t.Fatalf("err = %v, want FailureInvalid", err)
	}
	_, err = decode.NewMultipleDecoder().DecodeMultiple(context.Background(), nil, nil)
	if got := model.FailureOf(err); got == nil || got.Code != model.FailureInvalid {
		t.Fatalf("err = %v, want FailureInvalid", err)
	}
}

func TestContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	bmp := blankBitmap(t)
	if _, err := decode.NewDecoder().Decode(ctx, bmp, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("Decode err = %v, want context.Canceled", err)
	}
	if _, err := decode.NewMultipleDecoder().DecodeMultiple(ctx, bmp, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("DecodeMultiple err = %v, want context.Canceled", err)
	}
}

func TestDecodeMultiple(t *testing.T) {
	ctx := context.Background()
	bmp := encodeBitmap(t, model.FormatQRCode, "multi-qr", 200, 200)
	results, err := decode.NewMultipleDecoder().DecodeMultiple(ctx, bmp, nil)
	if err != nil {
		t.Fatalf("DecodeMultiple: %v", err)
	}
	if len(results) == 0 || results[0].GetText() != "multi-qr" {
		t.Fatalf("results = %v", results)
	}
}

func TestDecodeFromTestdata(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name   string
		file   string
		format model.BarcodeFormat
		text   string
		hints  model.DecodeHints
	}{
		{
			name:   "aztec",
			file:   "../../symbology/azt/testdata/aztec-1/hello.png",
			format: model.FormatAztec,
			text:   "hello",
		},
		{
			name:   "upce",
			file:   "../../symbology/linear/testdata/upce/1.png",
			format: model.FormatUPCE,
			text:   "01234565",
			hints: model.DecodeHints{
				model.DecodeHintPossibleFormats: []model.BarcodeFormat{model.FormatUPCE},
			},
		},
	}
	dec := decode.NewDecoder()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bmp, err := decode.DecodeFile(tc.file)
			if err != nil {
				t.Fatalf("DecodeFile(%s): %v", tc.file, err)
			}
			result, err := dec.Decode(ctx, bmp, tc.hints)
			if err != nil {
				t.Fatalf("Decode(%s): %v", tc.file, err)
			}
			if result.GetBarcodeFormat() != tc.format || result.GetText() != tc.text {
				t.Fatalf("result = %v %q, want %v %q",
					result.GetBarcodeFormat(), result.GetText(), tc.format, tc.text)
			}
		})
	}
}

type fakeDecoder struct {
	result   *model.Result
	err      error
	gotHints model.DecodeHints
	calls    int
}

func (f *fakeDecoder) Decode(ctx context.Context, src *model.BinaryBitmap, hints model.DecodeHints) (*model.Result, error) {
	f.calls++
	f.gotHints = hints
	return f.result, f.err
}

type fakeMultipleDecoder struct {
	results  []*model.Result
	err      error
	gotHints model.DecodeHints
	calls    int
}

func (f *fakeMultipleDecoder) DecodeMultiple(ctx context.Context, src *model.BinaryBitmap, hints model.DecodeHints) ([]*model.Result, error) {
	f.calls++
	f.gotHints = hints
	return f.results, f.err
}

func TestEndpoint(t *testing.T) {
	result := model.NewResult("hello", []byte{1, 2}, []model.ResultPoint{model.NewResultPoint(1.5, 2.5)}, model.FormatQRCode)
	result.PutMetadata(model.MetadataOrientation, 90)
	fake := &fakeDecoder{result: result}
	ep := decode.MakeEndpoint(fake)

	resp, err := ep(context.Background(), decode.DecodeRequest{
		Formats: []model.BarcodeFormat{model.FormatQRCode},
	})
	if err != nil {
		t.Fatalf("endpoint error: %v", err)
	}
	out, ok := resp.(decode.DecodeResponse)
	if !ok {
		t.Fatalf("response type %T", resp)
	}
	if out.Err != nil || len(out.Results) != 1 {
		t.Fatalf("response = %+v", out)
	}
	dto := out.Results[0]
	if dto.Text != "hello" || dto.Format != "QR_CODE" || len(dto.RawBytes) != 2 {
		t.Fatalf("dto = %+v", dto)
	}
	if len(dto.Points) != 1 || dto.Points[0] != [2]float64{1.5, 2.5} {
		t.Fatalf("points = %v", dto.Points)
	}
	if dto.Metadata["ORIENTATION"] != 90 {
		t.Fatalf("metadata = %v", dto.Metadata)
	}
	formats, ok := fake.gotHints[model.DecodeHintPossibleFormats].([]model.BarcodeFormat)
	if !ok || len(formats) != 1 || formats[0] != model.FormatQRCode {
		t.Fatalf("hints = %v", fake.gotHints)
	}
}

func TestEndpointKeepsHintsWithoutFormats(t *testing.T) {
	fake := &fakeDecoder{result: model.NewResult("x", nil, nil, model.FormatQRCode)}
	ep := decode.MakeEndpoint(fake)
	hints := model.DecodeHints{model.DecodeHintTryHarder: true}
	if _, err := ep(context.Background(), decode.DecodeRequest{Hints: hints}); err != nil {
		t.Fatalf("endpoint error: %v", err)
	}
	if len(fake.gotHints) != 1 || fake.gotHints[model.DecodeHintTryHarder] != true {
		t.Fatalf("hints = %v", fake.gotHints)
	}
}

func TestEndpointServiceError(t *testing.T) {
	fake := &fakeDecoder{err: model.NewNotFoundException("none")}
	ep := decode.MakeEndpoint(fake)
	resp, err := ep(context.Background(), decode.DecodeRequest{})
	if err != nil {
		t.Fatalf("endpoint error: %v", err)
	}
	out := resp.(decode.DecodeResponse)
	if out.Err == nil {
		t.Fatalf("expected response error")
	}
	if got := model.FailureOf(out.Err); got == nil || got.Code != model.FailureNotFound {
		t.Fatalf("failure = %+v", got)
	}
}

func TestEndpointBadRequest(t *testing.T) {
	fake := &fakeDecoder{}
	ep := decode.MakeEndpoint(fake)
	resp, err := ep(context.Background(), "not-a-request")
	if resp != nil || err == nil {
		t.Fatalf("resp = %v, err = %v", resp, err)
	}
	got := model.FailureOf(err)
	if got == nil || got.Code != model.FailureInvalid {
		t.Fatalf("failure = %+v", got)
	}
	if fake.calls != 0 {
		t.Fatalf("decoder called %d times", fake.calls)
	}
}

func TestMultipleEndpoint(t *testing.T) {
	fake := &fakeMultipleDecoder{results: []*model.Result{
		model.NewResult("a", nil, nil, model.FormatQRCode),
		model.NewResult("b", nil, nil, model.FormatQRCode),
	}}
	ep := decode.MakeMultipleEndpoint(fake)
	resp, err := ep(context.Background(), decode.DecodeRequest{})
	if err != nil {
		t.Fatalf("endpoint error: %v", err)
	}
	out := resp.(decode.DecodeResponse)
	if out.Err != nil || len(out.Results) != 2 || out.Results[0].Text != "a" || out.Results[1].Text != "b" {
		t.Fatalf("response = %+v", out)
	}
}

func TestMultipleEndpointBadRequest(t *testing.T) {
	ep := decode.MakeMultipleEndpoint(&fakeMultipleDecoder{})
	_, err := ep(context.Background(), 42)
	if got := model.FailureOf(err); got == nil || got.Code != model.FailureInvalid {
		t.Fatalf("failure = %+v", got)
	}
}

var _ decode.Decoder = (*fakeDecoder)(nil)
var _ decode.MultipleDecoder = (*fakeMultipleDecoder)(nil)

func TestDecodeEncodeRoundTrip(t *testing.T) {
	enc := encode.NewEncoder()
	dec := decode.NewDecoder()
	cases := []struct {
		name    string
		format  model.BarcodeFormat
		content string
		width   int
		height  int
		want    string
		hints   model.DecodeHints
	}{
		{"qr", model.FormatQRCode, "hello barcodex", 200, 200, "hello barcodex", nil},
		{"datamatrix", model.FormatDataMatrix, "hello dmtx", 120, 120, "hello dmtx", nil},
		{"code128", model.FormatCode128, "hello-128", 0, 60, "hello-128", nil},
		{"code39", model.FormatCode39, "HELLO39", 0, 60, "HELLO39", nil},
		{"code93", model.FormatCode93, "HELLO93", 0, 60, "HELLO93", nil},
		{"itf", model.FormatITF, "1234567890", 0, 60, "1234567890", nil},
		{"ean13", model.FormatEAN13, "123456789012", 0, 60, "1234567890128", nil},
		{"ean8", model.FormatEAN8, "1234567", 0, 60, "12345670", model.DecodeHints{
			model.DecodeHintPossibleFormats: []model.BarcodeFormat{model.FormatEAN8},
		}},
		{"upca", model.FormatUPCA, "12345678901", 0, 60, "123456789012", model.DecodeHints{
			model.DecodeHintPossibleFormats: []model.BarcodeFormat{model.FormatUPCA},
		}},
		{"upce", model.FormatUPCE, "1234567", 0, 60, "12345670", model.DecodeHints{
			model.DecodeHintPossibleFormats: []model.BarcodeFormat{model.FormatUPCE},
		}},
		{"codabar", model.FormatCodabar, "A40156B", 0, 60, "40156", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			matrix, err := enc.Encode(ctx, encode.EncodeParams{
				Content: tc.content,
				Format:  tc.format,
				Width:   tc.width,
				Height:  tc.height,
			})
			if err != nil {
				t.Fatalf("Encode(%v) failed: %v", tc.format, err)
			}
			result, err := dec.Decode(ctx, bitmapFromMatrix(matrix), tc.hints)
			if err != nil {
				t.Fatalf("Decode(%v) failed: %v", tc.format, err)
			}
			if result.GetBarcodeFormat() != tc.format {
				t.Fatalf("format = %v, want %v", result.GetBarcodeFormat(), tc.format)
			}
			if tc.want != "" && result.GetText() != tc.want {
				t.Fatalf("text = %q, want %q", result.GetText(), tc.want)
			}
			if result.GetText() == "" {
				t.Fatalf("text is empty")
			}
		})
	}
}

func TestDecodeTransport(t *testing.T) {
	ctx := context.Background()
	matrix, err := encode.NewEncoder().Encode(ctx, encode.EncodeParams{
		Content: "transport-qr",
		Format:  model.FormatQRCode,
		Width:   200,
		Height:  200,
	})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	var buf bytes.Buffer
	if err := encode.WritePNG(&buf, matrix); err != nil {
		t.Fatalf("WritePNG: %v", err)
	}
	resp, err := decode.Decode(ctx, decode.MakeEndpoint(decode.NewDecoder()), buf.Bytes(), decode.DecodeRequest{})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if resp.Err != nil {
		t.Fatalf("decode response error: %v", resp.Err)
	}
	if len(resp.Results) != 1 || resp.Results[0].Text != "transport-qr" || resp.Results[0].Format != "QR_CODE" {
		t.Fatalf("results = %+v", resp.Results)
	}
}

func TestDecodeTransportInvalidData(t *testing.T) {
	_, err := decode.Decode(context.Background(), decode.MakeEndpoint(decode.NewDecoder()), []byte("not an image"), decode.DecodeRequest{})
	if err == nil {
		t.Fatalf("Decode must fail on invalid data")
	}
}

func TestDecodeTransportMiss(t *testing.T) {
	ctx := context.Background()
	m, err := model.NewBitMatrix(48, 48)
	if err != nil {
		t.Fatalf("NewBitMatrix: %v", err)
	}
	var buf bytes.Buffer
	if err := encode.WritePNG(&buf, m); err != nil {
		t.Fatalf("WritePNG: %v", err)
	}
	resp, err := decode.Decode(ctx, decode.MakeEndpoint(decode.NewDecoder()), buf.Bytes(), decode.DecodeRequest{})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if resp.Err == nil {
		t.Fatalf("expected decode response error")
	}
	got := model.FailureOf(resp.Err)
	if got == nil || got.Code != model.FailureNotFound {
		t.Fatalf("failure = %+v", got)
	}
}

func TestDecodeTransportUnexpectedResponseType(t *testing.T) {
	ctx := context.Background()
	matrix, err := encode.NewEncoder().Encode(ctx, encode.EncodeParams{
		Content: "transport-qr",
		Format:  model.FormatQRCode,
		Width:   200,
		Height:  200,
	})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	var buf bytes.Buffer
	if err := encode.WritePNG(&buf, matrix); err != nil {
		t.Fatalf("WritePNG: %v", err)
	}
	bad := func(ctx context.Context, request any) (any, error) {
		return "unexpected", nil
	}
	_, err = decode.Decode(ctx, bad, buf.Bytes(), decode.DecodeRequest{})
	if got := model.FailureOf(err); got == nil || got.Code != model.FailureInternal {
		t.Fatalf("failure = %+v", got)
	}
}

type testImage struct {
	rect image.Rectangle
}

func (this *testImage) ColorModel() color.Model {
	return color.RGBAModel
}

func (this *testImage) Bounds() image.Rectangle {
	return this.rect
}

func (this *testImage) At(x, y int) color.Color {
	width := this.rect.Max.X - this.rect.Min.X
	height := this.rect.Max.Y - this.rect.Min.Y
	rgb := xy2rgb(x, y, width, height)
	r := byte((rgb >> 16) & 0xff)
	g := byte((rgb >> 8) & 0xff)
	b := byte(rgb & 0xff)
	return color.RGBA{r, g, b, 0xff}
}

func newTestImage(w, h int) *testImage {
	return &testImage{image.Rect(0, 0, w, h)}
}

func xy2rgb(x, y, width, height int) int {
	r := (255 * x * 2 / (width - 1)) & 0xff
	g := (255 * (x + y) / (width + height - 2)) & 0xff
	b := (255 * y * 2 / (height - 1)) & 0xff
	return (r << 16) + (g << 8) + b
}

func rgb2lumina(rgb int) byte {
	r := (rgb >> 16) & 0xff
	g := (rgb >> 8) & 0xff
	b := rgb & 0xff
	return byte((r + 2*g + b) / 4)
}

func TestDecodeBytes(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 10, 12))
	img.SetGray(0, 0, color.Gray{Y: 200})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	bmp, err := decode.DecodeBytes(buf.Bytes())
	if err != nil {
		t.Fatalf("DecodeBytes: %v", err)
	}
	if bmp.GetWidth() != 10 || bmp.GetHeight() != 12 {
		t.Fatalf("size = %dx%d, want 10x12", bmp.GetWidth(), bmp.GetHeight())
	}
}

func TestDecodeBytesInvalidData(t *testing.T) {
	if _, err := decode.DecodeBytes([]byte("not an image")); err == nil {
		t.Fatalf("DecodeBytes must fail on invalid data")
	}
}

func TestDecodeFile(t *testing.T) {
	m, err := model.NewBitMatrix(7, 9)
	if err != nil {
		t.Fatalf("NewBitMatrix: %v", err)
	}
	path := filepath.Join(t.TempDir(), "model.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := encode.WritePNG(file, m); err != nil {
		file.Close()
		t.Fatalf("WritePNG: %v", err)
	}
	file.Close()

	bmp, err := decode.DecodeFile(path)
	if err != nil {
		t.Fatalf("DecodeFile: %v", err)
	}
	if bmp.GetWidth() != 7 || bmp.GetHeight() != 9 {
		t.Fatalf("size = %dx%d, want 7x9", bmp.GetWidth(), bmp.GetHeight())
	}
}

func TestDecodeFileMissing(t *testing.T) {
	if _, err := decode.DecodeFile(filepath.Join(t.TempDir(), "missing.png")); err == nil {
		t.Fatalf("DecodeFile must fail on missing file")
	}
}

func TestNewBinaryBitmapFromImage(t *testing.T) {
	img := newTestImage(15, 10)
	bmp, e := decode.NewBinaryBitmapFromImage(img)
	if e != nil {
		t.Fatalf("NewBinaryBitmapFromImage returns error: %v", e)
	}
	if w, h := bmp.GetWidth(), bmp.GetHeight(); w != 15 || h != 10 {
		t.Fatalf("NewBinaryBitmapFromImage = %vx%v, expect 15x10", w, h)
	}
}

func TestNewLuminanceSourceFromImage(t *testing.T) {
	img := newTestImage(10, 10)
	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)
	imgs := []image.Image{img, rgba}
	for _, img := range imgs {
		src := decode.NewLuminanceSourceFromImage(img)
		if _, ok := src.(*decode.GoImageLuminanceSource); !ok {
			t.Fatalf("NewLuminanceSourceFromImage must return *GoImageLuminanceSource, %T", src)
		}
		matrix := src.GetMatrix()
		for y := 0; y < 10; y++ {
			for x := 0; x < 10; x++ {
				expect := rgb2lumina(xy2rgb(x, y, 10, 10))
				lumina := matrix[y*10+x]
				if lumina != expect {
					t.Fatalf("matrix[%v,%v] = %v, expect %v", x, y, lumina, expect)
				}
			}
		}
	}
}

func TestNewLuminanceSourceFromGray(t *testing.T) {
	img := newTestImage(10, 10)
	gray := image.NewGray(img.Bounds())
	draw.Draw(gray, gray.Bounds(), img, img.Bounds().Min, draw.Src)
	src := decode.NewLuminanceSourceFromImage(gray)
	if _, ok := src.(*decode.GoImageLuminanceSource); !ok {
		t.Fatalf("NewLuminanceSourceFromImage must return *GoImageLuminanceSource, %T", src)
	}
	matrix := src.GetMatrix()
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			expect := gray.GrayAt(x, y).Y
			lumina := matrix[y*10+x]
			if lumina != expect {
				t.Fatalf("matrix[%v,%v] = %v, expect %v", x, y, lumina, expect)
			}
		}
	}
}

func TestGoImageLuminanceSource_Crop(t *testing.T) {
	img := newTestImage(20, 20)
	src := decode.NewLuminanceSourceFromImage(img)
	_, e := src.Crop(10, 10, 20, 20)
	if e == nil {
		t.Fatalf("Crop must be error")
	}
	cropped, e := src.Crop(5, 5, 10, 10)
	if e != nil {
		t.Fatalf("Crop returns error, %v", e)
	}
	matrix := cropped.GetMatrix()
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			expect := rgb2lumina(xy2rgb(x+5, y+5, 20, 20))
			lumina := matrix[y*10+x]
			if lumina != expect {
				t.Fatalf("matrix[%v,%v] = %v, expect %v", x, y, lumina, expect)
			}
		}
	}
}

func TestGoImageLuminanceSource_Invert(t *testing.T) {
	img := newTestImage(10, 10)
	src := decode.NewLuminanceSourceFromImage(img)
	inverted := src.Invert()
	matrix := inverted.GetMatrix()
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			expect := 255 - rgb2lumina(xy2rgb(x, y, 10, 10))
			lumina := matrix[y*10+x]
			if lumina != expect {
				t.Fatalf("matrix[%v,%v] = %v, expect %v", x, y, lumina, expect)
			}
		}
	}
}

func TestGoImageLuminanceSource_RotateCounterClockwise(t *testing.T) {
	img := newTestImage(20, 20)
	src, _ := decode.NewLuminanceSourceFromImage(img).Crop(5, 3, 10, 15)
	if !src.IsRotateSupported() {
		t.Fatalf("IsRotateSupported must be true")
	}
	rotated, e := src.RotateCounterClockwise()
	if e != nil {
		t.Fatalf("RotateCounterClockwise returns error, %v", e)
	}
	if w, h := rotated.GetWidth(), rotated.GetHeight(); w != 15 || h != 10 {
		t.Fatalf("roated size = %v,%v, expect 15,10", w, h)
	}
	matrix := rotated.GetMatrix()
	for y := 0; y < 10; y++ {
		for x := 0; x < 15; x++ {
			oldx := 5 + 10 - 1 - y
			oldy := 3 + x
			expect := rgb2lumina(xy2rgb(oldx, oldy, 20, 20))
			lumina := matrix[y*15+x]
			if lumina != expect {
				t.Fatalf("matrix[%v,%v] = %v, expect %v", x, y, lumina, expect)
			}
		}
	}
}

func TestGoImageLuminanceSource_RotateCounterClockwise45(t *testing.T) {
	img := newTestImage(10, 10)
	src := decode.NewLuminanceSourceFromImage(img)
	_, e := src.RotateCounterClockwise45()
	if e == nil {
		t.Fatalf("RotateCounterClockwise45 must be error")
	}
}

func TestFullPipeline(t *testing.T) {
	ctx := context.Background()
	encodeEP := middleware.Validate()(middleware.Recover()(encode.MakeEndpoint(encode.NewEncoder())))
	decodeEP := middleware.Validate()(middleware.Recover()(decode.MakeEndpoint(decode.NewDecoder())))

	var pngBuf bytes.Buffer
	err := encode.EncodePNG(ctx, encodeEP, &pngBuf, encode.EncodeRequest{
		Content: "pipeline-qr",
		Format:  model.FormatQRCode,
		Width:   200,
		Height:  200,
	})
	if err != nil {
		t.Fatalf("EncodePNG: %v", err)
	}

	resp, err := decode.Decode(ctx, decodeEP, pngBuf.Bytes(), decode.DecodeRequest{})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if resp.Err != nil {
		t.Fatalf("decode response error: %v", resp.Err)
	}
	if len(resp.Results) != 1 || resp.Results[0].Text != "pipeline-qr" || resp.Results[0].Format != "QR_CODE" {
		t.Fatalf("results = %+v", resp.Results)
	}
}

func TestPipelineValidation(t *testing.T) {
	ctx := context.Background()
	encodeEP := middleware.Validate()(encode.MakeEndpoint(encode.NewEncoder()))
	err := encode.EncodePNG(ctx, encodeEP, &bytes.Buffer{}, encode.EncodeRequest{
		Content: "",
		Format:  model.FormatQRCode,
	})
	got := model.FailureOf(err)
	if got == nil || got.Code != model.FailureInvalid {
		t.Fatalf("failure = %+v", got)
	}

	decodeEP := middleware.Validate()(decode.MakeEndpoint(decode.NewDecoder()))
	_, err = decodeEP(ctx, decode.DecodeRequest{})
	got = model.FailureOf(err)
	if got == nil || got.Code != model.FailureInvalid {
		t.Fatalf("failure = %+v", got)
	}
}

func sampleQRImage(b *testing.B) image.Image {
	b.Helper()
	f, err := os.Open("../../symbology/qr/testdata/1.png")
	if err != nil {
		b.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		b.Fatal(err)
	}
	return img
}

func BenchmarkCachingImpact(b *testing.B) {
	img := sampleQRImage(b)

	bmp, err := decode.NewBinaryBitmapFromImage(img)
	if err != nil {
		b.Fatal(err)
	}
	if _, err := decode.NewDecoder().Decode(context.Background(), bmp, nil); err != nil {
		b.Fatal(err)
	}

	b.Run("WithoutCaching", func(b *testing.B) {
		decoder := decode.NewDecoder()
		for i := 0; i < b.N; i++ {
			bmp, _ := decode.NewBinaryBitmapFromImage(img)
			_, _ = decoder.Decode(context.Background(), bmp, nil)
		}
	})

	b.Run("WithCaching", func(b *testing.B) {
		bmp, _ := decode.NewBinaryBitmapFromImage(img)
		decoder := decode.NewDecoder()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = decoder.Decode(context.Background(), bmp, nil)
		}
	})
}

func TestWithFormatsIsHonouredForUPCEAN(t *testing.T) {
	ctx := context.Background()
	enc := encode.NewEncoder()
	mustEncode := func(content string, format model.BarcodeFormat) *model.BinaryBitmap {
		t.Helper()
		m, err := enc.Encode(ctx, encode.EncodeParams{Content: content, Format: format, Width: 0, Height: 60})
		if err != nil {
			t.Fatalf("Encode(%v): %v", format, err)
		}
		return bitmapFromMatrix(m)
	}
	upca := mustEncode("12345678901", model.FormatUPCA)
	ean8 := mustEncode("1234567", model.FormatEAN8)

	result, err := decode.NewDecoder(decode.WithFormats(model.FormatUPCA)).Decode(ctx, upca, nil)
	if err != nil {
		t.Fatalf("Decode UPC-A with WithFormats(UPCA): %v", err)
	}
	if result.GetBarcodeFormat() != model.FormatUPCA || result.GetText() != "123456789012" {
		t.Fatalf("got %v %q, want UPC-A 123456789012", result.GetBarcodeFormat(), result.GetText())
	}

	if _, err := decode.NewDecoder(decode.WithFormats(model.FormatEAN13)).Decode(ctx, ean8, nil); err == nil {
		t.Fatalf("EAN-8 image must not decode under WithFormats(EAN13)")
	}

	result, err = decode.NewDecoder().Decode(ctx, upca, nil)
	if err != nil {
		t.Fatalf("Decode UPC-A with defaults: %v", err)
	}
	if result.GetBarcodeFormat() != model.FormatEAN13 || result.GetText() != "0123456789012" {
		t.Fatalf("defaults: got %v %q, want EAN-13 0123456789012", result.GetBarcodeFormat(), result.GetText())
	}

	viaDecoder := decode.MakeEndpoint(decode.NewDecoder(decode.WithFormats(model.FormatUPCA)))
	resp, err := viaDecoder(ctx, decode.DecodeRequest{Image: upca})
	if err != nil {
		t.Fatalf("decoder endpoint: %v", err)
	}
	viaFormats := decode.MakeEndpoint(decode.NewDecoder())
	resp2, err := viaFormats(ctx, decode.DecodeRequest{Image: upca, Formats: []model.BarcodeFormat{model.FormatUPCA}})
	if err != nil {
		t.Fatalf("formats endpoint: %v", err)
	}
	a, b := resp.(decode.DecodeResponse), resp2.(decode.DecodeResponse)
	if a.Err != nil || b.Err != nil {
		t.Fatalf("endpoint errors: %v / %v", a.Err, b.Err)
	}
	if a.Results[0].Format != model.FormatUPCA.String() || b.Results[0].Format != model.FormatUPCA.String() {
		t.Fatalf("decoder and endpoint disagree: %q vs %q", a.Results[0].Format, b.Results[0].Format)
	}
}

func TestHintsAcceptBarcodeFormatsType(t *testing.T) {
	ctx := context.Background()
	m, err := encode.NewEncoder().Encode(ctx, encode.EncodeParams{Content: "typed hints", Format: model.FormatQRCode})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	bmp := bitmapFromMatrix(m)
	dec := decode.NewDecoder()
	for _, hints := range []model.DecodeHints{
		{model.DecodeHintPossibleFormats: model.BarcodeFormats{model.FormatQRCode}},
		{model.DecodeHintPossibleFormats: []model.BarcodeFormat{model.FormatQRCode}},
	} {
		if _, err := dec.Decode(ctx, bmp, hints); err != nil {
			t.Fatalf("QR hint %T: %v", hints[model.DecodeHintPossibleFormats], err)
		}
	}
	for _, hints := range []model.DecodeHints{
		{model.DecodeHintPossibleFormats: model.BarcodeFormats{model.FormatCode128}},
		{model.DecodeHintPossibleFormats: []model.BarcodeFormat{model.FormatCode128}},
	} {
		if _, err := dec.Decode(ctx, bmp, hints); err == nil {
			t.Fatalf("Code128 hint %T must exclude QR", hints[model.DecodeHintPossibleFormats])
		}
	}
}

func TestEndpointNilResultIsInternalFailure(t *testing.T) {
	resp, err := decode.MakeEndpoint(&fakeDecoder{})(context.Background(), decode.DecodeRequest{Image: blankBitmap(t)})
	if err != nil {
		t.Fatalf("endpoint error: %v", err)
	}
	if got := model.FailureOf(resp.(decode.DecodeResponse).Err); got == nil || got.Code != model.FailureInternal {
		t.Fatalf("failure = %+v, want Internal", got)
	}
	resp, err = decode.MakeMultipleEndpoint(&fakeMultipleDecoder{results: []*model.Result{nil}})(context.Background(), decode.DecodeRequest{Image: blankBitmap(t)})
	if err != nil {
		t.Fatalf("multiple endpoint error: %v", err)
	}
	if got := model.FailureOf(resp.(decode.DecodeResponse).Err); got == nil || got.Code != model.FailureInternal {
		t.Fatalf("failure = %+v, want Internal", got)
	}
}

func TestDecodeMultipleAggregatesAcrossFormats(t *testing.T) {
	r := decode.NewRegistry()
	r.RegisterDecoder(model.FormatQRCode, (&fakeDecoder{result: model.NewResult("a", nil, nil, model.FormatQRCode)}).Decode)
	r.RegisterDecoder(model.FormatCode128, (&fakeDecoder{result: model.NewResult("b", nil, nil, model.FormatCode128)}).Decode)
	results, err := decode.NewMultipleDecoder(decode.WithRegistry(r)).DecodeMultiple(context.Background(), blankBitmap(t), nil)
	if err != nil {
		t.Fatalf("DecodeMultiple: %v", err)
	}
	if len(results) != 2 || results[0].GetText() != "a" || results[1].GetText() != "b" {
		t.Fatalf("results = %v", results)
	}
}

func TestDecodeReturnsStrongestError(t *testing.T) {
	r := decode.NewRegistry()
	r.RegisterDecoder(model.FormatQRCode, (&fakeDecoder{err: model.NewChecksumException("checksum")}).Decode)
	r.RegisterDecoder(model.FormatRSS14, (&fakeDecoder{err: model.NewNotFoundException("not found")}).Decode)
	_, err := decode.NewDecoder(decode.WithRegistry(r)).Decode(context.Background(), blankBitmap(t), nil)
	if _, ok := err.(model.ChecksumException); !ok {
		t.Fatalf("err = %T %v, want ChecksumException", err, err)
	}
}

func TestConcurrentDecodeSharedBitmap(t *testing.T) {
	ctx := context.Background()
	m, err := encode.NewEncoder().Encode(ctx, encode.EncodeParams{Content: "shared", Format: model.FormatQRCode})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	bmp := bitmapFromMatrix(m)
	dec := decode.NewDecoder()
	const goroutines, iterations = 16, 10
	errs := make(chan error, goroutines*iterations)
	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				if _, err := dec.Decode(ctx, bmp, nil); err != nil {
					errs <- err
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent Decode: %v", err)
	}
}

func TestJPEGRoundTrip(t *testing.T) {
	ctx := context.Background()
	ep := encode.MakeEndpoint(encode.NewEncoder())
	var buf bytes.Buffer
	err := encode.EncodeJPEG(ctx, ep, &buf, encode.EncodeRequest{Content: "jpeg round trip", Format: model.FormatQRCode, Width: 200, Height: 200}, 90)
	if err != nil {
		t.Fatalf("EncodeJPEG: %v", err)
	}
	bmp, err := decode.DecodeBytes(buf.Bytes())
	if err != nil {
		t.Fatalf("DecodeBytes: %v", err)
	}
	result, err := decode.NewDecoder().Decode(ctx, bmp, nil)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if result.GetText() != "jpeg round trip" {
		t.Fatalf("text = %q", result.GetText())
	}
}
