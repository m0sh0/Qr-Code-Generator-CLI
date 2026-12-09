package generator

import (
	"github.com/piglig/go-qr/v2"
)

type QrLinkGenerator struct {
	Url string
}

func (*QrLinkGenerator) GenerateQrPng(url string) ([]byte, error) {
	qr, err := qr.Encode(url)
	if err != nil {
		return nil, err
	}

	png, err := qr.PNG()
	if err != nil {
		return nil, err
	}
	return png, nil
}

func (*QrLinkGenerator) GenerateQrUnicode(url string) (*qr.Code, error) {
	qr, err := qr.Encode(url)
	if err != nil {
		return nil, err
	}
	return qr, nil
}
