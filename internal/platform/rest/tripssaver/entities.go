package tripssaver

type Request struct {
	Tittle    string  `json:"tittle"`
	Country   string  `json:"country"`
	StartDate string  `json:"startDate"`
	EndDate   string  `json:"endDate"`
	Price     float64 `json:"price"`
	Status    string  `json:"status"`
}
