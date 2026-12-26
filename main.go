package main

import (
	"github.com/gen2brain/iup-go/iup"
)

func main() {
	iup.Open()
	defer iup.Close()

	iup.SetGlobal("APPID", "dev.xeraph.guardias")

	loadIcons()
	loadSpanish()

	state := NewState()

	dialog := iup.Dialog(
		iup.Hbox(
			CalendarPanel(state),
		).SetAttributes(`NMARGIN=8x8, GAP=8`),
	).SetAttributes(`TITLE="Guardias", EXPAND=YES, RESIZE=NO, MAXBOX=NO, MINBOX=NO`)
	defer dialog.Destroy()

	iup.Show(dialog)
	iup.MainLoop()
}
