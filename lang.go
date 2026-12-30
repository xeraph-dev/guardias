package main

import (
	"time"

	"github.com/gen2brain/iup-go/iup"
)

const (
	SPANISH_LK = "SPANISH_LK"
	ENGLISH_LK = "ENGLISH_LK"

	JANUARY_L   = "JANUARY_L"
	FEBRUARY_L  = "FEBRUARY_L"
	MARCH_L     = "MARCH_L"
	APRIL_L     = "APRIL_L"
	MAY_L       = "MAY_L"
	JUNE_L      = "JUNE_L"
	JULY_L      = "JULY_L"
	AUGUST_L    = "AUGUST_L"
	SEPTEMBER_L = "SEPTEMBER_L"
	OCTOBER_L   = "OCTOBER_L"
	NOVEMBER_L  = "NOVEMBER_L"
	DECEMBER_L  = "DECEMBER_L"

	TODAY_L   = "TODAY_L"
	WORKERS_L = "WORKERS_L"
	SUMMARY_L = "SUMMARY_L"
	ACTIVES_L = "ACTIVES_L"
	ADD_L     = "ADD_L"
	EDIT_L    = "EDIT_L"
	NAME_L    = "NAME_L"
)

func loadSpanish() {
	pack := iup.User()
	defer pack.Destroy()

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

	pack.SetAttribute(TODAY_L, "Hoy")
	pack.SetAttribute(WORKERS_L, "Trabajadores")
	pack.SetAttribute(SUMMARY_L, "Resumen")
	pack.SetAttribute(ACTIVES_L, "Activos")
	pack.SetAttribute(ADD_L, "Agregar")
	pack.SetAttribute(EDIT_L, "Editar")
	pack.SetAttribute(NAME_L, "Nombre")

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
