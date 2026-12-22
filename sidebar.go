package main

import "github.com/gen2brain/iup-go/iup"

func Sidebar() iup.Ihandle {
	return iup.Vbox(
		iup.Label("Guardias"),
		iup.Button("Calendar").On(iup.ActionCB, func(ih iup.Ihandle) int {
			iup.GetHandle(VIEW_SELECTOR).SetAttribute("VALUE", CALENDAR_VIEW_NAME)
			return iup.DEFAULT
		}),
		iup.Button("Settings").On(iup.ActionCB, func(ih iup.Ihandle) int {
			iup.GetHandle(VIEW_SELECTOR).SetAttribute("VALUE", SETTINGS_VIEW_NAME)
			return iup.DEFAULT
		}),
	)
}
