package main

import "publicholidayevents/app"

func main() {
	app := app.NewApp()
	app.Init()
	app.Run()

}
