package bootstrap

import (
	"fmt"
	"log"
	tripsOperation "mini-trips-svc/internal/operation/tripssaver"
	handler "mini-trips-svc/internal/platform/rest/tripssaver"
	"mini-trips-svc/internal/platform/tripssaver"
	"net/http"
)

func Run() {
	repo := tripssaver.NewTrip()
	op := tripsOperation.NewTripOperation(repo)
	hdl := handler.NewHandler(op)
	http.HandleFunc("/api/v1/trips", hdl.ServeHTTP)
	fmt.Println("Listening on port 8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}
