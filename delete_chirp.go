package main

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/migueldor/server/internal/auth"
)

func (cfg *apiConfig) handlerDeleteChirp(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "can't validate user", nil)
		return
	}

	validID, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized user", nil)
		return
	}

	IDString := r.PathValue("chirpID")
	ID, err := uuid.Parse(IDString)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't get chirp ID", err)
		return
	}

	dbChirp, err := cfg.db.GetChirpByID(r.Context(), ID)
	if err != nil {
		respondWithError(w, 404, "Couldn't get chirp", err)
		return
	}

	if validID != dbChirp.UserID {
		respondWithError(w, http.StatusForbidden, "you can't delete this chirp", nil)
		return
	}

	err = cfg.db.DeleteChirp(r.Context(), ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't delete chirp", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
