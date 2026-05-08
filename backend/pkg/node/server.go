package node

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/Shingirai-Chavula-cs/NET-401-Team4/backend/pkg/common"
)

// Server represents a storage node server.
// It exposes RPC endpoints for storing and retrieving chunks,
// and periodically sends heartbeats to the master.
type Server struct {
	// nodeID is the unique identifier for this node.
	nodeID common.NodeID

	// addr is the address this node listens on (e.g., "http://localhost:9001").
	addr string

	// masterAddr is the address of the master server.
	masterAddr string

	// store is the local chunk storage.
	store *ChunkStore

	// logger is for logging server events.
	logger *log.Logger

	// heartbeatTicker for periodic heartbeat sending.
	heartbeatTicker *time.Ticker

	// stopHeartbeat channel to signal heartbeat goroutine to stop.
	stopHeartbeat chan struct{}
}

// NewServer creates a new storage node server.
func NewServer(nodeID common.NodeID, listenAddr string, masterAddr string, dataDir string, capacityBytes int64) (*Server, error) {
	// Create chunk store
	store, err := NewChunkStore(dataDir, capacityBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to create chunk store: %w", err)
	}

	return &Server{
		nodeID:        nodeID,
		addr:          listenAddr,
		masterAddr:    masterAddr,
		store:         store,
		logger:        log.New(log.Writer(), fmt.Sprintf("[NODE:%s] ", nodeID), log.LstdFlags),
		stopHeartbeat: make(chan struct{}),
	}, nil
}

// Start starts the storage node server and blocks until a fatal error occurs.
func (s *Server) Start() error {
	// Register handlers
	http.HandleFunc(common.NodeStoreChunkPath, s.handleStoreChunk)
	http.HandleFunc(common.NodeRetrieveChunkPath, s.handleRetrieveChunk)
	http.HandleFunc(common.NodeHealthCheckPath, s.handleHealthCheck)

	s.logger.Printf("Storage node server starting on %s", s.addr)

	// Start background heartbeat goroutine
	go s.heartbeatDaemon()

	return http.ListenAndServe(s.addr, nil)
}

// ============================================================================
// RPC Handlers
// ============================================================================

// handleStoreChunk handles chunk storage requests from clients or the master.
// The chunk data is in the request body, and metadata is in headers.
func (s *Server) handleStoreChunk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract metadata from headers
	chunkID := common.ChunkID(r.Header.Get("X-Chunk-ID"))
	fileID := common.FileID(r.Header.Get("X-File-ID"))
	indexStr := r.Header.Get("X-Chunk-Index")
	sizeStr := r.Header.Get("X-Chunk-Size")

	if chunkID == "" {
		http.Error(w, "missing header: X-Chunk-ID", http.StatusBadRequest)
		return
	}

	if fileID == "" {
		http.Error(w, "missing header: X-File-ID", http.StatusBadRequest)
		return
	}

	// Parse index
	var index int
	_, err := fmt.Sscanf(indexStr, "%d", &index)
	if err != nil {
		http.Error(w, fmt.Sprintf("invalid chunk index: %s", indexStr), http.StatusBadRequest)
		return
	}

	// Read the chunk data from body (all of it)
	chunkData, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to read chunk data: %v", err), http.StatusBadRequest)
		return
	}

	// Validate chunk size if provided
	if sizeStr != "" {
		var expectedSize int64
		_, err := fmt.Sscanf(sizeStr, "%d", &expectedSize)
		if err == nil && expectedSize > 0 && int64(len(chunkData)) != expectedSize {
			http.Error(w, fmt.Sprintf("chunk size mismatch: expected %d, got %d", expectedSize, len(chunkData)), http.StatusBadRequest)
			return
		}
	}

	// Store the chunk
	if err := s.store.StoreChunk(chunkID, fileID, index, chunkData); err != nil {
		http.Error(w, fmt.Sprintf("error storing chunk: %v", err), http.StatusInternalServerError)
		return
	}

	resp := common.StoreChunkResponse{
		Status:  "ok",
		ChunkID: chunkID,
		Message: fmt.Sprintf("chunk %s stored successfully", chunkID),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)

	s.logger.Printf("Stored chunk %s from file %s", chunkID, fileID)
}

// handleRetrieveChunk handles chunk retrieval requests from clients.
func (s *Server) handleRetrieveChunk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	chunkID := common.ChunkID(r.URL.Query().Get(common.QueryParamChunkID))
	if chunkID == "" {
		http.Error(w, fmt.Sprintf("missing query parameter: %s", common.QueryParamChunkID), http.StatusBadRequest)
		return
	}

	// Retrieve the chunk
	data, err := s.store.RetrieveChunk(chunkID)
	if err != nil {
		http.Error(w, common.ErrChunkNotFound, http.StatusNotFound)
		return
	}

	// Write chunk data to response
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)

	s.logger.Printf("Retrieved chunk %s", chunkID)
}

// handleHealthCheck handles health check requests.
func (s *Server) handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":          "ok",
		"role":            "storage_node",
		"node_id":         s.nodeID,
		"chunks_stored":   s.store.GetChunkCount(),
		"used_space":      s.store.GetUsedSpace(),
		"available_space": s.store.GetAvailableSpace(),
		"total_capacity":  s.store.GetCapacity(),
	})
}

// ============================================================================
// Heartbeat Management
// ============================================================================

// heartbeatDaemon periodically sends heartbeats to the master.
func (s *Server) heartbeatDaemon() {
	ticker := time.NewTicker(common.DefaultHeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopHeartbeat:
			return
		case <-ticker.C:
			s.sendHeartbeat()
		}
	}
}

// sendHeartbeat sends a heartbeat to the master.
func (s *Server) sendHeartbeat() {
	req := common.HeartbeatRequest{
		NodeID:         s.nodeID,
		Addr:           s.addr,
		CapacityBytes:  s.store.GetCapacity(),
		AvailableBytes: s.store.GetAvailableSpace(),
		StoredChunks:   s.store.ListChunks(),
	}

	// Encode request to JSON
	body, err := json.Marshal(req)
	if err != nil {
		s.logger.Printf("error encoding heartbeat: %v", err)
		return
	}

	// Send heartbeat to master
	url := fmt.Sprintf("%s%s", s.masterAddr, common.MasterHeartbeatPath)
	httpReq, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		s.logger.Printf("error creating heartbeat request: %v", err)
		return
	}

	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: common.DefaultRPCTimeout,
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		s.logger.Printf("error sending heartbeat: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		s.logger.Printf("heartbeat rejected by master: %d", resp.StatusCode)
		return
	}

	// Optionally read response
	var hbResp common.HeartbeatResponse
	if err := json.NewDecoder(resp.Body).Decode(&hbResp); err != nil {
		// Ignore decode errors on response; we don't need it
	}

	s.logger.Printf("heartbeat sent to master (chunks: %d, available: %d bytes)", len(req.StoredChunks), req.AvailableBytes)
}

// ============================================================================
// Administrative Methods
// ============================================================================

// GetStore returns the chunk store for administrative queries.
func (s *Server) GetStore() *ChunkStore {
	return s.store
}

// GetNodeID returns the node ID.
func (s *Server) GetNodeID() common.NodeID {
	return s.nodeID
}

// Stop gracefully stops the server.
func (s *Server) Stop() {
	close(s.stopHeartbeat)
}

// ============================================================================
// Helper Methods for Testing
// ============================================================================

// StoreChunkDirect stores a chunk directly (used in testing).
func (s *Server) StoreChunkDirect(chunkID common.ChunkID, fileID common.FileID, index int, data []byte) error {
	return s.store.StoreChunk(chunkID, fileID, index, data)
}

// RetrieveChunkDirect retrieves a chunk directly (used in testing).
func (s *Server) RetrieveChunkDirect(chunkID common.ChunkID) ([]byte, error) {
	return s.store.RetrieveChunk(chunkID)
}
