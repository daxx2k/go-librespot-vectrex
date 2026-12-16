//go:build test_unit

package audio

import (
	"context"
	"errors"
	"fmt"
	"github.com/devgianlu/go-librespot/ap"
	"io"
	"testing"
)

func TestVXKeyResult(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{nil, "granted"}, {fmt.Errorf("wrapped: %w", &KeyProviderError{Code: 1}), "refused_1"},
		{context.DeadlineExceeded, "timeout"}, {context.Canceled, "canceled"},
		{ap.ErrAccesspointClosed, "disconnected"}, {io.ErrUnexpectedEOF, "truncated"},
		{io.EOF, "truncated"}, {errors.New("private details"), "other"},
	} {
		if got := keyResult(tc.err); got != tc.want {
			t.Errorf("got %s, want %s", got, tc.want)
		}
	}
}
