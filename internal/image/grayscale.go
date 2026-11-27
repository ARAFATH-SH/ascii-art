package image

import (
	"image"
	"image/color"
)

func GrayScale(img image.Image) *image.Gray {
	return GrayScaleInvert(img, false)
}

func GrayScaleInvert(img image.Image, invert bool) *image.Gray {
	bounds := img.Bounds()
	gray := image.NewGray(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := color.GrayModel.Convert(img.At(x, y)).(color.Gray)
			if invert {
				gray.Set(x, y, color.Gray{Y: 255 - c.Y})
			} else {
				gray.Set(x, y, c)
			}
		}
	}
	return gray
}
