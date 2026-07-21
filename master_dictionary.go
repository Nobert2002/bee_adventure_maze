package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

type WordResponse struct {
	Word   string `json:"word"`
	Length int    `json:"length"`
}

// Master Dictionary: Level matching Word Length perfectly (Level 1 = 4 Letters ... Level 12 = 15 Letters)
var dictionary = map[int][]string{
	1:  {"HOPE", "LOVE", "RISE", "ZEAL", "GLOW", "HEAL", "CALM", "PURE"}, // 4 Letters
	2:  {"FAITH", "BRAVE", "GRACE", "LIGHT", "DREAM", "SHINE", "PEACE"}, // 5 Letters
	3:  {"GROWTH", "ENERGY", "STRONG", "SPIRIT", "ACTION", "WISDOM"},         // 6 Letters
	4:  {"COURAGE", "BELIEVE", "PURPOSE", "HARMONY", "TRIUMPH", "INSPIRE"}, // 7 Letters
	5:  {"OPTIMISM", "STRENGTH", "PROGRESS", "KINDNESS", "PATIENCE"},         // 8 Letters
	6:  {"HAPPINESS", "GRATITUDE", "AMBITION", "AMAZEMENT", "ENDURANCE"}, // 9 Letters
	7:  {"COMPASSION", "EXCELLENCE", "CONFIDENCE", "INNOVATION"},         // 10 Letters
	8:  {"PERSEVERANCE", "INSPIRATIONAL", "EMPOWERMENT", "ACHIEVEMENT"}, // 11 Letters
	9:  {"DETERMINATION", "ENCOURAGEMENT", "LIGHTHEARTED"},               // 12 Letters
	10: {"TRANSFORMATION", "ACCOMPLISHMENT", "CONGRATULATIONS"},         // 13 Letters
	11: {"RESOURCEFULNESS", "CHARACTERISTIC", "REPRESENTATIVE"},         // 14 Letters
	12: {"CONSCIENTIOUSNESS", "CHARACTERIZATION"},                       // 15 Letters
}

func main() {
	// Initialize random number seed
	rand.Seed(time.Now().UnixNano())

	http.HandleFunc("/api/get-word", getWordHandler)

	log.Println("Go 12-Level Dictionary Server active on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func getWordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	levelStr := r.URL.Query().Get("level")
	level, err := strconv.Atoi(levelStr)
	
	// Cap the game boundaries between Level 1 and Level 12
	if err != nil || level < 1 || level > 12 {
		http.Error(w, "Invalid level request. Choose a level between 1 and 12.", http.StatusBadRequest)
		return
	}

	words, exists := dictionary[level]
	if !exists {
		http.Error(w, "Level content coming soon!", http.StatusNotFound)
		return
	}

	// Pick a random motivational word from the target level slice
	randomWord := words[rand.Intn(len(words))]

	response := WordResponse{
		Word:   randomWord,
		Length: len(randomWord),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
