package common

import "time"

// ChunkID is a unique identifier for a chunk.
// Format: {filename}-{index} (e.g., "document.pdf-0")
type ChunkID string

// NodeID is a unique identifier for a storage node.
// Format: typically "node-{randomID}" or "node-{index}"
type NodeID string

// FileID is a unique identifier for a file.
// For Phase 1, this is simply the filename.
type FileID string

// ============================================================================
// Node-related types
// ============================================================================

// NodeInfo represents the metadata about a storage node.
// The master server maintains a registry of these.
type NodeInfo struct {
	// NodeID is the unique identifier for this node.
	ID NodeID `json:"id"`

	// Addr is the address where this node can be reached (e.g., "http://node1:9001").
	Addr string `json:"addr"`

	// CapacityBytes is the total storage capacity of this node.
	CapacityBytes int64 `json:"capacity_bytes"`

	// AvailableBytes is the remaining available storage on this node.
	AvailableBytes int64 `json:"available_bytes"`

	// LastHeartbeat is the timestamp of the last heartbeat from this node.
	// Used by the master to detect node failures.
	LastHeartbeat time.Time `json:"last_heartbeat"`

	// IsHealthy indicates whether the master considers this node healthy.
	// Set to false if heartbeats are stale (> HeartbeatTimeoutDuration).
	IsHealthy bool `json:"is_healthy"`
}

// HeartbeatRequest is sent by a storage node to the master.
// Nodes send this periodically to report their health and status.
type HeartbeatRequest struct {
	// NodeID is the ID of the sending node.
	NodeID NodeID `json:"node_id"`

	// Addr is the address where this node can be reached.
	Addr string `json:"addr"`

	// CapacityBytes is the total capacity of this node.
	CapacityBytes int64 `json:"capacity_bytes"`

	// AvailableBytes is the available space on this node.
	AvailableBytes int64 `json:"available_bytes"`

	// StoredChunks is a list of chunk IDs currently stored on this node.
	StoredChunks []ChunkID `json:"stored_chunks"`
}

// HeartbeatResponse is sent by the master in response to a heartbeat.
type HeartbeatResponse struct {
	// Status is "ok" if the heartbeat was accepted.
	Status string `json:"status"`

	// Message provides any additional information.
	Message string `json:"message,omitempty"`
}

// ============================================================================
// Chunk-related types
// ============================================================================

// ChunkMetadata represents metadata for a single chunk.
type ChunkMetadata struct {
	// ID is the unique identifier for this chunk.
	ID ChunkID `json:"id"`

	// FileID is the ID of the file this chunk belongs to.
	FileID FileID `json:"file_id"`

	// Index is the 0-based index of this chunk within the file.
	Index int `json:"index"`

	// SizeBytes is the size of this chunk in bytes.
	SizeBytes int64 `json:"size_bytes"`

	// ReplicaNodeIDs is a list of node IDs where this chunk is stored.
	// For Phase 1, this is typically [nodeA, nodeB, nodeC].
	ReplicaNodeIDs []NodeID `json:"replica_node_ids"`

	// Checksum is the SHA256 hash of the chunk data (added in Phase 2).
	// For Phase 1, this can be empty.
	Checksum string `json:"checksum,omitempty"`

	// CreatedAt is the timestamp when this chunk was created.
	CreatedAt time.Time `json:"created_at"`

	// LastModified is the timestamp when this chunk was last modified.
	LastModified time.Time `json:"last_modified"`
}

// ============================================================================
// File-related types
// ============================================================================

// FileMetadata represents the metadata for a complete file.
// The master maintains a registry of these.
type FileMetadata struct {
	// ID is the unique identifier for this file (typically the filename).
	ID FileID `json:"id"`

	// Name is the original filename provided by the client.
	Name string `json:"name"`

	// SizeBytes is the total size of the file in bytes.
	SizeBytes int64 `json:"size_bytes"`

	// ChunkSize is the size of each chunk (last chunk may be smaller).
	ChunkSize int64 `json:"chunk_size"`

	// ChunkCount is the total number of chunks this file was split into.
	ChunkCount int `json:"chunk_count"`

	// ReplicationFactor is the target number of replicas for each chunk.
	ReplicationFactor int `json:"replication_factor"`

	// Chunks is a list of chunk IDs that make up this file.
	// Maintained in order: [chunk-0, chunk-1, chunk-2, ...].
	Chunks []ChunkID `json:"chunks"`

	// CreatedAt is the timestamp when this file was uploaded.
	CreatedAt time.Time `json:"created_at"`

	// LastModified is the timestamp when this file was last modified.
	LastModified time.Time `json:"last_modified"`

	// UploadedBy is metadata about who uploaded the file (for Phase 2+).
	// For Phase 1, this can be empty.
	UploadedBy string `json:"uploaded_by,omitempty"`
}

// ============================================================================
// RPC Request/Response types for Upload
// ============================================================================

// UploadMetadataRequest is sent by the client to the master to initiate an upload.
// The master responds with chunk placement information.
type UploadMetadataRequest struct {
	// Filename is the name of the file being uploaded.
	Filename string `json:"filename"`

	// FileSizeBytes is the total size of the file in bytes.
	FileSizeBytes int64 `json:"file_size_bytes"`

	// ChunkSizeBytes is the desired chunk size (master may override).
	// If 0, master uses default (e.g., 1MB).
	ChunkSizeBytes int64 `json:"chunk_size_bytes,omitempty"`

	// ReplicationFactor is the desired number of replicas (master may override).
	// If 0, master uses default (e.g., 2).
	ReplicationFactor int `json:"replication_factor,omitempty"`
}

// UploadMetadataResponse is sent by the master in response to an upload metadata request.
// It contains the chunk placement: which node each chunk should go to.
type UploadMetadataResponse struct {
	// FileID is the ID assigned to this file by the master.
	FileID FileID `json:"file_id"`

	// Filename is the filename.
	Filename string `json:"filename"`

	// ChunkSize is the chunk size (as determined by master).
	ChunkSize int64 `json:"chunk_size"`

	// ChunkCount is the number of chunks the file will be split into.
	ChunkCount int `json:"chunk_count"`

	// Chunks is a list of chunk placement info.
	// Index i contains placement for chunk i.
	Chunks []ChunkPlacement `json:"chunks"`
}

// ChunkPlacement describes where a chunk should be stored.
type ChunkPlacement struct {
	// ChunkID is the ID assigned to this chunk.
	ChunkID ChunkID `json:"chunk_id"`

	// Index is the 0-based index of this chunk within the file.
	Index int `json:"index"`

	// NodeAddrs is a list of node addresses where this chunk should be replicated.
	// The client sends the chunk to all these addresses.
	NodeAddrs []string `json:"node_addrs"`

	// NodeIDs is a list of node IDs corresponding to NodeAddrs (for master tracking).
	// Not typically used by client, but useful for master metadata.
	NodeIDs []NodeID `json:"node_ids,omitempty"`
}

// ============================================================================
// RPC Request/Response types for Download
// ============================================================================

// DownloadMetadataRequest is sent by the client to the master to initiate a download.
type DownloadMetadataRequest struct {
	// Filename is the name of the file to download.
	Filename string `json:"filename"`
}

// DownloadMetadataResponse is sent by the master in response to a download metadata request.
// It contains the chunk locations: which nodes have each chunk.
type DownloadMetadataResponse struct {
	// FileID is the ID of the file.
	FileID FileID `json:"file_id"`

	// Filename is the filename.
	Filename string `json:"filename"`

	// FileSizeBytes is the total size of the file.
	FileSizeBytes int64 `json:"file_size_bytes"`

	// ChunkSize is the size of each chunk (last chunk may be smaller).
	ChunkSize int64 `json:"chunk_size"`

	// ChunkCount is the total number of chunks.
	ChunkCount int `json:"chunk_count"`

	// Chunks is a list of chunk location info.
	// Index i contains location info for chunk i.
	Chunks []ChunkLocation `json:"chunks"`
}

// ChunkLocation describes where a chunk can be retrieved from.
type ChunkLocation struct {
	// ChunkID is the ID of the chunk.
	ChunkID ChunkID `json:"chunk_id"`

	// Index is the 0-based index of this chunk within the file.
	Index int `json:"index"`

	// SizeBytes is the size of this chunk.
	SizeBytes int64 `json:"size_bytes"`

	// NodeAddrs is a list of node addresses where this chunk is stored.
	// The client tries the first node, and falls back to others if it fails.
	NodeAddrs []string `json:"node_addrs"`

	// NodeIDs is a list of node IDs corresponding to NodeAddrs.
	NodeIDs []NodeID `json:"node_ids,omitempty"`
}

// ============================================================================
// RPC Request/Response types for Node operations
// ============================================================================

// StoreChunkRequest is sent by the client (or master) to a node to store a chunk.
// The request body contains the chunk data.
type StoreChunkRequest struct {
	// ChunkID is the ID of the chunk being stored.
	ChunkID ChunkID `json:"chunk_id"`

	// FileID is the ID of the file this chunk belongs to.
	FileID FileID `json:"file_id"`

	// Index is the index of this chunk within the file.
	Index int `json:"index"`

	// SizeBytes is the size of the chunk data.
	SizeBytes int64 `json:"size_bytes"`

	// Checksum is the SHA256 checksum of the chunk data (Phase 2).
	Checksum string `json:"checksum,omitempty"`
}

// StoreChunkResponse is sent by a node in response to a store chunk request.
type StoreChunkResponse struct {
	// Status is "ok" if successful, "error" otherwise.
	Status string `json:"status"`

	// Message provides details about the result.
	Message string `json:"message,omitempty"`

	// ChunkID is the chunk ID for confirmation.
	ChunkID ChunkID `json:"chunk_id"`
}

// RetrieveChunkRequest is sent by the client to a node to retrieve a chunk.
type RetrieveChunkRequest struct {
	// ChunkID is the ID of the chunk to retrieve.
	ChunkID ChunkID `json:"chunk_id"`
}

// RetrieveChunkResponse is sent by a node in response to a retrieve chunk request.
// The response body contains the chunk data.
type RetrieveChunkResponse struct {
	// Status is "ok" if successful, "not_found" if chunk doesn't exist, "error" otherwise.
	Status string `json:"status"`

	// Message provides details about the result.
	Message string `json:"message,omitempty"`

	// ChunkID is the chunk ID for confirmation.
	ChunkID ChunkID `json:"chunk_id"`

	// SizeBytes is the size of the chunk data.
	SizeBytes int64 `json:"size_bytes"`
}

// ============================================================================
// Error types
// ============================================================================

// ErrorResponse is a standardized error response sent by servers.
type ErrorResponse struct {
	// Status is the error status (e.g., "not_found", "internal_error").
	Status string `json:"status"`

	// Message is the error message.
	Message string `json:"message"`

	// Code is the HTTP status code.
	Code int `json:"code"`
}
