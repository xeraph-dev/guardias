package main

import (
	"github.com/gen2brain/iup-go/iup"
)

func MainDialog(state *AppState) iup.Ihandle {
	return iup.Dialog(
		iup.Hbox(
			CalendarPanel(state),
		).SetAttributes(`NMARGIN=8x8, GAP=8`),
	).SetAttributes(`TITLE="Guardias", EXPAND=YES, RESIZE=NO, MAXBOX=NO, MINBOX=NO`)
}

func main() {
	iup.Open()
	defer iup.Close()

	loadSpanish()

	state := NewAppState()

	dialog := MainDialog(state)
	defer dialog.Destroy()

	iup.Show(dialog)
	iup.MainLoop()
}
