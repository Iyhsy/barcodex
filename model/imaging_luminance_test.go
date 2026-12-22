package model

import (
	"reflect"
	"testing"

	errors "golang.org/x/xerrors"
)

type testLuminanceSource struct {
	LuminanceSourceBase
	get func(x, y int) byte
}

func newTestLuminanceSource(size int) LuminanceSource {
	return &testLuminanceSource{
		LuminanceSourceBase{size, size},
		func(x, y int) byte { return byte(255 * x / (size - 1)) },
	}
}

func (this *testLuminanceSource) GetRow(y int, row []byte) ([]byte, error) {
	if y >= this.GetHeight() {
		return row, errors.Errorf("y(%d) >= height(%d)", y, this.GetHeight())
	}
	width := this.GetWidth()
	for i := 0; i < width; i++ {
		row[i] = this.get(i, y)
	}
	return row, nil
}

func (this *testLuminanceSource) GetMatrix() []byte {
	width := this.GetWidth()
	height := this.GetHeight()
	matrix := make([]byte, width*height)
	for y := 0; y < height; y++ {
		this.GetRow(y, matrix[width*y:])
	}
	return matrix
}

func (this *testLuminanceSource) Invert() LuminanceSource {
	return LuminanceSourceInvert(this)
}

func (this *testLuminanceSource) String() string {
	return LuminanceSourceString(this)
}

func TestLuminanceSource(t *testing.T) {
	s := newTestLuminanceSource(16)

	if w, h := s.GetWidth(), s.GetHeight(); w != 16 || h != 16 {
		t.Fatalf("TestLuminanceSource size = %v,%v, expect (16,16)", w, h)
	}

	if s.IsCropSupported() {
		t.Fatalf("IsCropped is not false")
	}

	if _, e := s.Crop(1, 1, 10, 10); e == nil {
		t.Fatalf("Crop must be error")
	}

	if s.IsRotateSupported() {
		t.Fatalf("IsRotateSupported is not false")
	}

	if _, e := s.RotateCounterClockwise(); e == nil {
		t.Fatalf("RotateCounterClockwise must be error")
	}

	if _, e := s.RotateCounterClockwise45(); e == nil {
		t.Fatalf("RotateCounterClockwise45 must be error")
	}

	inv := s.Invert()
	if _, ok := inv.(*InvertedLuminanceSource); !ok {
		t.Fatalf("Invert returns %T, expect *InvertedLuminanceSource", inv)
	}

	expect := "" +
		"####++++....    \n" +
		"####++++....    \n" +
		"####++++....    \n" +
		"####++++....    \n" +
		"####++++....    \n" +
		"####++++....    \n" +
		"####++++....    \n" +
		"####++++....    \n" +
		"####++++....    \n" +
		"####++++....    \n" +
		"####++++....    \n" +
		"####++++....    \n" +
		"####++++....    \n" +
		"####++++....    \n" +
		"####++++....    \n" +
		"####++++....    \n"
	if str := s.String(); str != expect {
		t.Fatalf("s.String:\n%v\nexpect:\n%v", str, expect)
	}
}

func TestInvertedLuminanceSource(t *testing.T) {
	s := newTestLuminanceSource(16).Invert()

	expect := []byte{
		255, 238, 221, 204, 187, 170, 153, 136, 119, 102, 85, 68, 51, 34, 17, 0,
		255, 238, 221, 204, 187, 170, 153, 136, 119, 102, 85, 68, 51, 34, 17, 0,
		255, 238, 221, 204, 187, 170, 153, 136, 119, 102, 85, 68, 51, 34, 17, 0,
		255, 238, 221, 204, 187, 170, 153, 136, 119, 102, 85, 68, 51, 34, 17, 0,
		255, 238, 221, 204, 187, 170, 153, 136, 119, 102, 85, 68, 51, 34, 17, 0,
		255, 238, 221, 204, 187, 170, 153, 136, 119, 102, 85, 68, 51, 34, 17, 0,
		255, 238, 221, 204, 187, 170, 153, 136, 119, 102, 85, 68, 51, 34, 17, 0,
		255, 238, 221, 204, 187, 170, 153, 136, 119, 102, 85, 68, 51, 34, 17, 0,
		255, 238, 221, 204, 187, 170, 153, 136, 119, 102, 85, 68, 51, 34, 17, 0,
		255, 238, 221, 204, 187, 170, 153, 136, 119, 102, 85, 68, 51, 34, 17, 0,
		255, 238, 221, 204, 187, 170, 153, 136, 119, 102, 85, 68, 51, 34, 17, 0,
		255, 238, 221, 204, 187, 170, 153, 136, 119, 102, 85, 68, 51, 34, 17, 0,
		255, 238, 221, 204, 187, 170, 153, 136, 119, 102, 85, 68, 51, 34, 17, 0,
		255, 238, 221, 204, 187, 170, 153, 136, 119, 102, 85, 68, 51, 34, 17, 0,
		255, 238, 221, 204, 187, 170, 153, 136, 119, 102, 85, 68, 51, 34, 17, 0,
		255, 238, 221, 204, 187, 170, 153, 136, 119, 102, 85, 68, 51, 34, 17, 0,
	}

	_, e := s.GetRow(16, make([]byte, 16))
	if e == nil {
		t.Fatalf("GetRow must be error")
	}

	row, _ := s.GetRow(1, make([]byte, 16))
	if !reflect.DeepEqual(row, expect[:16]) {
		t.Fatalf("GetRow = %v, expect %v", row, expect[:16])
	}

	matrix := s.GetMatrix()
	if !reflect.DeepEqual(matrix, expect) {
		t.Fatalf("GetMatrix = %v, expect %v", matrix, expect)
	}

	if s.IsCropSupported() {
		t.Fatalf("IsCropped is not false")
	}

	if _, e := s.Crop(1, 1, 10, 10); e == nil {
		t.Fatalf("Crop must be error")
	}

	if s.IsRotateSupported() {
		t.Fatalf("IsRotateSupported is not false")
	}

	if _, e := s.RotateCounterClockwise(); e == nil {
		t.Fatalf("RotateCounterClockwise must be error")
	}

	if _, e := s.RotateCounterClockwise45(); e == nil {
		t.Fatalf("RotateCounterClockwise45 must be error")
	}

	inv := s.Invert()
	if _, ok := inv.(*testLuminanceSource); !ok {
		t.Fatalf("Invert returns %T, expect *testLuminanceSource", inv)
	}

	strexpect := "" +
		"    ....++++####\n" +
		"    ....++++####\n" +
		"    ....++++####\n" +
		"    ....++++####\n" +
		"    ....++++####\n" +
		"    ....++++####\n" +
		"    ....++++####\n" +
		"    ....++++####\n" +
		"    ....++++####\n" +
		"    ....++++####\n" +
		"    ....++++####\n" +
		"    ....++++####\n" +
		"    ....++++####\n" +
		"    ....++++####\n" +
		"    ....++++####\n" +
		"    ....++++####\n"
	if str := s.String(); str != strexpect {
		t.Fatalf("s.String:\n%v\nexpect:\n%v", str, strexpect)
	}
}

type croppableLS struct {
	LuminanceSource
	left, top, width, height int
}

func newCroppableLS(size int) LuminanceSource {
	return &croppableLS{newTestLuminanceSource(size), 0, 0, size, size}
}

func (this *croppableLS) GetWidth() int {
	return this.width
}

func (this *croppableLS) GetHeight() int {
	return this.height
}

func (this *croppableLS) IsCropSupported() bool {
	return true
}

func (this *croppableLS) Crop(left, top, width, height int) (LuminanceSource, error) {
	if left+width > this.width || top+height > this.height {
		return nil, errors.New("invalid argument")
	}
	return &croppableLS{
		this.LuminanceSource,
		this.left + left,
		this.top + top,
		width,
		height,
	}, nil
}

func (this *croppableLS) GetRow(y int, row []byte) ([]byte, error) {
	if len(row) < this.LuminanceSource.GetWidth() {
		row = make([]byte, this.LuminanceSource.GetWidth())
	}
	row, e := this.LuminanceSource.GetRow(this.top+y, row)
	if e != nil {
		return row, e
	}
	return row[this.left : this.left+this.width], nil
}

func (this *croppableLS) GetMatrix() []byte {
	matrix := make([]byte, 0, this.width*this.height)
	row := make([]byte, this.width)
	for y := 0; y < this.height; y++ {
		row, _ = this.GetRow(y, row)
		matrix = append(matrix, row...)
	}
	return matrix
}

func (this *croppableLS) String() string {
	return LuminanceSourceString(this)
}

func TestInvertedLuminanceSourceCrop(t *testing.T) {
	s := NewInvertedLuminanceSource(newCroppableLS(16))

	if !s.IsCropSupported() {
		t.Fatalf("IsCropSupported must be true")
	}

	c, e := s.Crop(5, 5, 8, 8)
	if e != nil {
		t.Fatalf("Crop returns error, %v", e)
	}

	if w, h := c.GetWidth(), c.GetHeight(); w != 8 || h != 8 {
		t.Fatalf("Croped size = %v,%v, expect 8,8", w, h)
	}

	row, _ := c.GetRow(1, make([]byte, 16))
	expect := []byte{170, 153, 136, 119, 102, 85, 68, 51}
	if !reflect.DeepEqual(row, expect) {
		t.Fatalf("Cropped row = %v, expect %v", row, expect)
	}
}

type dummyRotateLS90 struct {
	LuminanceSource
}

type dummyRotateLS45 struct {
	LuminanceSource
}

func (this *dummyRotateLS90) IsRotateSupported() bool {
	return true
}

func (this *dummyRotateLS45) IsRotateSupported() bool {
	return true
}

func (this *dummyRotateLS90) RotateCounterClockwise() (LuminanceSource, error) {
	return &dummyRotateLS90{this}, nil
}

func (this *dummyRotateLS90) RotateCounterClockwise45() (LuminanceSource, error) {
	return &dummyRotateLS45{this}, nil
}

func (this *dummyRotateLS45) RotateCounterClockwise() (LuminanceSource, error) {
	return &dummyRotateLS90{this}, nil
}

func (this *dummyRotateLS45) RotateCounterClockwise45() (LuminanceSource, error) {
	return &dummyRotateLS45{this}, nil
}

func TestInvertedLuminanceSourceRotate(t *testing.T) {
	s := NewInvertedLuminanceSource(&dummyRotateLS45{newTestLuminanceSource(16)})

	if !s.IsRotateSupported() {
		t.Fatalf("IsRotatedSupported must be true")
	}

	is90, e := s.RotateCounterClockwise()
	if e != nil {
		t.Fatalf("RotateCounterClockwise returns error, %v", e)
	}
	s90 := is90.Invert()
	if _, ok := s90.(*dummyRotateLS90); !ok {
		t.Fatalf("RotateCounterClockwise return type Inverted{%T}, expect Inverted{*dummyRotate90}", s90)
	}

	is45, e := s.RotateCounterClockwise45()
	if e != nil {
		t.Fatalf("RotateCounterClockwise45 returns error, %v", e)
	}
	s45 := is45.Invert()
	if _, ok := s45.(*dummyRotateLS45); !ok {
		t.Fatalf("RotateCounterClockwise return type Inverted{%T}, expect Inverted{*dummyRotate45}", s45)
	}
}

func makeYUVSource(w, h int) *PlanarYUVLuminanceSource {
	pixels := make([]byte, w*h*2)
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			pixels[j*w+i] = byte((i + j) * 255 / (w + h - 2))
		}
	}

	src, _ := NewPlanarYUVLuminanceSource(pixels, w, h, 0, 0, w, h, false)
	return src.(*PlanarYUVLuminanceSource)
}

func TestNewPlanarYUVLuminanceSource(t *testing.T) {
	_, e := NewPlanarYUVLuminanceSource(nil, 10, 10, 5, 5, 10, 10, false)
	if e == nil {
		t.Fatalf("NewPlanarYUVLuminanceSource must be error")
	}

	src, e := NewPlanarYUVLuminanceSource(
		[]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 0}, 5, 2, 0, 0, 5, 2, true)
	if e != nil {
		t.Fatalf("NewPlanarYUVLuminanceSource returns error, %v", e)
	}
	yuvsrc, ok := src.(*PlanarYUVLuminanceSource)
	if !ok {
		t.Fatalf("src is not *PlanarYUVLuminanceSource, %T", src)
	}
	expect := []byte{5, 4, 3, 2, 1, 0, 9, 8, 7, 6}
	if !reflect.DeepEqual(yuvsrc.yuvData, expect) {
		t.Fatalf("yuvData = %v, expect %v", yuvsrc.yuvData, expect)
	}
}

func TestPlanarYUVLuminanceSource_GetRow(t *testing.T) {
	src := makeYUVSource(10, 10)

	if _, e := src.GetRow(-1, nil); e == nil {
		t.Fatalf("GetRow must be error")
	}
	if _, e := src.GetRow(10, nil); e == nil {
		t.Fatalf("GetRow must be error")
	}

	row, e := src.GetRow(5, nil)
	if e != nil {
		t.Fatalf("GetRow returns error, %v", e)
	}
	expect := make([]byte, 10)
	for i := 0; i < 10; i++ {
		expect[i] = byte((5 + i) * 255 / 18)
	}
	if !reflect.DeepEqual(row, expect) {
		t.Fatalf("GetRow = %v, expect %v", row, expect)
	}
}

func TestPlanarYUVLuminanceSource_IsCropSupported(t *testing.T) {
	src := makeYUVSource(10, 10)
	if !src.IsCropSupported() {
		t.Fatalf("IsCropSupported must be true")
	}
}

func TestPlanarYUVLuminanceSource_GetCroppedMatrix(t *testing.T) {
	src := makeYUVSource(10, 10)

	matrix := src.GetMatrix()
	if !reflect.DeepEqual(matrix, src.yuvData) {
		t.Fatalf("GetMatrix:\n%v\nexpect:\n%v", matrix, src.yuvData)
	}

	_, e := src.Crop(8, 8, 8, 8)
	if e == nil {
		t.Fatalf("Crop(8,8,8,8) must be error")
	}

	crop, e := src.Crop(0, 3, 10, 5)
	if e != nil {
		t.Fatalf("Crop returns error, %v", e)
	}
	matrix = crop.GetMatrix()
	expect := make([]byte, 10*5)
	for j := 0; j < 5; j++ {
		for i := 0; i < 10; i++ {
			expect[j*10+i] = byte((i + j + 3) * 255 / 18)
		}
	}
	if !reflect.DeepEqual(matrix, expect) {
		t.Fatalf("GetMatrix:\n%v\nexpect:\n%v", matrix, expect)
	}

	crop2, e := crop.Crop(3, 0, 5, 5)
	if e != nil {
		t.Fatalf("Crop returns error, %v", e)
	}
	matrix = crop2.GetMatrix()
	expect = make([]byte, 5*5)
	for j := 0; j < 5; j++ {
		for i := 0; i < 5; i++ {
			expect[j*5+i] = byte((i + j + 6) * 255 / 18)
		}
	}
	if !reflect.DeepEqual(matrix, expect) {
		t.Fatalf("GetMatrix:\n%v\nexpect:\n%v", matrix, expect)
	}
}

func TestPlanarYUVLuminanceSource_RenderThumbnail(t *testing.T) {
	src := makeYUVSource(10, 10)

	thumb := src.RenderThumbnail()
	expect := make([]uint, 5*5)
	for j := uint(0); j < 5; j++ {
		for i := uint(0); i < 5; i++ {
			y := (i + j) * 2 * 255 / 18
			expect[j*5+i] = 0xff000000 | y*0x00010101
		}
	}
	if !reflect.DeepEqual(thumb, expect) {
		t.Fatalf("\n%v\n%v", thumb, expect)
	}
}

func TestPlanarYUVLuminanceSource_Invert(t *testing.T) {
	src := makeYUVSource(10, 10)
	inv := src.Invert()

	smat := src.GetMatrix()
	imat := inv.GetMatrix()

	if len(smat) < 100 || len(imat) < 100 {
		t.Fatalf("matrix length is not enough, smat=%v, imat=%v", len(smat), len(imat))
	}
	for i := 0; i < 100; i++ {
		if imat[i] != 255-smat[i] {
			t.Fatalf("inverted matrix[%v] = %v, expect %v", i, imat[i], 255-smat[i])
		}
	}
}

func TestPlanarYUVLuminanceSource_String(t *testing.T) {
	src := makeYUVSource(10, 10)
	str := src.String()
	expect := "" +
		"#####+++++\n" +
		"####+++++.\n" +
		"###+++++..\n" +
		"##+++++...\n" +
		"#+++++....\n" +
		"+++++.... \n" +
		"++++....  \n" +
		"+++....   \n" +
		"++....    \n" +
		"+....     \n"
	if str != expect {
		t.Fatalf("String:\n%v\nexpect:\n%v", str, expect)
	}
}

func makeRGBLSource(width, height int) *RGBLuminanceSource {
	pixels := make([]int, width*height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			pixels[y*width+x] = xy2rgb(x, y, width, height)
		}
	}
	return NewRGBLuminanceSource(width, height, pixels).(*RGBLuminanceSource)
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

func TestRGBLuminanceSource_GetRow(t *testing.T) {
	src := makeRGBLSource(10, 10)

	if _, e := src.GetRow(-1, nil); e == nil {
		t.Fatalf("GetRow(-1) must be error")
	}
	if _, e := src.GetRow(10, nil); e == nil {
		t.Fatalf("GetRow(-1) must be error")
	}

	row, e := src.GetRow(0, nil)
	if e != nil {
		t.Fatalf("GetRow(0) returns error, %v", e)
	}

	expect := []byte{0, 21, 42, 63, 84, 41, 63, 84, 105, 127}
	if !reflect.DeepEqual(row, expect) {
		t.Fatalf("GetRow(0) = %v, expect %v", row, expect)
	}

	row, e = src.GetRow(9, row)
	if e != nil {
		t.Fatalf("GetRow(0) returns error, %v", e)
	}

	expect = []byte{127, 148, 169, 191, 212, 169, 190, 211, 232, 254}
	if !reflect.DeepEqual(row, expect) {
		t.Fatalf("GetRow(0) = %v, expect %v", row, expect)
	}
}

func TestRGBLuminanceSource_GetMatrix(t *testing.T) {
	src := makeRGBLSource(10, 10)
	matrix := src.GetMatrix()
	if len(matrix) != len(src.luminances) {
		t.Fatalf("GetMatrix len=%d, expect %d", len(matrix), len(src.luminances))
	}
	for i := range matrix {
		x := i % src.dataWidth
		y := i / src.dataWidth
		if exp := rgb2lumina(xy2rgb(x, y, 10, 10)); matrix[i] != exp {
			t.Fatalf("GetMatrix matrix[%v] = %v, expect %v", i, matrix[i], exp)
		}
	}

	if !src.IsCropSupported() {
		t.Fatalf("IsCropSupported must be true")
	}

	if _, e := src.Crop(1, 0, 10, 10); e == nil {
		t.Fatalf("Crop must be error")
	}

	if _, e := src.Crop(0, 0, 10, 11); e == nil {
		t.Fatalf("Crop must be error")
	}

	crop, e := src.Crop(0, 2, 10, 6)
	if e != nil {
		t.Fatalf("Crop returns error, %v", e)
	}
	cmatrix := crop.GetMatrix()
	if !reflect.DeepEqual(cmatrix, matrix[20:len(matrix)-20]) {
		t.Fatalf("%v", crop)
	}

	crop, e = crop.Crop(2, 0, 6, 6)
	if e != nil {
		t.Fatalf("Crop returns error, %v", e)
	}
	cmatrix = crop.GetMatrix()
	expect := []byte{
		84, 105, 127, 84, 105, 126,
		105, 127, 148, 105, 127, 148,
		127, 148, 169, 126, 148, 169,
		84, 105, 126, 84, 105, 126,
		105, 127, 148, 105, 127, 148,
		126, 148, 169, 126, 148, 169,
	}
	if !reflect.DeepEqual(cmatrix, expect) {
		t.Fatalf("Cropped matrix = %v, expect %v", cmatrix, expect)
	}
}

func TestRGBLuminanceSource_Invert(t *testing.T) {
	src := makeRGBLSource(10, 10)
	inv := src.Invert()

	srcm := src.GetMatrix()
	invm := inv.GetMatrix()

	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			i := y*10 + x
			exp := byte(255 - int(srcm[i]))
			if invm[i] != exp {
				t.Fatalf("Inverted matrix[%v] = %v, expect %v", i, invm[i], exp)
			}
		}
	}
}

func TestRGBLuminanceSource_String(t *testing.T) {
	src := makeRGBLSource(10, 10)
	str := src.String()
	expect := "" +
		"####+##+++\n" +
		"###++#+++.\n" +
		"##++++++..\n" +
		"#+++.++...\n" +
		"+++..+... \n" +
		"##++++++..\n" +
		"#+++.++...\n" +
		"+++..+... \n" +
		"++......  \n" +
		"+... ..   \n"
	if str != expect {
		t.Fatalf("String:\n%vexpect:\n%v", str, expect)
	}
}
