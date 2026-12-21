package util

import (
	"fmt"
	"image/color"
	"strconv"

	"github.com/piglig/go-qr/v2"
)

func ParseColor(red, green, blue string) (color.RGBA, error) {
	r, err := parseChanel("red", red)
	if err != nil {
		return color.RGBA{}, err
	}

	g, err := parseChanel("green", green)
	if err != nil {
		return color.RGBA{}, err
	}

	b, err := parseChanel("blue", blue)
	if err != nil {
		return color.RGBA{}, err
	}

	return color.RGBA{R: r, G: g, B: b, A: 255}, nil
}

func ParseModuleShape(moduleShape string) (qr.ModuleShape, error) {
	switch moduleShape {
	case "square":
		return qr.ModuleSquare, nil
	case "rounded":
		return qr.ModuleRounded, nil
	case "dot":
		return qr.ModuleDot, nil
	}
	return 0, fmt.Errorf("%s is not a valid module shape", moduleShape)
}

func ParseFinderShape(finderShape string) (qr.FinderShape, error) {
	switch finderShape {
	case "square":
		return qr.FinderSquare, nil
	case "rounded":
		return qr.FinderRounded, nil
	case "circle":
		return qr.FinderCircle, nil
	}
	return 0, fmt.Errorf("%s is not a valid finder shape", finderShape)
}

func parseChanel(name, value string) (uint8, error) {
	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", name, err)
	}

	if n < 0 || n > 255 {
		return 0, fmt.Errorf("%s must be between 0 and 255", name)
	}
	return uint8(n), nil
}
