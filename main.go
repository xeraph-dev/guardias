package main

import "github.com/gen2brain/iup-go/iup"

func MainDialog() iup.Ihandle {
	return iup.Dialog(
		iup.Hbox(
			Sidebar(),
			iup.Zbox(
				CalendarView(), SettingsView(),
			).SetAttribute("VALUE", CALENDAR_VIEW_NAME).SetHandle(VIEW_SELECTOR),
		).SetAttributes(`NMARGIN=8x8, GAP=8`),
	).SetAttributes(`TITLE="Guardias", EXPAND=YES, RESIZE=NO, MAXBOX=NO, MINBOX=NO`)
}

func main() {
	iup.Open()
	defer iup.Close()

	dialog := MainDialog()
	defer dialog.Destroy()

	iup.Show(dialog)
	iup.MainLoop()
}
