package main

import (
	"fmt"
	"strconv"

	"github.com/gen2brain/iup-go/iup"
)

func CalendarCell(state *AppState, row, col int) iup.Ihandle {
	return iup.Frame(iup.Vbox(
		iup.Hbox(
			iup.Fill(),
			iup.Label(strconv.Itoa(state.CalendarCellData(row, col).Date().Day())).
				SetHandle(fmt.Sprintf(CALENDAR_CELL_LABEL_H+"%d:%d", row, col)).
				SetBool("ACTIVE", state.CalendarCellInMonth(row, col))),
	))
}

func CalendarPaginator(state *AppState) iup.Ihandle {
	update := func() {
		iup.GetHandle(CALENDAR_TITLE_LABEL_H).SetAttribute("TITLE", iup.GetLanguageString(MonthL(state.CalendarDate().Month()))+" "+strconv.Itoa(state.CalendarDate().Year()))

		for row := range 6 {
			for col := range 7 {
				ih := iup.GetHandle(fmt.Sprintf(CALENDAR_CELL_LABEL_H+"%d:%d", row, col))
				ih.SetAttribute("TITLE", strconv.Itoa(state.CalendarCellData(row, col).Date().Day())).
					SetBool("ACTIVE", state.CalendarCellInMonth(row, col))
			}
		}
		iup.Refresh(iup.GetHandle(CALENDAR_TITLE_LABEL_H))
		iup.RefreshChildren(iup.GetHandle(CALENDAR_H))
	}

	return iup.Hbox(
		iup.Label(
			iup.GetLanguageString(MonthL(state.CalendarDate().Month()))+" "+strconv.Itoa(state.CalendarDate().Year()),
		).SetAttributes("FONTSIZE=16").SetHandle(CALENDAR_TITLE_LABEL_H),
		iup.Fill(),
		iup.Button("<").On(iup.ActionCB, func(ih iup.Ihandle) int {
			state.PrevMonth()
			update()
			return iup.DEFAULT
		}),
		iup.Button("_@"+TODAY_L).On(iup.ActionCB, func(ih iup.Ihandle) int {
			state.Today()
			update()
			return iup.DEFAULT
		}),
		iup.Button(">").On(iup.ActionCB, func(ih iup.Ihandle) int {
			state.NextMonth()
			update()
			return iup.DEFAULT
		}),
	).SetAttributes("ALIGNMENT=ACENTER")
}

func Calendar(state *AppState) iup.Ihandle {
	cells := make([]iup.Ihandle, 42)
	for row := range 6 {
		for col := range 7 {
			cells[col+7*row] = CalendarCell(state, row, col)
		}
	}
	return iup.GridBox(cells...).SetAttributes(`NUMDIV=7, NORMALIZESIZE=BOTH, NGAPLIN=2, NGAPCOL=2`).SetHandle(CALENDAR_H)
}

func CalendarPanel(state *AppState) iup.Ihandle {
	return iup.Vbox(CalendarPaginator(state), Calendar(state))
}
