package main

import "github.com/gen2brain/iup-go/iup"

type App struct {
}

func NewApp() *App {
	app := &App{}

	return app
}

func (app *App) Show() {}

func (app *App) Destroy() {}

func main() {
	iup.Open()
	defer iup.Close()

	app := NewApp()
	defer app.Destroy()
	app.Show()

	iup.MainLoop()
}
