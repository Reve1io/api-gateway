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

type SearchMeta struct {
	JobID     string `json:"job_id"`
	Status    string `json:"status"`
	RequestID string `json:"request_id"`
	Partial   bool   `json:"partial"`
}

type SearchResponse struct {
	Meta SearchMeta `json:"meta"`
	Data Offer      `json:"data"`
}

type GetJobMeta struct {
	JobID   string `json:"job_id"`
	Status  string `json:"status"`
	Partial bool   `json:"partial"`
}

type GetJobResponse struct {
	Meta   GetJobMeta `json:"meta"`
	Data   Offer      `json:"data"`
	Errors []string   `json:"errors"`
}
