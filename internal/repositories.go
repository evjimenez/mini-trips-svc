package internal

import "context"

type TripsSaver interface {
	Save(ctx context.Context, request TripRequest) (ID string, err error)
}

type TripRetriever interface {
	Retrieve(ctx context.Context, ID string) (TripResponse, error)
}
