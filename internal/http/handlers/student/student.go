package students

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

    "github.com/go-playground/validator/v10"
	"github.com/myleadkart/student-api/internal/storage"
	"github.com/myleadkart/student-api/internal/types"
	"github.com/myleadkart/student-api/internal/utils/response"
)

func New(storage storage.Student) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		//niche likhi line se Student struct ka ek empty object ban jayega
		var student types.Student

		slog.Info("Creating a User....")

		// Decode() ka kaam kya hai?
		// Ye browser se aaye JSON data ko lekar student object ke andar bharna hai.
		// NewDecoder() → JSON padhne ke liye Decoder object banata hai.
		// Ab is line ko poora English me padhte hain. -->> err := json.NewDecoder(r.Body).Decode(&student)
		// "Client ne jo request body bheji hai, usko JSON Decoder se padhkar student struct ke andar fill kar do. Agar kuch problem aaye to error return kar dena."
		err := json.NewDecoder(r.Body).Decode(&student)

		if errors.Is(err, io.EOF) {
			// EOF ->  Ye Go ka ek predefined error hai.
			// EOF ka full form hai. -->> End Of File
			// Lekin HTTP Request me iska matlab thoda alag socho.
			// Yahan iska meaning hai. "Main Body padhne gaya, lekin Body me kuch tha hi nahi."
			// errors.Is(err, io.EOF) isla matlb hota hia ki "Is error chain ke andar kahin io.EOF hai kya?"
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("empty body")))
			return
		}
		if err != nil {
			response.WriteJson(w, http.StatusBadGateway, response.GeneralError(err))
			return
		}

		if err := validator.New().Struct(student); err != nil {
			validateErrs := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(validateErrs))
			return
		}

		lastId, err := storage.CreateStudent(
			student.Name,
			student.Email,
			student.Age,
		)

		slog.Info("User Created Successfully", slog.String("userId", fmt.Sprint(lastId)))
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, err)
			return
		}

		response.WriteJson(w, http.StatusCreated, map[string]int64{"id": lastId})
	}
}

func GetById(storage storage.Student) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		slog.Info("Getting User ID", slog.String("id", id))
		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}
		student, e := storage.GetStudentById(intId)
		if e != nil {
			response.WriteJson(w, http.StatusNotFound, response.GeneralError(e))
			return
		}
		response.WriteJson(w, http.StatusOK, student)
	}
}
