package api

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"go.uploadedlobster.com/musicbrainzws2"
)

type ApiState struct {
	client *musicbrainzws2.Client
	ctx context.Context
	conn *sql.DB
}

func NewApiState(db *sql.DB) *ApiState {
	s := new(ApiState)

	s.client = musicbrainzws2.NewClient(musicbrainzws2.AppInfo{
		Name:    "lifty_backend",
		Version: "2.0",
	})
	s.ctx = context.Background()
	s.conn = db

	return s
}

func (s *ApiState) LookupMusicInfo() (err error) {
	r := musicbrainzws2.SearchReleasesResult{}

	for attempts := 0;; attempts++ {
		if attempts >= 3 {
			return err
		}

		r, err = s.client.SearchReleases(s.ctx, musicbrainzws2.SearchFilter{
			Query: "Bell Bottom",
		}, musicbrainzws2.Paginator{Offset: 0, Limit: 100})
		/*r, err = s.client.SearchRecordings(s.ctx, musicbrainzws2.SearchFilter{
			Query: "Bell Bottom",
		}, musicbrainzws2.Paginator{Offset: 0, Limit: 100})*/

		if err != nil {
			switch err.(*musicbrainzws2.ClientError).StatusCode {
			case http.StatusTooManyRequests:
				time.Sleep(5 * time.Second)
				continue
			default:
				continue
			}
		}

		break
	}

	tx, err := s.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	startist, err := tx.Prepare("insert ignore into artists(mbid, artist_name) values (?, ?)")
	if err != nil {
		return err
	}
	defer startist.Close()

	stalbum, err := tx.Prepare("insert ignore into albums(mbid, title, release_date) values (?, ?, ?)")
	if err != nil {
		return err
	}
	defer stalbum.Close()

	stsong, err := tx.Prepare("insert ignore into songs(mbid, title, artist_id) values (?, ?, ?)")
	if err != nil {
		return err
	}
	defer stsong.Close()

	stlid, err := tx.Prepare("select last_insert_id()")
	if err != nil {
		return err
	}
	defer stsong.Close()

	var artistId, albumId int

	_ = albumId

	for _, song := range r.Releases {
		startist.Exec(song.ArtistCreditID, song.ArtistCredit.String())
		stlid.QueryRow().Scan(&artistId)
		stsong.Exec(song.ID, song.Title, artistId)
	}

	return tx.Commit()
}
