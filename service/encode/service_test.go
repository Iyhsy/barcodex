package encode_test

import (
	"bytes"
	"context"
	"errors"
	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/service/encode"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"reflect"
	"testing"
)

func TestDefaultRegistry(t *testing.T) {
	r := encode.DefaultRegistry()
	encoders := []model.BarcodeFormat{
		model.FormatQRCode, model.FormatDataMatrix,
		model.FormatEAN13, model.FormatEAN8, model.FormatUPCA, model.FormatUPCE,
		model.FormatCodabar, model.FormatCode39, model.FormatCode93, model.FormatCode128, model.FormatITF,
	}
	for _, f := range encoders {
		if !r.HasEncoder(f) {
			t.Fatalf("missing encoder for %v", f)
		}
	}
	if r.HasEncoder(model.FormatAztec) {
		t.Fatalf("unexpected encoder for Aztec")
	}
	if r.HasEncoder(model.FormatPDF417) {
		t.Fatalf("unexpected encoder for PDF417")
	}
}

func TestUnknownFormatEncode(t *testing.T) {
	_, err := encode.NewEncoder().Encode(context.Background(), encode.EncodeParams{
		Content: "x", Format: model.FormatPDF417, Width: 10, Height: 10,
	})
	if _, ok := err.(model.WriterException); !ok {
		t.Fatalf("err = %v, want WriterException", err)
	}
}

func TestContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := encode.NewEncoder().Encode(ctx, encode.EncodeParams{
		Content: "x", Format: model.FormatQRCode, Width: 10, Height: 10,
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Encode err = %v, want context.Canceled", err)
	}
}

func TestCustomRegistry(t *testing.T) {
	r := encode.NewRegistry()
	matrix, err := model.NewBitMatrix(4, 4)
	if err != nil {
		t.Fatalf("NewBitMatrix: %v", err)
	}
	var got encode.EncodeParams
	r.RegisterEncoder(model.FormatPDF417, func(ctx context.Context, params encode.EncodeParams) (*model.BitMatrix, error) {
		got = params
		return matrix, nil
	})
	enc := encode.NewEncoder(encode.WithRegistry(r))
	hints := model.EncodeHints{model.EncodeHintMargin: 2}
	out, err := enc.Encode(context.Background(), encode.EncodeParams{
		Content: "pdf417",
		Format:  model.FormatPDF417,
		Width:   20,
		Height:  10,
		Hints:   hints,
	})
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if out != matrix {
		t.Fatalf("matrix mismatch")
	}
	if got.Content != "pdf417" || got.Format != model.FormatPDF417 || got.Width != 20 || got.Height != 10 {
		t.Fatalf("params = %+v", got)
	}
	if got.Hints[model.EncodeHintMargin] != 2 {
		t.Fatalf("hints = %v", got.Hints)
	}
}

type fakeEncoder struct {
	params encode.EncodeParams
	matrix *model.BitMatrix
	err    error
	calls  int
}

func (f *fakeEncoder) Encode(ctx context.Context, params encode.EncodeParams) (*model.BitMatrix, error) {
	f.calls++
	f.params = params
	return f.matrix, f.err
}

func TestEndpoint(t *testing.T) {
	matrix, err := model.NewBitMatrix(10, 10)
	if err != nil {
		t.Fatalf("NewBitMatrix: %v", err)
	}
	fake := &fakeEncoder{matrix: matrix}
	ep := encode.MakeEndpoint(fake)
	hints := model.EncodeHints{model.EncodeHintMargin: 4}
	resp, err := ep(context.Background(), encode.EncodeRequest{
		Content: "hello",
		Format:  model.FormatQRCode,
		Width:   10,
		Height:  10,
		Hints:   hints,
	})
	if err != nil {
		t.Fatalf("endpoint error: %v", err)
	}
	out := resp.(encode.EncodeResponse)
	if out.Err != nil || out.Matrix != matrix {
		t.Fatalf("response = %+v", out)
	}
	if fake.params.Content != "hello" || fake.params.Format != model.FormatQRCode ||
		fake.params.Width != 10 || fake.params.Height != 10 || fake.params.Hints[model.EncodeHintMargin] != 4 {
		t.Fatalf("params = %+v", fake.params)
	}
}

func TestEndpointServiceError(t *testing.T) {
	fake := &fakeEncoder{err: model.NewWriterException("bad")}
	ep := encode.MakeEndpoint(fake)
	resp, err := ep(context.Background(), encode.EncodeRequest{Content: "x", Format: model.FormatQRCode})
	if err != nil {
		t.Fatalf("endpoint error: %v", err)
	}
	out := resp.(encode.EncodeResponse)
	if out.Err == nil {
		t.Fatalf("expected response error")
	}
	if got := model.FailureOf(out.Err); got == nil || got.Code != model.FailureWriter {
		t.Fatalf("failure = %+v", got)
	}
}

func TestEndpointBadRequest(t *testing.T) {
	ep := encode.MakeEndpoint(&fakeEncoder{})
	_, err := ep(context.Background(), "wrong")
	if got := model.FailureOf(err); got == nil || got.Code != model.FailureInvalid {
		t.Fatalf("failure = %+v", got)
	}
}

var _ encode.Encoder = (*fakeEncoder)(nil)

func TestEncodePNGTransport(t *testing.T) {
	var buf bytes.Buffer
	err := encode.EncodePNG(context.Background(), encode.MakeEndpoint(encode.NewEncoder()), &buf, encode.EncodeRequest{
		Content: "png-qr",
		Format:  model.FormatQRCode,
		Width:   120,
		Height:  120,
	})
	if err != nil {
		t.Fatalf("EncodePNG: %v", err)
	}
	img, err := png.Decode(&buf)
	if err != nil {
		t.Fatalf("png.Decode: %v", err)
	}
	if b := img.Bounds(); b.Dx() != 120 || b.Dy() != 120 {
		t.Fatalf("bounds = %v", b)
	}
}

func TestEncodeJPEGTransport(t *testing.T) {
	var buf bytes.Buffer
	err := encode.EncodeJPEG(context.Background(), encode.MakeEndpoint(encode.NewEncoder()), &buf, encode.EncodeRequest{
		Content: "jpeg-qr",
		Format:  model.FormatQRCode,
		Width:   120,
		Height:  120,
	}, 80)
	if err != nil {
		t.Fatalf("EncodeJPEG: %v", err)
	}
	img, _, err := image.Decode(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("image.Decode: %v", err)
	}
	if b := img.Bounds(); b.Dx() != 120 || b.Dy() != 120 {
		t.Fatalf("bounds = %v", b)
	}
}

func TestEncodeTransportServiceError(t *testing.T) {
	err := encode.EncodePNG(context.Background(), encode.MakeEndpoint(encode.NewEncoder()), &bytes.Buffer{}, encode.EncodeRequest{
		Content: "unknown-format",
		Format:  model.FormatPDF417,
		Width:   50,
		Height:  50,
	})
	got := model.FailureOf(err)
	if got == nil || got.Code != model.FailureWriter {
		t.Fatalf("failure = %+v", got)
	}
}

func TestEncodeTransportEndpointError(t *testing.T) {
	bad := func(ctx context.Context, request any) (any, error) {
		return "unexpected", nil
	}
	err := encode.EncodePNG(context.Background(), bad, &bytes.Buffer{}, encode.EncodeRequest{
		Content: "x",
		Format:  model.FormatQRCode,
		Width:   20,
		Height:  20,
	})
	got := model.FailureOf(err)
	if got == nil || got.Code != model.FailureInternal {
		t.Fatalf("failure = %+v", got)
	}
}

func TestMatrixImage_ColorModel(t *testing.T) {
	m, _ := model.NewBitMatrix(10, 10)
	img := encode.ToImage(m)
	c := img.ColorModel()
	if c != color.GrayModel {
		t.Fatalf("ColorModel = %v, wants %v", c, color.GrayModel)
	}
}

func TestMatrixImage_Bounds(t *testing.T) {
	m, _ := model.NewBitMatrix(10, 20)
	img := encode.ToImage(m)
	rect := img.Bounds()
	expect := image.Rect(0, 0, 10, 20)
	if !reflect.DeepEqual(rect, expect) {
		t.Fatalf("Bounds = %v, wants %v", rect, expect)
	}
}

func TestMatrixImage_At(t *testing.T) {
	str := "" +
		"# # #\n" +
		" # # \n" +
		"# # #\n"
	m, _ := model.ParseStringToBitMatrix(str, "#", " ")
	img := encode.ToImage(m)
	for j := 0; j < 3; j++ {
		for i := 0; i < 5; i++ {
			c := uint32(0)
			if !m.Get(i, j) {
				c = 0xffff
			}
			r, g, b, a := img.At(i, j).RGBA()
			if r != c || g != c || b != c || a != 0xffff {
				t.Fatalf(
					"At(%v,%v) = RGBA(%v,%v,%v,%v), wants (%v,%v,%v,%v)",
					i, j, r, g, b, a, c, c, c, 0xffff)
			}
		}
	}
}

func TestWritePNG(t *testing.T) {
	m, err := model.ParseStringToBitMatrix("# #\n # \n", "#", " ")
	if err != nil {
		t.Fatalf("ParseStringToBitMatrix: %v", err)
	}
	var buf bytes.Buffer
	if err := encode.WritePNG(&buf, m); err != nil {
		t.Fatalf("WritePNG: %v", err)
	}
	img, err := png.Decode(&buf)
	if err != nil {
		t.Fatalf("png.Decode: %v", err)
	}
	if b := img.Bounds(); b.Dx() != 3 || b.Dy() != 2 {
		t.Fatalf("bounds = %v", b)
	}
	black := color.GrayModel.Convert(img.At(0, 0)).(color.Gray)
	white := color.GrayModel.Convert(img.At(1, 0)).(color.Gray)
	if black.Y != 0 || white.Y != 255 {
		t.Fatalf("pixels black=%v white=%v", black, white)
	}
}

func TestWritePNGNilMatrix(t *testing.T) {
	var buf bytes.Buffer
	if err := encode.WritePNG(&buf, nil); err == nil {
		t.Fatalf("WritePNG(nil) must fail")
	}
}

func TestWriteJPEG(t *testing.T) {
	m, err := model.NewBitMatrix(16, 16)
	if err != nil {
		t.Fatalf("NewBitMatrix: %v", err)
	}
	var buf bytes.Buffer
	if err := encode.WriteJPEG(&buf, m, 80); err != nil {
		t.Fatalf("WriteJPEG: %v", err)
	}
	img, _, err := image.Decode(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("image.Decode: %v", err)
	}
	if b := img.Bounds(); b.Dx() != 16 || b.Dy() != 16 {
		t.Fatalf("bounds = %v", b)
	}
}

func TestWriteJPEGDefaultQuality(t *testing.T) {
	m, err := model.NewBitMatrix(8, 8)
	if err != nil {
		t.Fatalf("NewBitMatrix: %v", err)
	}
	var buf bytes.Buffer
	if err := encode.WriteJPEG(&buf, m, 0); err != nil {
		t.Fatalf("WriteJPEG: %v", err)
	}
}

func TestToImageNil(t *testing.T) {
	if img := encode.ToImage(nil); img != nil {
		t.Fatalf("ToImage(nil) = %v", img)
	}
}
