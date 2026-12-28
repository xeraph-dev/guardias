package main

import (
	"github.com/gen2brain/iup-go/iup"
)

func main() {
	iup.Open()
	defer iup.Close()

	iup.SetGlobal("APPID", "dev.xeraph.guardias")

	loadSpanish()

	state := NewState()

	dialog := iup.Dialog(
		iup.Hbox(
			CalendarPanel(state),
			WorkersPanel(state),
		).SetAttributes(`NMARGIN=8x8, GAP=8, EXPANDCHILDREN=YES, NORMALIZESIZE=VERTICAL`),
	).SetAttributes(`TITLE="Guardias", EXPAND=YES, RESIZE=NO, MAXBOX=NO, MINBOX=NO`).On(iup.AppearanceChangedCB, func(ih iup.Ihandle, darkMode int) int {
		for ih, icon := range state.icons {
			SetIconImage(state, ih, icon)
		}
		return iup.DEFAULT
	})
	defer dialog.Destroy()

	iup.Show(dialog)
	iup.MainLoop()
}
