package main

import (
	"time"

	"github.com/gen2brain/iup-go/iup"
)

type CalendarCellData struct {
	date time.Time
}

func (data CalendarCellData) Date() time.Time {
	return data.date
}

func (data CalendarCellData) IsCurrentDay() bool {
	now, date := time.Now(), data.date
	return now.Year() == date.Year() && now.Month() == date.Month() && now.Day() == date.Day()
}

type CalendarState struct {
	date     time.Time
	data     [][]CalendarCellData
	selected time.Time
}

type IHState struct {
	calendar struct {
		self  iup.Ihandle
		title iup.Ihandle
		cells [6][7]iup.Ihandle
	}
}

type State struct {
	calendar CalendarState
	ih       IHState
	icons    map[iup.Ihandle]Icon
}

func NewState() *State {
	state := &State{}
	state.calendar.date = time.Now()
	state.calendar.data = make([][]CalendarCellData, 6)
	for row := range 6 {
		state.calendar.data[row] = make([]CalendarCellData, 7)
	}
	state.icons = make(map[iup.Ihandle]Icon)

	state.refreshCalendarCellData()
	return state
}

func (state *State) CalendarCellInMonth(row int, col int) bool {
	data := state.calendar.data[row][col]
	left := state.calendar.date.AddDate(0, 0, -state.calendar.date.Day())
	right := state.calendar.date.AddDate(0, 1, 0)
	right = right.AddDate(0, 0, -right.Day()+1)
	return data.date.After(left) && data.date.Before(right)
}

func (state *State) NextMonth() {
	state.calendar.date = state.calendar.date.AddDate(0, 1, 0)
	state.refreshCalendarCellData()
}
func (state *State) PrevMonth() {
	state.calendar.date = state.calendar.date.AddDate(0, -1, 0)
	state.refreshCalendarCellData()
}
func (state *State) Today() {
	state.calendar.date = time.Now()
	state.refreshCalendarCellData()
}
func (state *State) SelectCalendarCell(row int, col int) {
	state.calendar.selected = state.calendar.data[row][col].date
}

func (state *State) refreshCalendarCellData() {
	date := state.calendar.date
	date = date.AddDate(0, 0, -time.Now().Day()).AddDate(0, 0, 1)
	date = date.AddDate(0, 0, -((int(date.Weekday()) + 6) % 7))
	for row := range 6 {
		for col := range 7 {
			state.calendar.data[row][col].date = date
			date = date.AddDate(0, 0, 1)
		}
	}
}
