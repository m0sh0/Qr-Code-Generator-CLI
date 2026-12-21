package generator

import (
	"image/color"

	"github.com/piglig/go-qr/v2"
)

type qrGenerator interface {
	GenerateQrPng(foregound color.Color) ([]byte, error)
	GenerateQrUnicode() (*qr.Code, error)
}
