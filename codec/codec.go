package codec

import (
	"fmt"
	"github.com/Iyhsy/barcodex/model"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/ianaindex"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/encoding/unicode"
	errors "golang.org/x/xerrors"
	"math"
	"strings"
	"sync"
)

const (
	whiteRectangleDetector_INIT_SIZE = 10
	whiteRectangleDetector_CORR      = 1
)

type BitSource struct {
	bytes      []byte
	byteOffset int
	bitOffset  int
}

func NewBitSource(bytes []byte) *BitSource {
	return &BitSource{
		bytes: bytes,
	}
}

func (this *BitSource) GetBitOffset() int {
	return this.bitOffset
}

func (this *BitSource) GetByteOffset() int {
	return this.byteOffset
}

func (this *BitSource) ReadBits(numBits int) (int, error) {
	if numBits < 1 || numBits > 32 || numBits > this.Available() {
		return 0, errors.Errorf("IllegalArgumentException: %v", numBits)
	}

	result := 0

	if this.bitOffset > 0 {
		bitsLeft := 8 - this.bitOffset
		toRead := bitsLeft
		if numBits < bitsLeft {
			toRead = numBits
		}
		bitsToNotRead := uint(bitsLeft - toRead)
		mask := byte((0xFF >> uint(8-toRead)) << bitsToNotRead)
		result = int(this.bytes[this.byteOffset]&mask) >> bitsToNotRead
		numBits -= toRead
		this.bitOffset += toRead
		if this.bitOffset == 8 {
			this.bitOffset = 0
			this.byteOffset++
		}
	}

	if numBits > 0 {
		for numBits >= 8 {
			result = (result << 8) | int(this.bytes[this.byteOffset]&0xFF)
			this.byteOffset++
			numBits -= 8
		}

		if numBits > 0 {
			bitsToNotRead := uint(8 - numBits)
			mask := byte((0xFF >> bitsToNotRead) << bitsToNotRead)
			result = (result << uint(numBits)) | int((this.bytes[this.byteOffset]&mask)>>bitsToNotRead)
			this.bitOffset += numBits
		}
	}

	return result, nil
}

func (this *BitSource) Available() int {
	return 8*(len(this.bytes)-this.byteOffset) - this.bitOffset
}

type CharacterSetECI struct {
	values             []int
	charset            encoding.Encoding
	name               string
	otherEncodingNames []string
}

var (
	valueToECI = map[int]*CharacterSetECI{}
	nameToECI  = map[string]*CharacterSetECI{}

	asciiEnc, _   = ianaindex.IANA.Encoding("US-ASCII")
	utf16beEnc, _ = ianaindex.IANA.Encoding("UTF-16BE")

	ECICp437    = newCharsetECI([]int{0, 2}, charmap.CodePage437, "Cp437")
	ECIISO88591 = newCharsetECI([]int{1, 3}, charmap.ISO8859_1, "ISO-8859-1", "ISO8859_1")
	ECIISO88592 = newCharsetECI([]int{4}, charmap.ISO8859_2, "ISO-8859-2", "ISO8859_2")
	ECIISO88593 = newCharsetECI([]int{5}, charmap.ISO8859_3, "ISO-8859-3", "ISO8859_3")
	ECIISO88594 = newCharsetECI([]int{6}, charmap.ISO8859_4, "ISO-8859-4", "ISO8859_4")
	ECIISO88595 = newCharsetECI([]int{7}, charmap.ISO8859_5, "ISO-8859-5", "ISO8859_5")

	ECIISO88597 = newCharsetECI([]int{9}, charmap.ISO8859_7, "ISO-8859-7", "ISO8859_7")

	ECIISO88599 = newCharsetECI([]int{11}, charmap.ISO8859_9, "ISO-8859-9", "ISO8859_9")

	ECIISO885913 = newCharsetECI([]int{15}, charmap.ISO8859_13, "ISO-8859-13", "ISO8859_13")

	ECIISO885915          = newCharsetECI([]int{17}, charmap.ISO8859_15, "ISO-8859-15", "ISO8859_15")
	ECIISO885916          = newCharsetECI([]int{18}, charmap.ISO8859_16, "ISO-8859-16", "ISO8859_16")
	ECISJIS               = newCharsetECI([]int{20}, japanese.ShiftJIS, "Shift_JIS", "SJIS")
	ECICp1250             = newCharsetECI([]int{21}, charmap.Windows1250, "windows-1250", "Cp1250")
	ECICp1251             = newCharsetECI([]int{22}, charmap.Windows1251, "windows-1251", "Cp1251")
	ECICp1252             = newCharsetECI([]int{23}, charmap.Windows1252, "windows-1252", "Cp1252")
	ECICp1256             = newCharsetECI([]int{24}, charmap.Windows1256, "windows-1256", "Cp1256")
	ECIUnicodeBigUnmarked = newCharsetECI([]int{25}, utf16beEnc, "UTF-16BE", "UnicodeBig", "UnicodeBigUnmarked")
	ECIUTF8               = newCharsetECI([]int{26}, unicode.UTF8, "UTF-8", "UTF8")
	ECIASCII              = newCharsetECI([]int{27, 170}, asciiEnc, "ASCII", "US-ASCII")
	ECIBig5               = newCharsetECI([]int{28}, traditionalchinese.Big5, "Big5")
	ECIGB18030            = newCharsetECI([]int{29}, simplifiedchinese.GB18030, "GB18030", "GB2312", "EUC_CN", "GBK")
	ECIEUCKR              = newCharsetECI([]int{30}, korean.EUCKR, "EUC-KR", "EUC_KR")
)

func newCharsetECI(values []int, charset encoding.Encoding, encodingNames ...string) *CharacterSetECI {
	c := &CharacterSetECI{
		values:             values,
		charset:            charset,
		name:               encodingNames[0],
		otherEncodingNames: encodingNames[1:],
	}
	for _, val := range values {
		valueToECI[val] = c
	}
	for _, name := range encodingNames {
		nameToECI[name] = c
	}
	iananame, _ := ianaindex.IANA.Name(charset)
	nameToECI[iananame] = c
	return c
}

func (this *CharacterSetECI) GetValue() int {
	return this.values[0]
}

func (this *CharacterSetECI) Name() string {
	return this.name
}

func (this *CharacterSetECI) GetCharset() encoding.Encoding {
	return this.charset
}

func GetCharacterSetECI(charset encoding.Encoding) (*CharacterSetECI, bool) {
	name, err := ianaindex.IANA.Name(charset)
	if err != nil {
		return nil, false
	}
	eci, ok := nameToECI[name]
	return eci, ok
}

func GetCharacterSetECIByValue(value int) (*CharacterSetECI, error) {
	if value < 0 || value >= 900 {
		return nil, model.NewFormatException()
	}
	eci, ok := valueToECI[value]
	if !ok {
		return nil, model.NewFormatException("ECI value %d is not registered", value)
	}
	return eci, nil
}

func GetCharacterSetECIByName(name string) (*CharacterSetECI, bool) {
	eci, ok := nameToECI[name]
	return eci, ok
}

var (
	PlatformDefaultEncoding = unicode.UTF8
	ShiftJISCharset         = japanese.ShiftJIS
	GB2312Charset           = simplifiedchinese.GB18030
	EUCJP                   = japanese.EUCJP
)

func GuessEncoding(bytes []byte, hints model.DecodeHints) (string, error) {
	c, err := GuessCharset(bytes, hints)
	if err != nil {
		return "", err
	}
	if c == ShiftJISCharset {
		return "SJIS", nil
	} else if c == unicode.UTF8 {
		return "UTF8", nil
	} else if c == charmap.ISO8859_1 {
		return "ISO8859_1", nil
	}
	return ianaindex.IANA.Name(c)
}

func GuessCharset(bytes []byte, hints model.DecodeHints) (encoding.Encoding, error) {
	if hint, ok := hints[model.DecodeHintCharacterSet]; ok {
		if charset, ok := hint.(encoding.Encoding); ok {
			return charset, nil
		}
		name := fmt.Sprintf("%v", hint)
		if eci, ok := GetCharacterSetECIByName(name); ok {
			return eci.GetCharset(), nil
		}

		return ianaindex.IANA.Encoding(name)
	}

	if len(bytes) > 2 {
		if bytes[0] == 0xfe && bytes[1] == 0xff {
			return unicode.UTF16(unicode.BigEndian, unicode.UseBOM), nil
		}
		if bytes[0] == 0xff && bytes[1] == 0xfe {
			return unicode.UTF16(unicode.LittleEndian, unicode.UseBOM), nil
		}
	}

	length := len(bytes)
	canBeISO88591 := true
	canBeShiftJIS := true
	canBeUTF8 := true
	utf8BytesLeft := 0
	utf2BytesChars := 0
	utf3BytesChars := 0
	utf4BytesChars := 0
	sjisBytesLeft := 0
	sjisKatakanaChars := 0
	sjisCurKatakanaWordLength := 0
	sjisCurDoubleBytesWordLength := 0
	sjisMaxKatakanaWordLength := 0
	sjisMaxDoubleBytesWordLength := 0
	isoHighOther := 0

	utf8bom := len(bytes) > 3 &&
		bytes[0] == 0xEF &&
		bytes[1] == 0xBB &&
		bytes[2] == 0xBF

	for i := 0; i < length && (canBeISO88591 || canBeShiftJIS || canBeUTF8); i++ {

		value := bytes[i] & 0xFF

		if canBeUTF8 {
			if utf8BytesLeft > 0 {
				if (value & 0x80) == 0 {
					canBeUTF8 = false
				} else {
					utf8BytesLeft--
				}
			} else if (value & 0x80) != 0 {
				if (value & 0x40) == 0 {
					canBeUTF8 = false
				} else {
					utf8BytesLeft++
					if (value & 0x20) == 0 {
						utf2BytesChars++
					} else {
						utf8BytesLeft++
						if (value & 0x10) == 0 {
							utf3BytesChars++
						} else {
							utf8BytesLeft++
							if (value & 0x08) == 0 {
								utf4BytesChars++
							} else {
								canBeUTF8 = false
							}
						}
					}
				}
			}
		}

		if canBeISO88591 {
			if value > 0x7F && value < 0xA0 {
				canBeISO88591 = false
			} else if value > 0x9F && (value < 0xC0 || value == 0xD7 || value == 0xF7) {
				isoHighOther++
			}
		}

		if canBeShiftJIS {
			if sjisBytesLeft > 0 {
				if value < 0x40 || value == 0x7F || value > 0xFC {
					canBeShiftJIS = false
				} else {
					sjisBytesLeft--
				}
			} else if value == 0x80 || value == 0xA0 || value > 0xEF {
				canBeShiftJIS = false
			} else if value > 0xA0 && value < 0xE0 {
				sjisKatakanaChars++
				sjisCurDoubleBytesWordLength = 0
				sjisCurKatakanaWordLength++
				if sjisCurKatakanaWordLength > sjisMaxKatakanaWordLength {
					sjisMaxKatakanaWordLength = sjisCurKatakanaWordLength
				}
			} else if value > 0x7F {
				sjisBytesLeft++

				sjisCurKatakanaWordLength = 0
				sjisCurDoubleBytesWordLength++
				if sjisCurDoubleBytesWordLength > sjisMaxDoubleBytesWordLength {
					sjisMaxDoubleBytesWordLength = sjisCurDoubleBytesWordLength
				}
			} else {

				sjisCurKatakanaWordLength = 0
				sjisCurDoubleBytesWordLength = 0
			}
		}
	}

	if canBeUTF8 && utf8BytesLeft > 0 {
		canBeUTF8 = false
	}
	if canBeShiftJIS && sjisBytesLeft > 0 {
		canBeShiftJIS = false
	}

	if canBeUTF8 && (utf8bom || utf2BytesChars+utf3BytesChars+utf4BytesChars > 0) {
		return unicode.UTF8, nil
	}

	if canBeShiftJIS && (sjisMaxKatakanaWordLength >= 3 || sjisMaxDoubleBytesWordLength >= 3) {
		return ShiftJISCharset, nil
	}

	if canBeISO88591 && canBeShiftJIS {
		if (sjisMaxKatakanaWordLength == 2 && sjisKatakanaChars == 2) || isoHighOther*10 >= length {
			return ShiftJISCharset, nil
		}
		return charmap.ISO8859_1, nil
	}

	if canBeISO88591 {
		return charmap.ISO8859_1, nil
	}
	if canBeShiftJIS {
		return ShiftJISCharset, nil
	}
	if canBeUTF8 {
		return unicode.UTF8, nil
	}

	return PlatformDefaultEncoding, nil
}

type WhiteRectangleDetector struct {
	image     *model.BitMatrix
	height    int
	width     int
	leftInit  int
	rightInit int
	downInit  int
	upInit    int
}

func NewWhiteRectangleDetectorFromImage(image *model.BitMatrix) (*WhiteRectangleDetector, error) {
	return NewWhiteRectangleDetector(
		image, whiteRectangleDetector_INIT_SIZE, image.GetWidth()/2, image.GetHeight()/2)
}

func NewWhiteRectangleDetector(image *model.BitMatrix, initSize, x, y int) (*WhiteRectangleDetector, error) {
	halfsize := initSize / 2
	d := &WhiteRectangleDetector{
		image:     image,
		height:    image.GetHeight(),
		width:     image.GetWidth(),
		leftInit:  x - halfsize,
		rightInit: x + halfsize,
		upInit:    y - halfsize,
		downInit:  y + halfsize,
	}
	if d.upInit < 0 || d.leftInit < 0 || d.downInit >= d.height || d.rightInit >= d.width {
		return nil, model.NewNotFoundException()
	}
	return d, nil
}

func (this *WhiteRectangleDetector) Detect() ([]model.ResultPoint, error) {
	left := this.leftInit
	right := this.rightInit
	up := this.upInit
	down := this.downInit
	sizeExceeded := false
	aBlackPointFoundOnBorder := true

	atLeastOneBlackPointFoundOnRight := false
	atLeastOneBlackPointFoundOnBottom := false
	atLeastOneBlackPointFoundOnLeft := false
	atLeastOneBlackPointFoundOnTop := false

	for aBlackPointFoundOnBorder {

		aBlackPointFoundOnBorder = false

		rightBorderNotWhite := true
		for (rightBorderNotWhite || !atLeastOneBlackPointFoundOnRight) && right < this.width {
			rightBorderNotWhite = this.containsBlackPoint(up, down, right, false)
			if rightBorderNotWhite {
				right++
				aBlackPointFoundOnBorder = true
				atLeastOneBlackPointFoundOnRight = true
			} else if !atLeastOneBlackPointFoundOnRight {
				right++
			}
		}

		if right >= this.width {
			sizeExceeded = true
			break
		}

		bottomBorderNotWhite := true
		for (bottomBorderNotWhite || !atLeastOneBlackPointFoundOnBottom) && down < this.height {
			bottomBorderNotWhite = this.containsBlackPoint(left, right, down, true)
			if bottomBorderNotWhite {
				down++
				aBlackPointFoundOnBorder = true
				atLeastOneBlackPointFoundOnBottom = true
			} else if !atLeastOneBlackPointFoundOnBottom {
				down++
			}
		}

		if down >= this.height {
			sizeExceeded = true
			break
		}

		leftBorderNotWhite := true
		for (leftBorderNotWhite || !atLeastOneBlackPointFoundOnLeft) && left >= 0 {
			leftBorderNotWhite = this.containsBlackPoint(up, down, left, false)
			if leftBorderNotWhite {
				left--
				aBlackPointFoundOnBorder = true
				atLeastOneBlackPointFoundOnLeft = true
			} else if !atLeastOneBlackPointFoundOnLeft {
				left--
			}
		}

		if left < 0 {
			sizeExceeded = true
			break
		}

		topBorderNotWhite := true
		for (topBorderNotWhite || !atLeastOneBlackPointFoundOnTop) && up >= 0 {
			topBorderNotWhite = this.containsBlackPoint(left, right, up, true)
			if topBorderNotWhite {
				up--
				aBlackPointFoundOnBorder = true
				atLeastOneBlackPointFoundOnTop = true
			} else if !atLeastOneBlackPointFoundOnTop {
				up--
			}
		}

		if up < 0 {
			sizeExceeded = true
			break
		}

	}

	if !sizeExceeded {

		maxSize := right - left

		var z model.ResultPoint
		for i := 1; z == nil && i < maxSize; i++ {
			z = this.getBlackPointOnSegment(left, down-i, left+i, down)
		}

		if z == nil {
			return nil, model.NewNotFoundException("no black point on left-down")
		}

		var t model.ResultPoint

		for i := 1; t == nil && i < maxSize; i++ {
			t = this.getBlackPointOnSegment(left, up+i, left+i, up)
		}

		if t == nil {
			return nil, model.NewNotFoundException("no black point on left-up")
		}

		var x model.ResultPoint

		for i := 1; x == nil && i < maxSize; i++ {
			x = this.getBlackPointOnSegment(right, up+i, right-i, up)
		}

		if x == nil {
			return nil, model.NewNotFoundException("no black point on right-up")
		}

		var y model.ResultPoint

		for i := 1; y == nil && i < maxSize; i++ {
			y = this.getBlackPointOnSegment(right, down-i, right-i, down)
		}

		if y == nil {
			return nil, model.NewNotFoundException("no black point on right-down")
		}

		return this.centerEdges(y, z, x, t), nil
	}

	return nil, model.NewNotFoundException()
}

func (this *WhiteRectangleDetector) getBlackPointOnSegment(aX, aY, bX, bY int) model.ResultPoint {
	dist := Round(DistanceInt(aX, aY, bX, bY))
	xStep := float64(bX-aX) / float64(dist)
	yStep := float64(bY-aY) / float64(dist)

	for i := 0; i < dist; i++ {
		x := Round(float64(aX) + float64(i)*xStep)
		y := Round(float64(aY) + float64(i)*yStep)
		if this.image.Get(x, y) {
			return model.NewResultPoint(float64(x), float64(y))
		}
	}
	return nil
}

func (this *WhiteRectangleDetector) centerEdges(y, z, x, t model.ResultPoint) []model.ResultPoint {

	yi := y.GetX()
	yj := y.GetY()
	zi := z.GetX()
	zj := z.GetY()
	xi := x.GetX()
	xj := x.GetY()
	ti := t.GetX()
	tj := t.GetY()

	if yi < float64(this.width)/2.0 {
		return []model.ResultPoint{
			model.NewResultPoint(ti-whiteRectangleDetector_CORR, tj+whiteRectangleDetector_CORR),
			model.NewResultPoint(zi+whiteRectangleDetector_CORR, zj+whiteRectangleDetector_CORR),
			model.NewResultPoint(xi-whiteRectangleDetector_CORR, xj-whiteRectangleDetector_CORR),
			model.NewResultPoint(yi+whiteRectangleDetector_CORR, yj-whiteRectangleDetector_CORR),
		}
	} else {
		return []model.ResultPoint{
			model.NewResultPoint(ti+whiteRectangleDetector_CORR, tj+whiteRectangleDetector_CORR),
			model.NewResultPoint(zi+whiteRectangleDetector_CORR, zj-whiteRectangleDetector_CORR),
			model.NewResultPoint(xi-whiteRectangleDetector_CORR, xj+whiteRectangleDetector_CORR),
			model.NewResultPoint(yi-whiteRectangleDetector_CORR, yj-whiteRectangleDetector_CORR),
		}
	}
}

func (this *WhiteRectangleDetector) containsBlackPoint(a, b, fixed int, horizontal bool) bool {

	if horizontal {
		for x := a; x <= b; x++ {
			if this.image.Get(x, fixed) {
				return true
			}
		}
	} else {
		for y := a; y <= b; y++ {
			if this.image.Get(fixed, y) {
				return true
			}
		}
	}

	return false
}

type GridSampler interface {
	SampleGrid(image *model.BitMatrix, dimensionX, dimensionY int,
		p1ToX, p1ToY, p2ToX, p2ToY, p3ToX, p3ToY, p4ToX, p4ToY float64,
		p1FromX, p1FromY, p2FromX, p2FromY, p3FromX, p3FromY, p4FromX, p4FromY float64) (*model.BitMatrix, error)

	SampleGridWithTransform(image *model.BitMatrix,
		dimensionX, dimensionY int, transform *PerspectiveTransform) (*model.BitMatrix, error)
}

var (
	gridSamplerMu sync.RWMutex
	gridSampler   GridSampler = NewDefaultGridSampler()
)

func SetGridSampler(newGridSampler GridSampler) {
	gridSamplerMu.Lock()
	gridSampler = newGridSampler
	gridSamplerMu.Unlock()
}

func GetGridSampler() GridSampler {
	gridSamplerMu.RLock()
	s := gridSampler
	gridSamplerMu.RUnlock()
	return s
}

func CheckAndNudgePoints(image *model.BitMatrix, points []float64) error {
	width := image.GetWidth()
	height := image.GetHeight()

	nudged := true
	maxOffset := len(points) - 1
	for offset := 0; offset < maxOffset && nudged; offset += 2 {
		x := int(points[offset])
		y := int(points[offset+1])
		if math.IsNaN(points[offset]) || math.IsNaN(points[offset+1]) ||
			math.IsInf(points[offset], 0) || math.IsInf(points[offset+1], 0) {
			return model.NewNotFoundException(
				"(w, h) = (%v, %v),  (x, y) = (%v, %v)", width, height, x, y)
		}
		if x < -1 || x > width || y < -1 || y > height {
			return model.NewNotFoundException(
				"(w, h) = (%v, %v),  (x, y) = (%v, %v)", width, height, x, y)
		}
		nudged = false
		if x == -1 {
			points[offset] = 0.0
			nudged = true
		} else if x == width {
			points[offset] = float64(width - 1)
			nudged = true
		}
		if y == -1 {
			points[offset+1] = 0.0
			nudged = true
		} else if y == height {
			points[offset+1] = float64(height - 1)
			nudged = true
		}
	}

	nudged = true
	for offset := len(points) - 2; offset >= 0 && nudged; offset -= 2 {
		x := int(points[offset])
		y := int(points[offset+1])
		if math.IsNaN(points[offset]) || math.IsNaN(points[offset+1]) ||
			math.IsInf(points[offset], 0) || math.IsInf(points[offset+1], 0) {
			return model.NewNotFoundException(
				"(w, h) = (%v, %v),  (x, y) = (%v, %v)", width, height, x, y)
		}
		if x < -1 || x > width || y < -1 || y > height {
			return model.NewNotFoundException(
				"(w, h) = (%v, %v),  (x, y) = (%v, %v)", width, height, x, y)
		}
		nudged = false
		if x == -1 {
			points[offset] = 0.0
			nudged = true
		} else if x == width {
			points[offset] = float64(width - 1)
			nudged = true
		}
		if y == -1 {
			points[offset+1] = 0.0
			nudged = true
		} else if y == height {
			points[offset+1] = float64(height - 1)
			nudged = true
		}
	}
	return nil
}

type DefaultGridSampler struct{}

func NewDefaultGridSampler() GridSampler {
	return DefaultGridSampler{}
}

func (s DefaultGridSampler) SampleGrid(image *model.BitMatrix, dimensionX, dimensionY int,
	p1ToX, p1ToY, p2ToX, p2ToY, p3ToX, p3ToY, p4ToX, p4ToY float64,
	p1FromX, p1FromY, p2FromX, p2FromY, p3FromX, p3FromY, p4FromX, p4FromY float64) (*model.BitMatrix, error) {

	transform := QuadrilateralToQuadrilateral(
		p1ToX, p1ToY, p2ToX, p2ToY, p3ToX, p3ToY, p4ToX, p4ToY,
		p1FromX, p1FromY, p2FromX, p2FromY, p3FromX, p3FromY, p4FromX, p4FromY)

	return s.SampleGridWithTransform(image, dimensionX, dimensionY, transform)
}

func (s DefaultGridSampler) SampleGridWithTransform(image *model.BitMatrix,
	dimensionX, dimensionY int, transform *PerspectiveTransform) (*model.BitMatrix, error) {

	if dimensionX <= 0 || dimensionY <= 0 {
		return nil, model.NewNotFoundException("dimensions X, Y = %v, %v", dimensionX, dimensionY)
	}
	bits, _ := model.NewBitMatrix(dimensionX, dimensionY)
	points := make([]float64, 2*dimensionX)
	for y := 0; y < dimensionY; y++ {
		max := len(points)
		iValue := float64(y) + 0.5
		for x := 0; x < max; x += 2 {
			points[x] = float64(x/2) + 0.5
			points[x+1] = iValue
		}
		transform.TransformPoints(points)

		e := CheckAndNudgePoints(image, points)
		if e != nil {
			return nil, model.WrapNotFoundException(e)
		}
		width := image.GetWidth()
		height := image.GetHeight()
		for x := 0; x < max; x += 2 {
			if math.IsNaN(points[x]) || math.IsNaN(points[x+1]) ||
				math.IsInf(points[x], 0) || math.IsInf(points[x+1], 0) {
				return nil, model.NewNotFoundException()
			}
			px := int(points[x])
			py := int(points[x+1])

			if px < 0 || py < 0 || px >= width || py >= height {
				return nil, model.NewNotFoundException()
			}

			if image.Get(px, py) {

				bits.Set(x/2, y)
			}
		}
	}
	return bits, nil
}

type PerspectiveTransform struct {
	a11, a21, a31 float64
	a12, a22, a32 float64
	a13, a23, a33 float64
}

func QuadrilateralToQuadrilateral(x0, y0, x1, y1, x2, y2, x3, y3,
	x0p, y0p, x1p, y1p, x2p, y2p, x3p, y3p float64) *PerspectiveTransform {

	qToS := QuadrilateralToSquare(x0, y0, x1, y1, x2, y2, x3, y3)
	sToQ := SquareToQuadrilateral(x0p, y0p, x1p, y1p, x2p, y2p, x3p, y3p)
	return sToQ.times(qToS)
}

func (p *PerspectiveTransform) TransformPoints(points []float64) {
	maxI := len(points) - 1
	for i := 0; i < maxI; i += 2 {
		x := points[i]
		y := points[i+1]
		denominator := p.a13*x + p.a23*y + p.a33
		points[i] = (p.a11*x + p.a21*y + p.a31) / denominator
		points[i+1] = (p.a12*x + p.a22*y + p.a32) / denominator
	}
}

func (p *PerspectiveTransform) TransformPointsXY(xValues, yValues []float64) {
	n := len(xValues)
	for i := 0; i < n; i++ {
		x := xValues[i]
		y := yValues[i]
		denominator := p.a13*x + p.a23*y + p.a33
		xValues[i] = (p.a11*x + p.a21*y + p.a31) / denominator
		yValues[i] = (p.a12*x + p.a22*y + p.a32) / denominator
	}
}

func SquareToQuadrilateral(x0, y0, x1, y1, x2, y2, x3, y3 float64) *PerspectiveTransform {
	dx3 := x0 - x1 + x2 - x3
	dy3 := y0 - y1 + y2 - y3
	if dx3 == 0.0 && dy3 == 0.0 {

		return &PerspectiveTransform{
			x1 - x0, x2 - x1, x0,
			y1 - y0, y2 - y1, y0,
			0.0, 0.0, 1.0}
	} else {
		dx1 := x1 - x2
		dx2 := x3 - x2
		dy1 := y1 - y2
		dy2 := y3 - y2
		denominator := dx1*dy2 - dx2*dy1
		a13 := (dx3*dy2 - dx2*dy3) / denominator
		a23 := (dx1*dy3 - dx3*dy1) / denominator
		return &PerspectiveTransform{
			x1 - x0 + a13*x1, x3 - x0 + a23*x3, x0,
			y1 - y0 + a13*y1, y3 - y0 + a23*y3, y0,
			a13, a23, 1.0}
	}
}

func QuadrilateralToSquare(x0, y0, x1, y1, x2, y2, x3, y3 float64) *PerspectiveTransform {

	return SquareToQuadrilateral(x0, y0, x1, y1, x2, y2, x3, y3).buildAdjoint()
}

func (p *PerspectiveTransform) buildAdjoint() *PerspectiveTransform {

	return &PerspectiveTransform{
		p.a22*p.a33 - p.a23*p.a32,
		p.a23*p.a31 - p.a21*p.a33,
		p.a21*p.a32 - p.a22*p.a31,
		p.a13*p.a32 - p.a12*p.a33,
		p.a11*p.a33 - p.a13*p.a31,
		p.a12*p.a31 - p.a11*p.a32,
		p.a12*p.a23 - p.a13*p.a22,
		p.a13*p.a21 - p.a11*p.a23,
		p.a11*p.a22 - p.a12*p.a21,
	}
}

func (p *PerspectiveTransform) times(other *PerspectiveTransform) *PerspectiveTransform {
	return &PerspectiveTransform{
		p.a11*other.a11 + p.a21*other.a12 + p.a31*other.a13,
		p.a11*other.a21 + p.a21*other.a22 + p.a31*other.a23,
		p.a11*other.a31 + p.a21*other.a32 + p.a31*other.a33,
		p.a12*other.a11 + p.a22*other.a12 + p.a32*other.a13,
		p.a12*other.a21 + p.a22*other.a22 + p.a32*other.a23,
		p.a12*other.a31 + p.a22*other.a32 + p.a32*other.a33,
		p.a13*other.a11 + p.a23*other.a12 + p.a33*other.a13,
		p.a13*other.a21 + p.a23*other.a22 + p.a33*other.a23,
		p.a13*other.a31 + p.a23*other.a32 + p.a33*other.a33,
	}
}

func Round(d float64) int {
	if d < 0.0 {
		return int(d - 0.5)
	}
	return int(d + 0.5)
}

func DistanceFloat(aX, aY, bX, bY float64) float64 {
	xDiff := aX - bX
	yDiff := aY - bY
	return math.Sqrt(xDiff*xDiff + yDiff*yDiff)
}

func DistanceInt(aX, aY, bX, bY int) float64 {
	xDiff := aX - bX
	yDiff := aY - bY
	return math.Sqrt(float64(xDiff*xDiff + yDiff*yDiff))
}

func Sum(arr []int) int {
	count := 0
	for _, a := range arr {
		count += a
	}
	return count
}

var (
	GFAztecData12        = NewGenericGF(0x1069, 4096, 1)
	GFAztecData10        = NewGenericGF(0x409, 1024, 1)
	GFAztecData6         = NewGenericGF(0x43, 64, 1)
	GFAztecParam         = NewGenericGF(0x13, 16, 1)
	GFQRCodeField256     = NewGenericGF(0x011D, 256, 0)
	GFDataMatrixField256 = NewGenericGF(0x012D, 256, 1)
	GFAztecData8         = GFDataMatrixField256
	GFMaxiCodeField64    = GFAztecData6
)

type GenericGF struct {
	expTable      []int
	logTable      []int
	zero          *GenericGFPoly
	one           *GenericGFPoly
	size          int
	primitive     int
	generatorBase int
}

func NewGenericGF(primitive, size, b int) *GenericGF {
	this := &GenericGF{
		primitive:     primitive,
		size:          size,
		generatorBase: b,
	}

	expTable := make([]int, size)
	logTable := make([]int, size)
	x := 1
	for i := 0; i < size; i++ {
		expTable[i] = x
		x *= 2
		if x >= size {
			x ^= primitive
			x &= size - 1
		}
	}
	for i := 0; i < size-1; i++ {
		logTable[expTable[i]] = i
	}
	this.expTable = expTable
	this.logTable = logTable

	this.zero, _ = NewGenericGFPoly(this, []int{0})
	this.one, _ = NewGenericGFPoly(this, []int{1})

	return this
}

func (this *GenericGF) GetZero() *GenericGFPoly {
	return this.zero
}

func (this *GenericGF) GetOne() *GenericGFPoly {
	return this.one
}

func (this *GenericGF) BuildMonomial(degree, coefficient int) (*GenericGFPoly, error) {
	if degree < 0 {
		return nil, errors.New("IllegalArgumentException")
	}
	if coefficient == 0 {
		return this.zero, nil
	}

	coefficients := make([]int, degree+1)
	coefficients[0] = coefficient
	return NewGenericGFPoly(this, coefficients)
}

func gfAddOrSubtract(a, b int) int {
	return a ^ b
}

func (this *GenericGF) Exp(a int) int {
	return this.expTable[a]
}

func (this *GenericGF) Log(a int) (int, error) {
	if a == 0 {
		return 0, errors.New("IllegalArgumentException")
	}
	return this.logTable[a], nil
}

func (this *GenericGF) Inverse(a int) (int, error) {
	if a == 0 {
		return 0, errors.New("IllegalArgumentException")
	}
	return this.expTable[this.size-this.logTable[a]-1], nil
}

func (this *GenericGF) Multiply(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	idx := this.logTable[a] + this.logTable[b]
	if idx >= this.size-1 {
		idx -= this.size - 1
	}
	return this.expTable[idx]
}

func (this *GenericGF) GetSize() int {
	return this.size
}

func (this *GenericGF) GetGeneratorBase() int {
	return this.generatorBase
}

func (this *GenericGF) String() string {
	return fmt.Sprintf("GF(0x%x,%d)", this.primitive, this.size)
}

type GenericGFPoly struct {
	field        *GenericGF
	coefficients []int
}

func NewGenericGFPoly(field *GenericGF, coefficients []int) (*GenericGFPoly, error) {
	if len(coefficients) == 0 {
		return nil, errors.New("IllegalArgumentException")
	}
	this := &GenericGFPoly{field: field}

	coefficientsLength := len(coefficients)
	if coefficientsLength > 1 && coefficients[0] == 0 {

		firstNonZero := 1
		for firstNonZero < coefficientsLength && coefficients[firstNonZero] == 0 {
			firstNonZero++
		}
		if firstNonZero == coefficientsLength {
			this.coefficients = []int{0}
		} else {
			this.coefficients = coefficients[firstNonZero:]
		}
	} else {
		this.coefficients = coefficients
	}

	return this, nil
}

func (this *GenericGFPoly) GetCoefficients() []int {
	return this.coefficients
}

func (this *GenericGFPoly) GetDegree() int {
	return len(this.coefficients) - 1
}

func (this *GenericGFPoly) IsZero() bool {
	return this.coefficients[0] == 0
}

func (this *GenericGFPoly) GetCoefficient(degree int) int {
	return this.coefficients[len(this.coefficients)-1-degree]
}

func (this *GenericGFPoly) EvaluateAt(a int) int {
	if a == 0 {

		return this.GetCoefficient(0)
	}
	if a == 1 {

		result := 0
		for _, coefficient := range this.coefficients {
			result = gfAddOrSubtract(result, coefficient)
		}
		return result
	}
	result := this.coefficients[0]
	size := len(this.coefficients)
	for i := 1; i < size; i++ {
		result = gfAddOrSubtract(this.field.Multiply(a, result), this.coefficients[i])
	}
	return result
}

func (this *GenericGFPoly) AddOrSubtract(other *GenericGFPoly) (*GenericGFPoly, error) {
	if this.field != other.field {
		return nil, errors.New("IllegalArgumentException: GenericGFPolys do not have same GenericGF field")
	}
	if this.IsZero() {
		return other, nil
	}
	if other.IsZero() {
		return this, nil
	}

	smallerCoefficients := this.coefficients
	largerCoefficients := other.coefficients
	if len(smallerCoefficients) > len(largerCoefficients) {
		smallerCoefficients, largerCoefficients = largerCoefficients, smallerCoefficients
	}
	sumDiff := make([]int, len(largerCoefficients))
	lengthDiff := len(largerCoefficients) - len(smallerCoefficients)

	copy(sumDiff, largerCoefficients[:lengthDiff])
	for i := lengthDiff; i < len(largerCoefficients); i++ {
		sumDiff[i] = gfAddOrSubtract(smallerCoefficients[i-lengthDiff], largerCoefficients[i])
	}

	return NewGenericGFPoly(this.field, sumDiff)
}

func (this *GenericGFPoly) Multiply(other *GenericGFPoly) (*GenericGFPoly, error) {
	if this.field != other.field {
		return nil, errors.New("IllegalArgumentException: GenericGFPolys do not have same GenericGF field")
	}
	if this.IsZero() || other.IsZero() {
		return this.field.GetZero(), nil
	}
	aCoefficients := this.coefficients
	aLength := len(aCoefficients)
	bCoefficients := other.coefficients
	bLength := len(bCoefficients)
	product := make([]int, aLength+bLength-1)
	for i := 0; i < aLength; i++ {
		aCoeff := aCoefficients[i]
		for j := 0; j < bLength; j++ {
			product[i+j] = gfAddOrSubtract(product[i+j],
				this.field.Multiply(aCoeff, bCoefficients[j]))
		}
	}
	return NewGenericGFPoly(this.field, product)
}

func (this *GenericGFPoly) MultiplyBy(scalar int) *GenericGFPoly {
	if scalar == 0 {
		return this.field.GetZero()
	}
	if scalar == 1 {
		return this
	}
	size := len(this.coefficients)
	product := make([]int, size)
	for i := 0; i < size; i++ {
		product[i] = this.field.Multiply(this.coefficients[i], scalar)
	}
	ret, _ := NewGenericGFPoly(this.field, product)
	return ret
}

func (this *GenericGFPoly) MultiplyByMonomial(degree, coefficient int) (*GenericGFPoly, error) {
	if degree < 0 {
		return nil, errors.New("IllegalArgumentException")
	}
	if coefficient == 0 {
		return this.field.GetZero(), nil
	}
	size := len(this.coefficients)
	product := make([]int, size+degree)
	for i := 0; i < size; i++ {
		product[i] = this.field.Multiply(this.coefficients[i], coefficient)
	}
	return NewGenericGFPoly(this.field, product)
}

func (this *GenericGFPoly) Divide(other *GenericGFPoly) (quotient, remainder *GenericGFPoly, e error) {
	if this.field != other.field {
		return nil, nil, errors.New("IllegalArgumentException: GenericGFPolys do not have same GenericGF field")
	}
	if other.IsZero() {
		return nil, nil, errors.New("IllegalArgumentException: Divide by 0")
	}

	quotient = this.field.GetZero()
	remainder = this

	denominatorLeadingTerm := other.GetCoefficient(other.GetDegree())
	inverseDenominatorLeadingTerm, e := this.field.Inverse(denominatorLeadingTerm)
	if e != nil {
		return nil, nil, e
	}

	for remainder.GetDegree() >= other.GetDegree() && !remainder.IsZero() {
		degreeDifference := remainder.GetDegree() - other.GetDegree()
		scale := this.field.Multiply(remainder.GetCoefficient(remainder.GetDegree()), inverseDenominatorLeadingTerm)

		term, e := other.MultiplyByMonomial(degreeDifference, scale)
		if e != nil {
			return nil, nil, e
		}
		iterationQuotient, e := this.field.BuildMonomial(degreeDifference, scale)
		if e != nil {
			return nil, nil, e
		}
		quotient, e = quotient.AddOrSubtract(iterationQuotient)
		if e != nil {
			return nil, nil, e
		}
		remainder, e = remainder.AddOrSubtract(term)
		if e != nil {
			return nil, nil, e
		}
	}

	return quotient, remainder, nil
}

func (this *GenericGFPoly) String() string {
	if this.IsZero() {
		return "0"
	}
	result := make([]byte, 0, 8*this.GetDegree())
	for degree := this.GetDegree(); degree >= 0; degree-- {
		coefficient := this.GetCoefficient(degree)
		if coefficient != 0 {
			if coefficient < 0 {
				if degree == this.GetDegree() {
					result = append(result, '-')
				} else {
					result = append(result, []byte(" - ")...)
				}
				coefficient = -coefficient
			} else {
				if len(result) > 0 {
					result = append(result, []byte(" + ")...)
				}
			}
			if degree == 0 || coefficient != 1 {
				alphaPower, _ := this.field.Log(coefficient)
				if alphaPower == 0 {
					result = append(result, byte('1'))
				} else if alphaPower == 1 {
					result = append(result, byte('a'))
				} else {
					result = append(result, []byte(fmt.Sprintf("a^%d", alphaPower))...)
				}
			}
			if degree != 0 {
				if degree == 1 {
					result = append(result, byte('x'))
				} else {
					result = append(result, []byte(fmt.Sprintf("x^%d", degree))...)
				}
			}
		}
	}
	return string(result)
}

type ReedSolomonDecoder struct {
	field *GenericGF
}

func NewReedSolomonDecoder(field *GenericGF) *ReedSolomonDecoder {
	return &ReedSolomonDecoder{field}
}

func (this *ReedSolomonDecoder) Decode(received []int, twoS int) ReedSolomonException {
	poly, e := NewGenericGFPoly(this.field, received)
	if e != nil {
		return WrapReedSolomonException(e)
	}
	syndromeCoefficients := make([]int, twoS)
	noError := true
	for i := 0; i < twoS; i++ {
		eval := poly.EvaluateAt(this.field.Exp(i + this.field.GetGeneratorBase()))
		syndromeCoefficients[len(syndromeCoefficients)-1-i] = eval
		if eval != 0 {
			noError = false
		}
	}
	if noError {
		return nil
	}
	syndrome, e := NewGenericGFPoly(this.field, syndromeCoefficients)
	if e != nil {
		return WrapReedSolomonException(e)
	}
	monomial, e := this.field.BuildMonomial(twoS, 1)
	if e != nil {
		return WrapReedSolomonException(e)
	}
	sigma, omega, e := this.runEuclideanAlgorithm(monomial, syndrome, twoS)
	if e != nil {
		return WrapReedSolomonException(e)
	}
	errorLocations, e := this.findErrorLocations(sigma)
	if e != nil {
		return WrapReedSolomonException(e)
	}
	errorMagnitudes, e := this.findErrorMagnitudes(omega, errorLocations)
	if e != nil {
		return WrapReedSolomonException(e)
	}
	for i := 0; i < len(errorLocations); i++ {
		log, e := this.field.Log(errorLocations[i])
		if e != nil {
			return WrapReedSolomonException(e)
		}
		position := len(received) - 1 - log
		if position < 0 {
			return NewReedSolomonException("Bad error location")
		}
		received[position] = gfAddOrSubtract(received[position], errorMagnitudes[i])
	}
	// With more than twoS/2 errors the decoder can still find a Chien-consistent
	// error locator and happily apply a wrong correction; the corrected word
	// must be a real codeword, otherwise report the miscorrection instead of
	// returning garbage that only fails later (or never).
	if !this.hasZeroSyndromes(received, twoS) {
		return NewReedSolomonException("Miscorrection: syndromes non-zero after correction")
	}
	return nil
}

// hasZeroSyndromes reports whether received is a valid codeword, i.e. every
// syndrome received(alpha^(i+generatorBase)) for i in [0, twoS) vanishes. It
// is Horner evaluation exactly like GenericGFPoly.EvaluateAt, inlined here to
// avoid materializing a polynomial for the re-check.
func (this *ReedSolomonDecoder) hasZeroSyndromes(received []int, twoS int) bool {
	for i := 0; i < twoS; i++ {
		a := this.field.Exp(i + this.field.GetGeneratorBase())
		s := 0
		for _, c := range received {
			s = gfAddOrSubtract(this.field.Multiply(a, s), c)
		}
		if s != 0 {
			return false
		}
	}
	return true
}

func (this *ReedSolomonDecoder) runEuclideanAlgorithm(a, b *GenericGFPoly, R int) (sigma, omega *GenericGFPoly, e error) {

	if a.GetDegree() < b.GetDegree() {
		a, b = b, a
	}

	rLast := a
	r := b
	tLast := this.field.GetZero()
	t := this.field.GetOne()

	for 2*r.GetDegree() >= R {
		rLastLast := rLast
		tLastLast := tLast
		rLast = r
		tLast = t

		if rLast.IsZero() {

			return nil, nil, NewReedSolomonException("r_{i-1} was zero")
		}
		r = rLastLast
		q := this.field.GetZero()
		denominatorLeadingTerm := rLast.GetCoefficient(rLast.GetDegree())
		dltInverse, e := this.field.Inverse(denominatorLeadingTerm)
		if e != nil {
			return nil, nil, e
		}
		for r.GetDegree() >= rLast.GetDegree() && !r.IsZero() {
			degreeDiff := r.GetDegree() - rLast.GetDegree()
			scale := this.field.Multiply(r.GetCoefficient(r.GetDegree()), dltInverse)
			monomial, e := this.field.BuildMonomial(degreeDiff, scale)
			if e != nil {
				return nil, nil, e
			}
			q, e = q.AddOrSubtract(monomial)
			if e != nil {
				return nil, nil, e
			}
			polynomial, e := rLast.MultiplyByMonomial(degreeDiff, scale)
			if e != nil {
				return nil, nil, e
			}
			r, e = r.AddOrSubtract(polynomial)
			if e != nil {
				return nil, nil, e
			}
		}

		q, e = q.Multiply(tLast)
		if e != nil {
			return nil, nil, e
		}
		t, e = q.AddOrSubtract(tLastLast)
		if e != nil {
			return nil, nil, e
		}

		if r.GetDegree() >= rLast.GetDegree() {
			return nil, nil, errors.Errorf(
				"IllegalStateException: Division algorithm failed to reduce polynomial? r: %v, rLast: %v", r, rLast)
		}
	}

	sigmaTildeAtZero := t.GetCoefficient(0)
	if sigmaTildeAtZero == 0 {
		return nil, nil, NewReedSolomonException("sigmaTilde(0) was zero")
	}

	inverse, e := this.field.Inverse(sigmaTildeAtZero)
	if e != nil {
		return nil, nil, e
	}

	return t.MultiplyBy(inverse), r.MultiplyBy(inverse), nil
}

func (this *ReedSolomonDecoder) findErrorLocations(errorLocator *GenericGFPoly) ([]int, error) {

	numErrors := errorLocator.GetDegree()
	if numErrors == 1 {
		return []int{errorLocator.GetCoefficient(1)}, nil
	}
	result := make([]int, numErrors)
	e := 0
	for i := 1; i < this.field.GetSize() && e < numErrors; i++ {
		if errorLocator.EvaluateAt(i) == 0 {
			var err error
			result[e], err = this.field.Inverse(i)
			if err != nil {
				return nil, err
			}
			e++
		}
	}
	if e != numErrors {
		return nil, NewReedSolomonException("Error locator degree does not match number of roots")
	}
	return result, nil
}

func (this *ReedSolomonDecoder) findErrorMagnitudes(errorEvaluator *GenericGFPoly, errorLocations []int) ([]int, error) {

	s := len(errorLocations)
	result := make([]int, s)
	for i := 0; i < s; i++ {
		xiInverse, e := this.field.Inverse(errorLocations[i])
		if e != nil {
			return nil, e
		}
		denominator := 1
		for j := 0; j < s; j++ {
			if i != j {

				term := this.field.Multiply(errorLocations[j], xiInverse)
				var termPlus1 int
				if (term & 0x1) == 0 {
					termPlus1 = term | 1
				} else {
					termPlus1 = term & ^1
				}
				denominator = this.field.Multiply(denominator, termPlus1)
			}
		}
		inverse, e := this.field.Inverse(denominator)
		if e != nil {
			return nil, e
		}
		result[i] = this.field.Multiply(errorEvaluator.EvaluateAt(xiInverse), inverse)
		if this.field.GetGeneratorBase() != 0 {
			result[i] = this.field.Multiply(result[i], xiInverse)
		}
	}
	return result, nil
}

type ReedSolomonEncoder struct {
	mu               sync.Mutex
	field            *GenericGF
	cachedGenerators []*GenericGFPoly
}

func NewReedSolomonEncoder(field *GenericGF) *ReedSolomonEncoder {
	gen, _ := NewGenericGFPoly(field, []int{1})
	return &ReedSolomonEncoder{
		field:            field,
		cachedGenerators: []*GenericGFPoly{gen},
	}
}

func (this *ReedSolomonEncoder) buildGenerator(degree int) *GenericGFPoly {
	this.mu.Lock()
	defer this.mu.Unlock()
	size := len(this.cachedGenerators)
	if degree >= size {
		lastGenerator := this.cachedGenerators[size-1]
		for d := size; d <= degree; d++ {
			poly, _ := NewGenericGFPoly(
				this.field, []int{1, this.field.Exp(d - 1 + this.field.GetGeneratorBase())})
			nextGenerator, _ := lastGenerator.Multiply(poly)
			this.cachedGenerators = append(this.cachedGenerators, nextGenerator)
			lastGenerator = nextGenerator
		}
	}
	return this.cachedGenerators[degree]
}

func (this *ReedSolomonEncoder) Encode(toEncode []int, ecBytes int) error {
	if ecBytes <= 0 {
		return errors.New("(IllegalArgumentException: No error correction bytes")
	}
	dataBytes := len(toEncode) - ecBytes
	if dataBytes <= 0 {
		return errors.New("IllegalArgumentException: No data bytes provided")
	}
	generator := this.buildGenerator(ecBytes)
	infoCoefficients := make([]int, dataBytes)
	copy(infoCoefficients, toEncode)
	info, _ := NewGenericGFPoly(this.field, infoCoefficients)
	info, _ = info.MultiplyByMonomial(ecBytes, 1)
	_, remainder, e := info.Divide(generator)
	if e != nil {
		return e
	}
	coefficients := remainder.GetCoefficients()
	numZeroCoefficients := ecBytes - len(coefficients)
	for i := 0; i < numZeroCoefficients; i++ {
		toEncode[dataBytes+i] = 0
	}
	copy(toEncode[dataBytes+numZeroCoefficients:], coefficients)
	return nil
}

type ReedSolomonException interface {
	error
	reedSolomonException()
}

type reedSolomonException struct {
	msg   string
	next  error
	frame errors.Frame
}

func (reedSolomonException) reedSolomonException() {}

func (e reedSolomonException) Error() string {
	return e.msg
}

func (e reedSolomonException) Unwrap() error {
	return e.next
}

func (e reedSolomonException) Format(s fmt.State, v rune) {
	errors.FormatError(e, s, v)
}

func (e reedSolomonException) FormatError(p errors.Printer) error {
	p.Print(e.msg)
	e.frame.Format(p)
	return e.next
}

func NewReedSolomonException(msg string) ReedSolomonException {
	return reedSolomonException{
		"ReedSolomonException: " + msg,
		nil,
		errors.Caller(1),
	}
}

func WrapReedSolomonException(err error) ReedSolomonException {
	msg := err.Error()
	if !strings.HasPrefix(msg, "ReedSolomonException") {
		msg = "ReedSolomonException: " + msg
	}

	return reedSolomonException{
		msg,
		err,
		errors.Caller(1),
	}
}

type DecoderResult struct {
	rawBytes                       []byte
	numBits                        int
	text                           string
	byteSegments                   [][]byte
	ecLevel                        string
	errorsCorrected                int
	erasures                       int
	other                          interface{}
	structuredAppendParity         int
	structuredAppendSequenceNumber int
	symbologyModifier              int
}

func NewDecoderResult(rawBytes []byte, text string, byteSegments [][]byte, ecLevel string) *DecoderResult {
	return NewDecoderResultWithParams(rawBytes, text, byteSegments, ecLevel, -1, -1, 0)
}

func NewDecoderResultWithSymbologyModifier(rawBytes []byte, text string, byteSegments [][]byte, ecLevel string, symbologyModifier int) *DecoderResult {
	return NewDecoderResultWithParams(rawBytes, text, byteSegments, ecLevel, -1, -1, symbologyModifier)
}

func NewDecoderResultWithSA(rawBytes []byte, text string, byteSegments [][]byte, ecLevel string, saSequence, saParity int) *DecoderResult {
	return NewDecoderResultWithParams(rawBytes, text, byteSegments, ecLevel, saSequence, saParity, 0)
}

func NewDecoderResultWithParams(rawBytes []byte, text string, byteSegments [][]byte, ecLevel string, saSequence, saParity, symbologyModifier int) *DecoderResult {
	return &DecoderResult{
		rawBytes:                       rawBytes,
		numBits:                        8 * len(rawBytes),
		text:                           text,
		byteSegments:                   byteSegments,
		ecLevel:                        ecLevel,
		structuredAppendParity:         saParity,
		structuredAppendSequenceNumber: saSequence,
		symbologyModifier:              symbologyModifier,
	}
}

func (this *DecoderResult) GetRawBytes() []byte {
	return this.rawBytes
}

func (this *DecoderResult) GetNumBits() int {
	return this.numBits
}

func (this *DecoderResult) SetNumBits(numBits int) {
	this.numBits = numBits
}

func (this *DecoderResult) GetText() string {
	return this.text
}

func (this *DecoderResult) GetByteSegments() [][]byte {
	return this.byteSegments
}

func (this *DecoderResult) GetECLevel() string {
	return this.ecLevel
}

func (this *DecoderResult) GetErrorsCorrected() int {
	return this.errorsCorrected
}

func (this *DecoderResult) SetErrorsCorrected(errorsCorrected int) {
	this.errorsCorrected = errorsCorrected
}

func (this *DecoderResult) GetErasures() int {
	return this.erasures
}

func (this *DecoderResult) SetErasures(erasures int) {
	this.erasures = erasures
}

func (this *DecoderResult) GetOther() interface{} {
	return this.other
}

func (this *DecoderResult) SetOther(other interface{}) {
	this.other = other
}

func (this *DecoderResult) HasStructuredAppend() bool {
	return this.structuredAppendParity >= 0 && this.structuredAppendSequenceNumber >= 0
}

func (this *DecoderResult) GetStructuredAppendParity() int {
	return this.structuredAppendParity
}

func (this *DecoderResult) GetStructuredAppendSequenceNumber() int {
	return this.structuredAppendSequenceNumber
}

func (this *DecoderResult) GetSymbologyModifier() int {
	return this.symbologyModifier
}

type DetectorResult struct {
	bits   *model.BitMatrix
	points []model.ResultPoint
}

func NewDetectorResult(bits *model.BitMatrix, points []model.ResultPoint) *DetectorResult {
	return &DetectorResult{bits, points}
}

func (d *DetectorResult) GetBits() *model.BitMatrix {
	return d.bits
}

func (d *DetectorResult) GetPoints() []model.ResultPoint {
	return d.points
}
