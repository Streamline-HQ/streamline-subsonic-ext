# streamline-subsonic-ext

[![CI](https://github.com/Streamline-HQ/streamline-subsonic-ext/actions/workflows/ci.yaml/badge.svg)](https://github.com/Streamline-HQ/streamline-subsonic-ext/actions/workflows/ci.yaml)
[![Release](https://img.shields.io/github/v/release/Streamline-HQ/streamline-subsonic-ext?sort=semver)](https://github.com/Streamline-HQ/streamline-subsonic-ext/releases/latest)
[![License: GPL-3.0](https://img.shields.io/github/license/Streamline-HQ/streamline-subsonic-ext)](LICENSE)

A [Subsonic](https://www.subsonic.org/pages/api.jsp) 1.16.1 and [OpenSubsonic](https://opensubsonic.netlify.app/) server for [Streamline](https://github.com/DataHearth/streamline), shipped as a Streamline extension: a WebAssembly module (`subsonic.wasm`) the server loads and runs in a sandbox.

It lets any Subsonic app (Symfonium, DSub, Ultrasonic, Tempo, play:Sub, Feishin, Sublime Music, …) browse, search, stream and download your Streamline library.

- **API** at `/extensions/subsonic/rest`: point apps at `https://your-host/extensions/subsonic`.
- **Public share pages** at `/extensions/subsonic/share/<token>`.
- **Library access is read-only**, through the views Streamline grants the extension. Everything the extension owns (Subsonic passwords, per-account permissions, stars, ratings, play counts, playlists, play queues, bookmarks, shares, internet radio stations) lives in its own database.

## Features

| Area | Support |
| --- | --- |
| Browsing | Artist index (ignoring a leading *The, El, La, Los, Las, Le, Les*), tag and folder views, genres, artist biography, similar artists and songs, top songs |
| Lists | Album lists (newest, random, alphabetical, by year, by genre, starred, highest rated, most played, recently played), random songs, songs by genre, now playing |
| Search | `search`, `search2`, `search3`, including the empty query apps use to sync a library |
| Stars, ratings, plays | Per-user stars, 1–5 ratings and scrobbling |
| Playlists | Create, edit, reorder, make public, with generated mosaic covers |
| Play queue | Saved per device and resumed elsewhere, by song or by index |
| Bookmarks | Positions in long tracks and mixes |
| Sharing | Public links to songs, albums, artists or playlists, with expiry and a web player page |
| Streaming | Original file with byte-range seeking, or on-the-fly MP3 / Opus / AAC transcoding through Streamline's ffmpeg service, with per-account bit-rate caps |
| Covers | Album, artist, song and playlist covers, scaled to the requested size and cached |
| Lyrics | Sidecar `.lrc` files (timed, enhanced LRC) and embedded lyrics tags, with their language |
| Internet radio | A shared station list, managed by admins |
| Adding music | `streamline/searchMusic` and `streamline/addMusic` search MusicBrainz and add or request an artist, album or track in Streamline, as the signed-in account; `streamline/musicState` tells whether an artist or album is already there or asked for. `searchMusic` with `genre` instead of `query` lists the albums of a genre the library does not hold, ranked by ListenBrainz listeners |
| Admin | Library rescan and scan status, user listing, own password change |

OpenSubsonic extensions: `formPost`, `songLyrics`, `transcodeOffset`, `indexBasedQueue`, and `streamlineMusic` (this server's own, for the three calls above); JSON, XML and JSONP responses.

Not supported: podcasts, chat, jukebox mode, video and avatars.

The full user guide is [docs/wiki/Subsonic.md](docs/wiki/Subsonic.md).

## Install

Requires a Streamline release that serves extensions at `/extensions/<name>` (extension contract version 2). Adding music also needs a release that knows the `music_requests` service; releases before v4.3.0 do not. From the version that answers `streamline/musicState`, the extension needs a Streamline release with the `music_state` host function and does not start on an older one (v4.3.0 included), so update Streamline first. Searching by `genre` (`streamlineMusic` version 2) needs a ListenBrainz token in Streamline's config (`metadata.listenbrainz_token`); without one it is not announced and everything else works. From the version that answers it, the extension needs a Streamline release with the `music_info` host function and does not start on an older one. Version 1.x of this extension targets the release before it, which mounted it at `/rest` and `/share`.

1. Download `subsonic.wasm` and `subsonic.wasm.sha256` from the [latest release](../../releases/latest).
2. In Streamline, open **Settings → Extensions → Add**, give the URL of `subsonic.wasm` and its SHA-256, then review the views, folders and services it asks for. See the [Extensions](https://github.com/DataHearth/streamline/wiki/Extensions) wiki page.
3. Each user generates a **Subsonic password** from the **Subsonic** card on their account page. It is separate from the web login password and never works for the web UI.
4. In the app, use `https://your-host/extensions/subsonic` as the server, the account's **email** as the user name and the Subsonic password. In apps that offer several server types, pick Subsonic or OpenSubsonic.

Admins set what an account may do from an app (stream, download, manage playlists, share, rate, change its own password, add music, maximum bit rate) on the account's page, under **Subsonic apps**.

> Nothing is carried over from the Subsonic server that used to be built into Streamline: every account starts without a Subsonic password, and stars, playlists and the rest start empty.

### Permissions it requests

An update that adds `music_requests` is not run until an admin approves it, and every Subsonic app is cut off meanwhile. Once Streamline is on a release that knows `music_requests`, add it to the extension's grants in Streamline's configuration before updating. Before that, do not: Streamline refuses a grant it does not know and the extension would fail to load.

| Kind | Granted |
| --- | --- |
| Views | `artists`, `artist_members`, `albums`, `album_artists`, `tracks`, `music_credits`, `music_files`, `genres`, `users`, `user_logins` |
| Folders | `music`, `artwork`, `cache` |
| Services | `ffmpeg` (transcoding, cover scaling), `library_scan` (rescan from an app), `music_requests` (search MusicBrainz and add or request music in the name of any account) |

## Development

Requires Go (version in `go.mod`) and [Task](https://taskfile.dev).

```sh
task build                                 # subsonic.wasm (GOOS=wasip1 GOARCH=wasm)
task lint                                  # golangci-lint on the guest and e2e/
task fmt
task test:unit                             # host-free specs, natively
STREAMLINE_BIN=/path/to/streamline task test:e2e   # end-to-end against a real Streamline binary
```

The extension SDK is the `github.com/datahearth/streamline/extensions/sdk` module from the Streamline repository. It has no tagged release yet, so `go.mod` pins it to a commit; move it with `go get github.com/datahearth/streamline/extensions/sdk@<commit>`. To build against a local Streamline checkout, add it to your own `go.work` with `go work use ../streamline/extensions/sdk`, and keep that out of commits.

Releases are cut with `task release VERSION=X.Y.Z`: it sets `version` in `main.go`, regenerates `CHANGELOG.md` with git-cliff, then tags and pushes. CI publishes `subsonic.wasm` and its checksum with notes built from that changelog section.


## Contributing

Bug reports and PRs welcome — see [CONTRIBUTING.md](CONTRIBUTING.md) for setup,
the build/test loop, conventions and the policy on AI-assisted PRs. Participation
is governed by the [Code of Conduct](CODE_OF_CONDUCT.md).

Found a vulnerability? Don't open an issue — see [SECURITY.md](SECURITY.md).

## Streamline repositories

| Repository | What it is |
| --- | --- |
| [streamline](https://github.com/DataHearth/streamline) | The server: media manager, web UI and extension host |
| [streamline-player](https://github.com/Streamline-HQ/streamline-player) | The player apps (Android TV, desktop, web) and the HLS streaming engine |
| [streamline-player-ext](https://github.com/Streamline-HQ/streamline-player-ext) | The `player` extension: the API the player apps talk to |
| [streamline-opds-ext](https://github.com/Streamline-HQ/streamline-opds-ext) | OPDS 1.2 catalog for e-reader apps |
| [streamline-subsonic-ext](https://github.com/Streamline-HQ/streamline-subsonic-ext) | Subsonic / OpenSubsonic server for music apps |

## License

[GPL-3.0](LICENSE).
