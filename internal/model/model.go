package model

type PriceBreak struct {
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

type Offer struct {
	MPN          string       `json:"mpn"`
	RequestedMPN string       `json:"requested_mpn"`
	RequestedQty int          `json:"requested_quantity"`
	Manufacturer string       `json:"manufacturer"`
	SellerName   string       `json:"seller_name,omitempty"`
	Supplier     string       `json:"supplier,omitempty"`
	Price        float64      `json:"price"`
	Currency     string       `json:"currency"`
	Stock        int          `json:"stock"`
	MOQ          int          `json:"moq"`
	DeliveryTime string       `json:"delivery_time"`
	PriceBreaks  []PriceBreak `json:"priceBreaks"`
	Source       string       `json:"source"`
}
