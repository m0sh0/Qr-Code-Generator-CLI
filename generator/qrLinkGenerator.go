package generator

import (
	"image/color"

	"github.com/piglig/go-qr/v2"
)

type QrLinkGenerator struct {
	Url string
}

func (g *QrLinkGenerator) GenerateQrPng(
	foreground color.Color,
	finderRingColor color.Color,
	finderCenterColor color.Color,
	moduleShape qr.ModuleShape,
	finderShape qr.FinderShape) ([]byte, error) {
	code, err := qr.Encode(g.Url)
	if err != nil {
		return nil, err
	}

	png, err := code.PNG(
		qr.WithForeground(foreground),
		qr.WithModuleShape(moduleShape),
		qr.WithFinderShape(finderShape),
		qr.WithFinderColor(finderRingColor, finderCenterColor),
	)
	if err != nil {
		return nil, err
	}
	return png, nil
}

func (g *QrLinkGenerator) GenerateQrUnicode() (*qr.Code, error) {
	code, err := qr.Encode(g.Url)
	if err != nil {
		return nil, err
	}
	return code, nil
}
