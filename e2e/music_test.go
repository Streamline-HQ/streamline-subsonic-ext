package e2e

import (
	"fmt"
	"net/url"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	outsideArtist = "mbar-00000000-0000-4000-8000-000000000001"
	outsideAlbum  = "mbal-00000000-0000-4000-8000-000000000002"
	outsideTrack  = "mbtr-00000000-0000-4000-8000-000000000003"
)

// None of these specs reaches MusicBrainz or ListenBrainz: each one stops at a
// check that runs before either is asked.
var _ = Describe("adding music", Label("e2e"), func() {
	validAdd := url.Values{
		"kind": {"album"}, "id": {outsideAlbum}, "title": {"IV"},
		"artistId": {outsideArtist}, "artistName": {"BADBADNOTGOOD"},
	}

	Context("with the Add music switch on, as every account starts", func() {
		var u *testUser

		BeforeEach(func() { u = app.subsonicUser("music") })

		It("reads the parameters, then the ids, before anything else", func() {
			Expect(errorCode(u.callError("streamline/searchMusic", nil))).
				To(Equal(10))
			Expect(errorCode(u.callError("streamline/searchMusic", url.Values{
				"query": {"  "},
			}))).To(Equal(10))
			Expect(errorCode(u.callError("streamline/searchMusic", url.Values{
				"genre": {"  "},
			}))).To(Equal(10))
			both := u.callError("streamline/searchMusic", url.Values{
				"query": {"badbadnotgood"}, "genre": {"Jazz"},
			})
			Expect(errorCode(both)).To(Equal(0))
			Expect(both["message"]).
				To(Equal("Give either query or genre, not both"))
			Expect(errorCode(u.callError("streamline/addMusic", nil))).To(Equal(10))

			bad := url.Values{
				"kind":  {"playlist"},
				"id":    {outsideAlbum},
				"title": {"x"},
			}
			Expect(errorCode(u.callError("streamline/addMusic", bad))).To(Equal(0))

			library := url.Values{"kind": {"artist"}, "id": {"ar-1"}, "title": {"x"}}
			Expect(errorCode(u.callError("streamline/addMusic", library))).
				To(Equal(70))
			wrongKind := url.Values{
				"kind": {"artist"}, "id": {outsideAlbum}, "title": {"x"},
			}
			Expect(errorCode(u.callError("streamline/addMusic", wrongKind))).
				To(Equal(70))
		})

		It("has no genre search without a ListenBrainz token", func() {
			refused := u.callError("streamline/searchMusic", url.Values{
				"genre": {"Jazz"},
			})
			Expect(errorCode(refused)).To(Equal(0))
			Expect(refused["message"]).
				To(Equal("Searching by genre is not available on this server"))
		})

		It("refuses a musicState with no id or a wrong one", func() {
			code := func(q url.Values) int {
				return errorCode(u.callError("streamline/musicState", q))
			}
			Expect(code(nil)).To(Equal(10))
			Expect(code(url.Values{"artistId": {"mbar-nope"}})).To(Equal(70))
			Expect(code(url.Values{"artistId": {"ar-1"}})).To(Equal(70))
			Expect(code(url.Values{"artistId": {outsideAlbum}})).To(Equal(70))
			Expect(code(url.Values{
				"artistId": {outsideArtist}, "albumId": {outsideArtist},
			})).To(Equal(70))
		})

		Context("with artists and albums in every state", Ordered, func() {
			mbid := func(n int) string {
				return fmt.Sprintf("0000a11c-0000-4000-8000-%012d", n)
			}
			BeforeAll(func() {
				now := coreTime(time.Now())
				exec := func(query string, args ...any) {
					GinkgoHelper()
					_, err := app.core.Exec(
						query,
						append([]any{now, now}, args...)...)
					Expect(err).NotTo(HaveOccurred())
				}
				for n, monitor := range map[int]string{1: "all", 2: "manual"} {
					exec(`INSERT INTO artists(create_time, update_time, mbid, name,
						monitor) VALUES(?, ?, ?, 'State', ?)`, mbid(n), monitor)
				}
				for n, a := range map[int]struct {
					monitored bool
					status    string
				}{
					10: {true, "available"}, 11: {true, "wanted"}, 12: {false, "wanted"},
				} {
					exec(`INSERT INTO albums(create_time, update_time, mbid, title,
						monitored, status, artist_albums) VALUES(?, ?, ?, 'State', ?, ?,
						(SELECT id FROM artists WHERE mbid = ?))`,
						mbid(n), a.monitored, a.status, mbid(1))
				}
				for n, kind := range map[int]string{3: "artist", 13: "album"} {
					exec(`INSERT INTO requests(create_time, update_time, media_type,
						media_mbid, title, user_requests)
						VALUES(?, ?, ?, ?, 'State', 1)`, kind, mbid(n))
				}
				// The shared library's specs count what the server holds.
				DeferCleanup(func() {
					for _, query := range []string{
						"DELETE FROM requests WHERE title = 'State'",
						"DELETE FROM albums WHERE title = 'State'",
						"DELETE FROM artists WHERE name = 'State'",
					} {
						_, err := app.core.Exec(query)
						Expect(err).NotTo(HaveOccurred())
					}
				})
			})

			DescribeTable(
				"answers the state of what it is asked about",
				func(artist, album int, want map[string]any) {
					q := url.Values{}
					if artist != 0 {
						q.Set("artistId", "mbar-"+mbid(artist))
					}
					if album != 0 {
						q.Set("albumId", "mbal-"+mbid(album))
					}
					Expect(obj(u.call("streamline/musicState", q), "musicState")).
						To(Equal(want))
				},
				Entry(
					"an artist held whole",
					1,
					0,
					map[string]any{"artist": "library"},
				),
				Entry(
					"an artist held as manual",
					2,
					0,
					map[string]any{"artist": "none"},
				),
				Entry("an artist asked for", 3, 0,
					map[string]any{"artist": "requested"}),
				Entry("an unknown artist", 4, 0, map[string]any{"artist": "none"}),
				Entry(
					"an album available",
					0,
					10,
					map[string]any{"album": "library"},
				),
				Entry(
					"an album monitored",
					0,
					11,
					map[string]any{"album": "requested"},
				),
				Entry(
					"an album not monitored",
					0,
					12,
					map[string]any{"album": "none"},
				),
				Entry(
					"an album asked for",
					0,
					13,
					map[string]any{"album": "requested"},
				),
				Entry("an unknown album", 0, 14, map[string]any{"album": "none"}),
				Entry("both", 3, 10,
					map[string]any{"artist": "requested", "album": "library"}),
			)

			It("answers XML", func() {
				got := u.get("streamline/musicState", url.Values{
					"f": {"xml"}, "artistId": {"mbar-" + mbid(1)},
					"albumId": {"mbal-" + mbid(11)},
				})
				Expect(string(got.Body)).To(ContainSubstring(
					`<musicState artist="library" album="requested"></musicState>`,
				))
			})
		})

		It("has no cover for an outside track", func() {
			wantCode(u.get("getCoverArt", url.Values{"id": {outsideTrack}}), 70)
		})

		It("answers the .view path as well", func() {
			Expect(errorCode(u.callError("streamline/searchMusic.view", nil))).
				To(Equal(10))
		})
	})

	Context("with the Add music switch off", func() {
		var u *testUser

		BeforeEach(func() {
			u = app.subsonicUser("nomusic")
			app.setSettings(u, map[string]any{"can_add_music": false})
		})

		It("refuses every call and the covers with error 50", func() {
			search := url.Values{"query": {"badbadnotgood"}}
			Expect(errorCode(u.callError("streamline/searchMusic", search))).
				To(Equal(50))
			genre := url.Values{"genre": {"Jazz"}}
			Expect(errorCode(u.callError("streamline/searchMusic", genre))).
				To(Equal(50))
			Expect(errorCode(u.callError("streamline/addMusic", validAdd))).
				To(Equal(50))
			state := url.Values{"artistId": {outsideArtist}}
			Expect(errorCode(u.callError("streamline/musicState", state))).
				To(Equal(50))
			for _, id := range []string{outsideArtist, outsideAlbum, outsideTrack} {
				wantCode(u.get("getCoverArt", url.Values{"id": {id}}), 50)
			}
		})

		It("refuses before it reads the parameters", func() {
			Expect(errorCode(u.callError("streamline/addMusic", nil))).To(Equal(50))
			Expect(errorCode(u.callError("streamline/musicState", nil))).
				To(Equal(50))
		})

		It(
			"still announces the capability, which is answered before sign-in",
			func() {
				advertised := list(
					rest(
						"getOpenSubsonicExtensions",
						url.Values{"f": {"json"}},
					).json(),
					"openSubsonicExtensions",
				)
				Expect(advertised).To(ContainElement(And(
					HaveKeyWithValue("name", "streamlineMusic"),
					HaveKeyWithValue("versions", ConsistOf(
						BeEquivalentTo(1), BeEquivalentTo(3),
					)),
				)))
			},
		)

		It("is lifted by switching it on again", func() {
			app.setSettings(u, map[string]any{"can_add_music": true})
			Expect(errorCode(u.callError("streamline/addMusic", nil))).To(Equal(10))
		})

		It("leaves another account's switch alone", func() {
			other := app.subsonicUser("music")
			Expect(errorCode(other.callError("streamline/addMusic", nil))).
				To(Equal(10))
		})
	})
})
