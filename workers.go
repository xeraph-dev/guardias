package main

import "github.com/gen2brain/iup-go/iup"

func WorkersForm(state *State) iup.Ihandle {
	return iup.Frame(
		iup.Vbox(
			iup.Label("form"),
		),
	)
}

func WorkersSummary(state *State) iup.Ihandle {
	return iup.Frame(
		iup.Vbox(
			iup.Label("summary"),
		),
	)
}

func WorkersPanel(state *State) iup.Ihandle {
	return iup.Tabs(
		WorkersForm(state).SetAttribute("TABTITLE", iup.GetLanguageString(WORKERS_L)),
		WorkersSummary(state).SetAttribute("TABTITLE", iup.GetLanguageString(SUMMARY_L)),
	)
}
