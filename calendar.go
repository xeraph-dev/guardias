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
			iup.Label(strconv.Itoa(state.CalendarCellData(row, col).Day())).
				SetHandle(fmt.Sprintf("CALENDAR_CELL_LABEL_%d:%d", row, col)).
				SetBool("ACTIVE", state.CalendarCellInMonth(row, col))),
	)).SetAttributes("MINSIZE=80x80")
}

func CalendarPaginator(state *AppState) iup.Ihandle {
	update := func() {
		for row := range 6 {
			for col := range 7 {
				ih := iup.GetHandle(fmt.Sprintf("CALENDAR_CELL_LABEL_%d:%d", row, col))
				ih.SetAttribute("TITLE", strconv.Itoa(state.CalendarCellData(row, col).Day())).
					SetBool("ACTIVE", state.CalendarCellInMonth(row, col))
			}
		}
		iup.RefreshChildren(iup.GetHandle("CALENDAR"))
	}

	return iup.Hbox(
		iup.Fill(),
		iup.Button("<").On(iup.ActionCB, func(ih iup.Ihandle) int {
			state.PrevMonth()
			update()
			return iup.DEFAULT
		}),
		iup.Button("Hoy").On(iup.ActionCB, func(ih iup.Ihandle) int {
			state.Today()
			update()
			return iup.DEFAULT
		}),
		iup.Button(">").On(iup.ActionCB, func(ih iup.Ihandle) int {
			state.NextMonth()
			update()
			return iup.DEFAULT
		}),
	)
}

func Calendar(state *AppState) iup.Ihandle {
	cells := make([]iup.Ihandle, 42)
	for row := range 6 {
		for col := range 7 {
			cells[col+7*row] = CalendarCell(state, row, col)
		}
	}
	return iup.GridBox(cells...).SetAttributes(`NUMDIV=7, NORMALIZESIZE=BOTH, NGAPLIN=2, NGAPCOL=2`).SetHandle("CALENDAR")
}

func CalendarPanel(state *AppState) iup.Ihandle {
	return iup.Vbox(CalendarPaginator(state), Calendar(state))
}
