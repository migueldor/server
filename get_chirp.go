package main

import (
	"net/http"

	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerGetChirp(w http.ResponseWriter, r *http.Request) {
	IDString := r.PathValue("chirpID")
	ID, err := uuid.Parse(IDString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't get chirp", err)
		return
	}
	dbChirp, err := cfg.db.GetChirpByID(r.Context(), ID)
	if err != nil {
		respondWithError(w, 404, "Couldn't get chirp", err)
		return
	}

	chirp := Chirp{
		ID:        dbChirp.ID,
		CreatedAt: dbChirp.CreatedAt,
		UpdatedAt: dbChirp.UpdatedAt,
		Body:      dbChirp.Body,
		UserID:    dbChirp.UserID,
	}
	respondWithJSON(w, http.StatusOK, chirp)
}
