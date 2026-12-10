package presenter

import (
	"gobrew/pkg/measure/color"
	"gobrew/pkg/measure/density"
	"gobrew/pkg/recipe/style"
	"gobrew/pkg/recipe/yeast"
)

type (
	// Number constrains numeric types accepted by [Range].
	Number interface {
		~int | ~int8 | ~int16 | ~int32 | ~int64 |
			~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
			~float32 | ~float64
	}

	// Range is an inclusive numeric interval in JSON responses.
	Range[T Number] struct {
		Min T `json:"min"`
		Max T `json:"max"`
	}
)

// Slice converts every element of items with convert. A nil input returns an
// empty non-nil slice so JSON always renders [] rather than null.
func Slice[In, Out any](items []In, convert func(In) Out) []Out {
	out := make([]Out, len(items))
	for i, item := range items {
		out[i] = convert(item)
	}

	return out
}

func densityRange(r *style.Range[density.Density]) *Range[float64] {
	if r == nil {
		return nil
	}

	return &Range[float64]{
		Min: r.Min.InSG(),
		Max: r.Max.InSG(),
	}
}

func floatRange(r *style.Range[float64]) *Range[float64] {
	if r == nil {
		return nil
	}

	return &Range[float64]{
		Min: r.Min,
		Max: r.Max,
	}
}

func colorRange(r *style.Range[color.Color]) *ColorRange {
	if r == nil {
		return nil
	}

	return &ColorRange{
		Min: NewColor(r.Min),
		Max: NewColor(r.Max),
	}
}

func temperatureRange(r *yeast.TemperatureRange) *Range[float64] {
	if r == nil {
		return nil
	}

	return &Range[float64]{
		Min: r.Min.InCelsius(),
		Max: r.Max.InCelsius(),
	}
}

func attenuationRange(r *yeast.AttenuationRange) *Range[float64] {
	if r == nil {
		return nil
	}

	return &Range[float64]{
		Min: r.Min,
		Max: r.Max,
	}
}

func nonNilSlice[T any](items []T) []T {
	if items == nil {
		return []T{}
	}

	return items
}
