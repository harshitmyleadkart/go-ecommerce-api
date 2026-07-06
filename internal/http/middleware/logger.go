package middleware

import (
	"fmt"
	"net/http"
)

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("========== Request Started ==========")
		fmt.Printf("Method : %s\n", r.Method)
		fmt.Printf("Path   : %s\n", r.URL.Path)

		// Next middleware ya actual handler ko call karo
		next.ServeHTTP(w, r)

		fmt.Println("========== Request Finished ==========")
	})
}
