package tripssaver

import (
	"context"
	"errors"
	"mini-trips-svc/internal"
	"time"
)

const layout = "02-01-2006"

type TripCreator interface {
	Create(ctx context.Context, request Request) (ID string, err error)
}

type TripOperation struct {
	saverRepo internal.TripsSaver
}

func NewTripOperation(saverRepo internal.TripsSaver) *TripOperation {
	return &TripOperation{saverRepo: saverRepo}
}

func (op *TripOperation) Create(ctx context.Context, request Request) (ID string, err error) {

	startDate, err := time.Parse(layout, request.StartDate)
	if err != nil {
		return ID, err
	}

	endDate, err := time.Parse(layout, request.EndDate)
	if err != nil {
		return ID, err
	}

	if endDate.Before(startDate) {
		return ID, errors.New("end date cannot be before start date")
	}

	//Por el tiempo, pero aqui me falto crear las validaciones de las fechas y del status
	id, err := op.saverRepo.Save(ctx, internal.TripRequest{
		Tittle:    request.Tittle,
		Country:   request.Country,
		StartDate: startDate,
		EndDate:   endDate,
		Price:     request.Price,
		Status:    request.Status,
	})
	if err != nil {
		return ID, err
	}

	return id, nil
}
