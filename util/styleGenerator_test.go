package util

import (
	"image/color"
	"testing"

	"github.com/piglig/go-qr/v2"
	"github.com/stretchr/testify/require"
)

func TestParseColorHexValid(t *testing.T) {
	tests := []struct {
		name     string
		hexCode  string
		expected color.RGBA
	}{
		{
			name:     "black with prefix",
			hexCode:  "#000000",
			expected: color.RGBA{R: 0, G: 0, B: 0, A: 255},
		},
		{
			name:     "white without prefix",
			hexCode:  "FFFFFF",
			expected: color.RGBA{R: 255, G: 255, B: 255, A: 255},
		},
		{
			name:     "mixed channels",
			hexCode:  "#0c80f0",
			expected: color.RGBA{R: 12, G: 128, B: 240, A: 255},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseColorHex(tt.hexCode)
			require.NoError(t, err)
			require.Equal(t, tt.expected, got)
		})
	}
}

func TestParseColorHexRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		hexCode string
	}{
		{"empty", ""},
		{"short", "#fff"},
		{"long", "#1234567"},
		{"non-hex character", "#gg0000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseColorHex(tt.hexCode)
			require.Error(t, err)
			require.Equal(t, color.RGBA{}, got)
		})
	}
}

func TestParseModuleShape(t *testing.T) {
	tests := []struct {
		input string
		want  qr.ModuleShape
	}{
		{"square", qr.ModuleSquare},
		{"rounded", qr.ModuleRounded},
		{"dot", qr.ModuleDot},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseModuleShape(tt.input)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestParseModuleShapeRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{"", "circle", "triangle", "unknown"} {
		t.Run(input, func(t *testing.T) {
			_, err := ParseModuleShape(input)
			require.ErrorContains(t, err, input+" is not a valid module shape")
		})
	}
}

func TestParseFinderShape(t *testing.T) {
	tests := []struct {
		input string
		want  qr.FinderShape
	}{
		{"square", qr.FinderSquare},
		{"rounded", qr.FinderRounded},
		{"circle", qr.FinderCircle},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseFinderShape(tt.input)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestParseFinderShapeRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{"", "dot", "triangle", "unknown"} {
		t.Run(input, func(t *testing.T) {
			_, err := ParseFinderShape(input)
			require.ErrorContains(t, err, input+" is not a valid finder shape")
		})
	}
}
