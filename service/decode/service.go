package decode

import (
	"context"
	"sync"

	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/symbology"
	"github.com/Iyhsy/barcodex/symbology/azt"
	"github.com/Iyhsy/barcodex/symbology/dmtx"
	"github.com/Iyhsy/barcodex/symbology/linear"
	"github.com/Iyhsy/barcodex/symbology/qr"
)

type Endpoint = func(ctx context.Context, request any) (response any, err error)

type Decoder interface {
	Decode(ctx context.Context, src *model.BinaryBitmap, hints model.DecodeHints) (*model.Result, error)
}

type MultipleDecoder interface {
	DecodeMultiple(ctx context.Context, src *model.BinaryBitmap, hints model.DecodeHints) ([]*model.Result, error)
}

type DecodeFunc func(ctx context.Context, src *model.BinaryBitmap, hints model.DecodeHints) (*model.Result, error)

type DecodeMultipleFunc func(ctx context.Context, src *model.BinaryBitmap, hints model.DecodeHints) ([]*model.Result, error)

type DecodeRequest struct {
	Image   *model.BinaryBitmap
	Formats []model.BarcodeFormat
	Hints   model.DecodeHints
}

type DecodeResponse struct {
	Results []ResultDTO
	Err     error
}

type ResultDTO struct {
	Text      string
	Format    string
	RawBytes  []byte
	Points    [][2]float64
	Metadata  map[string]any
	NumBits   int
	Timestamp int64
}

type Registry struct {
	mu            sync.RWMutex
	decoders      map[model.BarcodeFormat]DecodeFunc
	multiDecoders map[model.BarcodeFormat]DecodeMultipleFunc
}

func NewRegistry() *Registry {
	return &Registry{
		decoders:      make(map[model.BarcodeFormat]DecodeFunc),
		multiDecoders: make(map[model.BarcodeFormat]DecodeMultipleFunc),
	}
}

func (r *Registry) RegisterDecoder(format model.BarcodeFormat, fn DecodeFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.decoders[format] = fn
}

func (r *Registry) RegisterMultipleDecoder(format model.BarcodeFormat, fn DecodeMultipleFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.multiDecoders[format] = fn
}

func (r *Registry) HasDecoder(format model.BarcodeFormat) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.decoders[format]
	return ok
}

func (r *Registry) lookupDecoder(format model.BarcodeFormat) DecodeFunc {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.decoders[format]
}

func (r *Registry) lookupMultipleDecoder(format model.BarcodeFormat) DecodeMultipleFunc {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.multiDecoders[format]
}

func DefaultRegistry() *Registry {
	r := NewRegistry()
	r.RegisterDecoder(model.FormatQRCode, adaptReader(qr.NewReader))
	r.RegisterMultipleDecoder(model.FormatQRCode, adaptMultipleReader(qr.NewMultiReader))
	r.RegisterDecoder(model.FormatDataMatrix, adaptReader(func() symbology.Reader { return dmtx.NewReader() }))
	r.RegisterDecoder(model.FormatAztec, adaptReader(func() symbology.Reader { return azt.NewReader() }))
	for _, format := range []model.BarcodeFormat{model.FormatEAN13, model.FormatEAN8, model.FormatUPCA, model.FormatUPCE} {
		r.RegisterDecoder(format, upceanDecode(format))
	}
	r.RegisterDecoder(model.FormatCodabar, adaptReader(linear.NewCodaBarReader))
	r.RegisterDecoder(model.FormatCode39, adaptReader(linear.NewCode39Reader))
	r.RegisterDecoder(model.FormatCode93, adaptReader(linear.NewCode93Reader))
	r.RegisterDecoder(model.FormatCode128, adaptReader(linear.NewCode128Reader))
	r.RegisterDecoder(model.FormatITF, adaptReader(linear.NewITFReader))
	r.RegisterDecoder(model.FormatRSS14, adaptReader(linear.NewRSS14Reader))
	return r
}

func adaptReader(factory func() symbology.Reader) DecodeFunc {
	return func(ctx context.Context, src *model.BinaryBitmap, hints model.DecodeHints) (*model.Result, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return factory().Decode(src, hints)
	}
}

func adaptMultipleReader(factory func() symbology.MultipleBarcodeReader) DecodeMultipleFunc {
	return func(ctx context.Context, src *model.BinaryBitmap, hints model.DecodeHints) ([]*model.Result, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return factory().DecodeMultiple(src, hints)
	}
}

func upceanDecode(format model.BarcodeFormat) DecodeFunc {
	return func(ctx context.Context, src *model.BinaryBitmap, hints model.DecodeHints) (*model.Result, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		hints = applyFormats(hints, []model.BarcodeFormat{format})
		return linear.NewMultiFormatUPCEANReader(hints).Decode(src, hints)
	}
}

type Option func(*config)

type config struct {
	registry       *Registry
	defaultFormats []model.BarcodeFormat
}

func WithRegistry(r *Registry) Option {
	return func(c *config) {
		if r != nil {
			c.registry = r
		}
	}
}

func WithFormats(formats ...model.BarcodeFormat) Option {
	return func(c *config) {
		c.defaultFormats = append([]model.BarcodeFormat(nil), formats...)
	}
}

func newConfig(opts ...Option) *config {
	c := &config{}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	if c.registry == nil {
		c.registry = DefaultRegistry()
	}
	if len(c.defaultFormats) == 0 {
		c.defaultFormats = defaultDecodeOrder
	}
	return c
}

var defaultDecodeOrder = []model.BarcodeFormat{
	model.FormatQRCode,
	model.FormatDataMatrix,
	model.FormatAztec,
	model.FormatEAN13,
	model.FormatEAN8,
	model.FormatUPCA,
	model.FormatUPCE,
	model.FormatCodabar,
	model.FormatCode39,
	model.FormatCode93,
	model.FormatCode128,
	model.FormatITF,
	model.FormatRSS14,
}

type multiDecoder struct {
	cfg *config
}

func NewDecoder(opts ...Option) Decoder {
	return &multiDecoder{cfg: newConfig(opts...)}
}

func NewMultipleDecoder(opts ...Option) MultipleDecoder {
	return &multiDecoder{cfg: newConfig(opts...)}
}

func (d *multiDecoder) formats(hints model.DecodeHints) []model.BarcodeFormat {
	if hints != nil {
		if formats := model.PossibleFormats(hints); len(formats) > 0 {
			return dedupeFormats(formats)
		}
	}
	return d.cfg.defaultFormats
}

func dedupeFormats(formats []model.BarcodeFormat) []model.BarcodeFormat {
	seen := make(map[model.BarcodeFormat]bool, len(formats))
	result := make([]model.BarcodeFormat, 0, len(formats))
	for _, format := range formats {
		if seen[format] {
			continue
		}
		seen[format] = true
		result = append(result, format)
	}
	return result
}

func (d *multiDecoder) Decode(ctx context.Context, src *model.BinaryBitmap, hints model.DecodeHints) (*model.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if src == nil {
		return nil, model.NewFailure(model.FailureInvalid, "decode: nil image")
	}
	formats := d.formats(hints)
	hints = applyFormats(hints, formats)
	var lastErr error
	for _, format := range formats {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		fn := d.cfg.registry.lookupDecoder(format)
		if fn == nil {
			continue
		}
		result, err := fn(ctx, src, hints)
		if err == nil {
			return result, nil
		}
		if _, ok := err.(model.ReaderException); ok {
			lastErr = strongerReaderError(lastErr, err)
			continue
		}
		return nil, err
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, model.NewNotFoundException("No decoder registered for requested formats")
}

func (d *multiDecoder) DecodeMultiple(ctx context.Context, src *model.BinaryBitmap, hints model.DecodeHints) ([]*model.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if src == nil {
		return nil, model.NewFailure(model.FailureInvalid, "decode: nil image")
	}
	formats := d.formats(hints)
	hints = applyFormats(hints, formats)
	var results []*model.Result
	var lastErr error
	for _, format := range formats {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if fn := d.cfg.registry.lookupMultipleDecoder(format); fn != nil {
			found, err := fn(ctx, src, hints)
			if err == nil {
				results = append(results, found...)
				continue
			}
			if _, ok := err.(model.ReaderException); ok {
				lastErr = strongerReaderError(lastErr, err)
				continue
			}
			return nil, err
		}
		if fn := d.cfg.registry.lookupDecoder(format); fn != nil {
			result, err := fn(ctx, src, hints)
			if err == nil {
				results = append(results, result)
				continue
			}
			if _, ok := err.(model.ReaderException); ok {
				lastErr = strongerReaderError(lastErr, err)
				continue
			}
			return nil, err
		}
	}
	if len(results) > 0 {
		return results, nil
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, model.NewNotFoundException("No decoder registered for requested formats")
}

func MakeEndpoint(d Decoder) Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req, ok := request.(DecodeRequest)
		if !ok {
			return nil, model.NewFailure(model.FailureInvalid, "decode: unexpected request type")
		}
		result, err := d.Decode(ctx, req.Image, applyFormats(req.Hints, req.Formats))
		if err != nil {
			return DecodeResponse{Err: err}, nil
		}
		if result == nil {
			return DecodeResponse{Err: model.NewFailure(model.FailureInternal, "decode: nil result")}, nil
		}
		return DecodeResponse{Results: []ResultDTO{ResultToDTO(result)}}, nil
	}
}

func MakeMultipleEndpoint(d MultipleDecoder) Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req, ok := request.(DecodeRequest)
		if !ok {
			return nil, model.NewFailure(model.FailureInvalid, "decode: unexpected request type")
		}
		results, err := d.DecodeMultiple(ctx, req.Image, applyFormats(req.Hints, req.Formats))
		if err != nil {
			return DecodeResponse{Err: err}, nil
		}
		dtos := make([]ResultDTO, 0, len(results))
		for _, result := range results {
			if result == nil {
				return DecodeResponse{Err: model.NewFailure(model.FailureInternal, "decode: nil result")}, nil
			}
			dtos = append(dtos, ResultToDTO(result))
		}
		return DecodeResponse{Results: dtos}, nil
	}
}

func ResultToDTO(result *model.Result) ResultDTO {
	points := result.GetResultPoints()
	dtoPoints := make([][2]float64, 0, len(points))
	for _, p := range points {
		dtoPoints = append(dtoPoints, [2]float64{p.GetX(), p.GetY()})
	}
	metadata := make(map[string]any)
	for k, v := range result.GetResultMetadata() {
		metadata[k.String()] = v
	}
	return ResultDTO{
		Text:      result.GetText(),
		Format:    result.GetBarcodeFormat().String(),
		RawBytes:  result.GetRawBytes(),
		Points:    dtoPoints,
		Metadata:  metadata,
		NumBits:   result.GetNumBits(),
		Timestamp: result.GetTimestamp(),
	}
}

func strongerReaderError(cur, next error) error {
	if cur == nil || readerErrorRank(next) > readerErrorRank(cur) {
		return next
	}
	return cur
}

func readerErrorRank(err error) int {
	switch err.(type) {
	case model.ChecksumException:
		return 3
	case model.FormatException:
		return 2
	case model.ReaderException:
		return 1
	}
	return 0
}

func applyFormats(hints model.DecodeHints, formats []model.BarcodeFormat) model.DecodeHints {
	if len(formats) == 0 {
		return hints
	}
	merged := make(model.DecodeHints, len(hints)+1)
	for k, v := range hints {
		merged[k] = v
	}
	merged[model.DecodeHintPossibleFormats] = formats
	return merged
}
