package middleware

import (
	"github.com/fatih/color"
	"log"
	"net/http"
)

func LogMiddleware(next http.Handler) http.Handler {
	bgGreen := color.New(color.BgGreen).SprintFunc()
	textYellow := color.New(color.FgYellow).SprintFunc()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %d", bgGreen(r.Method), textYellow(r.RequestURI), http.StatusOK)
		next.ServeHTTP(w, r)
	})
}
