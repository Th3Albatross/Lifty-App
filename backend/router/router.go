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
	SongTitle string `query:"song_title" query:"title"`
	Limit     int    `query:"limit"`
	Page      int    `query:"page"`
}

type queryPlaylistPayload struct {
	UserId int `query:"userid"`
	Limit  int `query:"limit"`
	Page   int `query:"page"`
}

type addPlaylistPayload struct {
	UserId int    `json:"userid"`
	Mbid   string `json:"mbid"`
}

func InitializeEndpoints(handler *echo.Echo, db *sql.DB, api *api.ApiState) {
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

	handler.POST("/login", func(ctx echo.Context) error {
		var p credentialPayload
		if err := ctx.Bind(&p); err != nil {
			ctx.JSON(http.StatusBadRequest, map[string]any{
				"status": http.StatusBadRequest,
				"mesg":   err.Error(),
			})

			return err
		}

		valid, userId, err := database.ChkUser(db, p.Username, p.Password)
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
			"result": map[string]int{
				"userid": userId,
			},
		})

		return nil
	})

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

		var songs []types.Song
		var err error

		if exists == 0 {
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
			songs, err = database.QuerySongs(db, p.SongTitle, p.Limit, p.Page)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, map[string]any{
					"status": http.StatusInternalServerError,
					"mesg":   err.Error(),
					"result": nil,
				})

				return err
			}

		}

		ctx.JSON(http.StatusOK, map[string]any{
			"status": http.StatusOK,
			"mesg":   "OK",
			"result": songs,
		})

		return nil
	})

	handler.GET("/playlist_query", func(ctx echo.Context) error {
		var p queryPlaylistPayload
		if err := ctx.Bind(&p); err != nil {
			ctx.JSON(http.StatusBadRequest, map[string]any{
				"status": http.StatusBadRequest,
				"mesg":   err.Error(),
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

		songs, err := database.QueryPlaylist(db, p.UserId, p.Limit, p.Page)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, map[string]any{
				"status": http.StatusInternalServerError,
				"mesg":   err.Error(),
				"result": nil,
			})

			return err
		}

		ctx.JSON(http.StatusOK, map[string]any{
			"status": http.StatusOK,
			"mesg":   "OK",
			"result": songs,
		})

		return nil
	})

	handler.POST("/playlist_add", func(ctx echo.Context) error {
		var p addPlaylistPayload
		if err := ctx.Bind(&p); err != nil {
			ctx.JSON(http.StatusBadRequest, map[string]any{
				"status": http.StatusBadRequest,
				"mesg":   err.Error(),
			})
			return err
		}

		err := database.AddToPlaylist(db, p.UserId, p.Mbid)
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

	handler.POST("/playlist_del", func(ctx echo.Context) error {
		var p addPlaylistPayload
		if err := ctx.Bind(&p); err != nil {
			ctx.JSON(http.StatusBadRequest, map[string]any{
				"status": http.StatusBadRequest,
				"mesg":   err.Error(),
			})
			return err
		}

		err := database.DelFromPlaylist(db, p.UserId, p.Mbid)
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
}
