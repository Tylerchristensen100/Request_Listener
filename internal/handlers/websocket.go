package handlers

import (
	"fmt"
	"log"
	"net/http"

	"github.com/tylerchristensen100/request_listener/internal/broadcast"
	"github.com/tylerchristensen100/request_listener/internal/db"
	"github.com/tylerchristensen100/request_listener/internal/models"
	"github.com/tylerchristensen100/request_listener/internal/websocket"
)

func WebSocketHandler(res http.ResponseWriter, req *http.Request) {
	filterDomain := req.URL.Query().Get("domain")

	ws, err := websocket.Upgrader.Upgrade(res, req, nil)
	if err != nil {
		http.Error(res, "Could not open websocket connection", http.StatusBadRequest)
		return
	}
	defer ws.Close()

	if filterDomain == "" {
		log.Println("ws: new client connected without domain filter, rejecting connection")
		ws.WriteMessage(1, []byte("Error: domain query parameter is required"))
		ws.Close()
		return
	}

	updates := broadcast.RequestsBroadcaster.Subscribe(filterDomain)
	defer broadcast.RequestsBroadcaster.Unsubscribe(updates)

	initial := db.Snapshot(filterDomain)
	if len(initial) > 0 {
		if err := ws.WriteJSON(struct {
			Type     string           `json:"type"`
			Requests []models.Request `json:"requests"`
		}{
			Type:     "snapshot",
			Requests: initial,
		}); err != nil {
			log.Println("ws: write snapshot:", err)
			return
		}
	}

	for req := range updates {
		err := ws.WriteJSON(struct {
			Type string         `json:"type"`
			Data models.Request `json:"data"`
		}{
			Type: "request_added",
			Data: req,
		})
		if err != nil {
			log.Println("ws: write update:", err)
			return
		}
	}

	for {
		message, p, err := ws.ReadMessage()
		if err != nil {
			log.Println(err)
		}

		fmt.Printf("Received: %s\n", message)

		if err := ws.WriteMessage(message, p); err != nil {
			log.Println(err)
			return
		}
	}

}
