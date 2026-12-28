package main

import "github.com/gen2brain/iup-go/iup"

func WorkersForm(state *State) iup.Ihandle {
	return iup.Vbox(
		iup.Hbox(
			iup.Label("_@"+ACTIVES_L),
			iup.Fill(),
			SetIconImage(state, iup.Button(""), PlusIcon),
		).SetAttributes("ALIGNMENT=ACENTER, NMARGIN=4x0"),
		iup.Frame(
			iup.Vbox(
				iup.Frame(
					iup.Hbox(
						// SetIconImage(state, iup.Label(""), GripVerticalIcon),
						iup.Label("Trabajador 1"),
						iup.Fill(),
						SetIconImage(state, iup.Button(""), PencilIcon),
						SetIconImage(state, iup.Button(""), TrashIcon),
					).SetAttributes("ALIGNMENT=ACENTER, NGAP=4"),
				),
				iup.Frame(
					iup.Hbox(
						iup.Label("Trabajador 2"),
						iup.Fill(),
						SetIconImage(state, iup.Button(""), PencilIcon),
						SetIconImage(state, iup.Button(""), TrashIcon),
					).SetAttributes("ALIGNMENT=ACENTER, NGAP=4"),
				),
			).SetAttribute("NGAP", 2),
		),
	).SetAttributes("NGAP=2")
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
	).SetAttributes("CHILDOFFSET=0x4")
}
