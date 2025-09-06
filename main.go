package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/pixperk/graphyti/internal/graph"
)

type Server struct {
	graph *graph.Graph
}

func NewServer() *Server {
	return &Server{
		graph: graph.NewGraph(),
	}
}

type CreateNodeRequest struct {
	Labels []string          `json:"labels"`
	Props  map[string]string `json:"props"`
}

type CreateEdgeRequest struct {
	From  graph.ID          `json:"from"`
	To    graph.ID          `json:"to"`
	Label string            `json:"label"`
	Props map[string]string `json:"props"`
}

type QueryRequest struct {
	Label string `json:"label"`
	Prop  string `json:"prop,omitempty"`
	Value string `json:"value,omitempty"`
}

func (s *Server) createNode(w http.ResponseWriter, r *http.Request) {
	var req CreateNodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	nodeID := s.graph.CreateNode(req.Labels, req.Props)
	json.NewEncoder(w).Encode(map[string]graph.ID{"id": nodeID})
}

func (s *Server) createEdge(w http.ResponseWriter, r *http.Request) {
	var req CreateEdgeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	edgeID, err := s.graph.CreateEdge(req.From, req.To, req.Label, req.Props)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(map[string]graph.ID{"id": edgeID})
}

func (s *Server) getNode(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/node/")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid node id", http.StatusBadRequest)
		return
	}

	node, exists := s.graph.GetNode(graph.ID(id))
	if !exists {
		http.Error(w, "node not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(node)
}

func (s *Server) getEdge(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/edge/")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid edge id", http.StatusBadRequest)
		return
	}

	edge, exists := s.graph.GetEdge(graph.ID(id))
	if !exists {
		http.Error(w, "edge not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(edge)
}

func (s *Server) deleteNode(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/node/")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid node id", http.StatusBadRequest)
		return
	}

	if err := s.graph.DeleteNode(graph.ID(id)); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) deleteEdge(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/edge/")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid edge id", http.StatusBadRequest)
		return
	}

	if err := s.graph.DeleteEdge(graph.ID(id)); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) query(w http.ResponseWriter, r *http.Request) {
	var req QueryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := graph.NewQuery(s.graph)
	matcher := query.Match(req.Label)

	if req.Prop != "" && req.Value != "" {
		matcher = matcher.Where(req.Prop, req.Value)
	}

	nodes := matcher.Get()
	json.NewEncoder(w).Encode(nodes)
}

func (s *Server) shortestPath(w http.ResponseWriter, r *http.Request) {
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	from, err := strconv.ParseUint(fromStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid from id", http.StatusBadRequest)
		return
	}

	to, err := strconv.ParseUint(toStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid to id", http.StatusBadRequest)
		return
	}

	pathFinder := graph.NewPathFinder(s.graph)
	path := pathFinder.ShortestPath(graph.ID(from), graph.ID(to))

	json.NewEncoder(w).Encode(map[string][]graph.ID{"path": path})
}

func (s *Server) save(w http.ResponseWriter, r *http.Request) {
	filename := r.URL.Query().Get("file")
	if filename == "" {
		filename = "graph.json"
	}

	if err := s.graph.SaveToFile(filename); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"status": "saved"})
}

func (s *Server) load(w http.ResponseWriter, r *http.Request) {
	filename := r.URL.Query().Get("file")
	if filename == "" {
		filename = "graph.json"
	}

	if err := s.graph.LoadFromFile(filename); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"status": "loaded"})
}

func (s *Server) setupRoutes() {
	http.HandleFunc("/node", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			s.createNode(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/edge", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			s.createEdge(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/node/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			s.getNode(w, r)
		case "DELETE":
			s.deleteNode(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/edge/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			s.getEdge(w, r)
		case "DELETE":
			s.deleteEdge(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/query", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			s.query(w, r)
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/path", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			s.shortestPath(w, r)
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/save", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			s.save(w, r)
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/load", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			s.load(w, r)
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
}

func main() {
	server := NewServer()
	server.setupRoutes()

	fmt.Println("GraphyTi server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
