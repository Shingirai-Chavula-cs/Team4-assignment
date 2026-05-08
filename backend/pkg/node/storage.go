package node

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/Shingirai-Chavula-cs/NET-401-Team4/backend/pkg/common"
)

// ChunkStore handles local persistent storage of chunks.
// All operations are thread-safe via mutex protection.
type ChunkStore struct {
	// dataDir is the root directory where chunks are stored.
	// For Phase 1, this is a local filesystem directory.
	dataDir string

	// chunksDir is the subdirectory where chunk files are stored.
	chunksDir string

	// mu protects the chunk metadata map below.
	mu sync.RWMutex

	// chunkMetadata maps chunkID → basic metadata (size, etc.).
	// Used for quick lookups without filesystem access.
	chunkMetadata map[common.ChunkID]*ChunkInfo

	// capacity is the total storage capacity in bytes.
	capacity int64

	// used tracks the currently used storage in bytes.
	used int64
}

// ChunkInfo contains metadata about a stored chunk.
type ChunkInfo struct {
	ID        common.ChunkID
	FileID    common.FileID
	Index     int
	SizeBytes int64
}

// NewChunkStore creates a new ChunkStore.
// Creates the data directory if it doesn't exist.
func NewChunkStore(dataDir string, capacityBytes int64) (*ChunkStore, error) {
	chunksDir := filepath.Join(dataDir, "chunks")

	// Create directories if they don't exist
	if err := os.MkdirAll(chunksDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	store := &ChunkStore{
		dataDir:       dataDir,
		chunksDir:     chunksDir,
		chunkMetadata: make(map[common.ChunkID]*ChunkInfo),
		capacity:      capacityBytes,
		used:          0,
	}

	// Load existing chunks from disk
	if err := store.loadExistingChunks(); err != nil {
		return nil, fmt.Errorf("failed to load existing chunks: %w", err)
	}

	return store, nil
}

// ============================================================================
// Chunk Storage Operations
// ============================================================================

// StoreChunk writes chunk data to disk.
// Returns an error if the chunk already exists, storage is full, or I/O fails.
func (cs *ChunkStore) StoreChunk(chunkID common.ChunkID, fileID common.FileID, index int, data []byte) error {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	// Check if chunk already exists
	if _, exists := cs.chunkMetadata[chunkID]; exists {
		return fmt.Errorf("chunk %s already exists", chunkID)
	}

	// Check if there's enough space
	sizeBytes := int64(len(data))
	if cs.used+sizeBytes > cs.capacity {
		return fmt.Errorf("storage quota exceeded: need %d bytes, only %d available", sizeBytes, cs.capacity-cs.used)
	}

	// Write chunk to disk
	chunkPath := cs.getChunkPath(chunkID)
	if err := os.WriteFile(chunkPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write chunk: %w", err)
	}

	// Update metadata
	cs.chunkMetadata[chunkID] = &ChunkInfo{
		ID:        chunkID,
		FileID:    fileID,
		Index:     index,
		SizeBytes: sizeBytes,
	}

	cs.used += sizeBytes

	return nil
}

// RetrieveChunk reads chunk data from disk.
// Returns an error if the chunk doesn't exist or I/O fails.
func (cs *ChunkStore) RetrieveChunk(chunkID common.ChunkID) ([]byte, error) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	// Check if chunk exists
	info, exists := cs.chunkMetadata[chunkID]
	if !exists {
		return nil, fmt.Errorf("chunk %s not found", chunkID)
	}

	// Read chunk from disk
	chunkPath := cs.getChunkPath(chunkID)
	data, err := os.ReadFile(chunkPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read chunk: %w", err)
	}

	// Verify size matches metadata
	if int64(len(data)) != info.SizeBytes {
		return nil, fmt.Errorf("chunk size mismatch: expected %d, got %d", info.SizeBytes, len(data))
	}

	return data, nil
}

// DeleteChunk deletes a chunk from disk.
// Returns an error if the chunk doesn't exist or I/O fails.
func (cs *ChunkStore) DeleteChunk(chunkID common.ChunkID) error {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	// Check if chunk exists
	info, exists := cs.chunkMetadata[chunkID]
	if !exists {
		return fmt.Errorf("chunk %s not found", chunkID)
	}

	// Delete chunk from disk
	chunkPath := cs.getChunkPath(chunkID)
	if err := os.Remove(chunkPath); err != nil {
		return fmt.Errorf("failed to delete chunk: %w", err)
	}

	// Update metadata
	cs.used -= info.SizeBytes
	delete(cs.chunkMetadata, chunkID)

	return nil
}

// GetChunkInfo returns metadata about a stored chunk.
func (cs *ChunkStore) GetChunkInfo(chunkID common.ChunkID) (*ChunkInfo, error) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	info, exists := cs.chunkMetadata[chunkID]
	if !exists {
		return nil, fmt.Errorf("chunk %s not found", chunkID)
	}

	return info, nil
}

// ============================================================================
// Chunk Listing & Inventory
// ============================================================================

// ListChunks returns a list of all stored chunk IDs.
func (cs *ChunkStore) ListChunks() []common.ChunkID {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	chunkIDs := make([]common.ChunkID, 0, len(cs.chunkMetadata))
	for chunkID := range cs.chunkMetadata {
		chunkIDs = append(chunkIDs, chunkID)
	}

	return chunkIDs
}

// GetChunkCount returns the number of stored chunks.
func (cs *ChunkStore) GetChunkCount() int {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	return len(cs.chunkMetadata)
}

// ============================================================================
// Storage Capacity Tracking
// ============================================================================

// GetAvailableSpace returns the available storage space in bytes.
func (cs *ChunkStore) GetAvailableSpace() int64 {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	return cs.capacity - cs.used
}

// GetUsedSpace returns the currently used storage space in bytes.
func (cs *ChunkStore) GetUsedSpace() int64 {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	return cs.used
}

// GetCapacity returns the total storage capacity in bytes.
func (cs *ChunkStore) GetCapacity() int64 {
	return cs.capacity
}

// ============================================================================
// Private Helper Methods
// ============================================================================

// getChunkPath returns the full file path for a chunk.
func (cs *ChunkStore) getChunkPath(chunkID common.ChunkID) string {
	// Use chunk ID as filename directly (safe for Phase 1 chunk ID format)
	return filepath.Join(cs.chunksDir, string(chunkID))
}

// loadExistingChunks scans the chunks directory and loads existing chunks into metadata.
// This is called on startup to reconstruct the in-memory state from disk.
func (cs *ChunkStore) loadExistingChunks() error {
	entries, err := os.ReadDir(cs.chunksDir)
	if err != nil {
		// Directory might be empty initially, which is OK
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("failed to read chunks directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			// Skip directories (shouldn't be any, but be safe)
			continue
		}

		chunkID := common.ChunkID(entry.Name())
		chunkPath := filepath.Join(cs.chunksDir, entry.Name())

		// Get file size
		fileInfo, err := os.Stat(chunkPath)
		if err != nil {
			// Skip chunks we can't stat
			continue
		}

		sizeBytes := fileInfo.Size()

		// Add to metadata
		// Note: We don't have FileID or Index on reload, so we use empty values
		// In Phase 2, we'd persist this metadata separately
		cs.chunkMetadata[chunkID] = &ChunkInfo{
			ID:        chunkID,
			FileID:    "",
			Index:     -1, // Unknown
			SizeBytes: sizeBytes,
		}

		cs.used += sizeBytes
	}

	return nil
}

// ============================================================================
// Replication Helpers (Phase 2 preparation)
// ============================================================================

// ReplicateChunkTo copies a chunk to another node.
// This is called when a chunk needs to be replicated to recover from a failure.
// Implementation details are handled by the server layer.
func (cs *ChunkStore) GetChunkForReplication(chunkID common.ChunkID) (io.Reader, error) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	if _, exists := cs.chunkMetadata[chunkID]; !exists {
		return nil, fmt.Errorf("chunk %s not found", chunkID)
	}

	chunkPath := cs.getChunkPath(chunkID)
	file, err := os.Open(chunkPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open chunk for replication: %w", err)
	}

	return file, nil
}
