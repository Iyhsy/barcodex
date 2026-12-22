package model

import (
	"context"
	"errors"
)

const (
	FailureNotFound = "NotFound"
	FailureFormat   = "Format"
	FailureChecksum = "Checksum"
	FailureReader   = "Reader"
	FailureWriter   = "Writer"
	FailureInvalid  = "Invalid"
	FailureCanceled = "Canceled"
	FailureInternal = "Internal"
)

type Failure struct {
	Code    string
	Message string
}

func (f *Failure) Error() string {
	return f.Message
}

func NewFailure(code, message string) error {
	return &Failure{Code: code, Message: message}
}

func FailureOf(err error) *Failure {
	if err == nil {
		return nil
	}
	var coded *Failure
	if errors.As(err, &coded) {
		return &Failure{Code: coded.Code, Message: coded.Message}
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return &Failure{Code: FailureCanceled, Message: err.Error()}
	}
	var notFound NotFoundException
	if errors.As(err, &notFound) {
		return &Failure{Code: FailureNotFound, Message: err.Error()}
	}
	var format FormatException
	if errors.As(err, &format) {
		return &Failure{Code: FailureFormat, Message: err.Error()}
	}
	var checksum ChecksumException
	if errors.As(err, &checksum) {
		return &Failure{Code: FailureChecksum, Message: err.Error()}
	}
	var writer WriterException
	if errors.As(err, &writer) {
		return &Failure{Code: FailureWriter, Message: err.Error()}
	}
	var reader ReaderException
	if errors.As(err, &reader) {
		return &Failure{Code: FailureReader, Message: err.Error()}
	}
	return &Failure{Code: FailureInternal, Message: err.Error()}
}
