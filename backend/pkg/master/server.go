package master

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Shingirai-Chavula-cs/NET-401-Team4/backend/pkg/common"
)

// Server represents the master server.
// It exposes RPC endpoints for clients and storage nodes.
type Server struct {
	// metadata is the core metadata store.
	metadata *MetadataStore

	// addr is the address the server listens on.
	addr string

	// logger is for logging server events.
	logger *log.Logger

	// fileCounter is used to generate unique file IDs (simple counter-based approach).
	// In production, this would be a UUID or timestamp-based ID.
	fileCounter uint64
}

// NewServer creates a new master server.
func NewServer(addr string, replicationFactor int, chunkSizeBytes int64) *Server {
	return &Server{
		metadata: NewMetadataStore(replicationFactor, chunkSizeBytes),
		addr:     addr,
		logger:   log.New(log.Writer(), "[MASTER] ", log.LstdFlags),
	}
}

// Start starts the master server and blocks until a fatal error occurs.
func (s *Server) Start() error {
	// Register handlers
	http.HandleFunc(common.MasterHeartbeatPath, s.handleHeartbeat)
	http.HandleFunc(common.MasterUploadMetadataPath, s.handleUploadMetadata)
	http.HandleFunc(common.MasterDownloadMetadataPath, s.handleDownloadMetadata)

	// Health check endpoint
	http.HandleFunc(common.NodeHealthCheckPath, s.handleHealthCheck)

	s.logger.Printf("Master server starting on %s", s.addr)

	// Start background health check goroutine
	go s.healthCheckDaemon()

	return http.ListenAndServe(s.addr, nil)
}

// ============================================================================
// RPC Handlers
// ============================================================================

// handleHeartbeat handles heartbeat requests from storage nodes.
// Nodes send heartbeats to report they're alive and provide storage status.
func (s *Server) handleHeartbeat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req common.HeartbeatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("invalid request: %v", err), http.StatusBadRequest)
		return
	}

	// Register or update the node
	if err := s.metadata.RegisterNode(req.NodeID, req.Addr, req.CapacityBytes); err != nil {
		http.Error(w, fmt.Sprintf("error registering node: %v", err), http.StatusInternalServerError)
		return
	}

	// Update the heartbeat and stored chunks
	if err := s.metadata.UpdateNodeHeartbeat(req.NodeID, req.AvailableBytes, req.StoredChunks); err != nil {
		http.Error(w, fmt.Sprintf("error updating heartbeat: %v", err), http.StatusInternalServerError)
		return
	}

	resp := common.HeartbeatResponse{
		Status:  "ok",
		Message: "heartbeat received",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)

	s.logger.Printf("Heartbeat from node %s at %s", req.NodeID, req.Addr)
}

// handleUploadMetadata handles upload metadata requests from clients.
// Returns the chunk placement: which nodes each chunk should be replicated to.
func (s *Server) handleUploadMetadata(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req common.UploadMetadataRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("invalid request: %v", err), http.StatusBadRequest)
		return
	}

	// Validate request
	if req.Filename == "" {
		http.Error(w, "filename is required", http.StatusBadRequest)
		return
	}

	if req.FileSizeBytes <= 0 {
		http.Error(w, "file size must be positive", http.StatusBadRequest)
		return
	}

	// Use provided chunk size or default
	chunkSize := req.ChunkSizeBytes
	if chunkSize <= 0 {
		chunkSize = s.metadata.chunkSizeBytes
	}

	// Calculate chunk count
	chunkCount := int((req.FileSizeBytes + chunkSize - 1) / chunkSize)

	// Use provided replication factor or default
	replicationFactor := req.ReplicationFactor
	if replicationFactor <= 0 {
		replicationFactor = s.metadata.replicationFactor
	}

	// Validate replication factor
	if replicationFactor < common.MinReplicationFactor || replicationFactor > common.MaxReplicationFactor {
		http.Error(w, fmt.Sprintf("invalid replication factor: must be %d-%d", common.MinReplicationFactor, common.MaxReplicationFactor), http.StatusBadRequest)
		return
	}

	// Check if we have enough healthy nodes
	healthyNodes := s.metadata.GetHealthyNodes()
	if len(healthyNodes) < replicationFactor {
		http.Error(w, fmt.Sprintf("insufficient healthy nodes: need %d, have %d", replicationFactor, len(healthyNodes)), http.StatusInternalServerError)
		return
	}

	// Generate file ID (simple counter-based for Phase 1)
	s.fileCounter++
	fileID := common.FileID(fmt.Sprintf("file-%d", s.fileCounter))

	// Register the file
	_, err := s.metadata.RegisterFile(fileID, req.Filename, req.FileSizeBytes, chunkCount, replicationFactor)
	if err != nil {
		http.Error(w, fmt.Sprintf("error registering file: %v", err), http.StatusInternalServerError)
		return
	}

	// Determine chunk placement
	chunks := make([]common.ChunkPlacement, chunkCount)
	chunkIDs := make([]common.ChunkID, chunkCount)

	for i := 0; i < chunkCount; i++ {
		// Generate chunk ID
		chunkID := common.ChunkID(fmt.Sprintf("%s-%d", req.Filename, i))
		chunkIDs[i] = chunkID

		// Pick nodes for this chunk
		replicaNodeIDs, err := s.metadata.PickNodes(replicationFactor)
		if err != nil {
			http.Error(w, fmt.Sprintf("error picking nodes for chunk %d: %v", i, err), http.StatusInternalServerError)
			return
		}

		// Build node addresses
		nodeAddrs := make([]string, len(replicaNodeIDs))
		for j, nodeID := range replicaNodeIDs {
			nodeInfo, err := s.metadata.GetNode(nodeID)
			if err != nil {
				http.Error(w, fmt.Sprintf("error getting node info: %v", err), http.StatusInternalServerError)
				return
			}
			nodeAddrs[j] = nodeInfo.Addr
		}

		chunks[i] = common.ChunkPlacement{
			ChunkID:   chunkID,
			Index:     i,
			NodeAddrs: nodeAddrs,
			NodeIDs:   replicaNodeIDs,
		}

		// Register chunk metadata
		sizeBytes := chunkSize
		if i == chunkCount-1 {
			// Last chunk might be smaller
			lastChunkSize := req.FileSizeBytes % chunkSize
			if lastChunkSize > 0 {
				sizeBytes = lastChunkSize
			}
		}

		if err := s.metadata.RegisterChunk(chunkID, fileID, i, sizeBytes, replicaNodeIDs); err != nil {
			http.Error(w, fmt.Sprintf("error registering chunk: %v", err), http.StatusInternalServerError)
			return
		}
	}

	// Update file with chunk IDs
	if err := s.metadata.UpdateFileChunks(fileID, chunkIDs); err != nil {
		http.Error(w, fmt.Sprintf("error updating file chunks: %v", err), http.StatusInternalServerError)
		return
	}

	// Build response
	resp := common.UploadMetadataResponse{
		FileID:     fileID,
		Filename:   req.Filename,
		ChunkSize:  chunkSize,
		ChunkCount: chunkCount,
		Chunks:     chunks,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)

	s.logger.Printf("Upload metadata for file %s (%d chunks, %d replicas)", req.Filename, chunkCount, replicationFactor)
}

// handleDownloadMetadata handles download metadata requests from clients.
// Returns the chunk locations: which nodes have each chunk.
func (s *Server) handleDownloadMetadata(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req common.DownloadMetadataRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("invalid request: %v", err), http.StatusBadRequest)
		return
	}

	// Validate request
	if req.Filename == "" {
		http.Error(w, "filename is required", http.StatusBadRequest)
		return
	}

	// Look up file by name
	file, err := s.metadata.GetFileByName(req.Filename)
	if err != nil {
		http.Error(w, common.ErrFileNotFound, http.StatusNotFound)
		return
	}

	// Get all chunks for this file
	chunks, err := s.metadata.GetChunksForFile(file.ID)
	if err != nil {
		http.Error(w, fmt.Sprintf("error retrieving chunks: %v", err), http.StatusInternalServerError)
		return
	}

	// Build chunk locations
	chunkLocations := make([]common.ChunkLocation, len(chunks))
	for i, chunk := range chunks {
		nodeAddrs := make([]string, len(chunk.ReplicaNodeIDs))
		for j, nodeID := range chunk.ReplicaNodeIDs {
			nodeInfo, err := s.metadata.GetNode(nodeID)
			if err != nil {
				// If node is missing, skip it
				continue
			}
			nodeAddrs[j] = nodeInfo.Addr
		}

		chunkLocations[i] = common.ChunkLocation{
			ChunkID:   chunk.ID,
			Index:     i,
			SizeBytes: chunk.SizeBytes,
			NodeAddrs: nodeAddrs,
			NodeIDs:   chunk.ReplicaNodeIDs,
		}
	}

	// Build response
	resp := common.DownloadMetadataResponse{
		FileID:        file.ID,
		Filename:      file.Name,
		FileSizeBytes: file.SizeBytes,
		ChunkSize:     file.ChunkSize,
		ChunkCount:    file.ChunkCount,
		Chunks:        chunkLocations,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)

	s.logger.Printf("Download metadata for file %s", req.Filename)
}

// handleHealthCheck handles health check requests.
func (s *Server) handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"role":   "master",
	})
}

// ============================================================================
// Background Daemons
// ============================================================================

// healthCheckDaemon periodically checks node health and marks dead nodes.
// Called in the background.
func (s *Server) healthCheckDaemon() {
	ticker := time.NewTicker(common.DefaultHeartbeatCheckInterval)
	defer ticker.Stop()

	for range ticker.C {
		s.metadata.CheckNodeHealth(common.DefaultHeartbeatTimeoutDuration)
	}
}

// ============================================================================
// Administrative Methods
// ============================================================================

// GetMetadata returns the metadata store for administrative queries.
// Used for testing and debugging.
func (s *Server) GetMetadata() *MetadataStore {
	return s.metadata
}
