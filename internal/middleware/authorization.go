package middleware

import (
	"errors"
	"net/http"

	"github.com/jmoc3/API-with-go/api"
	"github.com/jmoc3/API-with-go/internal/tools"
	log "github.com/sirupsen/logrus"
)

var UnAuthorizedError error = errors.New("Invalid username or token")

func Authorization(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		var username string = request.URL.Query().Get("username")
		var token string = request.Header.Get("Authorization")
		var err error
		if username == "" && token == "" {
			log.Error(UnAuthorizedError)
			api.RequestErrorHandler(writer, UnAuthorizedError)
			return
		}

		var database *tools.DatabaseInterface
		database, err = tools.NewDatabase()
		if err != nil {
			api.InternalErrorHandler(writer)
			return
		}

		var loginDetails *tools.LoginDetails
		loginDetails = (*database).GetUserLoginDetails(username)

		if loginDetails == nil || (token != (*loginDetails).AuthToken) {
			log.Error(UnAuthorizedError)
			api.RequestErrorHandler(writer, UnAuthorizedError)
			return
		}

		next.ServeHTTP(writer, request)
	})
}
