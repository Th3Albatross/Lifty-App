package router

import (
	"database/sql"
	"fmt"
	"net/http"

	"backend/api"
	"backend/database"
	"backend/types"

	"github.com/labstack/echo"
)

type credentialPayload struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type queryPayload struct {
	SongTitle string `json:"song_title"`
	Limit     int    `json:"limit"`
	Page      int    `json:"page"`
}

func InitializeEndpoints(handler *echo.Echo, db *sql.DB, api *api.ApiState) {
	// Register
	handler.POST("/register", func(ctx echo.Context) error {
		var p credentialPayload
		if err := ctx.Bind(&p); err != nil {
			ctx.JSON(http.StatusBadRequest, map[string]any{
				"status": http.StatusBadRequest,
				"mesg":   err.Error(),
			})

			return err
		}

		err := database.AddUser(db, p.Username, p.Password)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, map[string]any{
				"status": http.StatusInternalServerError,
				"mesg":   err.Error(),
			})

			return err
		}

		ctx.JSON(http.StatusOK, map[string]any{
			"status": http.StatusOK,
			"mesg":   "OK",
		})

		return nil
	})

	// Login
	handler.POST("/login", func(ctx echo.Context) error {
		var p credentialPayload
		if err := ctx.Bind(&p); err != nil {
			ctx.JSON(http.StatusBadRequest, map[string]any{
				"status": http.StatusBadRequest,
				"mesg":   err.Error(),
			})

			return err
		}

		valid, err := database.ChkUser(db, p.Username, p.Password)
		if !valid {
			ctx.JSON(http.StatusInternalServerError, map[string]any{
				"status": http.StatusInternalServerError,
				"mesg":   err.Error(),
			})

			return err
		}

		ctx.JSON(http.StatusOK, map[string]any{
			"status": http.StatusOK,
			"mesg":   "OK",
		})

		return nil
	})

	// Query
	handler.GET("/query", func(ctx echo.Context) error {
		var p queryPayload
		if err := ctx.Bind(&p); err != nil {
			ctx.JSON(http.StatusBadRequest, map[string]any{
				"status": http.StatusBadRequest,
				"mesg":   err.Error(),
				"result": nil,
			})

			return err
		}

		if p.Limit <= 0 || p.Limit > 100 {
			ctx.JSON(http.StatusNotAcceptable, map[string]any{
				"status": http.StatusNotAcceptable,
				"mesg":   "Limit must be in range between 1 to 100!",
				"result": nil,
			})

			return nil
		}

		var exists int
		if err := db.QueryRow(`
		select exists (
			select 1 from songs where title like ?
		)
		`, fmt.Sprintf("%s%%", p.SongTitle)).Scan(&exists); err != nil {
			ctx.JSON(http.StatusInternalServerError, map[string]any{
				"status": http.StatusInternalServerError,
				"mesg":   err.Error(),
				"result": nil,
			})

			return err
		}

		songs := []types.Song{}
		if exists == 0 {
			var err error
			songs, err = api.LookupMusicInfoReturn(p.SongTitle, p.Limit, p.Page)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, map[string]any{
					"status": http.StatusInternalServerError,
					"mesg":   err.Error(),
					"result": nil,
				})

				return err
			}
		} else {
			rows, err := db.Query(`
			select songs.mbid, songs.title, artists.mbid, artists.artist_name from songs 
			inner join artists on songs.artist_id = artists.id 
			where songs.title like ? limit ? offset ?
			`, fmt.Sprintf("%s%%", p.SongTitle), p.Limit, p.Page*p.Limit)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, map[string]any{
					"status": http.StatusInternalServerError,
					"mesg":   err.Error(),
					"result": nil,
				})

				return err
			}

			for rows.Next() {
				var s types.Song
				rows.Scan(&s.Mbid, &s.Name, &s.Artist.Mbid, &s.Artist.Name)
				songs = append(songs, s)
			}

		}

		ctx.JSON(http.StatusOK, map[string]any{
			"status": http.StatusOK,
			"mesg":   "OK",
			"result": songs,
		})

		return nil
	})
}
