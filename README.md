# barcodex

A pure Go barcode scanning and encoding library.

## Supported Formats

### 2D barcodes

| Format      | Scanning           | Encoding           |
|-------------|--------------------|--------------------|
| QR Code     | :heavy_check_mark: | :heavy_check_mark: |
| Data Matrix | :heavy_check_mark: | :heavy_check_mark: |
| Aztec       | :heavy_check_mark: |                    |
| PDF 417     |                    |                    |
| MaxiCode    |                    |                    |

### 1D product barcodes

| Format    | Scanning           | Encoding           |
|-----------|--------------------|--------------------|
| UPC-A     | :heavy_check_mark: | :heavy_check_mark: |
| UPC-E     | :heavy_check_mark: | :heavy_check_mark: |
| EAN-8     | :heavy_check_mark: | :heavy_check_mark: |
| EAN-13    | :heavy_check_mark: | :heavy_check_mark: |

### 1D industrial barcodes

| Format       | Scanning           | Encoding           |
|--------------|--------------------|--------------------|
| Code 39      | :heavy_check_mark: | :heavy_check_mark: |
| Code 93      | :heavy_check_mark: | :heavy_check_mark: |
| Code 128     | :heavy_check_mark: | :heavy_check_mark: |
| Codabar      | :heavy_check_mark: | :heavy_check_mark: |
| ITF          | :heavy_check_mark: | :heavy_check_mark: |
| RSS-14       | :heavy_check_mark: |                    |
| RSS-Expanded |                    |                    |

### Multi-format readers and writers

| Component                      | Status             |
|--------------------------------|--------------------|
| Multi-format decode service    | :heavy_check_mark: |
| Multi-format encode service    | :heavy_check_mark: |
| MultiReader (QR multi-symbol)  | :heavy_check_mark: |
| MultiFormatUPCEANReader        | :heavy_check_mark: |
| ByQuadrantReader               |                    |
| GenericMultipleBarcodeReader   |                    |
| MultiFormatOneDReader          |                    |

## Project Layout

```
codec/          Shared algorithm kernel: bit streams, charset tables, grid sampler,
                white rectangle detector, Reed-Solomon, decoder results
model/          Domain entities in a single package:
                barcode_* (formats, hints, results, bit matrices, errors, failures)
                imaging_* (luminance sources, binarizers, binary bitmaps)
service/decode/ Decode service (Decode / DecodeMultiple), endpoint, registry,
                image input transport
service/encode/ Encode service, endpoint, registry, PNG/JPEG output transport
middleware/     Endpoint middleware: Validate, Recover, Logging
symbology/      Symbology contracts and codec implementations:
                qr, dmtx (Data Matrix), azt (Aztec), linear (UPC/EAN, Code 39/93/128,
                Codabar, ITF, RSS-14)
testkit/        Test helpers for image decoding and golden test data
```

## Usage

### Scanning a QR code from a file

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Iyhsy/barcodex/service/decode"
)

func main() {
	bmp, err := decode.DecodeFile("qrcode.jpg")
	if err != nil {
		log.Fatal(err)
	}

	result, err := decode.NewDecoder().Decode(context.Background(), bmp, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(result.GetText(), result.GetBarcodeFormat())
}
```

### Decoding with hints

```go
hints := model.DecodeHints{
	model.DecodeHintPossibleFormats: []model.BarcodeFormat{
		model.FormatQRCode,
		model.FormatCode128,
	},
	model.DecodeHintTryHarder: true,
}

result, err := decode.NewDecoder().Decode(context.Background(), bmp, hints)
```

Common decode hints:

| Hint                             | Value type                | Effect                                        |
|----------------------------------|---------------------------|-----------------------------------------------|
| `DecodeHintPossibleFormats`      | `[]BarcodeFormat` / `BarcodeFormats` | Restrict and order candidate formats |
| `DecodeHintTryHarder`            | any                       | Retry harder, including rotated 1D scans      |
| `DecodeHintPureBarcode`          | any                       | Skip detector for clean, cropped symbols      |
| `DecodeHintCharacterSet`         | string / `encoding.Encoding` | Override character set for text decoding |
| `DecodeHintAllowedLengths`       | `[]int`                   | Allowed lengths for 1D codes                  |
| `DecodeHintAllowedEANExtensions` | `[]int`                   | Allowed UPC/EAN extension lengths             |
| `DecodeHintAssumeGS1`            | any                       | Interpret GS1 format                          |
| `DecodeHintReturnCodabarStartEnd` | any                      | Keep Codabar start/stop letters in the text   |

`DecodeHintAlsoInverted` and `DecodeHintAssumeCode39CheckDigit` are defined for compatibility but not yet honored by any reader.

`WithFormats(...)` and `DecodeRequest.Formats` are equivalent to setting `DecodeHintPossibleFormats`; the `Decoder`, `MultipleDecoder` and endpoint paths all honor them the same way. For UPC/EAN the requested format is also what the result is reported as, so `WithFormats(model.FormatUPCA)` yields a `FormatUPCA` result instead of a `FormatEAN13` value with a leading zero.

### Decoding multiple symbols

```go
results, err := decode.NewMultipleDecoder().DecodeMultiple(context.Background(), bmp, nil)
```

`DecodeMultiple` tries every enabled format and returns the union of all symbols found, in format order. Unlike `Decode` it does not stop at the first success, so narrow it with `WithFormats` when the image holds a single symbol. If nothing is found, the strongest error is returned: `ChecksumException` beats `FormatException`, which beats `NotFoundException`.

### Decoding image bytes through an endpoint

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/Iyhsy/barcodex/middleware"
	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/service/decode"
)

func main() {
	data, err := os.ReadFile("qrcode.jpg")
	if err != nil {
		log.Fatal(err)
	}

	ep := middleware.Validate()(middleware.Recover()(decode.MakeEndpoint(decode.NewDecoder())))
	resp, err := decode.Decode(context.Background(), ep, data, decode.DecodeRequest{
		Formats: []model.BarcodeFormat{model.FormatQRCode},
	})
	if err != nil {
		log.Fatal(err)
	}
	if resp.Err != nil {
		log.Fatal(resp.Err)
	}

	for _, result := range resp.Results {
		fmt.Println(result.Text, result.Format)
	}
}
```

### Generating a Code 128 barcode

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/service/encode"
)

func main() {
	matrix, err := encode.NewEncoder().Encode(context.Background(), encode.EncodeParams{
		Content: "Hello, Gophers!",
		Format:  model.FormatCode128,
		Width:   250,
		Height:  50,
		Hints: model.EncodeHints{
			model.EncodeHintMargin: 16,
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	file, err := os.Create("barcode.png")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	if err := encode.WritePNG(file, matrix); err != nil {
		log.Fatal(err)
	}
}
```

### Encoding through an endpoint with middleware

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/Iyhsy/barcodex/middleware"
	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/service/encode"
)

func main() {
	ep := middleware.Validate()(middleware.Recover()(encode.MakeEndpoint(encode.NewEncoder())))

	file, err := os.Create("barcode.png")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	err = encode.EncodePNG(context.Background(), ep, file, encode.EncodeRequest{
		Content: "Hello, Gophers!",
		Format:  model.FormatCode128,
		Width:   250,
		Height:  50,
	})
	if err != nil {
		log.Fatal(err)
	}
}
```

`encode.WriteJPEG(w, matrix, quality)` and `encode.ToImage(matrix)` are available when PNG or an `image.Image` is needed.

### Error handling

Decode and encode failures are classified by `model.FailureOf`:

```go
_, err := decode.NewDecoder().Decode(ctx, bmp, nil)
if err != nil {
	failure := model.FailureOf(err)
	switch failure.Code {
	case model.FailureNotFound:
	case model.FailureFormat:
	case model.FailureChecksum:
	case model.FailureReader:
	case model.FailureWriter:
	case model.FailureInvalid:
	case model.FailureCanceled:
	case model.FailureInternal:
	}
}
```

Transport-level errors (such as decoding a response of an unexpected type) are returned directly as `error`; service-level errors are placed in the response `Err` field.

### Custom registries

Register custom codecs instead of using the default formats:

```go
registry := decode.NewRegistry()
registry.RegisterDecoder(model.FormatMaxiCode, func(
	ctx context.Context,
	src *model.BinaryBitmap,
	hints model.DecodeHints,
) (*model.Result, error) {
	return nil, model.NewNotFoundException()
})
decoder := decode.NewDecoder(decode.WithRegistry(registry), decode.WithFormats(model.FormatMaxiCode))
```

A decoder only tries the formats in its candidate list, so a custom format must be selected with `decode.WithFormats` (or a `DecodeHintPossibleFormats` hint); the default list covers the built-in formats only.

```go
registry := encode.NewRegistry()
registry.RegisterEncoder(model.FormatPDF417, func(
	ctx context.Context,
	params encode.EncodeParams,
) (*model.BitMatrix, error) {
	return nil, model.NewWriterException("not implemented")
})
encoder := encode.NewEncoder(encode.WithRegistry(registry))
```

`decode.WithFormats(formats...)` restricts the default decode candidate formats.

## Thread Safety

`BinaryBitmap` and `HybridBinarizer` are safe for concurrent access. Multiple goroutines can call `GetBlackMatrix()` on the same instance without external synchronization.

### Why This Matters

Creating a `BinaryBitmap` from an image has a noticeable preprocessing cost. For high-throughput services, caching preprocessed bitmaps offers substantial gains.

### Benchmark Illustration

```go
func sampleQRImage(b *testing.B) image.Image {
	b.Helper()
	f, err := os.Open("../../symbology/qr/testdata/1.png")
	if err != nil {
		b.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		b.Fatal(err)
	}
	return img
}

func BenchmarkCachingImpact(b *testing.B) {
	img := sampleQRImage(b)

	bmp, err := decode.NewBinaryBitmapFromImage(img)
	if err != nil {
		b.Fatal(err)
	}
	if _, err := decode.NewDecoder().Decode(context.Background(), bmp, nil); err != nil {
		b.Fatal(err)
	}

	b.Run("WithoutCaching", func(b *testing.B) {
		decoder := decode.NewDecoder()
		for i := 0; i < b.N; i++ {
			bmp, _ := decode.NewBinaryBitmapFromImage(img)
			_, _ = decoder.Decode(context.Background(), bmp, nil)
		}
	})

	b.Run("WithCaching", func(b *testing.B) {
		bmp, _ := decode.NewBinaryBitmapFromImage(img)
		decoder := decode.NewDecoder()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = decoder.Decode(context.Background(), bmp, nil)
		}
	})
}
```

Results measured on Apple M5 (10 cores, 16 GB) with go1.27.5 darwin/arm64, median of 5 runs of
`go test -run='^$' -bench=BenchmarkCachingImpact -benchmem -count=5 ./service/decode/`:

```
BenchmarkCachingImpact/WithoutCaching-10     1125   1069945 ns/op   624394 B/op   111 allocs/op
BenchmarkCachingImpact/WithCaching-10       10000    101785 ns/op     9421 B/op   101 allocs/op
```

Roughly a **10.5x improvement** in latency and a **66x reduction** in memory per decode when reusing cached `BinaryBitmap` instances. The live benchmark lives in `service/decode/service_test.go`.

### Caching Example

```go
import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"image/jpeg"
	"sync"

	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/service/decode"
)

type QRResult struct {
	Text string
}

type QRService struct {
	cache sync.Map
}

func (s *QRService) ProcessQR(imageData []byte) (*QRResult, error) {
	hash := sha256.Sum256(imageData)
	hashStr := hex.EncodeToString(hash[:])

	if cached, ok := s.cache.Load(hashStr); ok {
		return s.decodeQR(cached.(*model.BinaryBitmap))
	}

	img, _ := jpeg.Decode(bytes.NewReader(imageData))
	bmp, _ := decode.NewBinaryBitmapFromImage(img)
	s.cache.Store(hashStr, bmp)

	return s.decodeQR(bmp)
}

func (s *QRService) decodeQR(bmp *model.BinaryBitmap) (*QRResult, error) {
	reader := decode.NewDecoder()
	result, err := reader.Decode(context.Background(), bmp, nil)
	if err != nil {
		return nil, err
	}
	return &QRResult{Text: result.GetText()}, nil
}
```

## Development

```bash
go build ./...
go vet ./...
go test ./...
```

Test data lives under `symbology/<format>/testdata`.

## License

MIT License. See [LICENSE](LICENSE) for details.
