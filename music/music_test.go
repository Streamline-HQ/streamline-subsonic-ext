package music

import (
	"encoding/json"
	"encoding/xml"
	"errors"

	g "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/streamline-hq/streamline-subsonic-ext/envelope"
)

const (
	artistMBID = "00000000-0000-4000-8000-000000000001"
	albumMBID  = "00000000-0000-4000-8000-000000000002"
	trackMBID  = "00000000-0000-4000-8000-000000000003"

	artistID = "mbar-" + artistMBID
	albumID  = "mbal-" + albumMBID
	trackID  = "mbtr-" + trackMBID
)

// fakeHost answers from fixed values and records what it was asked.
type fakeHost struct {
	result   SearchResult
	outcome  string
	err      error
	searched []string
	genres   []string
	canGenre bool
	users    []uint32
	added    []AddCall
	state    StateResult
	asked    []StateCall
}

func (f *fakeHost) Search(userID uint32, query string) (SearchResult, error) {
	f.users = append(f.users, userID)
	f.searched = append(f.searched, query)
	return f.result, f.err
}

func (f *fakeHost) SearchGenre(
	userID uint32,
	genre string,
) (SearchResult, error) {
	f.users = append(f.users, userID)
	f.genres = append(f.genres, genre)
	return f.result, f.err
}

func (f *fakeHost) CanSearchGenre() (bool, error) { return f.canGenre, f.err }

func (f *fakeHost) Add(call AddCall) (AddResult, error) {
	f.users = append(f.users, call.UserID)
	f.added = append(f.added, call)
	return AddResult{Outcome: f.outcome}, f.err
}

func (f *fakeHost) State(call StateCall) (StateResult, error) {
	f.users = append(f.users, call.UserID)
	f.asked = append(f.asked, call)
	return f.state, f.err
}

func asEnvelope(err error) *envelope.Error {
	g.GinkgoHelper()
	apiErr, ok := errors.AsType[*envelope.Error](err)
	Expect(ok).To(BeTrue(), "not a Subsonic error: %v", err)
	return apiErr
}

var _ = g.Describe("Find", g.Label("unit"), func() {
	artist := ArtistRef{MBID: artistMBID, Name: "BADBADNOTGOOD", State: "none"}
	album := AlbumRef{
		MBID: albumMBID, Title: "IV", Type: "album", Year: 2016, State: "requested",
	}
	full := SearchResult{
		Artists: []ArtistHit{{
			MBID: artistMBID, Name: "BADBADNOTGOOD",
			Disambiguation: "Canadian jazz band", State: "none",
		}},
		Albums: []AlbumHit{{AlbumRef: album, Artist: artist}},
		Tracks: []TrackHit{{
			MBID: trackMBID, Title: "Time Moves Slow", Duration: 290,
			State: "none", Album: album, Artist: artist,
		}},
	}

	g.It("answers the three lists with outside ids and the host's states", func() {
		h := &fakeHost{result: full}
		got, err := Find(h, 7, "  badbadnotgood ", "  ")
		Expect(err).NotTo(HaveOccurred())
		Expect(h.searched).To(Equal([]string{"badbadnotgood"}))
		Expect(h.users).To(Equal([]uint32{7}))
		Expect(got).To(Equal(&Search{
			Artist: []SearchArtist{{
				ID: artistID, Name: "BADBADNOTGOOD",
				Disambiguation: "Canadian jazz band", CoverArt: artistID,
				State: "none",
			}},
			Album: []SearchAlbum{{
				ID: albumID, Name: "IV", Artist: "BADBADNOTGOOD",
				ArtistID: artistID, ArtistState: "none", Year: 2016,
				AlbumType: "album", CoverArt: albumID, State: "requested",
			}},
			Song: []SearchSong{{
				ID: trackID, Title: "Time Moves Slow", Duration: 290,
				Artist: "BADBADNOTGOOD", ArtistID: artistID, ArtistState: "none",
				Album: "IV", AlbumID: albumID, AlbumState: "requested",
				AlbumType: "album", Year: 2016, CoverArt: albumID, State: "none",
			}},
		}))
	})

	g.It(
		"leaves out an empty list, and a zero year, duration or disambiguation",
		func() {
			h := &fakeHost{result: SearchResult{
				Artists: []ArtistHit{{MBID: artistMBID, Name: "A", State: "none"}},
				Tracks: []TrackHit{{
					MBID: trackMBID, Title: "T", State: "none",
					Album:  AlbumRef{MBID: albumMBID, Title: "IV", State: "none"},
					Artist: artist,
				}},
			}}
			got, err := Find(h, 1, "ab", "")
			Expect(err).NotTo(HaveOccurred())

			raw, err := json.Marshal(got)
			Expect(err).NotTo(HaveOccurred())
			var tree map[string][]map[string]any
			Expect(json.Unmarshal(raw, &tree)).To(Succeed())
			Expect(tree).NotTo(HaveKey("album"))
			Expect(tree["artist"][0]).NotTo(HaveKey("disambiguation"))
			Expect(tree["song"][0]).NotTo(HaveKey("duration"))
			Expect(tree["song"][0]).NotTo(HaveKey("year"))
		},
	)

	g.It("writes the attributes as XML", func() {
		h := &fakeHost{result: full}
		got, err := Find(h, 1, "ab", "")
		Expect(err).NotTo(HaveOccurred())
		raw, err := xml.Marshal(struct {
			XMLName xml.Name `xml:"r"`
			*Search `xml:"musicSearch"`
		}{Search: got})
		Expect(err).NotTo(HaveOccurred())
		Expect(string(raw)).To(And(
			ContainSubstring(`<artist id="`+artistID+`" name="BADBADNOTGOOD"`),
			ContainSubstring(`<album id="`+albumID+`" name="IV"`),
			ContainSubstring(`<song id="`+trackID+`" title="Time Moves Slow"`),
			ContainSubstring(`state="requested"`),
		))
		Expect(string(raw)).NotTo(ContainSubstring("busy"))
	})

	g.DescribeTable("refuses a call with neither query nor genre with error 10",
		func(query, genre string) {
			h := &fakeHost{}
			_, err := Find(h, 1, query, genre)
			Expect(asEnvelope(err)).To(Equal(envelope.MissingParam("query")))
			Expect(h.searched).To(BeEmpty())
			Expect(h.genres).To(BeEmpty())
		},
		g.Entry("empty", "", ""),
		g.Entry("spaces", "   ", "   "),
	)

	g.It("refuses both a query and a genre with error 0", func() {
		h := &fakeHost{}
		_, err := Find(h, 1, "ab", "Jazz")
		apiErr := asEnvelope(err)
		Expect(apiErr.Code).To(Equal(envelope.CodeGeneric))
		Expect(apiErr.Message).To(Equal("Give either query or genre, not both"))
		Expect(h.searched).To(BeEmpty())
		Expect(h.genres).To(BeEmpty())
	})

	g.It("asks the host for a genre's albums", func() {
		h := &fakeHost{result: SearchResult{Albums: full.Albums}}
		got, err := Find(h, 7, " ", "  Hip Hop ")
		Expect(err).NotTo(HaveOccurred())
		Expect(h.genres).To(Equal([]string{"Hip Hop"}))
		Expect(h.searched).To(BeEmpty())
		Expect(h.users).To(Equal([]uint32{7}))
		Expect(got.Artist).To(BeEmpty())
		Expect(got.Song).To(BeEmpty())
		Expect(got.Album).To(HaveLen(1))
		Expect(got.Album[0].ID).To(Equal(albumID))
	})

	g.It("answers an empty search for a genre with nothing to offer", func() {
		got, err := Find(&fakeHost{}, 1, "", "Jazz")
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(&Search{}))
	})

	g.It("announces the genre search only when the host can run it", func() {
		Expect(Versions(&fakeHost{canGenre: true})).To(Equal([]int{1, 2, 3}))
		Expect(Versions(&fakeHost{})).To(Equal([]int{1, 3}))
		refused := &fakeHost{canGenre: true, err: &Error{Code: CodeDenied}}
		Expect(Versions(refused)).To(Equal([]int{1, 3}))
	})

	g.It("says a server without the genre search has none", func() {
		h := &fakeHost{err: &Error{Code: CodeUnavailable, Message: "no token"}}
		_, err := Find(h, 1, "", "Jazz")
		Expect(asEnvelope(err)).To(Equal(&envelope.Error{
			Code:    envelope.CodeGeneric,
			Message: "Searching by genre is not available on this server",
		}))
	})

	g.It("words a failed genre search without naming MusicBrainz alone", func() {
		h := &fakeHost{err: &Error{Code: CodeFailed, Message: "host words"}}
		_, err := Find(h, 1, "", "Jazz")
		Expect(asEnvelope(err).Message).To(Equal(
			"The genre's albums could not be fetched, try again later",
		))
	})

	g.It("answers an ok busy marker when the host is busy", func() {
		h := &fakeHost{
			err: &Error{Code: CodeBusy, Message: "two searches are running"},
		}
		got, err := Find(h, 1, "ab", "")
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(&Search{Busy: true}))
		raw, err := json.Marshal(got)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(raw)).To(Equal(`{"busy":true}`))
	})

	g.DescribeTable(
		"maps a host code to a Subsonic error",
		func(code string, wantCode int, wantMessage string) {
			h := &fakeHost{err: &Error{Code: code, Message: "host words"}}
			_, err := Find(h, 1, "ab", "")
			apiErr := asEnvelope(err)
			Expect(apiErr.Code).To(Equal(wantCode))
			Expect(apiErr.Message).To(Equal(wantMessage))
		},
		g.Entry(
			"denied",
			CodeDenied,
			0,
			"Adding music is not available on this server",
		),
		g.Entry(
			"unavailable",
			CodeUnavailable,
			0,
			"Adding music is not available on this server",
		),
		g.Entry("unknown user", CodeUnknownUser, 40, "Wrong username or password"),
		g.Entry("locked", CodeLocked, 40, "Wrong username or password"),
		g.Entry("invalid", CodeInvalid, 0, "host words"),
		g.Entry(
			"unsupported",
			CodeUnsupported,
			0,
			"Adding a single track is not available yet",
		),
		g.Entry(
			"failed",
			CodeFailed,
			0,
			"MusicBrainz could not be reached, try again later",
		),
	)

	g.It("hands a failed host call back as it is, for the generic error", func() {
		boom := errors.New("sdk: host call failed")
		_, err := Find(&fakeHost{err: boom}, 1, "ab", "")
		Expect(err).To(MatchError(boom))
		_, isAPI := errors.AsType[*envelope.Error](err)
		Expect(isAPI).To(BeFalse())
	})
})

var _ = g.Describe("Request", g.Label("unit"), func() {
	album := AddParams{
		Kind: "album", ID: albumID, Title: "IV",
		ArtistID: artistID, ArtistName: "BADBADNOTGOOD",
	}
	track := AddParams{
		Kind: "track", ID: trackID, Title: "Time Moves Slow",
		ArtistID: artistID, ArtistName: "BADBADNOTGOOD", AlbumID: albumID,
	}
	artist := AddParams{Kind: "artist", ID: artistID, Title: "BADBADNOTGOOD"}

	g.It("sends an artist with its MBID and name only", func() {
		h := &fakeHost{outcome: "added"}
		p := artist
		p.ArtistID, p.ArtistName, p.AlbumID = artistID, "x", albumID
		got, err := Request(h, 7, p)
		Expect(err).NotTo(HaveOccurred())
		Expect(got).To(Equal(&Add{Outcome: "added"}))
		Expect(h.added).To(Equal([]AddCall{{
			UserID: 7, Kind: "artist", MBID: artistMBID, Title: "BADBADNOTGOOD",
		}}))
	})

	g.It("sends an album with its artist", func() {
		h := &fakeHost{outcome: "requested"}
		p := album
		p.AlbumID = albumID
		got, err := Request(h, 7, p)
		Expect(err).NotTo(HaveOccurred())
		Expect(got.Outcome).To(Equal("requested"))
		Expect(h.added).To(Equal([]AddCall{{
			UserID: 7, Kind: "album", MBID: albumMBID, Title: "IV",
			ArtistMBID: artistMBID, ArtistName: "BADBADNOTGOOD",
		}}))
	})

	g.It("sends a track with its album and artist", func() {
		h := &fakeHost{outcome: "added"}
		_, err := Request(h, 7, track)
		Expect(err).NotTo(HaveOccurred())
		Expect(h.added).To(Equal([]AddCall{
			{
				UserID:     7,
				Kind:       "track",
				MBID:       trackMBID,
				Title:      "Time Moves Slow",
				AlbumMBID:  albumMBID,
				ArtistMBID: artistMBID,
				ArtistName: "BADBADNOTGOOD",
			},
		}))
	})

	g.It("refuses a kind that is not artist, album or track with error 0", func() {
		h := &fakeHost{}
		p := album
		p.Kind = "playlist"
		_, err := Request(h, 1, p)
		apiErr := asEnvelope(err)
		Expect(apiErr.Code).To(Equal(envelope.CodeGeneric))
		Expect(apiErr.Message).To(Equal("kind must be artist, album or track"))
		Expect(h.added).To(BeEmpty())
	})

	g.DescribeTable(
		"refuses a missing parameter with error 10",
		func(p AddParams, name string) {
			h := &fakeHost{}
			_, err := Request(h, 1, p)
			Expect(asEnvelope(err)).To(Equal(envelope.MissingParam(name)))
			Expect(h.added).To(BeEmpty())
		},
		g.Entry("kind", AddParams{ID: artistID, Title: "x"}, "kind"),
		g.Entry("id", AddParams{Kind: "artist", Title: "x"}, "id"),
		g.Entry(
			"title",
			AddParams{Kind: "artist", ID: artistID, Title: "  "},
			"title",
		),
		g.Entry("album artistId", AddParams{
			Kind: "album", ID: albumID, Title: "x", ArtistName: "n",
		}, "artistId"),
		g.Entry("album artistName", AddParams{
			Kind: "album", ID: albumID, Title: "x", ArtistID: artistID,
		}, "artistName"),
		g.Entry("track albumId", AddParams{
			Kind:       "track",
			ID:         trackID,
			Title:      "x",
			ArtistID:   artistID,
			ArtistName: "n",
		}, "albumId"),
	)

	g.DescribeTable(
		"refuses an id of the wrong kind with error 70",
		func(mutate func(*AddParams)) {
			h := &fakeHost{}
			p := track
			mutate(&p)
			_, err := Request(h, 1, p)
			Expect(asEnvelope(err).Code).To(Equal(envelope.CodeNotFound))
			Expect(h.added).To(BeEmpty())
		},
		g.Entry("an album id for a track", func(p *AddParams) { p.ID = albumID }),
		g.Entry("a library id", func(p *AddParams) { p.ID = "tr-42" }),
		g.Entry(
			"a track as the artist",
			func(p *AddParams) { p.ArtistID = trackID },
		),
		g.Entry(
			"an artist as the album",
			func(p *AddParams) { p.AlbumID = artistID },
		),
	)

	g.It("reports a missing parameter before a bad id", func() {
		p := album
		p.ID, p.Title = "nope", ""
		_, err := Request(&fakeHost{}, 1, p)
		Expect(asEnvelope(err).Code).To(Equal(envelope.CodeMissingParam))
	})

	g.DescribeTable(
		"maps a host code to a Subsonic error",
		func(code string, wantCode int, wantMessage string) {
			h := &fakeHost{err: &Error{Code: code, Message: "host words"}}
			_, err := Request(h, 1, track)
			apiErr := asEnvelope(err)
			Expect(apiErr.Code).To(Equal(wantCode))
			Expect(apiErr.Message).To(Equal(wantMessage))
		},
		g.Entry(
			"denied",
			CodeDenied,
			0,
			"Adding music is not available on this server",
		),
		g.Entry(
			"unavailable",
			CodeUnavailable,
			0,
			"Adding music is not available on this server",
		),
		g.Entry("unknown user", CodeUnknownUser, 40, "Wrong username or password"),
		g.Entry("locked", CodeLocked, 40, "Wrong username or password"),
		g.Entry("invalid", CodeInvalid, 0, "host words"),
		g.Entry(
			"unsupported",
			CodeUnsupported,
			0,
			"Adding a single track is not available yet",
		),
		g.Entry("failed", CodeFailed, 0, "Streamline could not take the request"),
	)

	g.It("hands a failed host call back as it is, for the generic error", func() {
		boom := errors.New("sdk: host call failed")
		_, err := Request(&fakeHost{err: boom}, 1, artist)
		Expect(err).To(MatchError(boom))
		_, isAPI := errors.AsType[*envelope.Error](err)
		Expect(isAPI).To(BeFalse())
	})
})

var _ = g.Describe("StateOf", g.Label("unit"), func() {
	g.DescribeTable(
		"asks for the ids given and answers their states and no other",
		func(artist, album string, call StateCall, answer StateResult, wantJSON, wantXML string) {
			h := &fakeHost{state: answer}

			got, err := StateOf(h, 7, artist, album)

			Expect(err).NotTo(HaveOccurred())
			call.UserID = 7
			Expect(h.asked).To(Equal([]StateCall{call}))
			raw, err := json.Marshal(got)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(raw)).To(Equal(wantJSON))
			raw, err = xml.Marshal(struct {
				XMLName xml.Name `xml:"r"`
				State   *State   `xml:"musicState"`
			}{State: got})
			Expect(err).NotTo(HaveOccurred())
			Expect(string(raw)).To(Equal("<r>" + wantXML + "</r>"))
		},
		g.Entry("an artist", artistID, "",
			StateCall{ArtistMBID: artistMBID}, StateResult{Artist: "library"},
			`{"artist":"library"}`,
			`<musicState artist="library"></musicState>`),
		g.Entry("an album", " ", albumID,
			StateCall{AlbumMBID: albumMBID}, StateResult{Album: "requested"},
			`{"album":"requested"}`,
			`<musicState album="requested"></musicState>`),
		g.Entry("both", artistID, albumID,
			StateCall{ArtistMBID: artistMBID, AlbumMBID: albumMBID},
			StateResult{Artist: "none", Album: "library"},
			`{"artist":"none","album":"library"}`,
			`<musicState artist="none" album="library"></musicState>`),
	)

	g.DescribeTable(
		"refuses ids it cannot ask about before asking",
		func(artist, album string, code int) {
			h := &fakeHost{}
			_, err := StateOf(h, 1, artist, album)
			Expect(asEnvelope(err).Code).To(Equal(code))
			Expect(h.asked).To(BeEmpty())
		},
		g.Entry("none", "", "", envelope.CodeMissingParam),
		g.Entry("blank ones", " ", " ", envelope.CodeMissingParam),
		g.Entry("a malformed artist", "mbar-nope", "", envelope.CodeNotFound),
		g.Entry("a malformed album", artistID, "nope", envelope.CodeNotFound),
		g.Entry("an album as the artist", albumID, "", envelope.CodeNotFound),
		g.Entry("an artist as the album", "", artistID, envelope.CodeNotFound),
		g.Entry("a library id", "ar-1", "", envelope.CodeNotFound),
	)

	g.DescribeTable(
		"maps a host code to a Subsonic error",
		func(code string, wantCode int, wantMessage string) {
			h := &fakeHost{err: &Error{Code: code, Message: "host words"}}
			_, err := StateOf(h, 1, artistID, "")
			apiErr := asEnvelope(err)
			Expect(apiErr.Code).To(Equal(wantCode))
			Expect(apiErr.Message).To(Equal(wantMessage))
		},
		g.Entry("denied", CodeDenied, 0,
			"Adding music is not available on this server"),
		g.Entry("locked", CodeLocked, 40, "Wrong username or password"),
		g.Entry("failed", CodeFailed, 0, "Streamline could not read its library"),
	)
})
