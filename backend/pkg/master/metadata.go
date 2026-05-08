package master

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/Shingirai-Chavula-cs/NET-401-Team4/backend/pkg/common"
)

// MetadataStore is the core metadata management component of the master server.
// It maintains registries for files, nodes, and chunks, and enforces consistency.
// All operations are thread-safe via mutex protection.
type MetadataStore struct {
	// mu protects all maps below
	mu sync.RWMutex

	// files maps filename → FileMetadata.
	// Used for file lookup and chunk placement retrieval.
	files map[common.FileID]common.FileMetadata

	// nodes maps nodeID → NodeInfo.
	// Used for node health tracking and placement decisions.
	nodes map[common.NodeID]*common.NodeInfo

	// chunks maps chunkID → ChunkMetadata.
	// Used for tracking chunk replicas and chunk-level metadata.
	chunks map[common.ChunkID]common.ChunkMetadata

	// nodeChunks maps nodeID → []chunkID.
	// Used for quick lookup: "which chunks are stored on node X?"
	// Important for re-replication (Phase 2) and heartbeat processing.
	nodeChunks map[common.NodeID][]common.ChunkID

	// replicationFactor is the target number of replicas per chunk.
	replicationFactor int

	// chunkSizeBytes is the default chunk size.
	chunkSizeBytes int64

	// Random source for node selection (thread-safe rand seeding).
	rng *rand.Rand
}

// NewMetadataStore creates a new MetadataStore with default configuration.
func NewMetadataStore(replicationFactor int, chunkSizeBytes int64) *MetadataStore {
	return &MetadataStore{
		files:             make(map[common.FileID]common.FileMetadata),
		nodes:             make(map[common.NodeID]*common.NodeInfo),
		chunks:            make(map[common.ChunkID]common.ChunkMetadata),
		nodeChunks:        make(map[common.NodeID][]common.ChunkID),
		replicationFactor: replicationFactor,
		chunkSizeBytes:    chunkSizeBytes,
		rng:               rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// ============================================================================
// Node Registry Operations
// ============================================================================

// RegisterNode adds a node to the registry or updates an existing node.
func (ms *MetadataStore) RegisterNode(nodeID common.NodeID, addr string, capacityBytes int64) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	if nodeID == "" {
		return fmt.Errorf("node ID cannot be empty")
	}

	now := time.Now()
	if node, exists := ms.nodes[nodeID]; exists {
		// Update existing node
		node.Addr = addr
		node.CapacityBytes = capacityBytes
		node.LastHeartbeat = now
		node.IsHealthy = true
		return nil
	}

	// Create new node
	ms.nodes[nodeID] = &common.NodeInfo{
		ID:             nodeID,
		Addr:           addr,
		CapacityBytes:  capacityBytes,
		AvailableBytes: capacityBytes,
		LastHeartbeat:  now,
		IsHealthy:      true,
	}

	ms.nodeChunks[nodeID] = make([]common.ChunkID, 0)
	return nil
}

// UpdateNodeHeartbeat updates the heartbeat timestamp for a node.
// Used when a node sends a heartbeat to report it's still alive.
func (ms *MetadataStore) UpdateNodeHeartbeat(nodeID common.NodeID, availableBytes int64, storedChunks []common.ChunkID) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	node, exists := ms.nodes[nodeID]
	if !exists {
		return fmt.Errorf("node %s not found", nodeID)
	}

	node.LastHeartbeat = time.Now()
	node.AvailableBytes = availableBytes
	node.IsHealthy = true

	// Update the stored chunks list for this node
	ms.nodeChunks[nodeID] = storedChunks

	return nil
}

// GetNode returns the NodeInfo for a given nodeID.
func (ms *MetadataStore) GetNode(nodeID common.NodeID) (*common.NodeInfo, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	node, exists := ms.nodes[nodeID]
	if !exists {
		return nil, fmt.Errorf("node %s not found", nodeID)
	}

	return node, nil
}

// GetHealthyNodes returns a list of all healthy nodes.
func (ms *MetadataStore) GetHealthyNodes() []*common.NodeInfo {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	var healthyNodes []*common.NodeInfo
	for _, node := range ms.nodes {
		if node.IsHealthy {
			healthyNodes = append(healthyNodes, node)
		}
	}
	return healthyNodes
}

// GetAllNodes returns a list of all nodes (healthy and unhealthy).
func (ms *MetadataStore) GetAllNodes() []*common.NodeInfo {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	nodes := make([]*common.NodeInfo, 0, len(ms.nodes))
	for _, node := range ms.nodes {
		nodes = append(nodes, node)
	}
	return nodes
}

// ============================================================================
// File Registry Operations
// ============================================================================

// RegisterFile adds a file to the registry.
// Called when a client uploads a file.
func (ms *MetadataStore) RegisterFile(fileID common.FileID, name string, sizeBytes int64, chunkCount int, replicationFactor int) (common.FileMetadata, error) {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	if fileID == "" {
		return common.FileMetadata{}, fmt.Errorf("file ID cannot be empty")
	}

	if name == "" {
		return common.FileMetadata{}, fmt.Errorf("filename cannot be empty")
	}

	if sizeBytes <= 0 {
		return common.FileMetadata{}, fmt.Errorf("file size must be positive")
	}

	if chunkCount <= 0 {
		return common.FileMetadata{}, fmt.Errorf("chunk count must be positive")
	}

	// Check if file already exists (for Phase 1, disallow overwrites)
	if _, exists := ms.files[fileID]; exists {
		return common.FileMetadata{}, fmt.Errorf("file %s already exists", fileID)
	}

	now := time.Now()
	fileMeta := common.FileMetadata{
		ID:                fileID,
		Name:              name,
		SizeBytes:         sizeBytes,
		ChunkSize:         ms.chunkSizeBytes,
		ChunkCount:        chunkCount,
		ReplicationFactor: replicationFactor,
		Chunks:            make([]common.ChunkID, chunkCount),
		CreatedAt:         now,
		LastModified:      now,
	}

	ms.files[fileID] = fileMeta
	return fileMeta, nil
}

// GetFile returns the FileMetadata for a given fileID.
func (ms *MetadataStore) GetFile(fileID common.FileID) (common.FileMetadata, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	file, exists := ms.files[fileID]
	if !exists {
		return common.FileMetadata{}, fmt.Errorf("file %s not found", fileID)
	}

	return file, nil
}

// GetFileByName returns the FileMetadata for a given filename.
// Used for convenience when clients refer to files by name.
func (ms *MetadataStore) GetFileByName(filename string) (common.FileMetadata, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	for _, file := range ms.files {
		if file.Name == filename {
			return file, nil
		}
	}

	return common.FileMetadata{}, fmt.Errorf("file %s not found", filename)
}

// UpdateFileChunks updates the chunk list for a file.
// Called after all chunks have been placed.
func (ms *MetadataStore) UpdateFileChunks(fileID common.FileID, chunkIDs []common.ChunkID) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	file, exists := ms.files[fileID]
	if !exists {
		return fmt.Errorf("file %s not found", fileID)
	}

	if len(chunkIDs) != file.ChunkCount {
		return fmt.Errorf("chunk count mismatch: expected %d, got %d", file.ChunkCount, len(chunkIDs))
	}

	file.Chunks = chunkIDs
	file.LastModified = time.Now()
	ms.files[fileID] = file

	return nil
}

// ListFiles returns all files in the metadata store.
// Used for administrative queries.
func (ms *MetadataStore) ListFiles() []common.FileMetadata {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	files := make([]common.FileMetadata, 0, len(ms.files))
	for _, file := range ms.files {
		files = append(files, file)
	}
	return files
}

// ============================================================================
// Chunk Registry Operations
// ============================================================================

// RegisterChunk adds a chunk to the registry.
// Called when a chunk is successfully placed on nodes.
func (ms *MetadataStore) RegisterChunk(chunkID common.ChunkID, fileID common.FileID, index int, sizeBytes int64, replicaNodeIDs []common.NodeID) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	if chunkID == "" {
		return fmt.Errorf("chunk ID cannot be empty")
	}

	if len(replicaNodeIDs) == 0 {
		return fmt.Errorf("chunk must have at least one replica")
	}

	now := time.Now()
	chunk := common.ChunkMetadata{
		ID:             chunkID,
		FileID:         fileID,
		Index:          index,
		SizeBytes:      sizeBytes,
		ReplicaNodeIDs: replicaNodeIDs,
		CreatedAt:      now,
		LastModified:   now,
	}

	ms.chunks[chunkID] = chunk

	// Also update the nodeChunks mapping
	for _, nodeID := range replicaNodeIDs {
		if _, exists := ms.nodeChunks[nodeID]; !exists {
			ms.nodeChunks[nodeID] = make([]common.ChunkID, 0)
		}
		ms.nodeChunks[nodeID] = append(ms.nodeChunks[nodeID], chunkID)
	}

	return nil
}

// GetChunk returns the ChunkMetadata for a given chunkID.
func (ms *MetadataStore) GetChunk(chunkID common.ChunkID) (common.ChunkMetadata, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	chunk, exists := ms.chunks[chunkID]
	if !exists {
		return common.ChunkMetadata{}, fmt.Errorf("chunk %s not found", chunkID)
	}

	return chunk, nil
}

// GetChunksForFile returns all chunks for a given file, in order.
func (ms *MetadataStore) GetChunksForFile(fileID common.FileID) ([]common.ChunkMetadata, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	file, exists := ms.files[fileID]
	if !exists {
		return nil, fmt.Errorf("file %s not found", fileID)
	}

	chunks := make([]common.ChunkMetadata, len(file.Chunks))
	for i, chunkID := range file.Chunks {
		chunk, exists := ms.chunks[chunkID]
		if !exists {
			return nil, fmt.Errorf("chunk %s not found", chunkID)
		}
		chunks[i] = chunk
	}

	return chunks, nil
}

// GetChunksForNode returns all chunks stored on a given node.
func (ms *MetadataStore) GetChunksForNode(nodeID common.NodeID) []common.ChunkID {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	if chunkIDs, exists := ms.nodeChunks[nodeID]; exists {
		// Return a copy to avoid external modifications
		result := make([]common.ChunkID, len(chunkIDs))
		copy(result, chunkIDs)
		return result
	}

	return []common.ChunkID{}
}

// ============================================================================
// Chunk Placement Algorithm
// ============================================================================

// PickNodes selects a list of distinct nodes for chunk placement.
// For Phase 1, uses simple random selection.
// Future: Can be enhanced with rack-awareness, capacity-awareness, etc.
func (ms *MetadataStore) PickNodes(count int) ([]common.NodeID, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	// Collect all healthy nodes
	healthyNodeIDs := make([]common.NodeID, 0)
	for nodeID, node := range ms.nodes {
		if node.IsHealthy {
			healthyNodeIDs = append(healthyNodeIDs, nodeID)
		}
	}

	// Validate we have enough healthy nodes
	if len(healthyNodeIDs) < count {
		return nil, fmt.Errorf("insufficient healthy nodes: need %d, have %d", count, len(healthyNodeIDs))
	}

	// Shuffle and pick the first 'count' nodes
	ms.rng.Shuffle(len(healthyNodeIDs), func(i, j int) {
		healthyNodeIDs[i], healthyNodeIDs[j] = healthyNodeIDs[j], healthyNodeIDs[i]
	})

	selected := make([]common.NodeID, count)
	copy(selected, healthyNodeIDs[:count])

	return selected, nil
}

// PickNodesExcluding selects nodes for placement, excluding specific node IDs.
// Useful for re-replication when a node fails.
func (ms *MetadataStore) PickNodesExcluding(count int, excludeNodeIDs []common.NodeID) ([]common.NodeID, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	// Create an exclude set for O(1) lookup
	excludeSet := make(map[common.NodeID]bool)
	for _, nodeID := range excludeNodeIDs {
		excludeSet[nodeID] = true
	}

	// Collect eligible nodes
	eligibleNodeIDs := make([]common.NodeID, 0)
	for nodeID, node := range ms.nodes {
		if node.IsHealthy && !excludeSet[nodeID] {
			eligibleNodeIDs = append(eligibleNodeIDs, nodeID)
		}
	}

	// Validate we have enough eligible nodes
	if len(eligibleNodeIDs) < count {
		return nil, fmt.Errorf("insufficient eligible nodes: need %d, have %d", count, len(eligibleNodeIDs))
	}

	// Shuffle and pick the first 'count' nodes
	ms.rng.Shuffle(len(eligibleNodeIDs), func(i, j int) {
		eligibleNodeIDs[i], eligibleNodeIDs[j] = eligibleNodeIDs[j], eligibleNodeIDs[i]
	})

	selected := make([]common.NodeID, count)
	copy(selected, eligibleNodeIDs[:count])

	return selected, nil
}

// ============================================================================
// Health Monitoring (Phase 2 preparation)
// ============================================================================

// MarkNodeUnhealthy marks a node as unhealthy (failed or timed out).
// Called when heartbeat times out.
func (ms *MetadataStore) MarkNodeUnhealthy(nodeID common.NodeID) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	node, exists := ms.nodes[nodeID]
	if !exists {
		return fmt.Errorf("node %s not found", nodeID)
	}

	node.IsHealthy = false
	return nil
}

// CheckNodeHealth updates node health based on heartbeat timeout.
// Should be called periodically (e.g., every 5 seconds).
func (ms *MetadataStore) CheckNodeHealth(timeoutDuration time.Duration) {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	now := time.Now()
	for _, node := range ms.nodes {
		if node.IsHealthy && now.Sub(node.LastHeartbeat) > timeoutDuration {
			node.IsHealthy = false
		}
	}
}
