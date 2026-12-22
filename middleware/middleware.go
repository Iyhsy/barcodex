package middleware

import (
	"context"
	"fmt"
	"github.com/Iyhsy/barcodex/model"
	"github.com/Iyhsy/barcodex/service/decode"
	"github.com/Iyhsy/barcodex/service/encode"
	"log/slog"
	"time"
)

type Endpoint = func(ctx context.Context, request any) (response any, err error)

type Middleware = func(Endpoint) Endpoint

func Validate() Middleware {
	return func(next Endpoint) Endpoint {
		return func(ctx context.Context, request any) (any, error) {
			if err := validateRequest(request); err != nil {
				return nil, err
			}
			return next(ctx, request)
		}
	}
}

func validateRequest(request any) error {
	switch req := request.(type) {
	case decode.DecodeRequest:
		return validateDecodeRequest(req)
	case *decode.DecodeRequest:
		if req == nil {
			return model.NewFailure(model.FailureInvalid, "validate: nil request")
		}
		return validateDecodeRequest(*req)
	case encode.EncodeRequest:
		return validateEncodeRequest(req)
	case *encode.EncodeRequest:
		if req == nil {
			return model.NewFailure(model.FailureInvalid, "validate: nil request")
		}
		return validateEncodeRequest(*req)
	}
	return nil
}

var encodableFormats = encode.DefaultRegistry()

func validateDecodeRequest(req decode.DecodeRequest) error {
	if req.Image == nil {
		return model.NewFailure(model.FailureInvalid, "validate: nil image")
	}
	for _, format := range req.Formats {
		if !validFormat(format) {
			return model.NewFailure(model.FailureInvalid, "validate: unknown barcode format")
		}
	}
	for _, format := range model.PossibleFormats(req.Hints) {
		if !validFormat(format) {
			return model.NewFailure(model.FailureInvalid, "validate: unknown barcode format in hints")
		}
	}
	return nil
}

func validateEncodeRequest(req encode.EncodeRequest) error {
	if req.Content == "" {
		return model.NewFailure(model.FailureInvalid, "validate: empty content")
	}
	if req.Width < 0 || req.Height < 0 {
		return model.NewFailure(model.FailureInvalid, "validate: negative dimensions")
	}
	if !encodableFormats.HasEncoder(req.Format) {
		return model.NewFailure(model.FailureInvalid, "validate: unsupported barcode format")
	}
	return nil
}

func validFormat(format model.BarcodeFormat) bool {
	return format >= model.FormatAztec && format <= model.FormatUPCEANExtension
}

func Recover() Middleware {
	return func(next Endpoint) Endpoint {
		return func(ctx context.Context, request any) (response any, err error) {
			defer func() {
				if r := recover(); r != nil {
					response = nil
					err = model.NewFailure(model.FailureInternal, fmt.Sprintf("panic: %v", r))
				}
			}()
			return next(ctx, request)
		}
	}
}

func Logging(logger *slog.Logger) Middleware {
	if logger == nil {
		logger = slog.Default()
	}
	return func(next Endpoint) Endpoint {
		return func(ctx context.Context, request any) (any, error) {
			start := time.Now()
			response, err := next(ctx, request)
			logger.Info("endpoint call",
				"request", fmt.Sprintf("%T", request),
				"duration", time.Since(start),
				"error", err)
			return response, err
		}
	}
}
