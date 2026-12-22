package model

import (
	"fmt"
	"strings"
	"testing"

	errors "golang.org/x/xerrors"
)

func testChecksumExceptionType(t testing.TB, e error) {
	t.Helper()
	var ce ChecksumException
	if !errors.As(e, &ce) {
		t.Fatalf("Type must be FormatException")
	}
	var re ReaderException
	if !errors.As(e, &re) {
		t.Fatalf("Type must be ReaderException")
	}
	var fe FormatException
	if errors.As(e, &fe) {
		t.Fatalf("Type must not be FormatException")
	}

	if _, ok := e.(ChecksumException); !ok {
		t.Fatalf("Type must be ChecksumException")
	}
	if _, ok := e.(ReaderException); !ok {
		t.Fatalf("Type must be ReaderException")
	}
	if _, ok := e.(NotFoundException); ok {
		t.Fatalf("Type must not be NotFoundException")
	}

	ce.checksumException()
	ce.readerException()
}

func TestNewChecksumException(t *testing.T) {
	var e error = NewChecksumException()
	testChecksumExceptionType(t, e)

	s := fmt.Sprintf("%+v", e)
	cases := []string{
		"ChecksumException",
		"TestNewChecksumException",
		"errors_test.go:",
	}
	for _, c := range cases {
		if strings.Index(s, c) < 0 {
			t.Fatalf("error message must contains \"%s\"", c)
		}
	}
}

func TestWrapChecksumException(t *testing.T) {
	base := errors.New("newchecksumexceptionstring")
	var e error = WrapChecksumException(base)

	testChecksumExceptionType(t, e)

	if !errors.Is(e, base) {
		t.Fatalf("err(%v) is not base(%v)", e, base)
	}

	wants := "ChecksumException: newchecksumexceptionstring"
	if msg := fmt.Sprintf("%v", e); msg != wants {
		t.Fatalf("e.Error() = \"%s\", wants \"%s\"", msg, wants)
	}
	e = WrapChecksumException(e)
	wants = "ChecksumException: ChecksumException: newchecksumexceptionstring"
	if msg := fmt.Sprintf("%v", e); msg != wants {
		t.Fatalf("e.Error() = \"%s\", wants \"%s\"", msg, wants)
	}
}

func testFormatExceptionType(t testing.TB, e error) {
	t.Helper()
	var fe FormatException
	if !errors.As(e, &fe) {
		t.Fatalf("Type must be FormatException")
	}
	var re ReaderException
	if !errors.As(e, &re) {
		t.Fatalf("Type must be ReaderException")
	}
	var ne NotFoundException
	if errors.As(e, &ne) {
		t.Fatalf("Type must not be NotFoundException")
	}

	if _, ok := e.(FormatException); !ok {
		t.Fatalf("Type must be FormatException")
	}
	if _, ok := e.(ReaderException); !ok {
		t.Fatalf("Type must be ReaderException")
	}
	if _, ok := e.(ChecksumException); ok {
		t.Fatalf("Type must not be ChecksumException")
	}

	fe.formatException()
	fe.readerException()
}

func TestFormatException(t *testing.T) {
	var e error = NewFormatException()
	testFormatExceptionType(t, e)
}

func TestNewFormatException(t *testing.T) {
	var e error = NewFormatException("testmsg %d, %d", 10, 20)
	testFormatExceptionType(t, e)

	msg := e.Error()
	wants := "FormatException: testmsg 10, 20"
	if msg != wants {
		t.Fatalf("Error() = \"%s\", wants \"%s\"", msg, wants)
	}
}

func TestWrapFormatException(t *testing.T) {
	base := errors.New("newformatexception")
	var e error = WrapFormatException(base)

	testFormatExceptionType(t, e)

	if !errors.Is(e, base) {
		t.Fatalf("err(%v) is not base(%v)", e, base)
	}

	wants := "FormatException: newformatexception"
	if msg := fmt.Sprintf("%v", e); msg != wants {
		t.Fatalf("e.Error() = \"%s\", wants \"%s\"", msg, wants)
	}
	e = WrapFormatException(e)
	wants = "FormatException: FormatException: newformatexception"
	if msg := fmt.Sprintf("%v", e); msg != wants {
		t.Fatalf("e.Error() = \"%s\", wants \"%s\"", msg, wants)
	}
}

func testNotFoundExceptionType(t testing.TB, e error) {
	t.Helper()
	var ne NotFoundException
	if !errors.As(e, &ne) {
		t.Fatalf("Type must be NotFoundException")
	}
	var re ReaderException
	if !errors.As(e, &re) {
		t.Fatalf("Type must be ReaderException")
	}
	var ce ChecksumException
	if errors.As(e, &ce) {
		t.Fatalf("Type must not be ChecksumException")
	}

	if _, ok := e.(NotFoundException); !ok {
		t.Fatalf("Type must be NotFoundException")
	}
	if _, ok := e.(ReaderException); !ok {
		t.Fatalf("Type must be ReaderException")
	}
	if _, ok := e.(FormatException); ok {
		t.Fatalf("Type must not be FormatException")
	}

	ne.notFoundException()
	ne.readerException()
}

func TestNewNotFoundException(t *testing.T) {
	var e error = NewNotFoundException()
	testNotFoundExceptionType(t, e)

	s := fmt.Sprintf("%+v", e)
	cases := []string{
		"NotFoundException",
		"TestNewNotFoundException",
		"errors_test.go:",
	}
	for _, c := range cases {
		if strings.Index(s, c) < 0 {
			t.Fatalf("error message must contains \"%s\"", c)
		}
	}

	e = NewNotFoundException("not %s", "found")
	msg := e.Error()
	wants := "NotFoundException: not found"
	if msg != wants {
		t.Fatalf("Error() = \"%s\", wants \"%s\"", msg, wants)
	}
}

func TestWrapNotFoundException(t *testing.T) {
	base := errors.New("newnotfoundexception")
	var e error = WrapNotFoundException(base)

	testNotFoundExceptionType(t, e)

	if !errors.Is(e, base) {
		t.Fatalf("err(%v) is not base(%v)", e, base)
	}

	wants := "NotFoundException: newnotfoundexception"
	if msg := fmt.Sprintf("%v", e); msg != wants {
		t.Fatalf("e.Error() = \"%s\", wants \"%s\"", msg, wants)
	}
	e = WrapNotFoundException(e)
	wants = "NotFoundException: NotFoundException: newnotfoundexception"
	if msg := fmt.Sprintf("%v", e); msg != wants {
		t.Fatalf("e.Error() = \"%s\", wants \"%s\"", msg, wants)
	}
}

func newTestException(args ...interface{}) ReaderException {
	return readerException{
		newException("TestException", args...),
	}
}

func TestException_Format(t *testing.T) {
	re := newTestException("%d %x", 10, 10)

	s := fmt.Sprintf("%+v", re)
	cases := []string{
		"TestException: 10 a:",
		"github.com/Iyhsy/barcodex/model.TestException_Format",
		"errors_test.go:",
	}
	for _, c := range cases {
		if strings.Index(s, c) < 0 {
			t.Fatalf("error message must contains \"%s\"\n%s", c, s)
		}
	}
}

func TestWrapReaderException(t *testing.T) {
	base := errors.New("base error")
	e := WrapReaderException(base)

	if !errors.Is(e, base) {
		t.Fatalf("err is not base")
	}

	s := fmt.Sprintf("%+v", e)
	cases := []string{
		"base error",
		"github.com/Iyhsy/barcodex/model.TestWrapReaderException",
		"errors_test.go:",
		"errors_test.go:",
	}
	for _, c := range cases {
		if strings.Index(s, c) < 0 {
			t.Fatalf("error message must contains \"%s\"\n%s", c, s)
		}
	}

	e.readerException()
}

func testWriterErrorType(t testing.TB, e error) {
	t.Helper()
	var we WriterException
	if !errors.As(e, &we) {
		t.Fatalf("Type must be WriterException")
	}
	var re ReaderException
	if errors.As(e, &re) {
		t.Fatalf("Type must not be ReaderException")
	}

	if _, ok := e.(WriterException); !ok {
		t.Fatalf("Type must be WriterException")
	}
	if _, ok := e.(ReaderException); ok {
		t.Fatalf("Type must not be ReaderException")
	}

	we.writerException()
}

func TestNewWriterException(t *testing.T) {
	var e error = NewWriterException("test message")
	testWriterErrorType(t, e)
}

func TestWrapWriterException(t *testing.T) {
	base := errors.New("test error")
	var e error = WrapWriterException(base)

	testWriterErrorType(t, e)

	if !errors.Is(e, base) {
		t.Fatalf("err(%v) is not base(%v)", e, base)
	}

	wants := "WriterException: test error"
	if msg := fmt.Sprintf("%v", e); msg != wants {
		t.Fatalf("e.Error() = \"%s\", wants \"%s\"", msg, wants)
	}
	e = WrapWriterException(e)
	wants = "WriterException: WriterException: test error"
	if msg := fmt.Sprintf("%v", e); msg != wants {
		t.Fatalf("e.Error() = \"%s\", wants \"%s\"", msg, wants)
	}
}
