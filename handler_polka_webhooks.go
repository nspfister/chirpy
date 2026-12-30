package main

import (
	"crypto/hmac"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/nspfister/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerPolkaWebhooks(w http.ResponseWriter, r *http.Request) {
	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid API key", err)
		return
	}
	if !hmac.Equal([]byte(apiKey), []byte(cfg.polkaKey)) {
		respondWithError(w, http.StatusUnauthorized, "Invalid API key", nil)
		return
	}

	type parameters struct {
		Event string          `json:"event"`
		Data  json.RawMessage `json:"data"`
	}
	type userUpgradeData struct {
		UserID string `json:"user_id"`
	}

	params := parameters{}
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters", err)
		return
	}
	if params.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	data := userUpgradeData{}
	if err := json.Unmarshal(params.Data, &data); err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode user data", err)
		return
	}
	userID, err := uuid.Parse(data.UserID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	rowsAffected, err := cfg.db.UpgradeUserToChirpyRed(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't upgrade user", err)
		return
	}
	if rowsAffected == 0 {
		respondWithError(w, http.StatusNotFound, "User not found", nil)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
