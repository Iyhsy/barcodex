package model

import (
	errors "golang.org/x/xerrors"
)

const (
	thumbnailScaleFactor = 2
)

type LuminanceSource interface {
	GetRow(y int, row []byte) ([]byte, error)

	GetMatrix() []byte

	GetWidth() int

	GetHeight() int

	IsCropSupported() bool

	Crop(left, top, width, height int) (LuminanceSource, error)

	IsRotateSupported() bool

	Invert() LuminanceSource

	RotateCounterClockwise() (LuminanceSource, error)

	RotateCounterClockwise45() (LuminanceSource, error)

	String() string
}

type LuminanceSourceBase struct {
	Width  int
	Height int
}

func (this *LuminanceSourceBase) GetWidth() int {
	return this.Width
}

func (this *LuminanceSourceBase) GetHeight() int {
	return this.Height
}

func (this *LuminanceSourceBase) IsCropSupported() bool {
	return false
}

func (this *LuminanceSourceBase) Crop(left, top, width, height int) (LuminanceSource, error) {
	return nil, errors.New("UnsupportedOperationException: This luminance source does not support cropping")
}

func (this *LuminanceSourceBase) IsRotateSupported() bool {
	return false
}

func (this *LuminanceSourceBase) RotateCounterClockwise() (LuminanceSource, error) {
	return nil, errors.New("UnsupportedOperationException: This luminance source does not support rotation by 90 degrees")
}

func (this *LuminanceSourceBase) RotateCounterClockwise45() (LuminanceSource, error) {
	return nil, errors.New("UnsupportedOperationException: This luminance source does not support rotation by 45 degrees")
}

func LuminanceSourceInvert(this LuminanceSource) LuminanceSource {
	return NewInvertedLuminanceSource(this)
}

func LuminanceSourceString(this LuminanceSource) string {
	width := this.GetWidth()
	height := this.GetHeight()
	row := make([]byte, width)
	result := make([]byte, 0, height*(width+1))

	for y := 0; y < height; y++ {
		var e error
		row, e = this.GetRow(y, row)
		if e != nil || len(row) < width {
			return string(result)
		}
		for x := 0; x < width; x++ {
			luminance := row[x] & 0xFF
			var c byte
			if luminance < 0x40 {
				c = '#'
			} else if luminance < 0x80 {
				c = '+'
			} else if luminance < 0xC0 {
				c = '.'
			} else {
				c = ' '
			}
			result = append(result, c)
		}
		result = append(result, '\n')
	}
	return string(result)
}

type InvertedLuminanceSource struct {
	LuminanceSource
}

func NewInvertedLuminanceSource(delegate LuminanceSource) LuminanceSource {
	return &InvertedLuminanceSource{delegate}
}

func (this *InvertedLuminanceSource) GetRow(y int, row []byte) ([]byte, error) {
	var e error
	row, e = this.LuminanceSource.GetRow(y, row)
	if e != nil {
		return row, e
	}
	width := this.GetWidth()
	for i := 0; i < width; i++ {
		row[i] = 255 - (row[i] & 0xff)
	}
	return row, nil
}

func (this *InvertedLuminanceSource) GetMatrix() []byte {
	matrix := this.LuminanceSource.GetMatrix()
	length := this.GetWidth() * this.GetHeight()
	invertedMatrix := make([]byte, length)
	for i := 0; i < length; i++ {
		invertedMatrix[i] = 255 - (matrix[i] & 0xff)
	}
	return invertedMatrix
}

func (this *InvertedLuminanceSource) Crop(left, top, width, height int) (LuminanceSource, error) {
	cropped, e := this.LuminanceSource.Crop(left, top, width, height)
	if e != nil {
		return nil, e
	}
	return NewInvertedLuminanceSource(cropped), nil
}

func (this *InvertedLuminanceSource) Invert() LuminanceSource {
	return this.LuminanceSource
}

func (this *InvertedLuminanceSource) RotateCounterClockwise() (LuminanceSource, error) {
	rotated, e := this.LuminanceSource.RotateCounterClockwise()
	if e != nil {
		return nil, e
	}
	return NewInvertedLuminanceSource(rotated), nil
}

func (this *InvertedLuminanceSource) RotateCounterClockwise45() (LuminanceSource, error) {
	rotated, e := this.LuminanceSource.RotateCounterClockwise45()
	if e != nil {
		return nil, e
	}
	return NewInvertedLuminanceSource(rotated), nil
}

func (this *InvertedLuminanceSource) String() string {
	return LuminanceSourceString(this)
}

type PlanarYUVLuminanceSource struct {
	LuminanceSourceBase
	yuvData    []byte
	dataWidth  int
	dataHeight int
	left       int
	top        int
}

func NewPlanarYUVLuminanceSource(yuvData []byte,
	dataWidth, dataHeight, left, top, width, height int,
	reverseHorizontal bool) (LuminanceSource, error) {

	if left < 0 || top < 0 || width < 0 || height < 0 ||
		left+width > dataWidth || top+height > dataHeight {
		return nil, errors.New("IllegalArgumentException: Crop rectangle does not fit within image data")
	}

	yuvsrc := &PlanarYUVLuminanceSource{
		LuminanceSourceBase{width, height},
		yuvData,
		dataWidth,
		dataHeight,
		left,
		top,
	}
	if reverseHorizontal {
		yuvsrc.reverseHorizontal(width, height)
	}
	return yuvsrc, nil
}

func (this *PlanarYUVLuminanceSource) Invert() LuminanceSource {
	return LuminanceSourceInvert(this)
}

func (this *PlanarYUVLuminanceSource) String() string {
	return LuminanceSourceString(this)
}

func (this *PlanarYUVLuminanceSource) GetRow(y int, row []byte) ([]byte, error) {
	if y < 0 || y >= this.GetHeight() {
		return nil, errors.Errorf("IllegalArgumentException: Requested row is outside the image: %v", y)
	}
	width := this.GetWidth()
	if row == nil || len(row) < width {
		row = make([]byte, width)
	}
	offset := (y+this.top)*this.dataWidth + this.left
	copy(row, this.yuvData[offset:offset+width])
	return row, nil
}

func (this *PlanarYUVLuminanceSource) GetMatrix() []byte {
	width := this.GetWidth()
	height := this.GetHeight()

	if width == this.dataWidth && height == this.dataHeight {
		return this.yuvData
	}

	area := width * height
	matrix := make([]byte, area)
	inputOffset := this.top*this.dataWidth + this.left

	if width == this.dataWidth {
		copy(matrix, this.yuvData[inputOffset:inputOffset+area])
		return matrix
	}

	for y := 0; y < height; y++ {
		outputOffset := y * width
		copy(matrix[outputOffset:], this.yuvData[inputOffset:inputOffset+width])
		inputOffset += this.dataWidth
	}
	return matrix
}

func (this *PlanarYUVLuminanceSource) IsCropSupported() bool {
	return true
}

func (this *PlanarYUVLuminanceSource) Crop(left, top, width, height int) (LuminanceSource, error) {
	if left < 0 || top < 0 || width < 0 || height < 0 ||
		left+width > this.GetWidth() || top+height > this.GetHeight() {
		return nil, errors.New("IllegalArgumentException: Crop rectangle does not fit within image data")
	}
	return NewPlanarYUVLuminanceSource(
		this.yuvData,
		this.dataWidth,
		this.dataHeight,
		this.left+left,
		this.top+top,
		width,
		height,
		false)
}

func (this *PlanarYUVLuminanceSource) RenderThumbnail() []uint {
	width := this.GetThumbnailWidth()
	height := this.GetThumbnailHeight()
	pixels := make([]uint, width*height)
	yuv := this.yuvData
	inputOffset := this.top*this.dataWidth + this.left

	for y := 0; y < height; y++ {
		outputOffset := y * width
		for x := 0; x < width; x++ {
			grey := uint(yuv[inputOffset+x*thumbnailScaleFactor]) & 0xff
			pixels[outputOffset+x] = 0xFF000000 | (grey * 0x00010101)
		}
		inputOffset += this.dataWidth * thumbnailScaleFactor
	}
	return pixels
}

func (this *PlanarYUVLuminanceSource) GetThumbnailWidth() int {
	return this.GetWidth() / thumbnailScaleFactor
}

func (this *PlanarYUVLuminanceSource) GetThumbnailHeight() int {
	return this.GetHeight() / thumbnailScaleFactor
}

func (this *PlanarYUVLuminanceSource) reverseHorizontal(width, height int) {
	yuvData := this.yuvData
	for y, rowStart := 0, this.top*this.dataWidth+this.left; y < height; y, rowStart = y+1, rowStart+this.dataWidth {
		middle := rowStart + width/2
		for x1, x2 := rowStart, rowStart+width-1; x1 < middle; x1, x2 = x1+1, x2-1 {
			yuvData[x1], yuvData[x2] = yuvData[x2], yuvData[x1]
		}
	}
}

type RGBLuminanceSource struct {
	LuminanceSourceBase
	luminances []byte
	dataWidth  int
	dataHeight int
	left       int
	top        int
}

func NewRGBLuminanceSource(width, height int, pixels []int) LuminanceSource {
	dataWidth := width
	dataHeight := height
	left := 0
	top := 0

	size := width * height
	luminances := make([]byte, size)
	for offset := 0; offset < size; offset++ {
		pixel := pixels[offset]
		r := (pixel >> 16) & 0xff
		g2 := (pixel >> 7) & 0x1fe
		b := pixel & 0xff

		luminances[offset] = byte((r + g2 + b) / 4)
	}

	return &RGBLuminanceSource{
		LuminanceSourceBase{width, height},
		luminances,
		dataWidth,
		dataHeight,
		left,
		top,
	}
}

func NewRGBLuminanceSourceFromLuminance(width, height int, luminances []byte) *RGBLuminanceSource {
	return &RGBLuminanceSource{
		LuminanceSourceBase{width, height},
		luminances,
		width,
		height,
		0,
		0,
	}
}

func (this *RGBLuminanceSource) GetRow(y int, row []byte) ([]byte, error) {
	if y < 0 || y >= this.GetHeight() {
		return row, errors.Errorf("IllegalArgumentException: Requested row is outside the image: %d", y)
	}
	width := this.GetWidth()
	if row == nil || len(row) < width {
		row = make([]byte, width)
	}
	offset := (y+this.top)*this.dataWidth + this.left
	copy(row, this.luminances[offset:offset+width])
	return row, nil
}

func (this *RGBLuminanceSource) GetMatrix() []byte {
	width := this.GetWidth()
	height := this.GetHeight()

	if width == this.dataWidth && height == this.dataHeight {
		return this.luminances
	}

	area := width * height
	matrix := make([]byte, area)
	inputOffset := this.top*this.dataWidth + this.left

	if width == this.dataWidth {
		copy(matrix, this.luminances[inputOffset:inputOffset+area])
		return matrix
	}

	for y := 0; y < height; y++ {
		outputOffset := y * width
		copy(matrix[outputOffset:outputOffset+width], this.luminances[inputOffset:inputOffset+width])
		inputOffset += this.dataWidth
	}
	return matrix
}

func (this *RGBLuminanceSource) IsCropSupported() bool {
	return true
}

func (this *RGBLuminanceSource) Crop(left, top, width, height int) (LuminanceSource, error) {
	if left < 0 || top < 0 || width < 0 || height < 0 ||
		left+width > this.GetWidth() || top+height > this.GetHeight() {
		return nil, errors.New("IllegalArgumentException: Crop rectangle does not fit within image data")
	}
	return &RGBLuminanceSource{
		LuminanceSourceBase: LuminanceSourceBase{width, height},
		luminances:          this.luminances,
		dataWidth:           this.dataWidth,
		dataHeight:          this.dataHeight,
		left:                this.left + left,
		top:                 this.top + top,
	}, nil
}

func (this *RGBLuminanceSource) Invert() LuminanceSource {
	return LuminanceSourceInvert(this)
}

func (this *RGBLuminanceSource) String() string {
	return LuminanceSourceString(this)
}
