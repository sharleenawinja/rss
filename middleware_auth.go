package main

import (
	"fmt"
	"net/http"

	"github.com/sharleen/rssagg/internal/auth"
	"github.com/sharleen/rssagg/internal/database"
)

type authedHandler func (http.ResponseWriter, *http.Request, database.User)

func (apiCfg *apiConfig) middlewareAuth(handler authedHandler) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey, err := auth.GetAPIKey(r.Header)
		if err != nil {
			respondWithError(w, http.StatusUnauthorized, fmt.Sprintln("Unauthorized"))
			return
		}

		user, err := apiCfg.DB.GetUserByAPIKey(r.Context(), apiKey)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, fmt.Sprintln("Couldn't get user"))
			return
		}

		handler(w, r, user)
	}
}
