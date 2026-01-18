package main

import (
	"net/http"
	"time"

	"github.com/migueldor/server/internal/auth"
)

func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	type newToken struct {
		Token string `json:"token"`
	}

	header := r.Header
	bearerToken, err := auth.GetBearerToken(header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "couldn't retrive refresh token from request", err)
		return
	}

	dbUser, err := cfg.db.GetUserFromRefreshToken(r.Context(), bearerToken)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "couldn't get user from database", err)
		return
	}

	tokenSecret := cfg.secret
	token, err := auth.MakeJWT(dbUser.ID, tokenSecret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "couldn't generate new token", err)
		return
	}

	respondWithJSON(w, http.StatusOK, newToken{
		Token: token,
	})
}
