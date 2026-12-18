package ids

import (
	"math"
	"strconv"
	"strings"

	g "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = g.Describe("ids", g.Label("unit"), func() {
	g.It("round-trips every kind", func() {
		for kind, format := range map[string]func(uint32) string{
			KindArtist:   Artist,
			KindAlbum:    Album,
			KindTrack:    Track,
			KindPlaylist: Playlist,
			KindShare:    Share,
			KindRadio:    Radio,
		} {
			s := format(42)
			Expect(s).To(Equal(kind + "-42"))
			gotKind, gotID, err := Parse(s)
			Expect(err).NotTo(HaveOccurred())
			Expect(gotKind).To(Equal(kind))
			Expect(gotID).To(Equal(uint32(42)))
		}
	})

	g.It("accepts the largest row id", func() {
		_, id, err := Parse(Track(math.MaxUint32))
		Expect(err).NotTo(HaveOccurred())
		Expect(id).To(Equal(uint32(math.MaxUint32)))
	})

	g.DescribeTable("rejects a malformed id",
		func(s string) {
			_, _, err := Parse(s)
			Expect(err).To(HaveOccurred())
		},
		g.Entry("empty", ""),
		g.Entry("no separator", "tr42"),
		g.Entry("unknown kind", "xx-1"),
		g.Entry("no number", "tr-"),
		g.Entry("not a number", "tr-abc"),
		g.Entry("negative", "tr--1"),
		g.Entry("signed", "tr-+1"),
		g.Entry("overflows uint32", "tr-"+strconv.FormatUint(math.MaxUint32+1, 10)),
		g.Entry("a bare number", "42"),
	)
})

var _ = g.Describe("outside ids", g.Label("unit"), func() {
	const mbid = "00000000-0000-4000-8000-00000000000a"

	g.It("round-trips every outside kind, lowercasing the MBID", func() {
		for _, kind := range []string{
			KindOutsideArtist, KindOutsideAlbum, KindOutsideTrack,
		} {
			s := Outside(kind, strings.ToUpper(mbid))
			Expect(s).To(Equal(kind + "-" + mbid))
			gotKind, gotMBID, err := ParseOutside(s)
			Expect(err).NotTo(HaveOccurred())
			Expect(gotKind).To(Equal(kind))
			Expect(gotMBID).To(Equal(mbid))
		}
	})

	g.It("is not a library id", func() {
		_, _, err := Parse(Outside(KindOutsideAlbum, mbid))
		Expect(err).To(HaveOccurred())
	})

	g.DescribeTable("rejects what is not an outside id",
		func(s string) {
			_, _, err := ParseOutside(s)
			Expect(err).To(HaveOccurred())
		},
		g.Entry("empty", ""),
		g.Entry("a library artist", "ar-42"),
		g.Entry("a library album", Album(42)),
		g.Entry("a library track", Track(42)),
		g.Entry("no tail", "mbal-"),
		g.Entry("unknown kind", "mbxx-"+mbid),
		g.Entry("not a UUID", "mbal-42"),
		g.Entry("upper case", "mbal-"+strings.ToUpper(mbid)),
		g.Entry("trailing text", "mbal-"+mbid+"x"),
		g.Entry("leading text", "x-mbal-"+mbid),
	)
})
