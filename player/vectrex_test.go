//go:build test_unit

package player

import (
	"context"
	"errors"
	"testing"

	"github.com/devgianlu/go-librespot/audio"
	meta "github.com/devgianlu/go-librespot/proto/spotify/metadata"
)

func TestVXTrackFile(t *testing.T) {
	mk := func(format meta.AudioFile_Format, id byte) *meta.AudioFile {
		return &meta.AudioFile{Format: &format, FileId: []byte{id}}
	}
	hi := mk(meta.AudioFile_OGG_VORBIS_320, 1)
	mid := mk(meta.AudioFile_OGG_VORBIS_160, 2)
	low := mk(meta.AudioFile_OGG_VORBIS_96, 3)
	refused := &audio.KeyProviderError{Code: 1}
	busy := &audio.KeyProviderError{Code: 2}
	files := []*meta.AudioFile{nil, {}, hi, low, mid}
	for _, tc := range []struct {
		name               string
		first              *meta.AudioFile
		list               []*meta.AudioFile
		primary, secondary error
		want               *meta.AudioFile
		final              error
		calls              int
	}{
		{"granted", hi, files, nil, nil, hi, nil, 1},
		{"nearest", hi, files, refused, nil, mid, nil, 2},
		{"lower", mid, files, refused, nil, low, nil, 2},
		{"both refused", hi, files, refused, refused, mid, refused, 2},
		{"rate limit", hi, files, busy, nil, hi, busy, 1},
		{"timeout", hi, files, context.DeadlineExceeded, nil, hi, context.DeadlineExceeded, 1},
		{"disabled", hi, nil, refused, nil, hi, refused, 1},
		{"no lower", low, files, refused, nil, low, refused, 1},
		{"duplicate or wrong codec", hi, []*meta.AudioFile{mk(meta.AudioFile_OGG_VORBIS_96, 1), mk(meta.AudioFile_MP3_160, 4)}, refused, nil, hi, refused, 1},
		{"canceled", hi, files, refused, nil, hi, context.Canceled, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			n := 0
			got, key, err := requestTrackFile(ctx, tc.first, tc.list, func(f *meta.AudioFile) ([]byte, error) {
				n++
				e := tc.primary
				if n == 1 && tc.name == "canceled" {
					cancel()
				}
				if n > 1 {
					e = tc.secondary
				}
				if e != nil {
					return nil, e
				}
				return f.FileId, nil
			})
			if got != tc.want || !errors.Is(err, tc.final) || n != tc.calls {
				t.Fatalf("result=%v error=%v calls=%d", got, err, n)
			}
			if err == nil && (len(key) != 1 || key[0] != got.FileId[0]) {
				t.Fatal("file mismatch")
			}
			if err != nil && key != nil {
				t.Fatal("unexpected data on failure")
			}
		})
	}
}
