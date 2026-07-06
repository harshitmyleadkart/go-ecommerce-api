package product

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/go-playground/validator/v10"

	"github.com/myleadkart/student-api/internal/storage"
	"github.com/myleadkart/student-api/internal/types"
	"github.com/myleadkart/student-api/internal/utils/response"
)

func Create(storage storage.Product) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		var product types.Product

		err := json.NewDecoder(r.Body).Decode(&product)

		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("empty body")))
			return
		}

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		if err := validator.New().Struct(product); err != nil {
			validateErr := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(validateErr))
			return
		}

		id, err := storage.CreateProduct(product)
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusCreated, map[string]int64{
			"id": id,
		})

	}
}