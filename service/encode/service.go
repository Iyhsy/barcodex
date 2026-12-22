package encode

import (
	"context"
	"sync"

	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/symbology"
	"github.com/Iyhsy/barcodex/symbology/dmtx"
	"github.com/Iyhsy/barcodex/symbology/linear"
	"github.com/Iyhsy/barcodex/symbology/qr"
)

type Endpoint = func(ctx context.Context, request any) (response any, err error)

type Encoder interface {
	Encode(ctx context.Context, params EncodeParams) (*model.BitMatrix, error)
}

type EncodeParams struct {
	Content       string
	Format        model.BarcodeFormat
	Width, Height int
	Hints         model.EncodeHints
}

type EncodeFunc func(ctx context.Context, params EncodeParams) (*model.BitMatrix, error)

type EncodeRequest struct {
	Content       string
	Format        model.BarcodeFormat
	Width, Height int
	Hints         model.EncodeHints
}

type EncodeResponse struct {
	Matrix *model.BitMatrix
	Err    error
}

type Registry struct {
	mu       sync.RWMutex
	encoders map[model.BarcodeFormat]EncodeFunc
}

func NewRegistry() *Registry {
	return &Registry{
		encoders: make(map[model.BarcodeFormat]EncodeFunc),
	}
}

func (r *Registry) RegisterEncoder(format model.BarcodeFormat, fn EncodeFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.encoders[format] = fn
}

func (r *Registry) HasEncoder(format model.BarcodeFormat) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.encoders[format]
	return ok
}

func (r *Registry) lookupEncoder(format model.BarcodeFormat) EncodeFunc {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.encoders[format]
}

func DefaultRegistry() *Registry {
	r := NewRegistry()
	r.RegisterEncoder(model.FormatQRCode, adaptWriter(func() symbology.Writer { return qr.NewWriter() }))
	r.RegisterEncoder(model.FormatDataMatrix, adaptWriter(dmtx.NewWriter))
	r.RegisterEncoder(model.FormatEAN13, adaptWriter(linear.NewEAN13Writer))
	r.RegisterEncoder(model.FormatEAN8, adaptWriter(linear.NewEAN8Writer))
	r.RegisterEncoder(model.FormatUPCA, adaptWriter(linear.NewUPCAWriter))
	r.RegisterEncoder(model.FormatUPCE, adaptWriter(linear.NewUPCEWriter))
	r.RegisterEncoder(model.FormatCodabar, adaptWriter(linear.NewCodaBarWriter))
	r.RegisterEncoder(model.FormatCode39, adaptWriter(linear.NewCode39Writer))
	r.RegisterEncoder(model.FormatCode93, adaptWriter(linear.NewCode93Writer))
	r.RegisterEncoder(model.FormatCode128, adaptWriter(linear.NewCode128Writer))
	r.RegisterEncoder(model.FormatITF, adaptWriter(linear.NewITFWriter))
	return r
}

func adaptWriter(factory func() symbology.Writer) EncodeFunc {
	return func(ctx context.Context, params EncodeParams) (*model.BitMatrix, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return factory().Encode(params.Content, params.Format, params.Width, params.Height, params.Hints)
	}
}

type Option func(*config)

type config struct {
	registry *Registry
}

func WithRegistry(r *Registry) Option {
	return func(c *config) {
		if r != nil {
			c.registry = r
		}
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
	return c
}

type multiEncoder struct {
	cfg *config
}

func NewEncoder(opts ...Option) Encoder {
	return &multiEncoder{cfg: newConfig(opts...)}
}

func (e *multiEncoder) Encode(ctx context.Context, params EncodeParams) (*model.BitMatrix, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	fn := e.cfg.registry.lookupEncoder(params.Format)
	if fn == nil {
		return nil, model.NewWriterException("IllegalArgumentException: No encoder registered for format %v", params.Format)
	}
	return fn(ctx, params)
}

func MakeEndpoint(e Encoder) Endpoint {
	return func(ctx context.Context, request any) (any, error) {
		req, ok := request.(EncodeRequest)
		if !ok {
			return nil, model.NewFailure(model.FailureInvalid, "encode: unexpected request type")
		}
		matrix, err := e.Encode(ctx, EncodeParams{
			Content: req.Content,
			Format:  req.Format,
			Width:   req.Width,
			Height:  req.Height,
			Hints:   req.Hints,
		})
		if err != nil {
			return EncodeResponse{Err: err}, nil
		}
		return EncodeResponse{Matrix: matrix}, nil
	}
}
