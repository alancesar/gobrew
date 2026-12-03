package presenter

type (
	Fermentable struct {
		Quantity Mass    `json:"quantity"`
		Color    Color   `json:"color"`
		PPG      float64 `json:"ppg"`
		Mashed   bool    `json:"mashed"`
	}
)
