package model

import (
	"sync"

	errors "golang.org/x/xerrors"
)

const (
	LUMINANCE_BITS    = 5
	LUMINANCE_SHIFT   = 8 - LUMINANCE_BITS
	LUMINANCE_BUCKETS = 1 << LUMINANCE_BITS

	BLOCK_SIZE_POWER  = 3
	BLOCK_SIZE        = 1 << BLOCK_SIZE_POWER
	BLOCK_SIZE_MASK   = BLOCK_SIZE - 1
	MINIMUM_DIMENSION = BLOCK_SIZE * 5
	MIN_DYNAMIC_RANGE = 24
)

type Binarizer interface {
	GetLuminanceSource() LuminanceSource

	GetBlackRow(y int, row *BitArray) (*BitArray, error)

	GetBlackMatrix() (*BitMatrix, error)

	CreateBinarizer(source LuminanceSource) Binarizer

	GetWidth() int
	GetHeight() int
}

type BinaryBitmap struct {
	binarizer Binarizer
	matrix    *BitMatrix
	once      sync.Once
	matrixErr error
}

func NewBinaryBitmap(binarizer Binarizer) (*BinaryBitmap, error) {
	if binarizer == nil {
		return nil, errors.New("IllegalArgumentException: Binarizer must be non-null")
	}
	return &BinaryBitmap{
		binarizer: binarizer,
		matrix:    nil,
		once:      sync.Once{},
		matrixErr: nil,
	}, nil
}

func (this *BinaryBitmap) GetWidth() int {
	return this.binarizer.GetWidth()
}

func (this *BinaryBitmap) GetHeight() int {
	return this.binarizer.GetHeight()
}

func (this *BinaryBitmap) GetBlackRow(y int, row *BitArray) (*BitArray, error) {
	return this.binarizer.GetBlackRow(y, row)
}

func (this *BinaryBitmap) GetBlackMatrix() (*BitMatrix, error) {
	this.once.Do(func() {
		this.matrix, this.matrixErr = this.binarizer.GetBlackMatrix()
		if this.matrix == nil && this.matrixErr == nil {
			this.matrixErr = NewNotFoundException("binarizer returned a nil matrix")
		}
	})
	if this.matrix == nil && this.matrixErr == nil {
		// The closure panicked before assigning anything, which leaves the Once
		// spent with (nil, nil); later callers must not get a nil matrix and
		// nil error. Nothing is cached here so concurrent callers never write
		// outside the Once.
		return nil, NewNotFoundException("binarizer black matrix computation did not complete")
	}
	return this.matrix, this.matrixErr
}

func (this *BinaryBitmap) IsCropSupported() bool {
	return this.binarizer.GetLuminanceSource().IsCropSupported()
}

func (this *BinaryBitmap) Crop(left, top, width, height int) (*BinaryBitmap, error) {
	newSource, e := this.binarizer.GetLuminanceSource().Crop(left, top, width, height)
	if e != nil {
		return nil, e
	}
	return NewBinaryBitmap(this.binarizer.CreateBinarizer(newSource))
}

func (this *BinaryBitmap) IsRotateSupported() bool {
	return this.binarizer.GetLuminanceSource().IsRotateSupported()
}

func (this *BinaryBitmap) RotateCounterClockwise() (*BinaryBitmap, error) {
	newSource, e := this.binarizer.GetLuminanceSource().RotateCounterClockwise()
	if e != nil {
		return nil, e
	}
	return NewBinaryBitmap(this.binarizer.CreateBinarizer(newSource))
}

func (this *BinaryBitmap) RotateCounterClockwise45() (*BinaryBitmap, error) {
	newSource, e := this.binarizer.GetLuminanceSource().RotateCounterClockwise45()
	if e != nil {
		return nil, e
	}
	return NewBinaryBitmap(this.binarizer.CreateBinarizer(newSource))
}

func (this *BinaryBitmap) String() string {
	matrix, e := this.GetBlackMatrix()
	if e != nil {
		if _, ok := e.(NotFoundException); ok {
			return ""
		}
		return e.Error()
	}
	return matrix.String()
}

type GlobalHistogramBinarizer struct {
	source     LuminanceSource
	luminances []byte
	buckets    []int
	mu         sync.Mutex
}

func NewGlobalHistgramBinarizer(source LuminanceSource) Binarizer {
	return &GlobalHistogramBinarizer{
		source:     source,
		luminances: []byte{},
		buckets:    make([]int, LUMINANCE_BUCKETS),
	}
}

func (this *GlobalHistogramBinarizer) GetLuminanceSource() LuminanceSource {
	return this.source
}

func (this *GlobalHistogramBinarizer) GetWidth() int {
	return this.source.GetWidth()
}

func (this *GlobalHistogramBinarizer) GetHeight() int {
	return this.source.GetHeight()
}

func (this *GlobalHistogramBinarizer) GetBlackRow(y int, row *BitArray) (*BitArray, error) {
	this.mu.Lock()
	defer this.mu.Unlock()
	source := this.GetLuminanceSource()
	width := source.GetWidth()
	if row == nil || row.GetSize() < width {
		row = NewBitArray(width)
	} else {
		row.Clear()
	}

	this.initArrays(width)
	localLuminances, e := source.GetRow(y, this.luminances)
	if e != nil {
		return nil, e
	}
	localBuckets := this.buckets
	for x := 0; x < width; x++ {
		localBuckets[(localLuminances[x]&0xff)>>LUMINANCE_SHIFT]++
	}
	blackPoint, e := this.estimateBlackPoint(localBuckets)
	if e != nil {
		return nil, e
	}

	if width < 3 {

		for x := 0; x < width; x++ {
			if int(localLuminances[x]&0xff) < blackPoint {
				row.Set(x)
			}
		}
	} else {
		left := int(localLuminances[0] & 0xff)
		center := int(localLuminances[1] & 0xff)
		for x := 1; x < width-1; x++ {
			right := int(localLuminances[x+1] & 0xff)

			if ((center*4)-left-right)/2 < blackPoint {
				row.Set(x)
			}
			left = center
			center = right
		}
	}
	return row, nil
}

func (this *GlobalHistogramBinarizer) GetBlackMatrix() (*BitMatrix, error) {
	this.mu.Lock()
	defer this.mu.Unlock()
	source := this.GetLuminanceSource()
	width := source.GetWidth()
	height := source.GetHeight()
	matrix, e := NewBitMatrix(width, height)
	if e != nil {
		return nil, e
	}

	this.initArrays(width)
	localBuckets := this.buckets
	for y := 1; y < 5; y++ {
		row := height * y / 5
		localLuminances, e := source.GetRow(row, this.luminances)
		if e != nil {
			return nil, e
		}
		right := (width * 4) / 5
		for x := width / 5; x < right; x++ {
			pixel := localLuminances[x] & 0xff
			localBuckets[pixel>>LUMINANCE_SHIFT]++
		}
	}
	blackPoint, e := this.estimateBlackPoint(localBuckets)
	if e != nil {
		return nil, e
	}

	localLuminances := source.GetMatrix()
	for y := 0; y < height; y++ {
		offset := y * width
		for x := 0; x < width; x++ {
			pixel := int(localLuminances[offset+x] & 0xff)
			if pixel < blackPoint {
				matrix.Set(x, y)
			}
		}
	}

	return matrix, nil
}

func (this *GlobalHistogramBinarizer) CreateBinarizer(source LuminanceSource) Binarizer {
	return NewGlobalHistgramBinarizer(source)
}

func (this *GlobalHistogramBinarizer) initArrays(luminanceSize int) {
	if len(this.luminances) < luminanceSize {
		this.luminances = make([]byte, luminanceSize)
	}
	for x := 0; x < LUMINANCE_BUCKETS; x++ {
		this.buckets[x] = 0
	}
}

func (this *GlobalHistogramBinarizer) estimateBlackPoint(buckets []int) (int, error) {

	numBuckets := len(buckets)
	maxBucketCount := 0
	firstPeak := 0
	firstPeakSize := 0
	for x := 0; x < numBuckets; x++ {
		if buckets[x] > firstPeakSize {
			firstPeak = x
			firstPeakSize = buckets[x]
		}
		if buckets[x] > maxBucketCount {
			maxBucketCount = buckets[x]
		}
	}

	secondPeak := 0
	secondPeakScore := 0
	for x := 0; x < numBuckets; x++ {
		distanceToBiggest := x - firstPeak

		score := buckets[x] * distanceToBiggest * distanceToBiggest
		if score > secondPeakScore {
			secondPeak = x
			secondPeakScore = score
		}
	}

	if firstPeak > secondPeak {
		firstPeak, secondPeak = secondPeak, firstPeak
	}

	if secondPeak-firstPeak <= numBuckets/16 {
		return 0, NewNotFoundException()
	}

	bestValley := secondPeak - 1
	bestValleyScore := -1
	for x := secondPeak - 1; x > firstPeak; x-- {
		fromFirst := x - firstPeak
		score := fromFirst * fromFirst * (secondPeak - x) * (maxBucketCount - buckets[x])
		if score > bestValleyScore {
			bestValley = x
			bestValleyScore = score
		}
	}

	return bestValley << LUMINANCE_SHIFT, nil
}

type HybridBinarizer struct {
	*GlobalHistogramBinarizer
	matrix    *BitMatrix
	once      sync.Once
	matrixErr error
}

func NewHybridBinarizer(source LuminanceSource) Binarizer {
	return &HybridBinarizer{
		GlobalHistogramBinarizer: NewGlobalHistgramBinarizer(source).(*GlobalHistogramBinarizer),
		matrix:                   nil,
		once:                     sync.Once{},
		matrixErr:                nil,
	}
}

func (this *HybridBinarizer) GetBlackMatrix() (*BitMatrix, error) {
	this.once.Do(func() {
		source := this.GetLuminanceSource()
		width := source.GetWidth()
		height := source.GetHeight()
		if width >= MINIMUM_DIMENSION && height >= MINIMUM_DIMENSION {
			luminances := source.GetMatrix()
			subWidth := width >> BLOCK_SIZE_POWER
			if (width & BLOCK_SIZE_MASK) != 0 {
				subWidth++
			}
			subHeight := height >> BLOCK_SIZE_POWER
			if (height & BLOCK_SIZE_MASK) != 0 {
				subHeight++
			}
			blackPoints := this.calculateBlackPoints(luminances, subWidth, subHeight, width, height)

			newMatrix, err := NewBitMatrix(width, height)
			if err != nil {
				this.matrixErr = err
				return
			}
			this.calculateThresholdForBlock(luminances, subWidth, subHeight, width, height, blackPoints, newMatrix)
			this.matrix = newMatrix
		} else {

			newMatrix, e := this.GlobalHistogramBinarizer.GetBlackMatrix()
			if e != nil {
				this.matrixErr = e
				return
			}
			this.matrix = newMatrix
		}
	})
	if this.matrix == nil && this.matrixErr == nil {
		// Same as BinaryBitmap.GetBlackMatrix: a panic inside the Once must not
		// poison every later call with a (nil, nil) result.
		return nil, NewNotFoundException("black matrix computation did not complete")
	}
	return this.matrix, this.matrixErr
}

func (this *HybridBinarizer) CreateBinarizer(source LuminanceSource) Binarizer {
	return NewHybridBinarizer(source)
}

func (this *HybridBinarizer) calculateThresholdForBlock(
	luminances []byte, subWidth, subHeight, width, height int, blackPoints []int, matrix *BitMatrix) {
	maxYOffset := height - BLOCK_SIZE
	maxXOffset := width - BLOCK_SIZE
	for y := 0; y < subHeight; y++ {
		yoffset := y << BLOCK_SIZE_POWER
		if yoffset > maxYOffset {
			yoffset = maxYOffset
		}
		top := this.cap(y, 2, subHeight-3)
		for x := 0; x < subWidth; x++ {
			xoffset := x << BLOCK_SIZE_POWER
			if xoffset > maxXOffset {
				xoffset = maxXOffset
			}
			left := this.cap(x, 2, subWidth-3)
			sum := 0
			for z := -2; z <= 2; z++ {
				blackRow := (top+z)*subWidth + left
				sum += blackPoints[blackRow-2] + blackPoints[blackRow-1] + blackPoints[blackRow] +
					blackPoints[blackRow+1] + blackPoints[blackRow+2]
			}
			average := sum / 25
			this.thresholdBlock(luminances, xoffset, yoffset, average, width, matrix)
		}
	}
}

func (this *HybridBinarizer) cap(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func (this *HybridBinarizer) thresholdBlock(luminances []byte, xoffset, yoffset, threshold, stride int, matrix *BitMatrix) {
	// xoffset+7 <= width-1 always holds, so an 8-pixel run never leaves the
	// row; it can straddle two 32-bit words, in which case the overflow bits
	// land in word i+1.
	for y, offset := 0, yoffset*stride+xoffset; y < BLOCK_SIZE; y, offset = y+1, offset+stride {
		var mask uint32
		for x := 0; x < BLOCK_SIZE; x++ {
			if int(luminances[offset+x]&0xFF) <= threshold {
				mask |= 1 << uint(x)
			}
		}
		if mask == 0 {
			continue
		}
		row := matrix.bits[(yoffset+y)*matrix.rowSize:]
		i := xoffset >> 5
		shift := uint(xoffset & 31)
		row[i] |= mask << shift
		if shift > 32-BLOCK_SIZE {
			row[i+1] |= mask >> (32 - shift)
		}
	}
}

// blackPoints is one flat slice indexed y*subWidth+x; a [][]int would cost one
// allocation per block row (77 for a 792x605 image).
func (this *HybridBinarizer) calculateBlackPoints(luminances []byte, subWidth, subHeight, width, height int) []int {
	maxYOffset := height - BLOCK_SIZE
	maxXOffset := width - BLOCK_SIZE
	blackPoints := make([]int, subWidth*subHeight)
	for y := 0; y < subHeight; y++ {
		row := y * subWidth
		prevRow := row - subWidth
		yoffset := y << BLOCK_SIZE_POWER
		if yoffset > maxYOffset {
			yoffset = maxYOffset
		}
		for x := 0; x < subWidth; x++ {
			xoffset := x << BLOCK_SIZE_POWER
			if xoffset > maxXOffset {
				xoffset = maxXOffset
			}
			sum := 0
			min := 0xFF
			max := 0
			for yy, offset := 0, yoffset*width+xoffset; yy < BLOCK_SIZE; yy, offset = yy+1, offset+width {
				for xx := 0; xx < BLOCK_SIZE; xx++ {
					pixel := int(luminances[offset+xx] & 0xFF)
					sum += pixel

					if pixel < min {
						min = pixel
					}
					if pixel > max {
						max = pixel
					}
				}

				if max-min > MIN_DYNAMIC_RANGE {

					for yy, offset = yy+1, offset+width; yy < BLOCK_SIZE; yy, offset = yy+1, offset+width {
						for xx := 0; xx < BLOCK_SIZE; xx++ {
							sum += int(luminances[offset+xx] & 0xFF)
						}
					}
				}
			}

			average := sum >> (BLOCK_SIZE_POWER * 2)
			if max-min <= MIN_DYNAMIC_RANGE {

				average = min / 2

				if y > 0 && x > 0 {

					averageNeighborBlackPoint :=
						(blackPoints[prevRow+x] + (2 * blackPoints[row+x-1]) + blackPoints[prevRow+x-1]) / 4
					if min < averageNeighborBlackPoint {
						average = averageNeighborBlackPoint
					}
				}
			}
			blackPoints[row+x] = average
		}
	}
	return blackPoints
}
