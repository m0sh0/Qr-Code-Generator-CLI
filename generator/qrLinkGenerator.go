package generator

import (
	"github.com/piglig/go-qr/v2"
)

type QrLinkGenerator struct {
	Url string
}

func (g *QrLinkGenerator) GenerateQrPng() ([]byte, error) {
	qr, err := qr.Encode(g.Url)
	if err != nil {
		return nil, err
	}

	png, err := qr.PNG()
	if err != nil {
		return nil, err
	}
	return png, nil
}

func (g *QrLinkGenerator) GenerateQrUnicode() (*qr.Code, error) {
	qr, err := qr.Encode(g.Url)
	if err != nil {
		return nil, err
	}
	return qr, nil
}
