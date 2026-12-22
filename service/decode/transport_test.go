package decode_test

import (
	"bytes"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/service/decode"
)

// genericLuminance is the At()-based formula of NewLuminanceSourceFromImage's
// default case; every fast path must reproduce it byte for byte.
func genericLuminance(img image.Image) []byte {
	rect := img.Bounds()
	width := rect.Max.X - rect.Min.X
	height := rect.Max.Y - rect.Min.Y
	out := make([]byte, 0, width*height)
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			lum := (r + 2*g + b) / 4
			out = append(out, byte((lum+(0xffff-a))*255/0xffff))
		}
	}
	return out
}

// Non-zero origin and an odd width so the fast paths exercise PixOffset/stride
// handling rather than a trivial 4*width == Stride layout.
var fastPathRect = image.Rect(2, 1, 2+13, 1+7)

// pattern returns a straight-alpha pixel with varying RGB and alpha so that
// premultiplication (RGBA) and the alpha scaling (NRGBA) actually matter.
func pattern(x, y int) color.NRGBA {
	r := uint8((37*x + 11*y + 200) % 256)
	g := uint8((91*x + 53*y + 7) % 256)
	b := uint8((13*x + 149*y + 40) % 256)
	a := []uint8{255, 0, 1, 127, 200, 255, 33}[(x+3*y)%7]
	return color.NRGBA{r, g, b, a}
}

func patternGray(x, y int) uint8 {
	c := color.GrayModel.Convert(pattern(x, y)).(color.Gray)
	return c.Y
}

func newPatternNRGBA() *image.NRGBA {
	img := image.NewNRGBA(fastPathRect)
	for y := fastPathRect.Min.Y; y < fastPathRect.Max.Y; y++ {
		for x := fastPathRect.Min.X; x < fastPathRect.Max.X; x++ {
			img.SetNRGBA(x, y, pattern(x, y))
		}
	}
	return img
}

func newPatternRGBA() *image.RGBA {
	img := image.NewRGBA(fastPathRect)
	for y := fastPathRect.Min.Y; y < fastPathRect.Max.Y; y++ {
		for x := fastPathRect.Min.X; x < fastPathRect.Max.X; x++ {
			img.Set(x, y, color.RGBAModel.Convert(pattern(x, y)))
		}
	}
	return img
}

func newPatternGray() *image.Gray {
	img := image.NewGray(fastPathRect)
	for y := fastPathRect.Min.Y; y < fastPathRect.Max.Y; y++ {
		for x := fastPathRect.Min.X; x < fastPathRect.Max.X; x++ {
			img.SetGray(x, y, color.Gray{patternGray(x, y)})
		}
	}
	return img
}

func newPatternPaletted() *image.Paletted {
	img := image.NewPaletted(fastPathRect, color.Palette{
		color.RGBA{0, 0, 0, 0},
		color.RGBA{255, 255, 255, 255},
		color.RGBA{200, 10, 30, 128},
		color.RGBA{10, 200, 30, 255},
	})
	for y := fastPathRect.Min.Y; y < fastPathRect.Max.Y; y++ {
		for x := fastPathRect.Min.X; x < fastPathRect.Max.X; x++ {
			img.SetColorIndex(x, y, uint8((x+y)%4))
		}
	}
	return img
}

// newYCbCrNeutral builds a 4:4:4 YCbCr image whose chroma planes are neutral
// (128), which is the only regime where copying the Y plane is equivalent to
// the At()-based luminance.
func newYCbCrNeutral() *image.YCbCr {
	img := image.NewYCbCr(fastPathRect, image.YCbCrSubsampleRatio444)
	for i := range img.Cb {
		img.Cb[i] = 128
		img.Cr[i] = 128
	}
	for y := fastPathRect.Min.Y; y < fastPathRect.Max.Y; y++ {
		for x := fastPathRect.Min.X; x < fastPathRect.Max.X; x++ {
			c := color.YCbCrModel.Convert(color.Gray{patternGray(x, y)}).(color.YCbCr)
			img.Y[img.YOffset(x, y)] = c.Y
		}
	}
	return img
}

func TestNewLuminanceSourceFromImageFastPaths(t *testing.T) {
	cases := []struct {
		name string
		img  image.Image
	}{
		{"Gray", newPatternGray()},
		{"RGBA", newPatternRGBA()},
		{"NRGBA", newPatternNRGBA()},
		{"Paletted", newPatternPaletted()},
		{"YCbCr", newYCbCrNeutral()},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := decode.NewLuminanceSourceFromImage(c.img)
			if w, h := src.GetWidth(), src.GetHeight(); w != 13 || h != 7 {
				t.Fatalf("size = %dx%d, want 13x7", w, h)
			}
			got := src.GetMatrix()
			want := genericLuminance(c.img)
			if !bytes.Equal(got, want) {
				t.Fatalf("%T: fast path differs from At()-based luminance\n got: %v\nwant: %v", c.img, got, want)
			}
		})
	}
}

// The YCbCr fast path copies the Y plane instead of converting to RGB. That is
// exact for neutral chroma but deliberately not for chromatic pixels; pin the
// actual contract so the deviation is not "fixed" silently.
func TestNewLuminanceSourceFromYCbCrChromatic(t *testing.T) {
	img := image.NewYCbCr(fastPathRect, image.YCbCrSubsampleRatio444)
	for y := fastPathRect.Min.Y; y < fastPathRect.Max.Y; y++ {
		for x := fastPathRect.Min.X; x < fastPathRect.Max.X; x++ {
			c := color.YCbCrModel.Convert(pattern(x, y)).(color.YCbCr)
			img.Y[img.YOffset(x, y)] = c.Y
			img.Cb[img.COffset(x, y)] = c.Cb
			img.Cr[img.COffset(x, y)] = c.Cr
		}
	}
	got := decode.NewLuminanceSourceFromImage(img).GetMatrix()
	wantY := make([]byte, 0, len(got))
	for y := fastPathRect.Min.Y; y < fastPathRect.Max.Y; y++ {
		for x := fastPathRect.Min.X; x < fastPathRect.Max.X; x++ {
			wantY = append(wantY, img.Y[img.YOffset(x, y)])
		}
	}
	if !bytes.Equal(got, wantY) {
		t.Fatalf("YCbCr fast path must return the Y plane\n got: %v\nwant: %v", got, wantY)
	}
	if bytes.Equal(got, genericLuminance(img)) {
		t.Fatalf("test image is expected to contain chromatic pixels whose At()-based luminance differs from Y")
	}
}

func TestDecodeBytesMalformedImageIsInvalid(t *testing.T) {
	malformed := map[string][]byte{
		"garbage":   []byte("not an image"),
		"empty":     nil,
		"truncated": {0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0, 1, 2, 3},
	}
	for name, data := range malformed {
		_, err := decode.DecodeBytes(data)
		got := model.FailureOf(err)
		if got == nil || got.Code != model.FailureInvalid {
			t.Fatalf("%s: DecodeBytes failure = %+v, want code %q", name, got, model.FailureInvalid)
		}
		if got.Message == "" {
			t.Fatalf("%s: failure message must carry the underlying cause", name)
		}
	}

	// DecodeFile shares the classification through DecodeBytes.
	path := filepath.Join(t.TempDir(), "malformed.png")
	if err := os.WriteFile(path, malformed["truncated"], 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	_, err := decode.DecodeFile(path)
	got := model.FailureOf(err)
	if got == nil || got.Code != model.FailureInvalid {
		t.Fatalf("DecodeFile failure = %+v, want code %q", got, model.FailureInvalid)
	}
}
