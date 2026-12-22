package model

import (
	"math"
	"time"
)

type Result struct {
	text           string
	rawBytes       []byte
	numBits        int
	resultPoints   []ResultPoint
	format         BarcodeFormat
	resultMetadata map[ResultMetadataType]interface{}
	timestamp      int64
}

func NewResult(text string, rawBytes []byte, resultPoints []ResultPoint, format BarcodeFormat) *Result {
	return NewResultWithTimestamp(
		text, rawBytes, resultPoints, format, time.Now().UnixNano()/int64(time.Millisecond))
}

func NewResultWithTimestamp(text string, rawBytes []byte, resultPoints []ResultPoint, format BarcodeFormat, timestamp int64) *Result {
	return NewResultWithNumBits(
		text, rawBytes, 8*len(rawBytes), resultPoints, format, timestamp)
}

func NewResultWithNumBits(text string, rawBytes []byte, numBits int, resultPoints []ResultPoint, format BarcodeFormat, timestamp int64) *Result {
	return &Result{
		text:           text,
		rawBytes:       rawBytes,
		numBits:        numBits,
		resultPoints:   resultPoints,
		format:         format,
		resultMetadata: nil,
		timestamp:      timestamp,
	}
}

func (this *Result) GetText() string {
	return this.text
}

func (this *Result) GetRawBytes() []byte {
	return this.rawBytes
}

func (this *Result) GetNumBits() int {
	return this.numBits
}

func (this *Result) GetResultPoints() []ResultPoint {
	return this.resultPoints
}

func (this *Result) GetBarcodeFormat() BarcodeFormat {
	return this.format
}

func (this *Result) GetResultMetadata() map[ResultMetadataType]interface{} {
	return this.resultMetadata
}

func (this *Result) PutMetadata(mdtype ResultMetadataType, value interface{}) {
	if this.resultMetadata == nil {
		this.resultMetadata = make(map[ResultMetadataType]interface{}, 1)
	}
	this.resultMetadata[mdtype] = value
}

func (this *Result) PutAllMetadata(metadata map[ResultMetadataType]interface{}) {
	if len(metadata) > 0 {
		if this.resultMetadata == nil {
			this.resultMetadata = metadata
		} else {
			for k, v := range metadata {
				this.resultMetadata[k] = v
			}
		}
	}
}

func (this *Result) AddResultPoints(newPoints []ResultPoint) {
	oldPoints := this.resultPoints
	if len(oldPoints) == 0 {
		this.resultPoints = newPoints
	} else if len(newPoints) > 0 {
		this.resultPoints = append(this.resultPoints, newPoints...)
	}
}

func (this *Result) GetTimestamp() int64 {
	return this.timestamp
}

func (this *Result) String() string {
	return this.text
}

type ResultPoint interface {
	GetX() float64
	GetY() float64
}

type ResultPointBase struct {
	x float64
	y float64
}

func NewResultPoint(x, y float64) ResultPoint {
	return ResultPointBase{x, y}
}

func (rp ResultPointBase) GetX() float64 {
	return rp.x
}

func (rp ResultPointBase) GetY() float64 {
	return rp.y
}

func OrderBestPatterns(pattern0, pattern1, pattern2 ResultPoint) (pointA, pointB, pointC ResultPoint) {

	zeroOneDistance := Distance(pattern0, pattern1)
	oneTwoDistance := Distance(pattern1, pattern2)
	zeroTwoDistance := Distance(pattern0, pattern2)

	if oneTwoDistance >= zeroOneDistance && oneTwoDistance >= zeroTwoDistance {
		pointB = pattern0
		pointA = pattern1
		pointC = pattern2
	} else if zeroTwoDistance >= oneTwoDistance && zeroTwoDistance >= zeroOneDistance {
		pointB = pattern1
		pointA = pattern0
		pointC = pattern2
	} else {
		pointB = pattern2
		pointA = pattern0
		pointC = pattern1
	}

	if crossProductZ(pointA, pointB, pointC) < 0.0 {
		pointA, pointC = pointC, pointA
	}

	return pointA, pointB, pointC
}

func Distance(pattern1, pattern2 ResultPoint) float64 {
	xDiff := pattern1.GetX() - pattern2.GetX()
	yDiff := pattern1.GetY() - pattern2.GetY()
	return math.Sqrt(xDiff*xDiff + yDiff*yDiff)
}

func crossProductZ(pointA, pointB, pointC ResultPoint) float64 {
	bX := pointB.GetX()
	bY := pointB.GetY()
	return ((pointC.GetX() - bX) * (pointA.GetY() - bY)) - ((pointC.GetY() - bY) * (pointA.GetX() - bX))
}

type ResultPointCallback func(ResultPoint)
