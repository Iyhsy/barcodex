package decode

import (
	"bytes"
	"context"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"

	errors "golang.org/x/xerrors"

	"github.com/Iyhsy/barcodex/model"
)

func Decode(ctx context.Context, ep Endpoint, data []byte, req DecodeRequest) (DecodeResponse, error) {
	bmp, err := DecodeBytes(data)
	if err != nil {
		return DecodeResponse{}, err
	}
	req.Image = bmp
	response, err := ep(ctx, req)
	if err != nil {
		return DecodeResponse{}, err
	}
	out, ok := response.(DecodeResponse)
	if !ok {
		return DecodeResponse{}, model.NewFailure(model.FailureInternal, "decode: unexpected response type")
	}
	return out, nil
}

func DecodeBytes(data []byte) (*model.BinaryBitmap, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		// Undecodable bytes are bad input, not an internal fault.
		return nil, model.NewFailure(model.FailureInvalid, "decode: invalid image: "+err.Error())
	}
	return NewBinaryBitmapFromImage(img)
}

func DecodeFile(path string) (*model.BinaryBitmap, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return DecodeBytes(data)
}

func NewBinaryBitmapFromImage(img image.Image) (*model.BinaryBitmap, error) {
	src := NewLuminanceSourceFromImage(img)
	return model.NewBinaryBitmap(model.NewHybridBinarizer(src))
}

type GoImageLuminanceSource struct {
	*model.RGBLuminanceSource
}

func NewLuminanceSourceFromImage(img image.Image) model.LuminanceSource {
	rect := img.Bounds()
	width := rect.Max.X - rect.Min.X
	height := rect.Max.Y - rect.Min.Y

	luminance := make([]byte, width*height)
	index := 0

	switch img := img.(type) {
	case *image.Gray:
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				y := img.GrayAt(x, y).Y
				luminance[index] = y
				index++
			}
		}
	case *image.YCbCr:
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			start := img.YOffset(rect.Min.X, y)
			copy(luminance[index:index+width], img.Y[start:start+width])
			index += width
		}
	case *image.RGBA:
		// Pix holds alpha-premultiplied RGBA and color.RGBA.RGBA() is a plain
		// 257x widen, so the generic (lum16 + 0xffff - a16)*255/0xffff collapses
		// exactly to (R + 2G + B)/4 + 255 - A for every possible 32-bit input.
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			row := img.Pix[img.PixOffset(rect.Min.X, y):]
			for x := 0; x < width; x++ {
				p := row[4*x : 4*x+4 : 4*x+4]
				luminance[index] = byte((uint32(p[0])+2*uint32(p[1])+uint32(p[2]))/4 + 255 - uint32(p[3]))
				index++
			}
		}
	case *image.NRGBA:
		// Non-premultiplied: replicate color.NRGBA.RGBA() (r = R*0x101*A/0xff,
		// ...) and the generic luminance formula in 32-bit so the result is
		// byte-exact with the At()-based path.
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			row := img.Pix[img.PixOffset(rect.Min.X, y):]
			for x := 0; x < width; x++ {
				p := row[4*x : 4*x+4 : 4*x+4]
				a := uint32(p[3])
				r := uint32(p[0]) * 0x101 * a / 0xff
				g := uint32(p[1]) * 0x101 * a / 0xff
				b := uint32(p[2]) * 0x101 * a / 0xff
				lum := (r + 2*g + b) / 4
				luminance[index] = byte((lum + 0xffff - a*0x101) * 255 / 0xffff)
				index++
			}
		}
	case image.RGBA64Image:
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				r, g, b, a := img.RGBA64At(x, y).RGBA()
				lum := (r + 2*g + b) / 4
				luminance[index] = byte((lum + (0xffff - a)) * 255 / 0xffff)
				index++
			}
		}
	default:
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				r, g, b, a := img.At(x, y).RGBA()
				lum := (r + 2*g + b) / 4
				luminance[index] = byte((lum + (0xffff - a)) * 255 / 0xffff)
				index++
			}
		}
	}

	return &GoImageLuminanceSource{model.NewRGBLuminanceSourceFromLuminance(width, height, luminance)}
}

func (this *GoImageLuminanceSource) Crop(left, top, width, height int) (model.LuminanceSource, error) {
	cropped, e := this.RGBLuminanceSource.Crop(left, top, width, height)
	if e != nil {
		return nil, e
	}
	return &GoImageLuminanceSource{cropped.(*model.RGBLuminanceSource)}, nil
}

func (this *GoImageLuminanceSource) Invert() model.LuminanceSource {
	return model.LuminanceSourceInvert(this)
}

func (this *GoImageLuminanceSource) IsRotateSupported() bool {
	return true
}

func (this *GoImageLuminanceSource) RotateCounterClockwise() (model.LuminanceSource, error) {
	width := this.GetWidth()
	height := this.GetHeight()
	matrix := this.GetMatrix()
	newLuminas := make([]byte, width*height)

	for j := 0; j < width; j++ {
		for i := 0; i < height; i++ {
			newLuminas[j*height+i] = matrix[i*width+(width-1-j)]
		}
	}
	return &GoImageLuminanceSource{model.NewRGBLuminanceSourceFromLuminance(height, width, newLuminas)}, nil
}

func (this *GoImageLuminanceSource) RotateCounterClockwise45() (model.LuminanceSource, error) {
	return nil, errors.New("RotateCounterClockwise45 is not implemented")
}
