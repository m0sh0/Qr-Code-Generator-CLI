package generator

import "github.com/piglig/go-qr/v2"

type qrGenerator interface {
	GenerateQrPng(url string) ([]byte, error)
	GenerateQrUnicode(url string) (*qr.Code, error)
}
