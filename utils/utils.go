package utils

import (
	"image"
	"math"
	"strings"

	"golang.org/x/image/draw"
)

func NRGBAToGray(img image.Image) *image.Gray {
	bounds := img.Bounds()
	gray := image.NewGray(bounds)
	draw.Draw(gray, bounds, img, bounds.Min, draw.Src)
	return gray
}
func ResizeImage(img image.Image, width, height int) image.Image {
	resized := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.NearestNeighbor.Scale(resized, resized.Bounds(), img, img.Bounds(), draw.Over, nil)
	return resized
}
func getChar(pixel uint8) rune {
	var chars = "@#S%?*+;:,. "
	value := float64(pixel) / 255.0
	gamma := 0.8
	value = math.Pow(value, gamma)
	index := int(value * float64(len(chars)-1))
	return rune(chars[index])
}
func ConvertToASCII(img *image.Gray) string {
	bounds := img.Bounds()
	var sb strings.Builder
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pix := img.GrayAt(x, y).Y
			pixChar := getChar(pix)
			sb.WriteRune(pixChar)
		}
		sb.WriteRune('\n')
	}
	return sb.String()
}
