package symbology

import (
	"github.com/Iyhsy/barcodex/model"
)

type Reader interface {
	DecodeWithoutHints(image *model.BinaryBitmap) (*model.Result, error)

	Decode(image *model.BinaryBitmap, hints model.DecodeHints) (*model.Result, error)

	Reset()
}

type Writer interface {
	EncodeWithoutHint(contents string, format model.BarcodeFormat, width, height int) (*model.BitMatrix, error)

	Encode(contents string, format model.BarcodeFormat, width, height int, hints model.EncodeHints) (*model.BitMatrix, error)
}

type MultipleBarcodeReader interface {
	DecodeMultipleWithoutHint(image *model.BinaryBitmap) ([]*model.Result, error)

	DecodeMultiple(image *model.BinaryBitmap, hints model.DecodeHints) ([]*model.Result, error)
}
