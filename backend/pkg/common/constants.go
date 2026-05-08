package common

import "time"

// ============================================================================
// Configuration Constants - Master Server
// ============================================================================

// DefaultMasterAddr is the default address the master server listens on.
const DefaultMasterAddr = ":8080"

// DefaultMasterHost is the default host (used for service discovery in K8s).
const DefaultMasterHost = "localhost"

// DefaultMasterPort is the default port.
const DefaultMasterPort = 8080

// ============================================================================
// Configuration Constants - Storage Nodes
// ============================================================================

// DefaultNodeAddr is the default address a storage node listens on.
const DefaultNodeAddr = "9001"

// DefaultNodeCapacityBytes is the default storage capacity per node (1GB).
const DefaultNodeCapacityBytes = int64(1024 * 1024 * 1024)

// ============================================================================
// DFS Configuration - Chunking & Replication
// ============================================================================

// DefaultChunkSizeBytes is the default chunk size (1MB).
const DefaultChunkSizeBytes = int64(1024 * 1024)

// DefaultReplicationFactor is the default number of replicas for each chunk.
const DefaultReplicationFactor = 2

// MinReplicationFactor is the minimum allowed replication factor.
const MinReplicationFactor = 1

// MaxReplicationFactor is the maximum allowed replication factor (for Phase 1, reasonable limit).
const MaxReplicationFactor = 5

// ============================================================================
// Heartbeat Configuration
// ============================================================================

// DefaultHeartbeatInterval is how often nodes send heartbeats to the master.
const DefaultHeartbeatInterval = 3 * time.Second

// DefaultHeartbeatTimeoutDuration is how long the master waits before marking a node as dead.
// If no heartbeat is received for this duration, the node is considered unhealthy.
const DefaultHeartbeatTimeoutDuration = 10 * time.Second

// DefaultHeartbeatCheckInterval is how often the master checks node health.
const DefaultHeartbeatCheckInterval = 5 * time.Second

// ============================================================================
// RPC Communication Configuration
// ============================================================================

// DefaultRPCTimeout is the timeout for RPC calls (client → master, master → node).
const DefaultRPCTimeout = 10 * time.Second

// DefaultChunkRetries is the number of times to retry retrieving a chunk from a node.
const DefaultChunkRetries = 3

// DefaultChunkRetryDelay is the delay between chunk retrieval retries.
const DefaultChunkRetryDelay = 1 * time.Second

// ============================================================================
// Node Storage Configuration
// ============================================================================

// DefaultNodeDataDir is the default directory where nodes store chunks.
const DefaultNodeDataDir = "./data"

// ============================================================================
// Master Metadata Configuration
// ============================================================================

// DefaultMetadataDir is the default directory where the master stores metadata (Phase 2+).
const DefaultMetadataDir = "./metadata"

// DefaultMetadataFile is the default filename for persisted metadata.
const DefaultMetadataFile = "metadata.json"

// ============================================================================
// RPC Endpoint Paths
// ============================================================================

// MasterHeartbeatPath is the RPC endpoint where nodes send heartbeats.
const MasterHeartbeatPath = "/rpc/heartbeat"

// MasterUploadMetadataPath is the RPC endpoint where clients request upload metadata.
const MasterUploadMetadataPath = "/rpc/upload_metadata"

// MasterDownloadMetadataPath is the RPC endpoint where clients request download metadata.
const MasterDownloadMetadataPath = "/rpc/download_metadata"

// NodeStoreChunkPath is the RPC endpoint where clients/master send chunks to nodes.
const NodeStoreChunkPath = "/rpc/store_chunk"

// NodeRetrieveChunkPath is the RPC endpoint where clients retrieve chunks from nodes.
const NodeRetrieveChunkPath = "/rpc/retrieve_chunk"

// NodeHealthCheckPath is the RPC endpoint for health checks (Phase 2+).
const NodeHealthCheckPath = "/healthz"

// ============================================================================
// Query Parameters
// ============================================================================

// QueryParamChunkID is the query parameter for chunk ID.
const QueryParamChunkID = "chunk_id"

// QueryParamFilename is the query parameter for filename.
const QueryParamFilename = "filename"

// QueryParamFileSizeBytes is the query parameter for file size.
const QueryParamFileSizeBytes = "file_size_bytes"

// QueryParamChunkSizeBytes is the query parameter for chunk size.
const QueryParamChunkSizeBytes = "chunk_size_bytes"

// QueryParamReplicationFactor is the query parameter for replication factor.
const QueryParamReplicationFactor = "replication_factor"

// ============================================================================
// Error Messages
// ============================================================================

// ErrFileNotFound is returned when a file is not found in the master.
const ErrFileNotFound = "file not found"

// ErrChunkNotFound is returned when a chunk is not found on a node.
const ErrChunkNotFound = "chunk not found"

// ErrInsufficientNodes is returned when there aren't enough healthy nodes for replication.
const ErrInsufficientNodes = "insufficient healthy nodes"

// ErrInvalidChunkSize is returned when chunk size is invalid.
const ErrInvalidChunkSize = "invalid chunk size"

// ErrInvalidReplicationFactor is returned when replication factor is invalid.
const ErrInvalidReplicationFactor = "invalid replication factor"

// ErrStorageQuotaExceeded is returned when a node runs out of storage.
const ErrStorageQuotaExceeded = "storage quota exceeded"

// ============================================================================
// Phase 1 Limitations & Notes
// ============================================================================

// Phase1: No persistent master metadata (all in-memory)
// Phase1: No checksum validation
// Phase1: No re-replication on node failure
// Phase1: No graceful metadata recovery
// Phase1: Master is a single point of failure
// Phase2+: Will add persistence, validation, automatic recovery
