package Animes

import (
	"encoding/json"
	"net/http"
	"strings"
	"text/template"
)

type heartbeatResponse struct {
	Status  string `json:"status"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func getHandler(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")

	if len(path) > 0 {
		mp4 := strings.HasSuffix(path, ".mp4")
		if mp4 {
			/*if len(r.Header.Get("Range")) == 0 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(heartbeatResponse{Status: "Unauthorized", Code: http.StatusUnauthorized, Message: "Range not found."})
				return
			}*/

			t, err := template.ParseFiles("../embed/index.html")
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(heartbeatResponse{Status: "Internal Server Error", Code: http.StatusInternalServerError})
				return
			}

			if err := t.Execute(w, map[string]interface{}{"Src": "/videos/file?path=" + path}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			//http.ServeFile(w, r, path)
		} else {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest, Message: "It's not an mp4 file."})
			return
		}
	} else {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(heartbeatResponse{Status: "Internal Server Error", Code: http.StatusInternalServerError, Message: "Videos not found."})
		return
	}
}

func getFile(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if len(path) > 0 {
		if strings.HasSuffix(path, ".css") || strings.HasSuffix(path, ".html") || strings.Contains(path, "embed/app.js") || strings.HasSuffix(path, ".mp4") {
			http.ServeFile(w, r, path)
		} else {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest, Message: "It's not an HTML or CSS or MP4 file."})

		}
	} else {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(heartbeatResponse{Status: "Bad Request", Code: http.StatusBadRequest, Message: "You must set PATH as valid QUERY in url. (html or css file)"})
	}
}

func tqtHandler(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(heartbeatResponse{Status: "OK", Code: http.StatusOK})
}

func heartbeat(w http.ResponseWriter, r *http.Request) {
	type heartbeatResponse struct {
		Code   int    `json:"code"`
		Status string `json:"status"`
	}

	json.NewEncoder(w).Encode(heartbeatResponse{Status: "OK", Code: http.StatusOK})
}
