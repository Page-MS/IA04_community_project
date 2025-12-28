package server

import (
	"IA04/simulation/pkg/builder"
	"IA04/simulation/pkg/common/consts"
	simulation "IA04/simulation/pkg/simulation"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

const defaultPort = ":8080"

type Server struct {
	simu              *simulation.Simulation
	mu                sync.RWMutex
	serv              *http.Server
	port              string
	newSimulationChan chan builder.SimulationConfig
}

func New(simu *simulation.Simulation, newSimulationChan chan builder.SimulationConfig) *Server {
	return &Server{
		simu:              simu,
		port:              defaultPort,
		newSimulationChan: newSimulationChan,
	}
}

func NewWithPort(simu *simulation.Simulation, port string) *Server {
	return &Server{
		simu: simu,
		port: port,
	}
}

func (s *Server) GetSimulation() *simulation.Simulation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.simu
}

func (s *Server) SetSimulation(simu *simulation.Simulation) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.simu = simu
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, this is the front server!"))
}

func (s *Server) getSimuJSON() ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	simState, err := json.Marshal(s.simu)
	if err != nil {
		log.Println("Error marshalling simulation state:", err)
		return nil, err
	}
	return simState, nil
}

func (s *Server) sendSimuStateSSE(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	ticker := time.NewTicker(consts.ServerUpdateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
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
	s.GetSimulation().Pause()
	w.Write([]byte("Simulation paused"))
}

func (s *Server) resumeSim(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	s.GetSimulation().Resume()
	w.Write([]byte("Simulation resumed"))
}

func (s *Server) stopSim(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	s.GetSimulation().Stop()
	w.Write([]byte("Simulation stopped"))
}

func (s *Server) createSimulation(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method not allowed"})
		return
	}

	var params builder.SimulationParams
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	if err := params.Validate(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	// send the new config to the channel
	config := params.ToConfig()
	s.newSimulationChan <- config

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Simulation created with %d agents", config.NumAgents),
	})
}

func (s *Server) getPresets(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	presets := map[string]interface{}{
		"default":     builder.FromConfig(builder.DefaultConfig()),
		"quick_test":  builder.FromConfig(builder.QuickTestConfig()),
		"small_test":  builder.FromConfig(builder.SmallTestConfig()),
		"balanced":    builder.FromConfig(builder.BalancedConfig()),
		"large_scale": builder.FromConfig(builder.LargeScaleConfig()),
	}

	json.NewEncoder(w).Encode(presets)
}

func (s *Server) getStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	simu := s.GetSimulation()
	status := map[string]interface{}{
		"state":        simu.State,
		"agents":       simu.AgentsCounter,
		"propositions": simu.PropositionCounter,
	}

	json.NewEncoder(w).Encode(status)
}

func (s *Server) Start() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", s.index)
	mux.HandleFunc("/simu-state", s.sendSimuStateSSE)
	mux.HandleFunc("/stop", s.stopSim)
	mux.HandleFunc("/pause", s.pauseSim)
	mux.HandleFunc("/resume", s.resumeSim)

	mux.HandleFunc("/api/simulations/create", s.createSimulation)
	mux.HandleFunc("/api/simulations/presets", s.getPresets)
	mux.HandleFunc("/api/simulations/status", s.getStatus)

	s.serv = &http.Server{
		Addr:    s.port,
		Handler: mux,
	}

	fmt.Println("Server listening on port", s.port)
	log.Fatal(s.serv.ListenAndServe())
}
