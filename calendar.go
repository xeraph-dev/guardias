package main

import "github.com/gen2brain/iup-go/iup"

func CalendarView() iup.Ihandle {
	return iup.Hbox(iup.Label("calendar")).SetHandle(CALENDAR_VIEW_NAME)
}
