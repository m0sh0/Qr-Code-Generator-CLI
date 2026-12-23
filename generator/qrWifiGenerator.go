package generator

import (
	"Qr-Code-Generator-CLI/util"
	"fmt"
	"image/color"
	"strings"

	"github.com/piglig/go-qr/v2"
	"github.com/piglig/go-qr/v2/payload"
)

type QrWifiGenerator struct {
	Ssid     string
	Password string
	Auth     payload.WiFiAuth
}

func (g *QrWifiGenerator) GenerateQrPng(
	foreground color.Color,
	finderRingColor color.Color,
	finderCenterColor color.Color,
	moduleShape qr.ModuleShape,
	finderShape qr.FinderShape) ([]byte, error) {
	payload := payload.WiFi{SSID: g.Ssid, Password: g.Password, Auth: g.Auth}

	code, err := qr.Encode(payload.String())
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

func (g *QrWifiGenerator) GenerateQrUnicode() (*qr.Code, error) {
	payload := payload.WiFi{SSID: g.Ssid, Password: g.Password, Auth: g.Auth}

	code, err := qr.Encode(payload.String())
	if err != nil {
		return nil, err
	}
	return code, nil
}

func ParseAuth(auth string) (payload.WiFiAuth, error) {
	switch strings.ToLower(strings.TrimSpace(auth)) {
	case "wpa":
		return payload.WPA, nil
	case "wep":
		return payload.WEP, nil
	case "nopass":
		return payload.NoPass, nil
	default:
		return payload.NoPass, fmt.Errorf(util.ErrInvalidAuth)
	}
}
