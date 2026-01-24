package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/tylerchristensen100/request_listener/internal/db"
	"github.com/tylerchristensen100/request_listener/internal/models"
)

func RequestListener(res http.ResponseWriter, req *http.Request) {

	body, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(res, "Could not read request body", http.StatusInternalServerError)
		return
	}
	origin := requestSender(req)

	if isIgnored(req) {
		res.WriteHeader(http.StatusForbidden)
		respond(res, req, "Request Blocked", origin, body)
		return
	}

	db.SaveRequest(models.Request{
		Origin:      origin,
		Path:        req.URL.Path,
		Method:      req.Method,
		Headers:     req.Header,
		QueryParams: req.URL.Query(),
		Body:        body,
		IPAddress:   req.RemoteAddr,
		Timestamp:   time.Now().UnixMilli(),
	})

	res.WriteHeader(http.StatusOK)
	respond(res, req, "Request Recieved", origin, body)

}

func respond(res http.ResponseWriter, req *http.Request, message string, origin string, body []byte) {
	log.Printf("Request received to %s by %s", req.URL.Path, origin)

	response := map[string]string{
		"message":   message,
		"origin":    origin,
		"path":      req.URL.Path,
		"ipAddress": req.RemoteAddr,
		"body":      string(body),
	}

	payload, err := json.Marshal(response)
	if err != nil {
		log.Printf("Could not marshal request: %v", err)
		return
	}

	res.Header().Set("Content-Type", "application/json")
	res.Write(payload)
}

func requestSender(r *http.Request) string {
	if origin := r.Header.Get("Origin"); origin != "" {
		return origin
	}

	if referer := r.Header.Get("Referer"); referer != "" {
		return referer
	}

	if ua := r.Header.Get("User-Agent"); ua != "" {
		return ua
	}

	return r.RemoteAddr
}

func isIgnored(req *http.Request) bool {
	ignoreList := db.IgnoreList()
	for _, path := range ignoreList {
		if strings.Contains(req.URL.Path, path) {
			return true
		}
	}
	return false
}
