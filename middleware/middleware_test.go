package middleware_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/Iyhsy/barcodex/middleware"
	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/service/decode"
	"github.com/Iyhsy/barcodex/service/encode"
)

func testBitmap(t *testing.T) *model.BinaryBitmap {
	t.Helper()
	src := model.NewRGBLuminanceSource(4, 4, make([]int, 16))
	bmp, err := model.NewBinaryBitmap(model.NewGlobalHistgramBinarizer(src))
	if err != nil {
		t.Fatalf("NewBinaryBitmap: %v", err)
	}
	return bmp
}

func passthrough(calls *int) middleware.Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		*calls++
		return "ok", nil
	}
}

func TestValidateAcceptsValidRequests(t *testing.T) {
	cases := []any{
		decode.DecodeRequest{Image: testBitmap(t), Formats: []model.BarcodeFormat{model.FormatQRCode}},
		decode.DecodeRequest{
			Image: testBitmap(t),
			Hints: model.DecodeHints{model.DecodeHintPossibleFormats: []model.BarcodeFormat{model.FormatCode128}},
		},
		encode.EncodeRequest{Content: "hello", Format: model.FormatQRCode, Width: 10, Height: 10},
	}
	for _, req := range cases {
		calls := 0
		ep := middleware.Validate()(passthrough(&calls))
		resp, err := ep(context.Background(), req)
		if err != nil || resp != "ok" || calls != 1 {
			t.Fatalf("req %T: resp=%v err=%v calls=%d", req, resp, err, calls)
		}
	}
}

func TestValidateRejectsInvalidRequests(t *testing.T) {
	cases := []struct {
		name string
		req  any
	}{
		{"nil image", decode.DecodeRequest{}},
		{"unknown request format", decode.DecodeRequest{
			Image:   testBitmap(t),
			Formats: []model.BarcodeFormat{model.BarcodeFormat(999)},
		}},
		{"unknown hints format", decode.DecodeRequest{
			Image: testBitmap(t),
			Hints: model.DecodeHints{model.DecodeHintPossibleFormats: []model.BarcodeFormat{model.BarcodeFormat(999)}},
		}},
		{"empty content", encode.EncodeRequest{Format: model.FormatQRCode, Width: 10, Height: 10}},
		{"negative width", encode.EncodeRequest{Content: "x", Format: model.FormatQRCode, Width: -1, Height: 10}},
		{"negative height", encode.EncodeRequest{Content: "x", Format: model.FormatQRCode, Width: 10, Height: -1}},
		{"unknown encode format", encode.EncodeRequest{
			Content: "x", Format: model.BarcodeFormat(999), Width: 10, Height: 10,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			ep := middleware.Validate()(passthrough(&calls))
			resp, err := ep(context.Background(), tc.req)
			if resp != nil || err == nil {
				t.Fatalf("resp=%v err=%v", resp, err)
			}
			got := model.FailureOf(err)
			if got == nil || got.Code != model.FailureInvalid {
				t.Fatalf("failure = %+v", got)
			}
			if calls != 0 {
				t.Fatalf("next called %d times", calls)
			}
		})
	}
}

func TestValidatePassesUnknownRequestType(t *testing.T) {
	calls := 0
	ep := middleware.Validate()(passthrough(&calls))
	if _, err := ep(context.Background(), "raw"); err != nil || calls != 1 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}

func TestRecover(t *testing.T) {
	inner := func(ctx context.Context, request any) (any, error) {
		panic("boom")
	}
	ep := middleware.Recover()(inner)
	resp, err := ep(context.Background(), nil)
	if resp != nil || err == nil {
		t.Fatalf("resp=%v err=%v", resp, err)
	}
	got := model.FailureOf(err)
	if got == nil || got.Code != model.FailureInternal {
		t.Fatalf("failure = %+v", got)
	}

	calls := 0
	ep = middleware.Recover()(passthrough(&calls))
	resp, err = ep(context.Background(), nil)
	if err != nil || resp != "ok" || calls != 1 {
		t.Fatalf("resp=%v err=%v calls=%d", resp, err, calls)
	}
}

func TestLogging(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	calls := 0
	ep := middleware.Logging(logger)(passthrough(&calls))
	resp, err := ep(context.Background(), decode.DecodeRequest{})
	if err != nil || resp != "ok" || calls != 1 {
		t.Fatalf("resp=%v err=%v calls=%d", resp, err, calls)
	}
	out := buf.String()
	if !strings.Contains(out, "endpoint call") || !strings.Contains(out, "DecodeRequest") {
		t.Fatalf("log = %q", out)
	}
}

func validate(t *testing.T, request any) error {
	t.Helper()
	ep := middleware.Validate()(func(context.Context, any) (any, error) { return nil, nil })
	_, err := ep(context.Background(), request)
	return err
}

func TestValidateAcceptsPointerRequests(t *testing.T) {
	if err := validate(t, &decode.DecodeRequest{Image: testBitmap(t)}); err != nil {
		t.Fatalf("pointer DecodeRequest: %v", err)
	}
	if err := validate(t, &encode.EncodeRequest{Content: "x", Format: model.FormatQRCode}); err != nil {
		t.Fatalf("pointer EncodeRequest: %v", err)
	}
	if got := model.FailureOf(validate(t, (*decode.DecodeRequest)(nil))); got == nil || got.Code != model.FailureInvalid {
		t.Fatalf("nil pointer: %+v", got)
	}
}

func TestValidateRejectsUnencodableFormat(t *testing.T) {
	if got := model.FailureOf(validate(t, encode.EncodeRequest{Content: "x", Format: model.FormatAztec})); got == nil || got.Code != model.FailureInvalid {
		t.Fatalf("Aztec: %+v, want Invalid", got)
	}
	if err := validate(t, encode.EncodeRequest{Content: "x", Format: model.FormatCode128}); err != nil {
		t.Fatalf("Code128 must be encodable: %v", err)
	}
}

func TestValidateHonoursTypedPossibleFormatsHint(t *testing.T) {
	req := decode.DecodeRequest{Image: testBitmap(t), Hints: model.DecodeHints{
		model.DecodeHintPossibleFormats: model.BarcodeFormats{model.BarcodeFormat(999)},
	}}
	if got := model.FailureOf(validate(t, req)); got == nil || got.Code != model.FailureInvalid {
		t.Fatalf("typed hint: %+v, want Invalid", got)
	}
}
