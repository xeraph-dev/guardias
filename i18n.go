package main

import "github.com/gen2brain/iup-go/iup"

const (
	SPANISH_LK = "SPANISH"
	ENGLISH_LK = "ENGLISH"

	CALENDAR_TODAY_L = "CALENDAR_TODAY"
)

func loadSpanish() {
	pack := iup.User()
	defer pack.Destroy()

	pack.SetAttribute(CALENDAR_TODAY_L, "Hoy")

	iup.SetLanguagePack(pack)
	iup.SetLanguage(SPANISH_LK)
}
