package product


import (
	"net/http"
	"strconv"

	"github.com/myleadkart/student-api/internal/storage"
	"github.com/myleadkart/student-api/internal/utils/response"
)

func GetByID(storage storage.Product) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		id := r.PathValue("id")

		productID, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		product, err := storage.GetProductByID(productID)
		if err != nil {
			response.WriteJson(w, http.StatusNotFound, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, product)
	}
}

func GetAll(storage storage.Product) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		products, err := storage.GetAllProducts()
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, products)
	}
}