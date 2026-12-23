package generator

import (
	"image/color"

	"github.com/piglig/go-qr/v2"
)

type qrGenerator interface {
	GenerateQrPng(
		foreground color.Color,
		finderRingColor color.Color,
		finderCenterColor color.Color,
		moduleShape qr.ModuleShape,
		finderShape qr.FinderShape,
	) ([]byte, error)
	GenerateQrUnicode() (*qr.Code, error)
}
