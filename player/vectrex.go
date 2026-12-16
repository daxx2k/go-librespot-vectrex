package player

import (
	"bytes"
	"context"
	"errors"

	"github.com/devgianlu/go-librespot/audio"
	meta "github.com/devgianlu/go-librespot/proto/spotify/metadata"
)

// Try at most one lower-quality Vorbis rendition listed for this same track.
// Both files require an independent grant through the normal key provider.
func requestTrackFile(ctx context.Context, first *meta.AudioFile, files []*meta.AudioFile, request func(*meta.AudioFile) ([]byte, error)) (*meta.AudioFile, []byte, error) {
	key, err := request(first)
	var refusal *audio.KeyProviderError
	if !errors.As(err, &refusal) || refusal.Code != 1 || GetAudioFileFormatAudioFormat(first.GetFormat()) != AudioFormatOGGVorbis {
		return first, key, err
	}
	var next *meta.AudioFile
	best := 0
	for _, f := range files {
		if f == nil || f.Format == nil || len(f.FileId) == 0 || bytes.Equal(f.FileId, first.FileId) || GetAudioFileFormatAudioFormat(f.GetFormat()) != AudioFormatOGGVorbis {
			continue
		}
		rate := GetFormatBitrate(f.GetFormat())
		if rate > best && rate < GetFormatBitrate(first.GetFormat()) {
			next, best = f, rate
		}
	}
	if next == nil {
		return first, nil, err
	}
	if ctx.Err() != nil {
		return first, nil, ctx.Err()
	}
	key, err = request(next)
	return next, key, err
}
