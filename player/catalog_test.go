//go:build test_unit

package player

import (
	"bytes"
	"testing"

	meta "github.com/devgianlu/go-librespot/proto/spotify/metadata"
)

func TestVerifyRelink(t *testing.T) {
	gid := bytes.Repeat([]byte{1}, 16)
	track := &meta.Track{Gid: gid}
	if !validRelink(gid, track, "GB") {
		t.Fatal("expected matching permitted record")
	}
	if validRelink(gid, nil, "GB") || validRelink(gid, track, "") || validRelink(gid[:15], track, "GB") || validRelink(make([]byte, 16), track, "GB") {
		t.Fatal("accepted incomplete or inconsistent metadata")
	}
	track.Restriction = []*meta.Restriction{{CountryRestriction: &meta.Restriction_CountriesForbidden{CountriesForbidden: "GB"}}}
	if validRelink(gid, track, "GB") {
		t.Fatal("accepted unavailable track")
	}
}
