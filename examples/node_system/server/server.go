package server

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"
    "path/filepath"
    "sync"

    "github.com/deadsy/sdfx/examples/node_system/generator"
    "github.com/deadsy/sdfx/examples/node_system/graph"
    "github.com/deadsy/sdfx/examples/node_system/parser"
)

// Server provides HTTP API for the node system
type Server struct {
    port     int
    graphs   map[string]*GraphSession
    mu       sync.RWMutex
    staticDir string
}

// GraphSession holds a graph editing session
type GraphSession struct {
    ID         string `json:"id"`
    SourceFile string `json:"sourceFile"`
    GraphJSON  []byte `json:"graphJSON"`
}

// NewServer creates a new HTTP server
func NewServer(port int) *Server {
    return &Server{
        port:     port,
        graphs:   make(map[string]*GraphSession),
        staticDir: filepath.Join(os.Getenv("HOME"), ".local", "share", "node_system"),
    }
}

// Start starts the HTTP server
func (s *Server) Start() error {
    // Ensure static directory exists
    if err := os.MkdirAll(s.staticDir, 0755); err != nil {
        log.Printf("Warning: failed to create static directory: %v", err)
    }

    // Set up routes
    http.HandleFunc("/api/parse", s.handleParse)
    http.HandleFunc("/api/graph/", s.handleGraph)
    http.HandleFunc("/api/generate", s.handleGenerate)
    http.HandleFunc("/api/validate", s.handleValidate)
    http.HandleFunc("/api/preview", s.handlePreview)
    http.HandleFunc("/health", s.handleHealth)

    // Serve static files
    http.HandleFunc("/", s.handleStatic)

    addr := fmt.Sprintf(":%d", s.port)
    log.Printf("Starting Node System Server on %s", addr)
    log.Printf("Web UI available at http://localhost%s", addr)

    return http.ListenAndServe(addr, nil)
}

// handleParse handles parsing Go example files
func (s *Server) handleParse(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var req struct {
        FilePath string `json:"filePath"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
        return
    }

    // Resolve relative paths from examples directory
    if !filepath.IsAbs(req.FilePath) {
        req.FilePath = filepath.Join(os.Getenv("PWD"), "examples", req.FilePath)
    }

    // Parse the file
    graph, err := parser.ParseExample(req.FilePath)
    if err != nil {
        http.Error(w, fmt.Sprintf("Failed to parse: %v", err), http.StatusInternalServerError)
        return
    }

    // Convert to JSON
    graphJSON, err := graph.ToJSON()
    if err != nil {
        http.Error(w, fmt.Sprintf("Failed to serialize graph: %v", err), http.StatusInternalServerError)
        return
    }

    // Create session
    sessionID := generateSessionID()
    session := &GraphSession{
        ID:         sessionID,
        SourceFile: req.FilePath,
        GraphJSON:  graphJSON,
    }

    s.mu.Lock()
    s.graphs[sessionID] = session
    s.mu.Unlock()

    // Return response
    response := map[string]interface{}{
        "sessionID": sessionID,
        "graph":     json.RawMessage(graphJSON),
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

// handleGraph handles graph operations
func (s *Server) handleGraph(w http.ResponseWriter, r *http.Request) {
    sessionID := r.URL.Path[len("/api/graph/"):]

    if r.Method == http.MethodGet {
        // Get graph
        s.mu.RLock()
        session, exists := s.graphs[sessionID]
        s.mu.RUnlock()

        if !exists {
            http.Error(w, "Session not found", http.StatusNotFound)
            return
        }

        w.Header().Set("Content-Type", "application/json")
        w.Write(session.GraphJSON)

    } else if r.Method == http.MethodPut {
        // Update graph
        var update struct {
            Graph json.RawMessage `json:"graph"`
        }

        if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
            http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
            return
        }

        s.mu.Lock()
        if session, exists := s.graphs[sessionID]; exists {
            session.GraphJSON = update.Graph
        }
        s.mu.Unlock()

        w.WriteHeader(http.StatusOK)
        json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
    }
}

// handleGenerate handles code generation
func (s *Server) handleGenerate(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var req struct {
        SessionID string `json:"sessionID"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
        return
    }

    s.mu.RLock()
    session, exists := s.graphs[req.SessionID]
    s.mu.RUnlock()

    if !exists {
        http.Error(w, "Session not found", http.StatusNotFound)
        return
    }

    // Parse graph from JSON
    g, err := graph.FromJSON(session.GraphJSON)
    if err != nil {
        http.Error(w, fmt.Sprintf("Failed to parse graph: %v", err), http.StatusInternalServerError)
        return
    }

    // Generate code
    gen := generator.NewGenerator(g)
    code, err := gen.Generate()
    if err != nil {
        http.Error(w, fmt.Sprintf("Failed to generate code: %v", err), http.StatusInternalServerError)
        return
    }

    response := map[string]interface{}{
        "code": code,
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

// handleValidate validates graph structure
func (s *Server) handleValidate(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var req struct {
        SessionID string `json:"sessionID"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
        return
    }

    s.mu.RLock()
    session, exists := s.graphs[req.SessionID]
    s.mu.RUnlock()

    if !exists {
        http.Error(w, "Session not found", http.StatusNotFound)
        return
    }

    // Parse and validate graph
    _, err := graph.FromJSON(session.GraphJSON)
    if err != nil {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]interface{}{
            "valid": false,
            "error": err.Error(),
        })
        return
    }

    response := map[string]interface{}{
        "valid": true,
        "errors": []string{},
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

// handlePreview generates a preview (placeholder)
func (s *Server) handlePreview(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var req struct {
        SessionID string `json:"sessionID"`
        NodeID    string `json:"nodeID"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
        return
    }

    // TODO: Implement actual preview generation
    // For now, return a placeholder
    response := map[string]interface{}{
        "previewAvailable": false,
        "message":          "Preview generation not yet implemented",
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

// handleHealth handles health check
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{
        "status": "ok",
        "version": "1.0.0",
    })
}

// handleStatic serves static files
func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
    // Serve index.html for root
    if r.URL.Path == "/" {
        http.ServeFile(w, r, filepath.Join(s.staticDir, "index.html"))
        return
    }

    // Try to serve file from static directory
    filePath := filepath.Join(s.staticDir, r.URL.Path)
    if _, err := os.Stat(filePath); err == nil {
        http.ServeFile(w, r, filePath)
        return
    }

    // Return 404
    http.NotFound(w, r)
}

// generateSessionID generates a unique session ID
func generateSessionID() string {
    return fmt.Sprintf("session_%d", len(os.Args)+os.Getpid())
}
