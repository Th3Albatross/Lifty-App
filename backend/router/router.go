package router

import (
	"backend/database"
	"database/sql"
	"net/http"

	"github.com/labstack/echo"
)

type credentialPayload struct {
	Username string `json:"username"`
	Password string `json:"password"`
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
}
