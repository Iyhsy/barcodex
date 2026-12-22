package model

import (
	"reflect"
	"testing"
	"time"
)

func TestResult(t *testing.T) {
	text := "teststr"
	rawBytes := []byte{1, 2, 3, 4}
	resultPoints := []ResultPoint{
		NewResultPoint(10, 20),
		NewResultPoint(20, 30),
	}
	format := FormatAztec

	nowmilli := time.Now().UnixNano() / int64(time.Millisecond)
	result := NewResult(text, rawBytes, resultPoints, format)

	if r := result.GetText(); r != text {
		t.Fatalf("GetText = %v, expect %v", r, text)
	}
	if r := result.GetRawBytes(); !reflect.DeepEqual(r, rawBytes) {
		t.Fatalf("GetRawBytes = %v, expect %v", r, rawBytes)
	}
	if r := result.GetNumBits(); r != len(rawBytes)*8 {
		t.Fatalf("GetNumBits = %v, expect %v", r, len(rawBytes)*8)
	}
	if r := result.GetResultPoints(); !reflect.DeepEqual(r, resultPoints) {
		t.Fatalf("GetResultPoints = %v, expect %v", r, resultPoints)
	}
	if r := result.GetBarcodeFormat(); r != format {
		t.Fatalf("GetBarcodeFormat = %v, expect %v", r, format)
	}
	if r := result.GetResultMetadata(); r != nil {
		t.Fatalf("GetResulMetadata = %v, expect %v", r, nil)
	}
	if r := result.GetTimestamp(); r < nowmilli-100 || nowmilli+100 < r {
		t.Fatalf("GetTimestamp = %v, expect %v", r, nowmilli)
	}
	if r := result.String(); r != text {
		t.Fatalf("String = %v, expect %v", r, text)
	}

	metadata := map[ResultMetadataType]interface{}{
		MetadataOrientation:              90,
		MetadataErrorCorrectionLevel:     "M",
		MetadataStructuredAppendSequence: 0x14,
		MetadataStructuredAppendParity:   0xab,
	}
	key := MetadataStructuredAppendSequence
	metadata1 := make(map[ResultMetadataType]interface{})
	metadata1[key] = metadata[key]

	result.PutMetadata(key, metadata[key])
	if r := result.GetResultMetadata(); !reflect.DeepEqual(r, metadata1) {
		t.Fatalf("metadata = %v, expect %v", r, metadata1)
	}
	result.PutAllMetadata(nil)
	if r := result.GetResultMetadata(); !reflect.DeepEqual(r, metadata1) {
		t.Fatalf("metadata = %v, expect %v", r, metadata1)
	}
	result.PutAllMetadata(metadata)
	if r := result.GetResultMetadata(); !reflect.DeepEqual(r, metadata) {
		t.Fatalf("metadata = %v, expect %v", r, metadata)
	}

	newPoints := []ResultPoint{NewResultPoint(30, 40)}
	allPoints := append(resultPoints, newPoints...)
	result.AddResultPoints(newPoints)
	if r := result.GetResultPoints(); !reflect.DeepEqual(r, allPoints) {
		t.Fatalf("resultPoints = %v, expect %v", r, allPoints)
	}

	result = NewResult("", nil, nil, 1)
	if r := result.GetNumBits(); r != 0 {
		t.Fatalf("GetNumBits = %v, expect %v", r, 0)
	}

	result.PutAllMetadata(metadata)
	if r := result.GetResultMetadata(); !reflect.DeepEqual(r, metadata) {
		t.Fatalf("metadata = %v, expect %v", r, metadata)
	}

	result.AddResultPoints(newPoints)
	if r := result.GetResultPoints(); !reflect.DeepEqual(r, newPoints) {
		t.Fatalf("resultPoints = %v, expect %v", r, newPoints)
	}
}

func TestResultPoint_GetXY(t *testing.T) {
	rp := NewResultPoint(0.5, 2.0)
	if x := rp.GetX(); x != 0.5 {
		t.Fatalf("GetX() = %v, expect %v", x, 0.5)
	}
	if y := rp.GetY(); y != 2.0 {
		t.Fatalf("GetY() = %v, expect %v", y, 2.0)
	}
}

func TestResultPoint_OrderBestPatterns(t *testing.T) {
	a := NewResultPoint(1.5, -1)
	b := NewResultPoint(1, 2)
	c := NewResultPoint(-1, 1)

	r0, r1, r2 := OrderBestPatterns(a, b, c)
	if r0 != a || r1 != b || r2 != c {
		t.Fatalf("not best pattern [%v, %v, %v], expect [%v, %v, %v]", r0, r1, r2, a, b, c)
	}

	r0, r1, r2 = OrderBestPatterns(c, b, a)
	if r0 != a || r1 != b || r2 != c {
		t.Fatalf("not best pattern [%v, %v, %v], expect [%v, %v, %v]", r0, r1, r2, a, b, c)
	}

	r0, r1, r2 = OrderBestPatterns(b, c, a)
	if r0 != a || r1 != b || r2 != c {
		t.Fatalf("not best pattern [%v, %v, %v], expect [%v, %v, %v]", r0, r1, r2, a, b, c)
	}

	r0, r1, r2 = OrderBestPatterns(c, a, b)
	if r0 != a || r1 != b || r2 != c {
		t.Fatalf("not best pattern [%v, %v, %v], expect [%v, %v, %v]", r0, r1, r2, a, b, c)
	}
}
