package models

type Product struct {
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	OldPrice float64 `json:"old_price,omitempty"`
	URL      string  `json:"url"`
	Category string  `json:"category"`
}

type Category struct {
	Name string
	URL  string
}

type ParserConfig struct {
	BaseURL    string
	ProxyURL   string
	Categories []Category
}
