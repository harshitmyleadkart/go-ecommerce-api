package product

import (
	"net/http"
	"strconv"

	"github.com/myleadkart/student-api/internal/storage"
	"github.com/myleadkart/student-api/internal/utils/response"
)

func Delete(storage storage.Product) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		id := r.PathValue("id")

		productID, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		err = storage.DeleteProduct(productID)
		if err != nil {
			response.WriteJson(w, http.StatusNotFound, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, map[string]string{
			"message": "Product deleted successfully",
		})
	}
}