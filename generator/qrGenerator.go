package generator

import (
	"github.com/piglig/go-qr/v2"
)

func GenerateQrPng(link string) ([]byte, error) {
	qr, err := qr.Encode(link)
	if err != nil {
		return nil, err
	}

	png, err := qr.PNG()
	if err != nil {
		return nil, err
	}
	return png, nil
}

func GenerateQrUnicode(link string) (*qr.Code, error) {
	qr, err := qr.Encode(link)
	if err != nil {
		return nil, err
	}
	return qr, nil
}
