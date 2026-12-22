package model

import (
	"context"
	"errors"
	"testing"
)

func TestFailureOf(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code string
	}{
		{"not found", NewNotFoundException("x"), FailureNotFound},
		{"format", NewFormatException("x"), FailureFormat},
		{"checksum", NewChecksumException("x"), FailureChecksum},
		{"reader", WrapReaderException(errors.New("x")), FailureReader},
		{"writer", NewWriterException("x"), FailureWriter},
		{"coded", NewFailure(FailureInvalid, "x"), FailureInvalid},
		{"canceled", context.Canceled, FailureCanceled},
		{"internal", errors.New("boom"), FailureInternal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FailureOf(tc.err)
			if got == nil || got.Code != tc.code {
				t.Fatalf("failure = %+v, want code %q", got, tc.code)
			}
		})
	}
	if got := FailureOf(nil); got != nil {
		t.Fatalf("FailureOf(nil) = %+v", got)
	}
}
