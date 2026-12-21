package generator

import (
	"image/color"

	"github.com/piglig/go-qr/v2"
)

type QrLinkGenerator struct {
	Url string
}

func (g *QrLinkGenerator) GenerateQrPng(foreground color.Color) ([]byte, error) {
	code, err := qr.Encode(g.Url)
	if err != nil {
		return nil, err
	}

	png, err := code.PNG(qr.WithForeground(foreground))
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
