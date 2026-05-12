package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/sharleen/rssagg/internal/database"
)

func (apiCfg *apiConfig) handlerCreateFeed(w http.ResponseWriter, r *http.Request, user database.User) {
	type parameters struct {
		Name string `json:"name"`
		URL string `json:"url"`
	}
	decoder := json.NewDecoder(r.Body)

	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	feed, err := apiCfg.DB.CreateFeed(r.Context(), database.CreateFeedParams{
		ID: uuid.New(), 
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name: params.Name,
		Url: params.URL,
		UserID: user.ID,
	})
	if err != nil {
		log.Printf("Failed to create feed: %v", err)
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintln("Couldn't create feed"))
		return
	}

	respondWithJSON(w, http.StatusCreated, databaseFeedToAPIFeed(feed))
}

func (apiCfg *apiConfig) handlerGetFeeds(w http.ResponseWriter, r *http.Request) {
	feeds, err := apiCfg.DB.GetFeeds(r.Context())
	if err != nil {
		log.Printf("Failed to get feeds: %v", err)
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintln("Couldn't get feeds"))
		return
	}

	respondWithJSON(w, http.StatusOK, databaseFeedsToAPIFeeds(feeds))
}