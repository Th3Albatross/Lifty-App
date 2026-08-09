package main

import (
	"backend/api"
	"backend/database"
	"backend/router"
	"fmt"

	"github.com/labstack/echo"
)

func _main() {
	s := api.NewApiState(database.InitializeDB())
	fmt.Println(s.LookupMusicInfo("Fixing a hole"))
}

func main() {
	e := echo.New()
	db := database.InitializeDB()
	api := api.NewApiState(db)

	//e.Use(middleware.Recover())

	router.InitializeEndpoints(e, db, api)

	if err := e.Start(":8080"); err != nil {
		panic(err)
	}
}
