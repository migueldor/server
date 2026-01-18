package main

import (
	"net/http"
	"sort"

	"github.com/google/uuid"
	"github.com/migueldor/server/internal/database"
)

func (cfg *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {
	s1 := r.URL.Query().Get("author_id")
	dbChirps := make([]database.Chirp, 0)
	var err error = nil
	if s1 != "" {
		var id uuid.UUID
		id, err = uuid.Parse(s1)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Couldn't parse user id", err)
			return
		}
		dbChirps, err = cfg.db.GetChirpsByUserID(r.Context(), id)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Couldn't get chirps", err)
			return
		}

	} else {
		dbChirps, err = cfg.db.GetChirps(r.Context())
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Couldn't get chirps", err)
			return
		}
	}

	chirps := []Chirp{}
	for i := range dbChirps {
		chirp := Chirp{
			ID:        dbChirps[i].ID,
			CreatedAt: dbChirps[i].CreatedAt,
			UpdatedAt: dbChirps[i].UpdatedAt,
			Body:      dbChirps[i].Body,
			UserID:    dbChirps[i].UserID,
		}
		chirps = append(chirps, chirp)
	}

	s2 := r.URL.Query().Get("sort")
	if s2 == "asc" || s2 == "" {
		sort.Slice(chirps, func(i, j int) bool { return chirps[i].CreatedAt.Before(chirps[j].CreatedAt) })
	}
	if s2 == "desc" {
		sort.Slice(chirps, func(i, j int) bool { return chirps[i].CreatedAt.After(chirps[j].CreatedAt) })
	}

	respondWithJSON(w, http.StatusOK, chirps)

}
