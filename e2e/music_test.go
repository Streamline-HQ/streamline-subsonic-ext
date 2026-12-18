package e2e

import (
	"net/url"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	outsideArtist = "mbar-00000000-0000-4000-8000-000000000001"
	outsideAlbum  = "mbal-00000000-0000-4000-8000-000000000002"
	outsideTrack  = "mbtr-00000000-0000-4000-8000-000000000003"
)

// None of these specs reaches MusicBrainz: each one stops at a check that
// runs before the host is called.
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

		It("refuses both calls and the covers with error 50", func() {
			search := url.Values{"query": {"badbadnotgood"}}
			Expect(errorCode(u.callError("streamline/searchMusic", search))).
				To(Equal(50))
			Expect(errorCode(u.callError("streamline/addMusic", validAdd))).
				To(Equal(50))
			for _, id := range []string{outsideArtist, outsideAlbum, outsideTrack} {
				wantCode(u.get("getCoverArt", url.Values{"id": {id}}), 50)
			}
		})

		It("refuses before it reads the parameters", func() {
			Expect(errorCode(u.callError("streamline/addMusic", nil))).To(Equal(50))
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
					HaveKeyWithValue("versions", ConsistOf(BeEquivalentTo(1))),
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
