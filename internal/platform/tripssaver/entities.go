package tripssaver

import "time"

type Request struct {
	ID        string
	Tittle    string
	Country   string
	StartDate time.Time
	EndDate   time.Time
	Price     float64
	Status    string
}
