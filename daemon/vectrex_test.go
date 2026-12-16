//go:build test_unit

package daemon

import (
	"fmt"
	librespot "github.com/devgianlu/go-librespot"
	"github.com/devgianlu/go-librespot/audio"
	"testing"
)

func TestVXRefusalStopsOnlyInDiagnosticMode(t *testing.T) {
	err := fmt.Errorf("load: %w", &audio.KeyProviderError{Code: 1})
	t.Setenv("VX_KEY_DIAG", "")
	if !shouldSkipMedia(err) {
		t.Fatal("default skip policy changed")
	}
	t.Setenv("VX_KEY_DIAG", "1")
	if shouldSkipMedia(err) || !isUnplayableMedia(err) {
		t.Fatal("unexpected refusal policy")
	}
	if !shouldSkipMedia(librespot.ErrMediaRestricted) || !shouldSkipMedia(librespot.ErrNoSupportedFormats) {
		t.Fatal("unrelated skip policy changed")
	}
}
