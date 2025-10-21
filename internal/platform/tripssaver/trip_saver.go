package tripssaver

import (
	"context"
	"encoding/json"
	"fmt"
	"mini-trips-svc/internal"

	"github.com/google/uuid"
)

type tripRepo struct {
	trip map[string]Request
}

func NewTrip() *tripRepo {
	return &tripRepo{trip: make(map[string]Request)}
}

func (t tripRepo) Save(ctx context.Context, request internal.TripRequest) (string, error) {
	uuid, _ := uuid.NewUUID()
	req := Request{
		ID:        uuid.String(),
		Tittle:    request.Tittle,
		Country:   request.Country,
		StartDate: request.StartDate,
		EndDate:   request.EndDate,
		Price:     request.Price,
		Status:    request.Status,
	}
	t.trip[req.ID] = req

	fmt.Println("Trip was saved successfully")
	response, err := json.Marshal(t.trip)
	if err != nil {
		return "", err
	}
	fmt.Println(string(response))

	ID := t.trip[req.ID].ID

	return ID, nil
}
