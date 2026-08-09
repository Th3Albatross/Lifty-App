package router

import (
	"database/sql"
	"fmt"
	"net/http"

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
}

func InitializeEndpoints(handler *echo.Echo, db *sql.DB) {
	// Register
	handler.POST("/register", func(ctx echo.Context) error {
		var p credentialPayload
		if err := ctx.Bind(&p); err != nil {
			ctx.JSON(http.StatusInternalServerError, map[string]any{
				"status": 500,
				"mesg":   err.Error(),
			})

			return err
		}

		err := database.AddUser(db, p.Username, p.Password)
		if err != nil {
			ctx.JSON(http.StatusOK, map[string]any{
				"status": 500,
				"mesg":   err.Error(),
			})

			return err
		}

		ctx.JSON(http.StatusOK, map[string]any{
			"status": 200,
			"mesg":   "OK",
		})

		return nil
	})

	// Login
	handler.POST("/login", func(ctx echo.Context) error {
		var p credentialPayload
		if err := ctx.Bind(&p); err != nil {
			ctx.JSON(http.StatusInternalServerError, map[string]any{
				"status": 500,
				"mesg":   err.Error(),
			})

			return err
		}

		valid, err := database.ChkUser(db, p.Username, p.Password)
		if !valid {
			ctx.JSON(http.StatusInternalServerError, map[string]any{
				"status": 500,
				"mesg":   err.Error(),
			})

			return err
		}

		ctx.JSON(http.StatusOK, map[string]any{
			"status": 200,
			"mesg":   "OK",
		})

		return nil
	})

	// Query
	handler.GET("/query", func(ctx echo.Context) error {
		var p queryPayload
		if err := ctx.Bind(&p); err != nil {
			ctx.JSON(http.StatusInternalServerError, map[string]any{
				"status": 500,
				"mesg":   err.Error(),
				"result": nil,
			})

			return err
		}

		rows, err := db.Query(`
		select songs.mbid, songs.title, artists.mbid, artists.artist_name from songs 
		inner join artists on songs.artist_id = artists.id 
		where songs.title like ?
		`, fmt.Sprintf("%s%%", p.SongTitle))
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, map[string]any{
				"status": 500,
				"mesg":   err.Error(),
				"result": nil,
			})

			return err
		}

		_ = rows.Err()
		songs := []types.Song{}

		for rows.Next() {
			var s types.Song
			rows.Scan(&s.Mbid, &s.Name, &s.Artist.Mbid, &s.Artist.Name)
			songs = append(songs, s)
		}

		ctx.JSON(http.StatusOK, map[string]any{
			"status": 200,
			"mesg":   "OK",
			"result": songs,
		})

		return nil
	})
}
