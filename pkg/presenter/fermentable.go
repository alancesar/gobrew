package presenter

// Fermentable is the JSON representation of a fermentable ingredient. It is
// not used by any endpoint yet.
type Fermentable struct {
	Quantity Mass  `json:"quantity"`
	Color    Color `json:"color"`
	// PPG is the gravity points per pound per US gallon.
	PPG    float64 `json:"ppg"    validate:"gt=0"`
	Mashed bool    `json:"mashed"`
}
