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
)

//go:embed icons/chevron-left.png
var chevronLeftRaw []byte
var chevronLeftPNG image.Image

//go:embed icons/chevron-right.png
var chevronRightRaw []byte
var chevronRightPNG image.Image

func init() {
	chevronLeftPNG = must(png.Decode(bytes.NewReader(chevronLeftRaw)))
	chevronRightPNG = must(png.Decode(bytes.NewReader(chevronRightRaw)))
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
	}

	size := ih.GetInt("FONTSIZE")
	r, g, b := ih.GetRGB("FGCOLOR")
	base = colorizeImage(base, color.RGBA{r, g, b, 0})

	return ih.SetAttributeHandle("IMAGE", iup.ImageFromImage(base).SetAttribute("RESIZE", size, size))
}
