package internal

import "time"

type TripRequest struct {
	ID      string
	Tittle  string
	Country string

	//usar expresiones regulares
	StartDate time.Time //19-10-2025
	EndDate   time.Time //25-10-2025

	Price  float64
	Status string
}
