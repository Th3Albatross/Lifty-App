package main

import (
	"backend/api"
	"backend/database"
	"backend/router"
	"fmt"

	"github.com/labstack/echo"
)

func main() {
	s := api.NewApiState(database.InitializeDB())
	fmt.Println(s.LookupMusicInfo())
}

func _main() {
	e := echo.New()
	db := database.InitializeDB()

	//e.Use(middleware.Recover())

	router.InitializeEndpoints(e, db)

	if err := e.Start(":8080"); err != nil {
		panic(err)
	}
}
