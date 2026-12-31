package main

import (
	"encoding/json"
	"errors"

	"github.com/datahearth/streamline/extensions/sdk"
	"github.com/streamline-hq/streamline-subsonic-ext/music"
)

func init() {
	register("streamline/searchMusic", searchMusic)
	register("streamline/addMusic", addMusic)
	register("streamline/musicState", musicState)
}

func searchMusic(c *reqCtx) sdk.Response {
	if err := c.require(permAddMusic); err != nil {
		return c.failErr(err)
	}
	res, err := music.Find(
		streamlineMusic{},
		c.user.ID,
		c.param("query"),
		c.param("genre"),
	)
	if err != nil {
		return c.failErr(err)
	}
	return c.ok(&body{MusicSearch: res})
}

func addMusic(c *reqCtx) sdk.Response {
	if err := c.require(permAddMusic); err != nil {
		return c.failErr(err)
	}
	res, err := music.Request(streamlineMusic{}, c.user.ID, music.AddParams{
		Kind:       c.param("kind"),
		ID:         c.param("id"),
		Title:      c.param("title"),
		ArtistID:   c.param("artistId"),
		ArtistName: c.param("artistName"),
		AlbumID:    c.param("albumId"),
	})
	if err != nil {
		return c.failErr(err)
	}
	return c.ok(&body{MusicAdd: res})
}

func musicState(c *reqCtx) sdk.Response {
	if err := c.require(permAddMusic); err != nil {
		return c.failErr(err)
	}
	res, err := music.StateOf(
		streamlineMusic{}, c.user.ID, c.param("artistId"), c.param("albumId"),
	)
	if err != nil {
		return c.failErr(err)
	}
	return c.ok(&body{MusicState: res})
}

// streamlineMusic is the music_requests host functions as music.Host. The
// SDK's types and music's carry the same JSON, so an answer crosses by it.
type streamlineMusic struct{}

func (streamlineMusic) Search(
	userID uint32,
	query string,
) (music.SearchResult, error) {
	res, err := sdk.MusicSearch(userID, query)
	if err != nil {
		return music.SearchResult{}, hostError(err)
	}
	return convert[music.SearchResult](res)
}

func (streamlineMusic) SearchGenre(
	userID uint32,
	genre string,
) (music.SearchResult, error) {
	res, err := sdk.MusicSearchGenre(userID, genre)
	if err != nil {
		return music.SearchResult{}, hostError(err)
	}
	return convert[music.SearchResult](res)
}

func (streamlineMusic) CanSearchGenre() (bool, error) {
	info, err := sdk.MusicInfo()
	if err != nil {
		return false, hostError(err)
	}
	return info.GenreSearch, nil
}

func (streamlineMusic) Add(call music.AddCall) (music.AddResult, error) {
	in, err := convert[sdk.MusicAddCall](call)
	if err != nil {
		return music.AddResult{}, err
	}
	res, err := sdk.MusicAdd(in)
	if err != nil {
		return music.AddResult{}, hostError(err)
	}
	return convert[music.AddResult](res)
}

func (streamlineMusic) State(call music.StateCall) (music.StateResult, error) {
	in, err := convert[sdk.MusicStateCall](call)
	if err != nil {
		return music.StateResult{}, err
	}
	res, err := sdk.MusicState(in)
	if err != nil {
		return music.StateResult{}, hostError(err)
	}
	return convert[music.StateResult](res)
}

// hostError is a refusal the host coded, as music names it; any other error
// is a failed host call and passes.
func hostError(err error) error {
	if refusal, ok := errors.AsType[*sdk.MusicError](err); ok {
		return &music.Error{Code: refusal.Code, Message: refusal.Message}
	}
	return err
}

func convert[To any](from any) (To, error) {
	var to To
	raw, err := json.Marshal(from)
	if err != nil {
		return to, err
	}
	return to, json.Unmarshal(raw, &to)
}
