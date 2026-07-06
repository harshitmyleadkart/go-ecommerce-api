package routes

import (
	"github.com/go-chi/chi/v5"

	product "github.com/myleadkart/student-api/internal/http/handlers/product"
	"github.com/myleadkart/student-api/internal/storage"
)

func RegisterProductRoutes(router chi.Router, storage storage.Product) {

	router.Route("/products", func(r chi.Router) {

		r.Post("/", product.Create(storage))

	})

}