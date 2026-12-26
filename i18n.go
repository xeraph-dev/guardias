package main

import (
	"time"

	"github.com/gen2brain/iup-go/iup"
)

const (
	SPANISH_LK = "SPANISH"
	ENGLISH_LK = "ENGLISH"

	TODAY_L = "TODAY"

	JANUARY_L   = "JANUARY"
	FEBRUARY_L  = "FEBRUARY"
	MARCH_L     = "MARCH"
	APRIL_L     = "APRIL"
	MAY_L       = "MAY"
	JUNE_L      = "JUNE"
	JULY_L      = "JULY"
	AUGUST_L    = "AUGUST"
	SEPTEMBER_L = "SEPTEMBER"
	OCTOBER_L   = "OCTOBER"
	NOVEMBER_L  = "NOVEMBER"
	DECEMBER_L  = "DECEMBER"
)

func loadSpanish() {
	pack := iup.User()
	defer pack.Destroy()

	pack.SetAttribute(TODAY_L, "Hoy")

	pack.SetAttribute(JANUARY_L, "enero")
	pack.SetAttribute(FEBRUARY_L, "febrero")
	pack.SetAttribute(MARCH_L, "marzo")
	pack.SetAttribute(APRIL_L, "abril")
	pack.SetAttribute(MAY_L, "mayo")
	pack.SetAttribute(JUNE_L, "junio")
	pack.SetAttribute(JULY_L, "julio")
	pack.SetAttribute(AUGUST_L, "agosto")
	pack.SetAttribute(SEPTEMBER_L, "septiembre")
	pack.SetAttribute(OCTOBER_L, "octubre")
	pack.SetAttribute(NOVEMBER_L, "noviembre")
	pack.SetAttribute(DECEMBER_L, "diciembre")

	iup.SetLanguagePack(pack)
	iup.SetLanguage(SPANISH_LK)
}

func MonthL(month time.Month) string {
	switch month {
	case time.January:
		return JANUARY_L
	case time.February:
		return FEBRUARY_L
	case time.March:
		return MARCH_L
	case time.April:
		return APRIL_L
	case time.May:
		return MAY_L
	case time.June:
		return JUNE_L
	case time.July:
		return JULY_L
	case time.August:
		return AUGUST_L
	case time.September:
		return SEPTEMBER_L
	case time.October:
		return OCTOBER_L
	case time.November:
		return NOVEMBER_L
	case time.December:
		return DECEMBER_L
	default:
		panic("invalid month: " + month.String())
	}
}
