package color

import "strconv"

const (
	hexBase    = 16
	hexBitSize = 8
)

var (
	// srmToRGB maps each integer SRM value to the approximate shade of a beer
	// with that color. It is indexed directly by SRM: the array has maxSRMValue+1
	// slots and index 0 is unused, since SRM starts at minSRMValue (1). Keys are
	// constant, so an out-of-range key is a compile error.
	srmToRGB = [maxSRMValue + 1]RGB{
		1:  "#FFE699",
		2:  "#FFD878",
		3:  "#FFCA5A",
		4:  "#FFBF42",
		5:  "#FBB123",
		6:  "#F8A600",
		7:  "#F39C00",
		8:  "#EA8F00",
		9:  "#E58500",
		10: "#DE7C00",
		11: "#D77200",
		12: "#CF6900",
		13: "#CB6200",
		14: "#C35900",
		15: "#BB5100",
		16: "#B54C00",
		17: "#B04500",
		18: "#A63E00",
		19: "#A13700",
		20: "#9B3200",
		21: "#952D00",
		22: "#8E2900",
		23: "#882300",
		24: "#821E00",
		25: "#7B1A00",
		26: "#771900",
		27: "#701400",
		28: "#6A0E00",
		29: "#660D00",
		30: "#5E0B00",
		31: "#5A0A02",
		32: "#560A05",
		33: "#520907",
		34: "#4C0505",
		35: "#470606",
		36: "#440607",
		37: "#3F0708",
		38: "#3B0607",
		39: "#3A070B",
		40: "#36080A",
	}
)

type (
	// RGB is a color in "#RRGGBB" hexadecimal notation.
	RGB string
)

// RGB8 returns the 8-bit (0–255) red, green and blue components of rgb. It
// returns (0, 0, 0) if rgb is not a valid "#RRGGBB" string.
func (rgb RGB) RGB8() (r, g, b uint8) {
	if len(rgb) != len("#RRGGBB") || rgb[0] != '#' {
		return 0, 0, 0
	}

	red, errR := strconv.ParseUint(string(rgb[1:3]), hexBase, hexBitSize)
	green, errG := strconv.ParseUint(string(rgb[3:5]), hexBase, hexBitSize)
	blue, errB := strconv.ParseUint(string(rgb[5:7]), hexBase, hexBitSize)

	if errR != nil || errG != nil || errB != nil {
		return 0, 0, 0
	}

	return uint8(red), uint8(green), uint8(blue)
}
