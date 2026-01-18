package main

import (
	"net/http"

	"github.com/migueldor/server/internal/auth"
)

func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {

	header := r.Header
	bearerToken, err := auth.GetBearerToken(header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "couldn't retrive refresh token from request", err)
		return
	}

	_, err = cfg.db.RevokeRefreshToken(r.Context(), bearerToken)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "couldn't retrive refresh token from database", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}
