package model

import (
	"image"
	"image/color"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	errors "golang.org/x/xerrors"
)

type testBinarizer struct {
	source LuminanceSource
}

func (this *testBinarizer) GetLuminanceSource() LuminanceSource {
	return this.source
}

func (this *testBinarizer) GetBlackRow(y int, row *BitArray) (*BitArray, error) {
	width := this.GetWidth()
	if row.GetSize() < width {
		row = NewBitArray(width)
	} else {
		row.Clear()
	}
	rawrow, e := this.source.GetRow(y, make([]byte, width))
	if e != nil {
		return row, e
	}
	for i, v := range rawrow {
		if v < 128 {
			row.Set(i)
		}
	}
	return row, nil
}

func (this *testBinarizer) GetBlackMatrix() (*BitMatrix, error) {
	width := this.GetWidth()
	height := this.GetHeight()
	matrix, _ := NewBitMatrix(width, height)
	row := NewBitArray(width)
	for y := 0; y < height; y++ {
		row, _ = this.GetBlackRow(y, row)
		for x := 0; x < width; x++ {
			if row.Get(x) {
				matrix.Set(x, y)
			}
		}
	}
	return matrix, nil
}

func (this *testBinarizer) CreateBinarizer(source LuminanceSource) Binarizer {
	return &testBinarizer{source}
}

func (this *testBinarizer) GetWidth() int {
	return this.source.GetWidth()
}

func (this *testBinarizer) GetHeight() int {
	return this.source.GetHeight()
}

func TestBinaryBitmap(t *testing.T) {
	if _, e := NewBinaryBitmap(nil); e == nil {
		t.Fatalf("NewBinaryBitmap must be error")
	}

	binarizer := &testBinarizer{newTestLuminanceSource(16)}
	bmp, e := NewBinaryBitmap(binarizer)
	if e != nil {
		t.Fatalf("NewBinaryBitmap return error, %v", e)
	}
	if w, h := bmp.GetWidth(), bmp.GetHeight(); w != 16 || h != 16 {
		t.Fatalf("width,height = %v,%v, expect 16,16", w, h)
	}

	arr, e := bmp.GetBlackRow(0, NewBitArray(16))
	if e != nil {
		t.Fatalf("GetBlackRow returns error, %v", e)
	}
	for i := 0; i < arr.GetSize(); i++ {
		if arr.Get(i) != (i < 8) {
			t.Fatalf("BlackRow.Get(%v) = %v, expect %v", i, arr.Get(i), (i < 8))
		}
	}

	matrix, e := bmp.GetBlackMatrix()
	if e != nil {
		t.Fatalf("GetBlackRow returns error, %v", e)
	}
	for y := 0; y < matrix.GetHeight(); y++ {
		for x := 0; x < matrix.GetWidth(); x++ {
			if matrix.Get(x, y) != (x < 8) {
				t.Fatalf("BlackMatrix.Get(%v,%v) = %v, expect %v", x, y, matrix.Get(x, y), (x < 8))
			}
		}
	}

	if bmp.IsCropSupported() {
		t.Fatalf("IsCropSupported must false")
	}
	if _, e := bmp.Crop(1, 1, 3, 3); e == nil {
		t.Fatalf("Crop must be error")
	}
	if bmp.IsRotateSupported() {
		t.Fatalf("IsRotateSupported must false")
	}
	if _, e := bmp.RotateCounterClockwise(); e == nil {
		t.Fatalf("RotateCounterClockwise must be error")
	}
	if _, e := bmp.RotateCounterClockwise45(); e == nil {
		t.Fatalf("RotateCounterClockwise45 must be error")
	}

	expectStr := "" +
		"X X X X X X X X                 \n" +
		"X X X X X X X X                 \n" +
		"X X X X X X X X                 \n" +
		"X X X X X X X X                 \n" +
		"X X X X X X X X                 \n" +
		"X X X X X X X X                 \n" +
		"X X X X X X X X                 \n" +
		"X X X X X X X X                 \n" +
		"X X X X X X X X                 \n" +
		"X X X X X X X X                 \n" +
		"X X X X X X X X                 \n" +
		"X X X X X X X X                 \n" +
		"X X X X X X X X                 \n" +
		"X X X X X X X X                 \n" +
		"X X X X X X X X                 \n" +
		"X X X X X X X X                 \n"
	if bmp.String() != expectStr {
		t.Fatalf("\n%v", bmp)
	}
}

type notFoundBinarizer struct {
	testBinarizer
}

func (this *notFoundBinarizer) GetBlackMatrix() (*BitMatrix, error) {
	return nil, NewNotFoundException()
}

type illegalBinarizer struct {
	testBinarizer
}

func (this *illegalBinarizer) GetBlackMatrix() (*BitMatrix, error) {
	return nil, errors.New("IllegalException")
}

func TestBinaryBitmap_NotFound(t *testing.T) {
	var binarizer Binarizer = &notFoundBinarizer{testBinarizer{newTestLuminanceSource(16)}}
	bmp, _ := NewBinaryBitmap(binarizer)

	if _, e := bmp.GetBlackMatrix(); e == nil {
		t.Fatalf("GetBlackMatrix() must be error")
	}
	if s := bmp.String(); s != "" {
		t.Fatalf("Bitmap string = \"%v\", expect \"\"", s)
	}

	bmp, _ = NewBinaryBitmap(&testBinarizer{newCroppableLS(16)})
	if !bmp.IsCropSupported() {
		t.Fatalf("IsCropSupported must true")
	}
	bmp2, e := bmp.Crop(3, 3, 8, 8)
	if e != nil {
		t.Fatalf("Crop returns error, %v", e)
	}
	if w, h := bmp2.GetWidth(), bmp2.GetHeight(); w != 8 || h != 8 {
		t.Fatalf("cropped size = %v,%v, expect 8,8", w, h)
	}

	bmp, _ = NewBinaryBitmap(&testBinarizer{&dummyRotateLS90{newTestLuminanceSource(16)}})
	if !bmp.IsRotateSupported() {
		t.Fatalf("IsRotateSupported must true")
	}
	bmp2, e = bmp.RotateCounterClockwise()
	if e != nil {
		t.Fatalf("RotateCounterClockwise returns error, %v", e)
	}
	src := bmp2.binarizer.GetLuminanceSource()
	if _, ok := src.(*dummyRotateLS90); !ok {
		t.Fatalf("rotated source type must be *dummyRotateLS90, %T", src)
	}
	bmp2, e = bmp.RotateCounterClockwise45()
	if e != nil {
		t.Fatalf("RotateCounterClockwise45 returns error, %v", e)
	}
	src = bmp2.binarizer.GetLuminanceSource()
	if _, ok := src.(*dummyRotateLS45); !ok {
		t.Fatalf("rotated source type must be *dummyRotateLS45, %T", src)
	}
}

func TestBinaryBitmap_Illegal(t *testing.T) {
	var binarizer Binarizer = &illegalBinarizer{testBinarizer{newTestLuminanceSource(16)}}
	bmp, _ := NewBinaryBitmap(binarizer)
	expect := "IllegalException"
	if s := bmp.String(); s != expect {
		t.Fatalf("string = \"%v\", expect \"%v\"", s, expect)
	}
}

func TestBinaryBitmap_SafeConcurrent(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 200, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			img.Set(x, y, color.Gray{uint8((x + y) % 256)})
		}
	}

	bmp, err := newBinaryBitmapFromImage(img)
	if err != nil {
		t.Fatalf("Failed to create binary bitmap: %v", err)
	}

	var wg sync.WaitGroup
	var panicCount int32
	var successCount int32

	numGoroutines := runtime.NumCPU() * 100

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			defer func() {
				if r := recover(); r != nil {
					atomic.AddInt32(&panicCount, 1)
					t.Errorf("Goroutine %d panicked: %v", id, r)
				}
			}()

			matrix, err := bmp.GetBlackMatrix()
			if err != nil {
				t.Errorf("Goroutine %d got error: %v", id, err)
				return
			}

			for y := 0; y < matrix.GetHeight(); y++ {
				for x := 0; x < matrix.GetWidth(); x++ {
					_ = matrix.Get(x, y)
				}
			}

			atomic.AddInt32(&successCount, 1)
		}(i)
	}

	wg.Wait()

	if panicCount > 0 {
		t.Errorf("Got %d panics accessing shared BinaryBitmap", panicCount)
	}

	t.Logf("All %d goroutines completed successfully (0 panics)", successCount)
}

func TestHybridBinarizer_SafeConcurrent(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 200, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			img.Set(x, y, color.Gray{uint8((x + y) % 256)})
		}
	}

	source := imageLuminanceSource(img)
	binarizer := NewHybridBinarizer(source)

	var wg sync.WaitGroup
	var panicCount int32
	var successCount int32

	numGoroutines := runtime.NumCPU() * 100

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			defer func() {
				if r := recover(); r != nil {
					atomic.AddInt32(&panicCount, 1)
					t.Errorf("Goroutine %d panicked: %v", id, r)
				}
			}()

			matrix, err := binarizer.GetBlackMatrix()
			if err != nil {
				t.Errorf("Goroutine %d got error: %v", id, err)
				return
			}

			for y := 0; y < matrix.GetHeight(); y++ {
				for x := 0; x < matrix.GetWidth(); x++ {
					_ = matrix.Get(x, y)
				}
			}

			atomic.AddInt32(&successCount, 1)
		}(i)
	}

	wg.Wait()

	if panicCount > 0 {
		t.Errorf("Got %d panics accessing shared HybridBinarizer", panicCount)
	}

	t.Logf("All %d goroutines completed successfully with HybridBinarizer (0 panics)", successCount)
}

func TestGetBlackMatrixCalledOnce(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 100, 100))

	t.Run("BinaryBitmap", func(t *testing.T) {
		source := imageLuminanceSource(img)
		callCount := int32(0)

		countingBinarizer := &countingBinarizer{
			Binarizer: NewHybridBinarizer(source),
			count:     &callCount,
		}

		bmp, _ := NewBinaryBitmap(countingBinarizer)

		var wg sync.WaitGroup
		for i := 0; i < 100; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, _ = bmp.GetBlackMatrix()
			}()
		}
		wg.Wait()

		if count := atomic.LoadInt32(&callCount); count != 1 {
			t.Errorf("GetBlackMatrix was called %d times, expected 1", count)
		}
	})

	t.Run("HybridBinarizer", func(t *testing.T) {
		source := imageLuminanceSource(img)
		binarizer := NewHybridBinarizer(source)

		var wg sync.WaitGroup
		matrices := make([]*BitMatrix, 100)

		for i := 0; i < 100; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				matrix, _ := binarizer.GetBlackMatrix()
				matrices[idx] = matrix
			}(i)
		}
		wg.Wait()

		firstMatrix := matrices[0]
		for i := 1; i < 100; i++ {
			if matrices[i] != firstMatrix {
				t.Errorf("Matrix %d is a different instance than matrix 0", i)
			}
		}
	})
}

type countingBinarizer struct {
	Binarizer
	count *int32
}

func (c *countingBinarizer) GetBlackMatrix() (*BitMatrix, error) {
	atomic.AddInt32(c.count, 1)
	return c.Binarizer.GetBlackMatrix()
}

func TestRaceDetector(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 100, 100))
	bmp, _ := newBinaryBitmapFromImage(img)

	var wg sync.WaitGroup

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = bmp.GetBlackMatrix()
		}()
	}

	wg.Wait()
}

func BenchmarkConcurrentGetBlackMatrix(b *testing.B) {
	img := image.NewGray(image.Rect(0, 0, 200, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			img.Set(x, y, color.Gray{uint8((x + y) % 256)})
		}
	}

	b.Run("BinaryBitmap", func(b *testing.B) {
		b.RunParallel(func(pb *testing.PB) {
			bmp, _ := newBinaryBitmapFromImage(img)
			for pb.Next() {
				_, _ = bmp.GetBlackMatrix()
			}
		})
	})

	b.Run("HybridBinarizer", func(b *testing.B) {
		b.RunParallel(func(pb *testing.PB) {
			source := imageLuminanceSource(img)
			binarizer := NewHybridBinarizer(source)
			for pb.Next() {
				_, _ = binarizer.GetBlackMatrix()
			}
		})
	})
}

func newTestLuminanceSource2(size int) LuminanceSource {
	return &testLuminanceSource{
		LuminanceSourceBase{size, size},
		func(x, y int) byte {
			if (y+x)%2 == 0 {
				return 10 + byte(50*x/size)
			}
			return 250 - byte(50*x/size)
		},
	}
}

func newTestBlackSource(size int) LuminanceSource {
	return &testLuminanceSource{
		LuminanceSourceBase{size, size},
		func(x, y int) byte { return 0 },
	}
}

func TestGlobalHistgramBinarizer(t *testing.T) {
	size := 32
	src := newTestLuminanceSource2(size)
	ghb := NewGlobalHistgramBinarizer(src)

	if s := ghb.GetLuminanceSource(); s != src {
		t.Fatalf("GetLuminanceSource = %p, expect %p", s, src)
	}
	if w, h := ghb.GetWidth(), ghb.GetHeight(); w != size || h != size {
		t.Fatalf("GetWidth,GetHeight = %v,%v, expect %v,%v", w, h, size, size)
	}
}

func TestGlobalHistgramBinarizer_estimateBlackPoint(t *testing.T) {
	g := GlobalHistogramBinarizer{}

	buckets := []int{0, 0, 0, 15, 12, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	_, e := g.estimateBlackPoint(buckets)
	if _, ok := e.(NotFoundException); !ok {
		t.Fatalf("estimateBlackPoint must be NotFoundException, %T", e)
	}

	buckets = []int{0, 0, 0, 15, 12, 12, 5, 14, 16, 19, 20, 18, 0, 0, 0, 0}
	valley := 6 << LUMINANCE_SHIFT
	r, e := g.estimateBlackPoint(buckets)
	if e != nil {
		t.Fatalf("estimateBlackPoint returns error, %v", e)
	}
	if r != valley {
		t.Fatalf("estimateBlackPoint = %v, expect %v", r, valley)
	}
}

func TestGlobalHistgramBinarizer_GetBlackRow(t *testing.T) {
	src := newTestLuminanceSource2(16)
	ghb := NewGlobalHistgramBinarizer(src)

	if _, e := ghb.GetBlackRow(16, nil); e == nil {
		t.Fatalf("GetBlackRow must be error")
	}

	r, e := ghb.GetBlackRow(1, nil)
	if e != nil {
		t.Fatalf("GetBlackRow returns error, %v", e)
	}
	expect := " .X.X.X.X .X.X.X.."
	if r.String() != expect {
		t.Fatalf("GetBlackRow = \"%v\", expect \"%v\"", r, expect)
	}

	ghb = ghb.CreateBinarizer(newTestBlackSource(16))
	_, e = ghb.GetBlackRow(0, r)
	if _, ok := e.(NotFoundException); !ok {
		t.Fatalf("GetBlackRow must be NotFoundException, %T", e)
	}

	ghb = ghb.CreateBinarizer(newTestLuminanceSource2(2))
	r, e = ghb.GetBlackRow(0, nil)
	if e != nil {
		t.Fatalf("GetBlackRow returns error, %v", e)
	}
	expect = " X."
	if r.String() != expect {
		t.Fatalf("GetBlackRow = \"%v\", expect \"%v\"", r, expect)
	}
}

func TestGlobalHistgramBinarizer_GetBlackMatrix(t *testing.T) {
	ghb := NewGlobalHistgramBinarizer(newTestLuminanceSource2(0))
	_, e := ghb.GetBlackMatrix()
	if e == nil {
		t.Fatalf("GetBlackMatrix must be error")
	}

	ghb = NewGlobalHistgramBinarizer(newTestBlackSource(16))
	_, e = ghb.GetBlackMatrix()
	if _, ok := e.(NotFoundException); !ok {
		t.Fatalf("GetBlackMatrix must be NotFoundException, %T", e)
	}

	src := newTestLuminanceSource2(16)
	rawmatrix := src.GetMatrix()
	ghb = NewGlobalHistgramBinarizer(src)
	m, e := ghb.GetBlackMatrix()
	if e != nil {
		t.Fatalf("GetBlackMatrix returns error, %v", e)
	}
	for w := 0; w < m.GetWidth(); w++ {
		for h := 0; h < m.GetHeight(); h++ {
			expect := rawmatrix[w+m.GetHeight()*h] < 128
			if r := m.Get(w, h); r != expect {
				t.Fatalf("GetBlackMatrix [%v,%v] is %v, expect %v", w, h, r, expect)
			}
		}
	}
}

var luminancesSize = 31

var luminances = []byte{
	0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 128, 128, 0, 0, 0, 0, 0, 0, 0,
	255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	255, 255, 255, 255, 255, 255, 255, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255, 255, 255, 255, 255,
}

func TestHybridBinarizer(t *testing.T) {
	src := newTestLuminanceSource2(63)
	b := NewHybridBinarizer(src)

	m, e := b.GetBlackMatrix()
	if e != nil {
		t.Fatalf("GetBlackMatrix returns error, %v", e)
	}
	for y := 0; y < m.GetHeight(); y++ {
		for x := 0; x < m.GetWidth(); x++ {
			expect := (x+y)%2 == 0
			if r := m.Get(x, y); r != expect {
				t.Fatalf("GetBlackMatrix [%v,%v] is %v, expect %v", x, y, r, expect)
			}
		}
	}
	m, e = b.GetBlackMatrix()
	if e != nil {
		t.Fatalf("GetBlackMatrix returns error, %v", e)
	}
	for y := 0; y < m.GetHeight(); y++ {
		for x := 0; x < m.GetWidth(); x++ {
			expect := (x+y)%2 == 0
			if r := m.Get(x, y); r != expect {
				t.Fatalf("GetBlackMatrix [%v,%v] is %v, expect %v", x, y, r, expect)
			}
		}
	}

	b = b.CreateBinarizer(newTestLuminanceSource2(39))
	m, e = b.GetBlackMatrix()
	if e != nil {
		t.Fatalf("GetBlackMatrix returns error, %v", e)
	}
	for y := 0; y < m.GetHeight(); y++ {
		for x := 0; x < m.GetWidth(); x++ {
			expect := (x+y)%2 == 0
			if r := m.Get(x, y); r != expect {
				t.Fatalf("GetBlackMatrix [%v,%v] is %v, expect %v", x, y, r, expect)
			}
		}
	}

	b = b.CreateBinarizer(newTestBlackSource(39))
	m, e = b.GetBlackMatrix()
	if _, ok := e.(NotFoundException); !ok {
		t.Fatalf("GetBlackMatrix must be NotFoundException, %T", e)
	}
}

func TestHybridBinarizer_calculateBlackPoints(t *testing.T) {
	b := &HybridBinarizer{}
	// Flat y*subWidth+x layout of rows {0,127,0,0}, {0,31,251,29}, {127,71,106,123}, {31,65,76,195}.
	expect := []int{
		0, 127, 0, 0,
		0, 31, 251, 29,
		127, 71, 106, 123,
		31, 65, 76, 195,
	}
	points := b.calculateBlackPoints(luminances, 4, 4, luminancesSize, luminancesSize)
	if !reflect.DeepEqual(points, expect) {
		t.Fatalf("calculateBlackpoints:\n%v\nexpect:\n%v", points, expect)
	}
}

func imageLuminanceSource(img image.Image) LuminanceSource {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	pixels := make([]int, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			g := color.GrayModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.Gray)
			v := int(g.Y)
			pixels[y*w+x] = (v << 16) | (v << 8) | v
		}
	}
	return NewRGBLuminanceSource(w, h, pixels)
}

func newBinaryBitmapFromImage(img image.Image) (*BinaryBitmap, error) {
	return NewBinaryBitmap(NewHybridBinarizer(imageLuminanceSource(img)))
}

// thresholdBlock packs an 8-pixel run into a word mask; a run starting at
// x%32 > 24 straddles two words. Compare against the straightforward per-pixel
// version for every start column of a row that is not a multiple of 32.
func TestHybridBinarizer_thresholdBlockWordStraddle(t *testing.T) {
	const width, blockRows = 73, BLOCK_SIZE
	lums := make([]byte, blockRows*width)
	for i := range lums {
		lums[i] = byte((i*29 + i/5) % 256)
	}
	for xoffset := 0; xoffset+BLOCK_SIZE-1 < width; xoffset++ {
		for _, threshold := range []int{0, 100, 200, 255} {
			got, _ := NewBitMatrix(width, blockRows)
			(&HybridBinarizer{}).thresholdBlock(lums, xoffset, 0, threshold, width, got)
			want, _ := NewBitMatrix(width, blockRows)
			for y := 0; y < blockRows; y++ {
				for x := 0; x < BLOCK_SIZE; x++ {
					if int(lums[y*width+xoffset+x]) <= threshold {
						want.Set(xoffset+x, y)
					}
				}
			}
			if !reflect.DeepEqual(got.bits, want.bits) {
				t.Fatalf("xoffset=%d threshold=%d:\n got %032b\nwant %032b", xoffset, threshold, got.bits, want.bits)
			}
		}
	}
}

type nilMatrixBinarizer struct {
	testBinarizer
}

func (this *nilMatrixBinarizer) GetBlackMatrix() (*BitMatrix, error) {
	return nil, nil
}

func TestBinaryBitmap_NilMatrixResult(t *testing.T) {
	bmp, _ := NewBinaryBitmap(&nilMatrixBinarizer{testBinarizer{newTestLuminanceSource(16)}})
	m, e := bmp.GetBlackMatrix()
	if m != nil {
		t.Fatalf("matrix must be nil")
	}
	if _, ok := e.(NotFoundException); !ok {
		t.Fatalf("error = (%T) %v, expect NotFoundException", e, e)
	}
	m2, e2 := bmp.GetBlackMatrix()
	if m2 != nil || e2 != e {
		t.Fatalf("repeat call = (%v, %v), expect the cached (%v, %v)", m2, e2, m, e)
	}
	if s := bmp.String(); s != "" {
		t.Fatalf("String() = %q, expect \"\" for NotFoundException", s)
	}
}

type panickingBinarizer struct {
	testBinarizer
}

func (this *panickingBinarizer) GetBlackMatrix() (*BitMatrix, error) {
	panic("binarizer exploded")
}

func TestBinaryBitmap_PoisonedOnceAfterPanic(t *testing.T) {
	bmp, _ := NewBinaryBitmap(&panickingBinarizer{testBinarizer{newTestLuminanceSource(16)}})
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("the first call must propagate the binarizer panic")
			}
		}()
		_, _ = bmp.GetBlackMatrix()
	}()

	// Every later call must yield (nil, error) rather than (nil, nil), and
	// concurrent callers must stay race-free.
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m, e := bmp.GetBlackMatrix()
			if m != nil || e == nil {
				t.Errorf("got (%v, %v), want (nil, error)", m, e)
				return
			}
			if _, ok := e.(NotFoundException); !ok {
				t.Errorf("error = (%T) %v, expect NotFoundException", e, e)
			}
		}()
	}
	wg.Wait()
	if s := bmp.String(); s != "" {
		t.Fatalf("String() = %q, expect \"\" for NotFoundException", s)
	}
}

type panickingMatrixSource struct {
	LuminanceSource
}

func (this *panickingMatrixSource) GetMatrix() []byte {
	panic("luminance source exploded")
}

func TestHybridBinarizer_PoisonedOnceAfterPanic(t *testing.T) {
	// >= MINIMUM_DIMENSION so GetBlackMatrix takes the hybrid path and reads
	// the full luminance matrix.
	binarizer := NewHybridBinarizer(&panickingMatrixSource{newTestLuminanceSource(64)})
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("the first call must propagate the source panic")
			}
		}()
		_, _ = binarizer.GetBlackMatrix()
	}()

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m, e := binarizer.GetBlackMatrix()
			if m != nil || e == nil {
				t.Errorf("got (%v, %v), want (nil, error)", m, e)
				return
			}
			if _, ok := e.(NotFoundException); !ok {
				t.Errorf("error = (%T) %v, expect NotFoundException", e, e)
			}
		}()
	}
	wg.Wait()
}
