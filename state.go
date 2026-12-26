package main

import (
	"context"
	"time"
)

type CalendarCellData struct {
	date time.Time
}

func (data CalendarCellData) Date() time.Time {
	return data.date
}

type AppState struct {
	calendarDate time.Time
	calendarData [][]CalendarCellData
}

func NewAppState() *AppState {
	state := &AppState{}
	state.calendarDate = time.Now()
	state.calendarData = make([][]CalendarCellData, 6)
	for row := range 6 {
		state.calendarData[row] = make([]CalendarCellData, 7)
	}

	state.refreshCalendarCellData()
	return state
}

func (state *AppState) CalendarDate() time.Time { return state.calendarDate }
func (state *AppState) CalendarCellData(row int, col int) CalendarCellData {
	return state.calendarData[row][col]
}
func (state *AppState) CalendarCellInMonth(row int, col int) bool {
	data := state.calendarData[row][col]
	left := state.calendarDate.AddDate(0, 0, -state.calendarDate.Day())
	right := state.calendarDate.AddDate(0, 1, 0)
	right = right.AddDate(0, 0, -right.Day()+1)
	return data.date.After(left) && data.date.Before(right)
}

func (state *AppState) NextMonth() {
	state.calendarDate = state.calendarDate.AddDate(0, 1, 0)
	state.refreshCalendarCellData()
}
func (state *AppState) PrevMonth() {
	state.calendarDate = state.calendarDate.AddDate(0, -1, 0)
	state.refreshCalendarCellData()
}
func (state *AppState) Today() {
	state.calendarDate = time.Now()
	state.refreshCalendarCellData()
}

func (state *AppState) refreshCalendarCellData() {
	date := state.calendarDate
	date = date.AddDate(0, 0, -time.Now().Day()).AddDate(0, 0, 1)
	date = date.AddDate(0, 0, -((int(date.Weekday()) + 6) % 7))
	for row := range 6 {
		for col := range 7 {
			state.calendarData[row][col].date = date
			date = date.AddDate(0, 0, 1)
		}
	}
}

func GetAppState(ctx context.Context) *AppState { return ctx.Value("APP_STATE").(*AppState) }
func SetAppState(ctx context.Context, state *AppState) context.Context {
	return context.WithValue(ctx, "APP_STATE", state)
}
