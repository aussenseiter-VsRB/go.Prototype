package response

import (
	"encoding/json"
	"net/http"
)

type API struct {
	Status  string      `json:"status"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	resp := API{
		Status: http.StatusText(status),
		Data:   data,
	}

	json.NewEncoder(w).Encode(resp)
}

func Error(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	resp := API{
		Status:  http.StatusText(status),
		Message: message,
	}

	json.NewEncoder(w).Encode(resp)
}

func ValidationError(w http.ResponseWriter, status int, message string, errors interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	resp := API{
		Status:  http.StatusText(status),
		Message: message,
		Errors:  errors,
	}

	json.NewEncoder(w).Encode(resp)
}
