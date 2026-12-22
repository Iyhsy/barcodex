package encode

import (
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"

	"github.com/Iyhsy/barcodex/model"
)

func EncodePNG(ctx context.Context, ep Endpoint, w io.Writer, req EncodeRequest) error {
	matrix, err := encodeMatrix(ctx, ep, req)
	if err != nil {
		return err
	}
	return WritePNG(w, matrix)
}

func EncodeJPEG(ctx context.Context, ep Endpoint, w io.Writer, req EncodeRequest, quality int) error {
	matrix, err := encodeMatrix(ctx, ep, req)
	if err != nil {
		return err
	}
	return WriteJPEG(w, matrix, quality)
}

func encodeMatrix(ctx context.Context, ep Endpoint, req EncodeRequest) (*model.BitMatrix, error) {
	response, err := ep(ctx, req)
	if err != nil {
		return nil, err
	}
	out, ok := response.(EncodeResponse)
	if !ok {
		return nil, model.NewFailure(model.FailureInternal, "encode: unexpected response type")
	}
	if out.Err != nil {
		return nil, out.Err
	}
	return out.Matrix, nil
}

type MatrixImage struct {
	*model.BitMatrix
}

func ToImage(m *model.BitMatrix) image.Image {
	if m == nil {
		return nil
	}
	return MatrixImage{m}
}

func (img MatrixImage) ColorModel() color.Model {
	return color.GrayModel
}

func (img MatrixImage) Bounds() image.Rectangle {
	return image.Rect(0, 0, img.GetWidth(), img.GetHeight())
}

func (img MatrixImage) At(x, y int) color.Color {
	c := color.Gray{0}
	if !img.Get(x, y) {
		c.Y = 255
	}
	return c
}

func WritePNG(w io.Writer, m *model.BitMatrix) error {
	if m == nil {
		return errors.New("encode: nil matrix")
	}
	return png.Encode(w, ToImage(m))
}

func WriteJPEG(w io.Writer, m *model.BitMatrix, quality int) error {
	if m == nil {
		return errors.New("encode: nil matrix")
	}
	if quality <= 0 {
		quality = 75
	}
	return jpeg.Encode(w, ToImage(m), &jpeg.Options{Quality: quality})
}
