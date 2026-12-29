package main

import (
	"time"

	"github.com/gen2brain/iup-go/iup"
)

type Worker struct {
	name string
}

type State struct {
	icons map[iup.Ihandle]Icon

	calendar struct {
		date time.Time
		data [6][7]struct {
			date time.Time
		}
		selected time.Time
	}

	workers      map[int]Worker
	nextWorkerID int

	ih struct {
		calendar struct {
			self  iup.Ihandle
			title iup.Ihandle
			cells [6][7]iup.Ihandle
		}
		workers struct {
			active iup.Ihandle
			add    struct {
				form iup.Ihandle
				name iup.Ihandle
			}
		}
	}
}

func NewState() *State {
	state := &State{}
	state.calendar.date = time.Now()
	state.icons = make(map[iup.Ihandle]Icon)
	state.workers = make(map[int]Worker)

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
func (state *State) AddWorker(name string) int {
	id := state.nextWorkerID
	state.workers[id] = Worker{
		name: name,
	}
	state.nextWorkerID++
	return id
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
