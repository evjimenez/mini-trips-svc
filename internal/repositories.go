package internal

import "context"

type TripsSaver interface {
	Save(ctx context.Context, request TripRequest) error
}

//Para poder crear los otros endpoints, solo se tendria que agregar mas interfaces y crear capas rest y de operacion
