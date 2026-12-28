package main

import (
	"image"
	"image/color"
	"log"
	"time"
)

func must[T any](t T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return t
}

func colorizeImage(src image.Image, c color.Color) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	r8, g8, b8, _ := c.RGBA()

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := src.At(x, y).RGBA()
			dst.SetRGBA(x-b.Min.X, y-b.Min.Y, color.RGBA{
				uint8(r8 >> 8), uint8(g8 >> 8), uint8(b8 >> 8), uint8(a >> 8),
			})
		}
	}
	return dst
}

func isDateToday(date time.Time) bool {
	now := time.Now()
	return now.Year() == date.Year() && now.Month() == date.Month() && now.Day() == date.Day()
}
