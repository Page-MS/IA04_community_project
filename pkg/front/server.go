package front

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

const defaultPort = ":8080"

type ServerInterface interface {
	Start()
}

type Server struct {
	Bridge *InteractionBridge
	serv   *http.Server
	port   string
}

var _ ServerInterface = (*Server)(nil)

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, this is the front server!"))
}

func (s *Server) getSimuState(w http.ResponseWriter, r *http.Request) {
	simState, _ := json.Marshal(s.Bridge.simulation)
	w.Header().Set("Content-Type", "application/json")
	w.Write(simState)
}

func (s *Server) Start() {
	hand := http.NewServeMux()
	hand.HandleFunc("/", s.index)
	hand.HandleFunc("/simu-state", s.getSimuState)

	s.serv = &http.Server{
		Addr:    s.port,
		Handler: hand,
	}

	fmt.Println("Listening on port", s.port)
	log.Fatal(s.serv.ListenAndServe())
}

func NewServer(bridge *InteractionBridge) *Server {
	return &Server{
		Bridge: bridge,
		port:   defaultPort,
	}
}
