package testkit

import (
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"reflect"
	"testing"

	errors "golang.org/x/xerrors"

	"github.com/Iyhsy/barcodex/codec"

	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/symbology"
)

func ExpandBitMatrix(src *model.BitMatrix, factor int) *model.BitMatrix {
	dst, _ := model.NewBitMatrix(src.GetWidth()*factor, src.GetHeight()*factor)
	for j := 0; j < src.GetHeight(); j++ {
		y := j * factor
		for i := 0; i < src.GetWidth(); i++ {
			x := i * factor
			if src.Get(i, j) {
				dst.SetRegion(x, y, factor, factor)
			}
		}
	}
	return dst
}

func MirrorBitMatrix(src *model.BitMatrix) *model.BitMatrix {
	dst, _ := model.NewBitMatrix(src.GetHeight(), src.GetWidth())
	for j := 0; j < src.GetHeight(); j++ {
		for i := 0; i < src.GetWidth(); i++ {
			if src.Get(i, j) {
				dst.Set(j, i)
			}
		}
	}
	return dst
}

func NewBitArrayFromString(str string) *model.BitArray {
	arr := model.NewBitArray(len(str))
	for i, c := range str {
		if c == '1' {
			arr.Set(i)
		}
	}
	return arr
}

func NewBinaryBitmapFromBitMatrix(matrix *model.BitMatrix) *model.BinaryBitmap {
	src := newTestBitMatrixSource(matrix)
	binarizer := model.NewHybridBinarizer(src)
	bmp, _ := model.NewBinaryBitmap(binarizer)
	return bmp
}

func NewBinaryBitmapFromFile(filename string) *model.BinaryBitmap {
	file, _ := os.Open(filename)
	defer file.Close()
	img, _, _ := image.Decode(file)
	rect := img.Bounds()
	w, h := rect.Dx(), rect.Dy()
	luminance := make([]byte, w*h)
	index := 0
	switch img := img.(type) {
	case *image.Gray:
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				luminance[index] = img.GrayAt(x, y).Y
				index++
			}
		}
	case *image.YCbCr:
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			start := img.YOffset(rect.Min.X, y)
			copy(luminance[index:index+w], img.Y[start:start+w])
			index += w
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
	src := &rotatableSource{model.NewRGBLuminanceSourceFromLuminance(w, h, luminance)}
	bmp, _ := model.NewBinaryBitmap(model.NewHybridBinarizer(src))
	return bmp
}

type rotatableSource struct {
	*model.RGBLuminanceSource
}

func (s *rotatableSource) Crop(left, top, width, height int) (model.LuminanceSource, error) {
	cropped, err := s.RGBLuminanceSource.Crop(left, top, width, height)
	if err != nil {
		return nil, err
	}
	return &rotatableSource{cropped.(*model.RGBLuminanceSource)}, nil
}

func (s *rotatableSource) Invert() model.LuminanceSource {
	return model.LuminanceSourceInvert(s)
}

func (s *rotatableSource) IsRotateSupported() bool {
	return true
}

func (s *rotatableSource) RotateCounterClockwise() (model.LuminanceSource, error) {
	width, height := s.GetWidth(), s.GetHeight()
	matrix := s.GetMatrix()
	rotated := make([]byte, width*height)
	for j := 0; j < width; j++ {
		for i := 0; i < height; i++ {
			rotated[j*height+i] = matrix[i*width+(width-1-j)]
		}
	}
	return &rotatableSource{model.NewRGBLuminanceSourceFromLuminance(height, width, rotated)}, nil
}

func (s *rotatableSource) RotateCounterClockwise45() (model.LuminanceSource, error) {
	return nil, errors.New("RotateCounterClockwise45 is not implemented")
}

type testBitMatrixSource struct {
	model.LuminanceSourceBase
	matrix *model.BitMatrix
}

func newTestBitMatrixSource(matrix *model.BitMatrix) model.LuminanceSource {
	return &testBitMatrixSource{
		model.LuminanceSourceBase{Width: matrix.GetWidth(), Height: matrix.GetHeight()},
		matrix,
	}
}

func (this *testBitMatrixSource) GetRow(y int, row []byte) ([]byte, error) {
	for x := 0; x < this.matrix.GetWidth(); x++ {
		if this.matrix.Get(x, y) {
			row[x] = 0
		} else {
			row[x] = 255
		}
	}
	return row, nil
}

func (this *testBitMatrixSource) GetMatrix() []byte {
	width := this.GetWidth()
	height := this.GetHeight()
	matrix := make([]byte, width*height)
	for y := 0; y < height; y++ {
		offset := y * width
		for x := 0; x < width; x++ {
			if !this.matrix.Get(x, y) {
				matrix[offset+x] = 255
			}
		}
	}
	return matrix
}

func (this *testBitMatrixSource) Invert() model.LuminanceSource {
	return model.LuminanceSourceInvert(this)
}

func (this *testBitMatrixSource) String() string {
	return model.LuminanceSourceString(this)
}

type DummyGridSampler struct{}

func (s DummyGridSampler) SampleGrid(image *model.BitMatrix, dimensionX, dimensionY int,
	p1ToX, p1ToY, p2ToX, p2ToY, p3ToX, p3ToY, p4ToX, p4ToY float64,
	p1FromX, p1FromY, p2FromX, p2FromY, p3FromX, p3FromY, p4FromX, p4FromY float64) (*model.BitMatrix, error) {
	return nil, errors.New("dummy sampler")
}

func (s DummyGridSampler) SampleGridWithTransform(image *model.BitMatrix,
	dimensionX, dimensionY int, transform *codec.PerspectiveTransform) (*model.BitMatrix, error) {
	return nil, errors.New("dummy sampler")
}

func TestFile(t testing.TB, reader symbology.Reader, file, expectText string,
	expectFormat model.BarcodeFormat, hints model.DecodeHints,
	metadata map[model.ResultMetadataType]interface{}) {
	t.Helper()
	bmp := NewBinaryBitmapFromFile(file)
	result, e := reader.Decode(bmp, hints)
	if e != nil {
		t.Fatalf("TestFail(%v) reader.Decode failed: %v", file, e)
	}
	if txt := result.GetText(); txt != expectText {
		t.Fatalf("TestFile(%v) = \"%v\", wants \"%v\"", file, txt, expectText)
	}
	if format := result.GetBarcodeFormat(); format != expectFormat {
		t.Fatalf("TestFile(%v) format = %v, wants %v", file, format, expectFormat)
	}

	meta := result.GetResultMetadata()
	for k, v := range metadata {
		m, ok := meta[k]
		if !ok {
			t.Fatalf("TestFile(%v) metadata[%v] not found", file, k)
		}
		if !reflect.DeepEqual(m, v) {
			t.Fatalf("TestFile(%v) metadata[%v] = %#v, wants %#v", file, k, m, v)
		}
	}
}
