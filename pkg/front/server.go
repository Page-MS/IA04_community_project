package front

import (
	com "IA04/simulation/pkg/common"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

const defaultPort = ":8080"

type Server struct {
	Bridge InteractionBridge
	serv   *http.Server
	port   string
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, this is the front server!"))
}

func (s *Server) getSimuJSON() ([]byte, error) {
	simState, err := json.Marshal(s.Bridge.simulation)
	if err != nil {
		log.Println("Error marshalling simulation state:", err)
		return nil, err
	}
	return simState, nil
}

func (s *Server) sendSimuStateSSE(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// Flusher to support streaming
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	// Send update to front every x ms
	ticker := time.NewTicker(com.ServerUpdateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return // client disconnected
		case <-ticker.C:
			state, err := s.getSimuJSON()
			if err != nil {
				http.Error(w, "Error getting simulation state", http.StatusInternalServerError)
				return
			}
			fmt.Fprintf(w, "data: {\"data\": %s}\n\n", state)
			flusher.Flush()
		}
	}
}

func (s *Server) pauseSim(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	simu := s.Bridge.simulation
	simu.Pause()
	w.Write([]byte("Simulation paused"))
}

func (s *Server) resumeSim(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	simu := s.Bridge.simulation
	simu.Resume()
	w.Write([]byte("Simulation resumed"))
}

func (s *Server) stopSim(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	simu := s.Bridge.simulation
	simu.Stop()
	w.Write([]byte("Simulation stopped"))
}

func (s *Server) Start() {
	hand := http.NewServeMux()
	hand.HandleFunc("/", s.index)
	hand.HandleFunc("/simu-state", s.sendSimuStateSSE)
	hand.HandleFunc("/stop", s.stopSim)
	hand.HandleFunc("/pause", s.pauseSim)
	hand.HandleFunc("/resume", s.resumeSim)

	s.serv = &http.Server{
		Addr:    s.port,
		Handler: hand,
	}

	fmt.Println("Listening on port", s.port)
	log.Fatal(s.serv.ListenAndServe())
}

func NewServer(bridge InteractionBridge) *Server {
	return &Server{
		Bridge: bridge,
		port:   defaultPort,
	}
}
