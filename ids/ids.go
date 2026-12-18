// Package ids is the Subsonic id scheme: every id the server hands out is
// "<kind>-<row id>", so one parameter can name any kind and a handler can
// refuse the wrong one.
package ids

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const (
	KindArtist   = "ar"
	KindAlbum    = "al"
	KindTrack    = "tr"
	KindPlaylist = "pl"
	KindShare    = "sh"
	KindRadio    = "rs"
)

var knownKinds = map[string]struct{}{
	KindArtist: {}, KindAlbum: {}, KindTrack: {},
	KindPlaylist: {}, KindShare: {}, KindRadio: {},
}

func Format(kind string, id uint32) string {
	return fmt.Sprintf("%s-%d", kind, id)
}

func Artist(id uint32) string   { return Format(KindArtist, id) }
func Album(id uint32) string    { return Format(KindAlbum, id) }
func Track(id uint32) string    { return Format(KindTrack, id) }
func Playlist(id uint32) string { return Format(KindPlaylist, id) }
func Share(id uint32) string    { return Format(KindShare, id) }
func Radio(id uint32) string    { return Format(KindRadio, id) }

// Parse splits an id into its kind and row id. A kind this server never hands
// out, a missing or non-numeric tail and a tail that overflows uint32 are all
// malformed.
func Parse(s string) (kind string, id uint32, err error) {
	kind, tail, found := strings.Cut(s, "-")
	if _, known := knownKinds[kind]; !found || !known {
		return "", 0, fmt.Errorf("malformed id %q", s)
	}
	n, err := strconv.ParseUint(tail, 10, 32)
	if err != nil {
		return "", 0, fmt.Errorf("malformed id %q: %w", s, err)
	}
	return kind, uint32(n), nil
}

// An outside id names a MusicBrainz entity that may not be in the library:
// "<kind>-<mbid>". These kinds are not in knownKinds, so Parse refuses them
// and a library handler answers them as an id it does not know.
const (
	KindOutsideArtist = "mbar"
	KindOutsideAlbum  = "mbal"
	KindOutsideTrack  = "mbtr"
)

var outsideRe = regexp.MustCompile(
	`^(mbar|mbal|mbtr)-([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})$`,
)

func Outside(kind, mbid string) string { return kind + "-" + strings.ToLower(mbid) }

// ParseOutside splits an outside id into its kind and MBID. Anything else,
// a library id included, is malformed.
func ParseOutside(s string) (kind, mbid string, err error) {
	m := outsideRe.FindStringSubmatch(s)
	if m == nil {
		return "", "", fmt.Errorf("malformed outside id %q", s)
	}
	return m[1], m[2], nil
}
