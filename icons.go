package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/png"

	"github.com/gen2brain/iup-go/iup"
)

type Icon int

const (
	ChevronLeftIcon Icon = iota
	ChevronRightIcon
	GripVerticalIcon
	PencilIcon
	TrashIcon
	PlusIcon
)

//go:embed icons/chevron-left.png
var chevronLeftRaw []byte
var chevronLeftPNG image.Image

//go:embed icons/chevron-right.png
var chevronRightRaw []byte
var chevronRightPNG image.Image

//go:embed icons/grip-vertical.png
var gripVerticalRaw []byte
var gripVerticalPNG image.Image

//go:embed icons/pencil.png
var pencilRaw []byte
var pencilPNG image.Image

//go:embed icons/trash.png
var trashRaw []byte
var trashPNG image.Image

//go:embed icons/plus.png
var plusRaw []byte
var plusPNG image.Image

func init() {
	chevronLeftPNG = must(png.Decode(bytes.NewReader(chevronLeftRaw)))
	chevronRightPNG = must(png.Decode(bytes.NewReader(chevronRightRaw)))
	gripVerticalPNG = must(png.Decode(bytes.NewReader(gripVerticalRaw)))
	pencilPNG = must(png.Decode(bytes.NewReader(pencilRaw)))
	trashPNG = must(png.Decode(bytes.NewReader(trashRaw)))
	plusPNG = must(png.Decode(bytes.NewReader(plusRaw)))
}

func SetIconImage(state *State, ih iup.Ihandle, icon Icon) iup.Ihandle {
	state.icons[ih] = icon

	if imh := ih.GetAttributeHandle("IMAGE"); imh != 0 {
		iup.Destroy(imh)
	}

	var base image.Image
	switch icon {
	case ChevronLeftIcon:
		base = chevronLeftPNG
	case ChevronRightIcon:
		base = chevronRightPNG
	case GripVerticalIcon:
		base = gripVerticalPNG
	case PencilIcon:
		base = pencilPNG
	case TrashIcon:
		base = trashPNG
	case PlusIcon:
		base = plusPNG
	}

	size := ih.GetInt("FONTSIZE")
	r, g, b := ih.GetRGB("FGCOLOR")
	base = colorizeImage(base, color.RGBA{r, g, b, 0})

	return ih.SetAttributeHandle("IMAGE", iup.ImageFromImage(base).SetAttribute("RESIZE", size, size))
}
