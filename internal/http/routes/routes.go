package routes

import (
	"github.com/go-chi/chi/v5"
	product "github.com/myleadkart/student-api/internal/http/handlers/product"
	students "github.com/myleadkart/student-api/internal/http/handlers/student"
	"github.com/myleadkart/student-api/internal/storage/postgres"
)

func RegisterRoutes(router chi.Router, db *postgres.Postgres) {

	router.Route("/api", func(r chi.Router) {

		r.Route("/students", func(r chi.Router) {
			r.Post("/", students.New(db))
			r.Get("/{id}", students.GetById(db))
		})

		r.Route("/products", func(r chi.Router) {
			r.Post("/", product.Create(db))

			r.Get("/", product.GetAll(db))
			r.Delete("/{id}", product.Delete(db))

			r.Get("/{id}", product.GetByID(db))
			r.Put("/{id}", product.Update(db))
		})

	})

}
