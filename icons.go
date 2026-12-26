package main

import (
	"bytes"
	_ "embed"
	"image/png"

	"github.com/gen2brain/iup-go/iup"
)


//go:embed icons/chevron-left.png
var chevronLeftPNG []byte

func GetIconImage(color string, size int, name string)  {}

func loadIcons() {
	iup.ImageFromImage(must(png.Decode(bytes.NewReader(chevronLeftPNG))))
}
