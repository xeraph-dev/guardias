package main

import "github.com/gen2brain/iup-go/iup"

func WorkersActiveListItem(state *State, id int) iup.Ihandle {
	worker := state.workers[id]

	return iup.Frame(
		iup.Hbox(
			// SetIconImage(state, iup.Label(""), GripVerticalIcon),
			iup.Label(worker.name),
			iup.Fill(),
			SetIconImage(state, iup.Button(""), PencilIcon).On(iup.ActionCB, func(iup.Ihandle) int {

				return iup.DEFAULT
			}),
			SetIconImage(state, iup.Button(""), TrashIcon),
		).SetAttributes("ALIGNMENT=ACENTER, NGAP=4"),
	)
}

func WorkersForm(state *State) iup.Ihandle {
	state.ih.workers.add.name = iup.Text()

	var addFormPopover iup.Ihandle
	addFormPopover = iup.Popover(
		iup.Vbox(
			iup.Hbox(iup.Label("_@"+NAME_L), state.ih.workers.add.name).SetAttribute("ALIGNMENT", "ACENTER"),
			iup.Button("_@"+ADD_L).On(iup.ActionCB, func(ih iup.Ihandle) int {
				if name := state.ih.workers.add.name.GetAttribute("VALUE"); name != "" {
					item := WorkersActiveListItem(state, state.AddWorker(name))
					list := iup.Append(state.ih.workers.active, item)
					iup.Map(item)
					iup.Refresh(list)

					addFormPopover.SetBool("VISIBLE", false)
					state.ih.workers.add.name.SetAttribute("VALUE", nil)
				}
				return iup.DEFAULT
			}),
		).SetAttributes("GAP=8, NMARGIN=8x8"),
	).SetAttribute("PLACEMENT", "BOTTOM")

	addButton := SetIconImage(state, iup.Button(""), PlusIcon).On(iup.ActionCB, func(ih iup.Ihandle) int {
		addFormPopover.SetBool("VISIBLE", true)
		return iup.DEFAULT
	})
	addFormPopover.SetAttributeHandle("ANCHOR", addButton)

	state.ih.workers.active = iup.Vbox().SetAttribute("NGAP", 2)

	return iup.Vbox(
		iup.Hbox(
			iup.Label("_@"+ACTIVES_L),
			iup.Fill(),
			addButton,
		).SetAttributes("ALIGNMENT=ACENTER, NMARGIN=4x0"),
		iup.Frame(iup.ScrollBox(state.ih.workers.active).On(iup.ActionCB, func(ih iup.Ihandle) int {
			iup.DrawParentBackground(ih)
			return iup.DEFAULT
		})),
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
