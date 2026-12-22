package main

import "github.com/gen2brain/iup-go/iup"

func SettingsView() iup.Ihandle {
	return iup.Hbox(iup.Label("settings")).SetHandle(SETTINGS_VIEW_NAME)
}
