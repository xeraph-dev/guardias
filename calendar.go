package main

import (
	"strconv"

	"github.com/gen2brain/iup-go/iup"
)

func CalendarCell(state *State, row, col int) iup.Ihandle {
	data := state.calendar.data[row][col]

	state.ih.calendar.cells[row][col] = iup.Label(strconv.Itoa(data.date.Day())).SetBool("ACTIVE", state.CalendarCellInMonth(row, col))

	if isDateToday(data.date) {
		state.ih.calendar.cells[row][col].SetRGB("FGCOLOR", 255, 0, 0)
	}

	return iup.Frame(
		iup.BackgroundBox(
			iup.Vbox(
				iup.Hbox(iup.Fill(), state.ih.calendar.cells[row][col]),
			),
		).On(iup.ActionCB, func(ih iup.Ihandle) int {
			iup.DrawParentBackground(ih)
			return iup.DEFAULT
		}).On(iup.ButtonCB, func(ih iup.Ihandle, button, pressed, x, y int, status string) int {
			if button == iup.BUTTON1 && state.ih.calendar.cells[row][col].GetBool("ACTIVE") {
				if !state.calendar.selected.IsZero() {
					for row := range 6 {
						for col := range 7 {
							if state.calendar.selected.Equal(state.calendar.data[row][col].date) {
								state.ih.calendar.cells[row][col].SetAttribute("FGCOLOR", nil)
							}
							if isDateToday(state.calendar.data[row][col].date) {
								state.ih.calendar.cells[row][col].SetRGB("FGCOLOR", 255, 0, 0)
							}
						}
					}
				}
				state.SelectCalendarCell(row, col)
				state.ih.calendar.cells[row][col].SetRGB("FGCOLOR", 0, 0, 255)
			}
			return iup.DEFAULT
		}),
	)

}

func CalendarPaginator(state *State) iup.Ihandle {
	update := func() {
		state.ih.calendar.title.SetAttribute("TITLE", iup.GetLanguageString(MonthL(state.calendar.date.Month()))+" "+strconv.Itoa(state.calendar.date.Year()))

		for row := range 6 {
			for col := range 7 {
				data := state.calendar.data[row][col]
				ih := state.ih.calendar.cells[row][col]
				ih.SetAttribute("TITLE", strconv.Itoa(data.date.Day())).
					SetBool("ACTIVE", state.CalendarCellInMonth(row, col))
				if isDateToday(data.date) {
					ih.SetRGB("FGCOLOR", 255, 0, 0)
				} else {
					ih.SetAttribute("FGCOLOR", nil)
				}
				if !state.calendar.selected.IsZero() && state.calendar.selected.Equal(state.calendar.data[row][col].date) {
					state.ih.calendar.cells[row][col].SetRGB("FGCOLOR", 0, 0, 255)
				}
			}
		}
		iup.Refresh(state.ih.calendar.title)
		iup.RefreshChildren(state.ih.calendar.self)
	}

	state.ih.calendar.title = iup.Label(
		iup.GetLanguageString(MonthL(state.calendar.date.Month())) + " " + strconv.Itoa(state.calendar.date.Year()),
	).SetAttributes("FONTSIZE=16")

	return iup.Hbox(
		state.ih.calendar.title,
		iup.Fill(),
		SetIconImage(state, iup.Button(""), ChevronLeftIcon).On(iup.ActionCB, func(ih iup.Ihandle) int {
			state.PrevMonth()
			update()
			return iup.DEFAULT
		}),
		iup.Button("_@"+TODAY_L).On(iup.ActionCB, func(ih iup.Ihandle) int {
			state.Today()
			update()
			return iup.DEFAULT
		}),
		SetIconImage(state, iup.Button(""), ChevronRightIcon).On(iup.ActionCB, func(ih iup.Ihandle) int {
			state.NextMonth()
			update()
			return iup.DEFAULT
		}),
	).SetAttributes("ALIGNMENT=ACENTER").SetAttribute("NGAP", 8)
}

func Calendar(state *State) iup.Ihandle {
	cells := make([]iup.Ihandle, 42)
	for row := range 6 {
		for col := range 7 {
			cells[col+7*row] = CalendarCell(state, row, col)
		}
	}
	return iup.GridBox(cells...).SetAttributes(`NUMDIV=7, NORMALIZESIZE=BOTH, NGAPLIN=2, NGAPCOL=2`)
}

func CalendarPanel(state *State) iup.Ihandle {
	return iup.Vbox(CalendarPaginator(state), Calendar(state)).SetAttribute("NGAP", 8)
}
