# Subsonic

The **Subsonic extension** ([streamline-subsonic-ext](https://github.com/Streamline-HQ/streamline-subsonic-ext), installed from Settings → Extensions, see [Extensions](https://github.com/DataHearth/streamline/wiki/Extensions)) speaks the Subsonic API (version 1.16.1) at `/extensions/subsonic/rest`, plus the OpenSubsonic extensions most modern apps look for. Point any Subsonic app at `https://your-host/extensions/subsonic` (the app adds `/rest` itself; in apps that offer several server types, such as Feishin, pick Subsonic or OpenSubsonic, not Navidrome) and sign in with your **email** as the user name and your **Subsonic password** as the password. Generate that password on the Account page (the **Subsonic** card, shown once the extension runs); it is separate from your login password and never works for the web UI.

Apps such as Symfonium, DSub, Ultrasonic, Tempo, play:Sub, Feishin and Sublime Music speak this API.

## What works

| Area | What you get |
| --- | --- |
| Browsing | Artists (A–Z index, filed past a leading The, El, La, Los, Las, Le or Les), artist → albums → songs in both the tag view and the folder view, genres, artist biography (the Wikipedia overview) and similar artists |
| Lists | Album lists: newest, random, A–Z by name or artist, by year, by genre, starred, highest rated, most played, recently played. Random songs, songs by genre, now playing, starred items |
| Search | All three versions (`search`, `search2`, `search3`), including the empty query apps use to sync the whole library |
| Stars, ratings and plays | Star and unstar songs, albums and artists; rate them 1–5; scrobbling counts plays and records when you last played something |
| Playlists | Create, rename, comment, reorder by removing and adding, make public, delete |
| Play queue sync | Save the queue on one device and pick it up on another, by song or by position (OpenSubsonic `indexBasedQueue`) |
| Bookmarks | Save a position in a song (useful for long tracks and DJ mixes) |
| Sharing | Public links to songs, albums, artists or playlists, with an optional description and expiry date |
| Streaming | The original file with seeking, or a transcode to MP3, Opus or AAC when the app asks for a lower bitrate or another format |
| Lyrics | From a `.lrc` file next to the song (timed, karaoke-style in apps that support it) or from lyrics embedded in the file's tags |
| Downloads | The original file, for offline listening |
| Internet radio | A shared list of radio streams; any user can listen, only admins can add, edit or remove stations |
| Adding music | An app that supports `streamlineMusic` searches MusicBrainz for artists, albums and tracks and adds them to Streamline, as the signed-in account: an admin or member adds at once, a request-only account sends a request. See [Adding music](#adding-music) |
| Library scan | "Rescan" in an app starts Streamline's library scan (admins only); the scan status reports how many tracks have a file |
| Users | Read your own account and change your own Subsonic password; admins can list accounts. Accounts and their Subsonic permissions are managed in the web UI |

Apps see only what you can play: an album appears once at least one of its songs is on disk, and an artist once one of their albums does. The rest of a followed discography (albums, EPs and singles Streamline knows about but holds no file for) stays out of the apps, and an album's song count and length cover its playable songs. **Newest** lists albums by when their music arrived, not by when the artist was added.

**Genres** come from each album's MusicBrainz genres; an album with none takes the genre of its artists (a split or a collaboration counts under each of them). A song shows its album's first genre, and genre lists, random songs and "songs by genre" match any of an album's genres.

**Similar artists** are the ones Streamline relates to the artist: those sharing a release with it, a band member, or a credit on each other's songs (featuring, performers); the list is filled up with artists of the same genre. Streamline has no listening-based similarity (such as last.fm's). Similar songs mix the artist's own songs with those of related artists and of its genre.

Each song carries its bit rate and, for a lossless file Streamline has measured, its bit depth and sampling rate (OpenSubsonic `bitDepth`, `samplingRate`), which apps that read them show as a quality badge such as 24-bit / 96 kHz.

Covers are cached by the app for a day (`Cache-Control: private, max-age=86400`). An app that asks for a cover at a size gets it scaled down so its larger side is that size, never enlarged; the scaled copy is kept in the extension's cache folder.

Not available: podcasts, chat, jukebox mode, video and avatars.

## Stars, ratings and play counts

Stars, ratings and play counts belong to you: other users never see yours. Playing a song through to the end in an app with scrobbling turned on counts one play on the song, its album and its artist, so "most played" and "recently played" album lists fill in as you listen. **Top songs** for an artist rank their songs by plays across every user, and stay empty until someone has listened.

**Now playing** shows what everyone is listening to, by user name (email) and app. An entry disappears when the song finishes, or a few minutes after the song should have ended if the app never says so. It is kept in the extension's own database.

## Playlists

A playlist is private to you unless you make it public. Public playlists show up for every user, but only you (or an admin) can change or delete them. Apps that read OpenSubsonic's `readonly` flag hide the edit actions on a playlist you cannot change. A song whose file disappears from the library is skipped when the playlist is shown, and comes back if the file returns.

## Sharing

Sharing creates a link like `https://your-host/extensions/subsonic/share/AbCdEf…` that anyone can open without an account. The page lists the shared songs with a player for each one and the album cover. It shows your display name, never your email. A link to an album or artist always plays what is in the library when it is opened, so an album shared before all its tracks arrived includes them later.

- The link is the only protection, so share it the way you would share a file.
- A link with an expiry date stops working on that date; deleting the share stops it at once.
- A link plays with its owner's permissions: creating one needs both the stream and share permissions, an account whose share permission is switched off stops every link it handed out, and one whose stream permission is switched off leaves its links listing songs without playing them, and a link's songs play within its owner's maximum bitrate.
- Your app's share list shows how often each link was opened and when it was last opened.
- The page is built from the address your app used to reach Streamline, so make sure the app points at your public address if you want links that work outside your network.

## Transcoding

By default an app gets the original file, so seeking and caching work as with any download. Streamline converts on the fly when the app asks for it:

- a **maximum bitrate** lower than the file's (common for "mobile data" settings), or
- a **format** other than the file's: MP3, Opus or AAC. A file already in that format is sent as it is: an AAC `.m4a` asked for as AAC, an Opus `.ogg` asked for as Opus (Streamline reads the file's codec to tell).

The converted stream uses the requested bitrate, between 32 and 320 kbps (MP3 defaults to 192, Opus to 128, AAC to 192 when only a format is asked for). Converted streams cannot be seeked by byte range; apps that support OpenSubsonic's `transcodeOffset` restart the stream at the right time instead. Starting at a time converts the song, so it needs Streamline's ffmpeg service: when none is available the app gets an error rather than the song from its start. An app that asks for the original file (`format=raw`) never gets a conversion: a start time is then ignored, and the app seeks by byte range. Any other conversion that cannot run sends the original file instead. The extension is granted the `ffmpeg` service, which runs Streamline's own ffmpeg with full trust.

## Lyrics

Put a `.lrc` file with the same name next to the song (`01 - Song.flac` and `01 - Song.lrc`, or `.LRC`) for timed lyrics. Lyrics embedded in the file are read too. Apps that ask for every version (OpenSubsonic `getLyricsBySongId`) get the `.lrc` first, then each embedded lyrics tag (for instance one per language), with the same words listed once. Apps that ask for one version get the `.lrc` when there is one. Section headers such as `[Chorus: Artist]` in untimed lyrics are kept as lines. Streamline never fetches lyrics from the internet: it only reads what is on disk.

Each version carries its language when the source names one: an `[la:fr]` line in the `.lrc`, or the language of an embedded MP3 lyrics frame (`eng`). Otherwise the language is unknown (`xxx`).

Looking lyrics up by artist and title (`getLyrics`) matches the artist the song is credited to as well as its album's, whatever the case.

## Users

Accounts are managed by an admin in Streamline's web UI (Settings → Users), never from a Subsonic app. An app's admin screen can list accounts (admins only), but creating, editing or deleting one is refused with a message pointing to the web UI. Anyone can read their own account.

- **The user name is the email** you sign in with.
- **Changing your password from an app** changes your own Subsonic password only, never your web login password, and only if your account allows it. Nobody can change another account's password from an app, admins included.
- **Permissions.** On a user's page in the web UI, the **Subsonic apps** card (an admin edits it for another user) has switches for what the account may do from an app: stream, download, create and edit playlists, create share links, rate, add music, and change their own Subsonic password. Every account starts with all of them on. They never limit the web UI, and browsing, searching, starring and scrobbling are always allowed.
- **Maximum bitrate.** The same card caps the account's streams (64 to 320 kbps, or no limit). Every stream above the cap is converted, even when the app asks for the original file. The cap needs Streamline's ffmpeg: without it the original file is sent.

## Adding music

`streamline/searchMusic` (`query` or `genre`) and `streamline/addMusic` (`kind`, `id`, `title`, and for an album or track `artistId`, `artistName`, and for a track `albumId`) answer in the usual envelope, as `musicSearch` and `musicAdd`. The ids they hand out (`mbar-…`, `mbal-…`, `mbtr-…`, a MusicBrainz id after the prefix) name music that may not be in the library, and `getCoverArt` serves the cover of an artist or album among them. An artist's cover is only known for a while after a search that listed it; otherwise `getCoverArt` answers a bare 404.

`searchMusic` takes `query` or `genre`: neither is error 10, both is error 0. With `genre`, a genre's name such as `Hip Hop`, `musicSearch` lists up to 30 studio albums and soundtracks of that genre that the library does not hold, at most two per artist, drawn at random from what people listen to on [ListenBrainz](https://listenbrainz.org) and sorted by number of listeners. The draw is kept for a day, so the list changes from one day to the next and a very popular album can be missing from it. It holds albums only, and is empty when nothing is found. `genre` needs version 2 of `streamlineMusic`, which is there only when Streamline's config holds a ListenBrainz token (`metadata.listenbrainz_token`); without one `genre` is error 0. It is error 0 too when ListenBrainz or MusicBrainz does not answer: nothing is remembered, and a later try can succeed.

Each item has a `state`: `none`, `requested` or `library`. A search answers `<musicSearch busy="true"/>` while Streamline is running other searches for this extension; the app asks again. `musicAdd` answers `added` or `requested`.

`streamline/musicState` answers the state of an artist or an album the app already knows by its MusicBrainz id, without a search. It takes `artistId` (`mbar-…`), `albumId` (`mbal-…`) or both, and answers `{"musicState": {"artist": "library", "album": "none"}}`, or `<musicState artist="library" album="none"/>` in XML, with only the fields asked about. The states are the ones a search gives: `library` is an artist followed for all its releases or an album available, `requested` one that is on its way or waits for approval, and `none` anything else that can still be asked for, an id Streamline does not know included. Neither id is error 10, and a malformed id or one of another kind is error 70. It reads Streamline's database only, so it answers at once.

`getOpenSubsonicExtensions` lists `streamlineMusic` with versions 1 (`searchMusic` and `addMusic`), 2 (`searchMusic` by `genre`, only with a ListenBrainz token) and 3 (`musicState`).

The **Add music** switch on the **Subsonic apps** card turns these calls and the covers off for an account, with error 50. It is on by default. `getOpenSubsonicExtensions` is answered before sign-in and lists `streamlineMusic` whatever the switch says. Streamline must approve the `music_requests` service for the extension.

Adding a single track needs track requests in Streamline, which do not exist yet: `addMusic` with `kind=track` answers an error until they do.

## Library scan

Streamline does not scan a music folder for new files: music arrives through downloads and imports (see [Importing an Existing Library](https://github.com/DataHearth/streamline/wiki/Importing-an-Existing-Library)). A rescan from an app starts the library scan the host offers extensions, which notices files that were deleted or moved outside Streamline; `getScanStatus` answers whether it is running and how many tracks hold a file. Only admins can start it.

## Starting fresh

This extension replaces the Subsonic server that used to be built into Streamline, and nothing is carried over from it: every account has to generate a new Subsonic password, and stars, ratings, play counts, playlists, play queues, bookmarks, shares and radio stations start empty.
