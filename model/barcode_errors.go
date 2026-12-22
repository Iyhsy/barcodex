package model

import (
	"fmt"

	errors "golang.org/x/xerrors"
)

type ChecksumException interface {
	ReaderException
	checksumException()
}

type checksumException struct {
	exception
}

func (checksumException) readerException() {}

func (checksumException) checksumException() {}

func NewChecksumException(args ...interface{}) ChecksumException {
	return checksumException{
		newException("ChecksumException", args...),
	}
}

func WrapChecksumException(e error) ChecksumException {
	return checksumException{
		wrapException("ChecksumException", e),
	}
}

type FormatException interface {
	ReaderException
	formatException()
}

type formatException struct {
	exception
}

func (formatException) readerException() {}

func (formatException) formatException() {}

func NewFormatException(args ...interface{}) FormatException {
	return formatException{
		newException("FormatException", args...),
	}
}

func WrapFormatException(e error) FormatException {
	return formatException{
		wrapException("FormatException", e),
	}
}

type NotFoundException interface {
	ReaderException
	notFoundException()
}

type notFoundException struct {
	exception
}

func (notFoundException) readerException() {}

func (notFoundException) notFoundException() {}

func NewNotFoundException(args ...interface{}) NotFoundException {
	return notFoundException{
		newException("NotFoundException", args...),
	}
}

func WrapNotFoundException(e error) NotFoundException {
	return notFoundException{
		wrapException("NotFoundException", e),
	}
}

type ReaderException interface {
	error
	readerException()
}

type readerException struct {
	exception
}

func WrapReaderException(e error) ReaderException {
	return readerException{
		wrapException("ReaderException", e),
	}
}

func (readerException) readerException() {}

type exception struct {
	msg   string
	next  error
	frame errors.Frame
}

func newException(prefix string, args ...interface{}) exception {
	msg := prefix
	if len(args) > 0 {
		var format string
		var fargs []interface{}
		if s, ok := args[0].(string); ok {
			if len(args) == 1 {
				format = "%s"
				fargs = []interface{}{s}
			} else {
				format = s
				fargs = args[1:]
			}
		} else if len(args) == 1 {
			format = "%v"
			fargs = args
		} else {
			format = "%v"
			fargs = []interface{}{args}
		}
		msg += ": " + fmt.Sprintf(format, fargs...)
	}
	return exception{
		msg,
		nil,
		errors.Caller(2),
	}
}

func wrapException(msg string, next error) exception {
	return exception{
		msg,
		next,
		errors.Caller(2),
	}
}

func (e exception) Error() string {
	return e.msg
}

func (e exception) Unwrap() error {
	return e.next
}

func (e exception) Format(s fmt.State, v rune) {
	errors.FormatError(e, s, v)
}

func (e exception) FormatError(p errors.Printer) error {
	p.Print(e.msg)
	e.frame.Format(p)
	return e.next
}

type WriterException interface {
	error
	writerException()
}

type writerException struct {
	exception
}

func (writerException) writerException() {}

func NewWriterException(args ...interface{}) WriterException {
	return writerException{
		newException("WriterException", args...),
	}
}

func WrapWriterException(err error) WriterException {
	return writerException{
		wrapException("WriterException", err),
	}
}
