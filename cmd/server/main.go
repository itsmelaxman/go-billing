package main

import (
	"fmt"
	"log"
	"net/http"

	billing "github.com/itsmelaxman/go-billing"
)

func main() {
	handler := billing.NewBillingHandler()
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	port := ":8080"
	fmt.Printf("Billing API running on http://localhost%s\n", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
