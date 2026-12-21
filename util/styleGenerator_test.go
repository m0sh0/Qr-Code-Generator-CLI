package util

import (
	"image/color"
	"testing"

	"github.com/piglig/go-qr/v2"
	"github.com/stretchr/testify/require"
)

func TestParseStyleValidRGB(t *testing.T) {
	tests := []struct {
		name  string
		red   string
		green string
		blue  string
		want  color.RGBA
	}{
		{
			name:  "all zero",
			red:   "0",
			green: "0",
			blue:  "0",
			want:  color.RGBA{R: 0, G: 0, B: 0, A: 255},
		},
		{
			name:  "all maximum",
			red:   "255",
			green: "255",
			blue:  "255",
			want:  color.RGBA{R: 255, G: 255, B: 255, A: 255},
		},
		{
			name:  "mixed values",
			red:   "12",
			green: "128",
			blue:  "240",
			want:  color.RGBA{R: 12, G: 128, B: 240, A: 255},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseColor(tt.red, tt.green, tt.blue)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestParseStyleRejectsInvalidChannels(t *testing.T) {
	tests := []struct {
		name    string
		red     string
		green   string
		blue    string
		wantErr string
	}{
		{"non-integer red", "x", "2", "3", "red must be an integer"},
		{"non-integer green", "1", "x", "3", "green must be an integer"},
		{"non-integer blue", "1", "2", "x", "blue must be an integer"},
		{"negative red", "-1", "2", "3", "red must be between 0 and 255"},
		{"too-large green", "1", "256", "3", "green must be between 0 and 255"},
		{"negative blue", "1", "2", "-1", "blue must be between 0 and 255"},
		{"empty red", "", "2", "3", "red must be an integer"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseColor(tt.red, tt.green, tt.blue)
			require.ErrorContains(t, err, tt.wantErr)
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
