// Package music is the Subsonic side of adding music to Streamline: the
// streamline/searchMusic, streamline/addMusic and streamline/musicState
// answers, built from what Streamline's music_requests host functions return. The host is behind Host
// so the package runs without one; its types mirror the SDK's, field for
// field, because the SDK only builds as wasm.
package music

import (
	"errors"
	"strings"

	"github.com/streamline-hq/streamline-subsonic-ext/envelope"
	"github.com/streamline-hq/streamline-subsonic-ext/ids"
)

// The codes of an Error, as the host names them.
const (
	CodeDenied      = "denied"
	CodeUnavailable = "unavailable"
	CodeInvalid     = "invalid"
	CodeUnsupported = "unsupported"
	CodeUnknownUser = "unknown_user"
	CodeLocked      = "locked"
	CodeBusy        = "busy"
	CodeFailed      = "failed"
)

// Error is a refusal the host answered with a code.
type Error struct{ Code, Message string }

func (e *Error) Error() string { return e.Message }

// Host is Streamline's music_requests service. UserID is the account the call
// is made for; the host trusts it.
type Host interface {
	Search(userID uint32, query string) (SearchResult, error)
	SearchGenre(userID uint32, genre string) (SearchResult, error)
	// CanSearchGenre tells whether SearchGenre can answer on this server.
	CanSearchGenre() (bool, error)
	Add(call AddCall) (AddResult, error)
	State(call StateCall) (StateResult, error)
}

type ArtistRef struct {
	MBID  string `json:"mbid"`
	Name  string `json:"name"`
	State string `json:"state"`
}

type AlbumRef struct {
	MBID  string `json:"mbid"`
	Title string `json:"title"`
	Type  string `json:"type"`
	Year  uint16 `json:"year,omitempty"`
	State string `json:"state"`
}

type ArtistHit struct {
	MBID           string `json:"mbid"`
	Name           string `json:"name"`
	Disambiguation string `json:"disambiguation,omitempty"`
	State          string `json:"state"`
}

type AlbumHit struct {
	AlbumRef
	Artist ArtistRef `json:"artist"`
}

type TrackHit struct {
	MBID     string    `json:"mbid"`
	Title    string    `json:"title"`
	Duration uint32    `json:"duration,omitempty"`
	State    string    `json:"state"`
	Album    AlbumRef  `json:"album"`
	Artist   ArtistRef `json:"artist"`
}

type SearchResult struct {
	Artists []ArtistHit `json:"artists"`
	Albums  []AlbumHit  `json:"albums"`
	Tracks  []TrackHit  `json:"tracks"`
}

type AddCall struct {
	UserID     uint32 `json:"user_id"`
	Kind       string `json:"kind"`
	MBID       string `json:"mbid"`
	AlbumMBID  string `json:"album_mbid,omitempty"`
	ArtistMBID string `json:"artist_mbid,omitempty"`
	ArtistName string `json:"artist_name,omitempty"`
	Title      string `json:"title"`
}

type AddResult struct {
	Outcome string `json:"outcome"`
}

type StateCall struct {
	UserID     uint32 `json:"user_id"`
	ArtistMBID string `json:"artist_mbid,omitempty"`
	AlbumMBID  string `json:"album_mbid,omitempty"`
}

type StateResult struct {
	Artist string `json:"artist,omitempty"`
	Album  string `json:"album,omitempty"`
}

// Search is the musicSearch element. A state is none, requested or library.
type Search struct {
	Busy   bool           `xml:"busy,attr,omitempty" json:"busy,omitempty"`
	Artist []SearchArtist `xml:"artist"              json:"artist,omitempty"`
	Album  []SearchAlbum  `xml:"album"               json:"album,omitempty"`
	Song   []SearchSong   `xml:"song"                json:"song,omitempty"`
}

type SearchArtist struct {
	ID             string `xml:"id,attr"                       json:"id"`
	Name           string `xml:"name,attr"                     json:"name"`
	Disambiguation string `xml:"disambiguation,attr,omitempty" json:"disambiguation,omitempty"`
	CoverArt       string `xml:"coverArt,attr"                 json:"coverArt"`
	State          string `xml:"state,attr"                    json:"state"`
}

type SearchAlbum struct {
	ID          string `xml:"id,attr"             json:"id"`
	Name        string `xml:"name,attr"           json:"name"`
	Artist      string `xml:"artist,attr"         json:"artist"`
	ArtistID    string `xml:"artistId,attr"       json:"artistId"`
	ArtistState string `xml:"artistState,attr"    json:"artistState"`
	Year        uint16 `xml:"year,attr,omitempty" json:"year,omitempty"`
	AlbumType   string `xml:"albumType,attr"      json:"albumType"`
	CoverArt    string `xml:"coverArt,attr"       json:"coverArt"`
	State       string `xml:"state,attr"          json:"state"`
}

type SearchSong struct {
	ID          string `xml:"id,attr"                 json:"id"`
	Title       string `xml:"title,attr"              json:"title"`
	Duration    uint32 `xml:"duration,attr,omitempty" json:"duration,omitempty"`
	Artist      string `xml:"artist,attr"             json:"artist"`
	ArtistID    string `xml:"artistId,attr"           json:"artistId"`
	ArtistState string `xml:"artistState,attr"        json:"artistState"`
	Album       string `xml:"album,attr"              json:"album"`
	AlbumID     string `xml:"albumId,attr"            json:"albumId"`
	AlbumState  string `xml:"albumState,attr"         json:"albumState"`
	AlbumType   string `xml:"albumType,attr"          json:"albumType"`
	Year        uint16 `xml:"year,attr,omitempty"     json:"year,omitempty"`
	CoverArt    string `xml:"coverArt,attr"           json:"coverArt"`
	State       string `xml:"state,attr"              json:"state"`
}

// Add is the musicAdd element: outcome is added or requested.
type Add struct {
	Outcome string `xml:"outcome,attr" json:"outcome"`
}

// State is the musicState element: the state of each id asked about, the other
// left out.
type State struct {
	Artist string `xml:"artist,attr,omitempty" json:"artist,omitempty"`
	Album  string `xml:"album,attr,omitempty"  json:"album,omitempty"`
}

// Versions are the versions of streamlineMusic h can answer: 1 is searchMusic
// and addMusic, 2 adds searchMusic by genre, 3 adds musicState. An app sends a
// genre only when it reads 2, so 2 is there only when h can search one.
func Versions(h Host) []int {
	if can, err := h.CanSearchGenre(); err != nil || !can {
		return []int{1, 3}
	}
	return []int{1, 2, 3}
}

// Find searches MusicBrainz for query, or lists the albums of genre that the
// library does not hold, for the account userID. A busy host
// answers a Search with only Busy set, not an error, so an app can tell it
// from a failure.
func Find(h Host, userID uint32, query, genre string) (*Search, error) {
	query, genre = strings.TrimSpace(query), strings.TrimSpace(genre)
	search, term := h.Search, query
	failed := "MusicBrainz could not be reached, try again later"
	switch {
	case query == "" && genre == "":
		return nil, envelope.MissingParam("query")
	case query != "" && genre != "":
		return nil, &envelope.Error{
			Code:    envelope.CodeGeneric,
			Message: "Give either query or genre, not both",
		}
	case genre != "":
		search, term = h.SearchGenre, genre
		failed = "The genre's albums could not be fetched, try again later"
	}
	res, err := search(userID, term)
	if err != nil {
		hostErr, _ := errors.AsType[*Error](err)
		if hostErr != nil && hostErr.Code == CodeBusy {
			return &Search{Busy: true}, nil
		}
		if genre != "" && hostErr != nil && hostErr.Code == CodeUnavailable {
			return nil, &envelope.Error{
				Code:    envelope.CodeGeneric,
				Message: "Searching by genre is not available on this server",
			}
		}
		return nil, apiError(err, failed)
	}
	out := &Search{}
	for _, a := range res.Artists {
		id := ids.Outside(ids.KindOutsideArtist, a.MBID)
		out.Artist = append(out.Artist, SearchArtist{
			ID: id, Name: a.Name, Disambiguation: a.Disambiguation,
			CoverArt: id, State: a.State,
		})
	}
	for _, a := range res.Albums {
		id := ids.Outside(ids.KindOutsideAlbum, a.MBID)
		out.Album = append(out.Album, SearchAlbum{
			ID: id, Name: a.Title, Artist: a.Artist.Name,
			ArtistID:    ids.Outside(ids.KindOutsideArtist, a.Artist.MBID),
			ArtistState: a.Artist.State, Year: a.Year, AlbumType: a.Type,
			CoverArt: id, State: a.State,
		})
	}
	for _, t := range res.Tracks {
		albumID := ids.Outside(ids.KindOutsideAlbum, t.Album.MBID)
		out.Song = append(out.Song, SearchSong{
			ID:          ids.Outside(ids.KindOutsideTrack, t.MBID),
			Title:       t.Title,
			Duration:    t.Duration,
			Artist:      t.Artist.Name,
			ArtistID:    ids.Outside(ids.KindOutsideArtist, t.Artist.MBID),
			ArtistState: t.Artist.State,
			Album:       t.Album.Title,
			AlbumID:     albumID,
			AlbumState:  t.Album.State,
			AlbumType:   t.Album.Type,
			Year:        t.Album.Year,
			CoverArt:    albumID,
			State:       t.State,
		})
	}
	return out, nil
}

// AddParams are the parameters of streamline/addMusic as the app sent them.
type AddParams struct {
	Kind, ID, Title, ArtistID, ArtistName, AlbumID string
}

// Request adds, or asks for, the artist, album or track the parameters name,
// as the account userID. Every missing parameter is error 10 before any id is
// read, and an id of the wrong kind is error 70.
func Request(h Host, userID uint32, p AddParams) (*Add, error) {
	kind := strings.TrimSpace(p.Kind)
	if kind == "" {
		return nil, envelope.MissingParam("kind")
	}
	idKind, ok := map[string]string{
		"artist": ids.KindOutsideArtist,
		"album":  ids.KindOutsideAlbum,
		"track":  ids.KindOutsideTrack,
	}[kind]
	if !ok {
		return nil, &envelope.Error{
			Code:    envelope.CodeGeneric,
			Message: "kind must be artist, album or track",
		}
	}
	needArtist, needAlbum := kind != "artist", kind == "track"
	for _, req := range []struct {
		name  string
		value string
		need  bool
	}{
		{"id", p.ID, true},
		{"title", p.Title, true},
		{"artistId", p.ArtistID, needArtist},
		{"artistName", p.ArtistName, needArtist},
		{"albumId", p.AlbumID, needAlbum},
	} {
		if req.need && strings.TrimSpace(req.value) == "" {
			return nil, envelope.MissingParam(req.name)
		}
	}

	call := AddCall{UserID: userID, Kind: kind, Title: strings.TrimSpace(p.Title)}
	var err error
	if call.MBID, err = outsideMBID(p.ID, idKind); err != nil {
		return nil, err
	}
	if needArtist {
		call.ArtistName = strings.TrimSpace(p.ArtistName)
		if call.ArtistMBID, err = outsideMBID(
			p.ArtistID,
			ids.KindOutsideArtist,
		); err != nil {
			return nil, err
		}
	}
	if needAlbum {
		if call.AlbumMBID, err = outsideMBID(
			p.AlbumID,
			ids.KindOutsideAlbum,
		); err != nil {
			return nil, err
		}
	}

	res, err := h.Add(call)
	if err != nil {
		return nil, apiError(err, "Streamline could not take the request")
	}
	return &Add{Outcome: res.Outcome}, nil
}

// StateOf is the state of the artist, the album or both, in the words a search
// gives its hits. At least one id is required, else error 10; an id of the
// wrong kind is error 70.
func StateOf(h Host, userID uint32, artistID, albumID string) (*State, error) {
	hasArtist := strings.TrimSpace(artistID) != ""
	hasAlbum := strings.TrimSpace(albumID) != ""
	if !hasArtist && !hasAlbum {
		return nil, envelope.MissingParam("artistId or albumId")
	}
	call := StateCall{UserID: userID}
	var err error
	if hasArtist {
		if call.ArtistMBID, err = outsideMBID(
			artistID,
			ids.KindOutsideArtist,
		); err != nil {
			return nil, err
		}
	}
	if hasAlbum {
		if call.AlbumMBID, err = outsideMBID(
			albumID,
			ids.KindOutsideAlbum,
		); err != nil {
			return nil, err
		}
	}
	res, err := h.State(call)
	if err != nil {
		return nil, apiError(err, "Streamline could not read its library")
	}
	return &State{Artist: res.Artist, Album: res.Album}, nil
}

// outsideMBID is the MBID of an outside id of the wanted kind; any other id is
// error 70, as for an id the server does not know.
func outsideMBID(id, wantKind string) (string, error) {
	kind, mbid, err := ids.ParseOutside(id)
	if err != nil || kind != wantKind {
		return "", envelope.NotFound()
	}
	return mbid, nil
}

// apiError is the Subsonic error for a failed host call. failed is worded by
// the caller, who knows what was being done. Anything that is not a coded
// refusal, a failed host call included, comes back as it is for the generic
// error.
func apiError(err error, failed string) error {
	hostErr, ok := errors.AsType[*Error](err)
	if !ok {
		return err
	}
	generic := func(msg string) error {
		return &envelope.Error{Code: envelope.CodeGeneric, Message: msg}
	}
	switch hostErr.Code {
	case CodeDenied, CodeUnavailable:
		return generic("Adding music is not available on this server")
	case CodeUnknownUser, CodeLocked:
		return envelope.WrongCredentials()
	case CodeInvalid:
		return generic(hostErr.Message)
	case CodeUnsupported:
		return generic("Adding a single track is not available yet")
	case CodeFailed:
		return generic(failed)
	}
	return err
}
