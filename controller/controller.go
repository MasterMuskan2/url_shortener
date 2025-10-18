package controller

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"url/database"
	"url/model"
)

func hashURL(longURL string) string {
	h := sha1.New()
	h.Write([]byte(longURL))
	bs := h.Sum(nil)
	return base64.URLEncoding.EncodeToString(bs)[:8]
}

// Getting all the stored URLs

func GetAllUrl(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(database.UrlStore)
}

// There will be a POST Method for the input URL and the resultant shortened URL will be displayed

func ShortenUrl(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// We will receive a URL

	var InputUrl model.URL

	_ = json.NewDecoder(r.Body).Decode(&InputUrl)

	if val, exists := database.UrlStore[InputUrl.InputUrl]; exists{
		InputUrl.OutputUrl = val
		json.NewEncoder(w).Encode(InputUrl)
		return 
	}

	// If it doesn't exists

	InputUrl.OutputUrl = "http://"+hashURL(InputUrl.InputUrl)
	database.UrlStore[InputUrl.InputUrl]="http://"+InputUrl.OutputUrl
	json.NewEncoder(w).Encode(InputUrl)
}
