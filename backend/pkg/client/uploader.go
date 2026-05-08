package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/Shingirai-Chavula-cs/NET-401-Team4/backend/pkg/common"
)

// Uploader handles file uploads to the DFS.
type Uploader struct {
	masterAddr string
	client     *http.Client
}

// NewUploader creates a new Uploader.
func NewUploader(masterAddr string) *Uploader {
	return &Uploader{
		masterAddr: masterAddr,
		client: &http.Client{
			Timeout: common.DefaultRPCTimeout,
		},
	}
}

// Upload uploads a file to the DFS.
// It reads the file, requests chunk placement from the master,
// and uploads each chunk to the assigned nodes.
func (u *Uploader) Upload(filePath string) error {
	// Read file
	fileData, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	// Get file info
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("failed to stat file: %w", err)
	}

	fileName := fileInfo.Name()
	fileSizeBytes := fileInfo.Size()

	// Request chunk placement from master
	metaReq := common.UploadMetadataRequest{
		Filename:          fileName,
		FileSizeBytes:     fileSizeBytes,
		ChunkSizeBytes:    common.DefaultChunkSizeBytes,
		ReplicationFactor: common.DefaultReplicationFactor,
	}

	metaResp, err := u.requestUploadMetadata(metaReq)
	if err != nil {
		return fmt.Errorf("failed to get upload metadata from master: %w", err)
	}

	fmt.Printf("Uploading file: %s (%d bytes)\n", fileName, fileSizeBytes)
	fmt.Printf("  File ID: %s\n", metaResp.FileID)
	fmt.Printf("  Chunks: %d x %d bytes\n", metaResp.ChunkCount, metaResp.ChunkSize)

	// Upload each chunk
	for i, placement := range metaResp.Chunks {
		// Extract chunk data
		start := int64(i) * metaResp.ChunkSize
		end := start + metaResp.ChunkSize
		if end > fileSizeBytes {
			end = fileSizeBytes
		}

		chunkData := fileData[start:end]

		fmt.Printf("  Uploading chunk %d/%d (%d bytes) to %d nodes...\n",
			i+1, metaResp.ChunkCount, len(chunkData), len(placement.NodeAddrs))

		// Upload to all replica nodes
		for j, nodeAddr := range placement.NodeAddrs {
			if err := u.uploadChunkToNode(nodeAddr, placement.ChunkID, metaResp.FileID, i, chunkData); err != nil {
				fmt.Printf("    Warning: failed to upload to node %s: %v\n", nodeAddr, err)
				// Continue to next node (replication ensures coverage)
			} else {
				fmt.Printf("    Replica %d/%d: ✓ uploaded\n", j+1, len(placement.NodeAddrs))
			}
		}
	}

	fmt.Printf("Upload complete: %s\n", fileName)
	return nil
}

// requestUploadMetadata requests chunk placement from the master.
func (u *Uploader) requestUploadMetadata(req common.UploadMetadataRequest) (*common.UploadMetadataResponse, error) {
	// Encode request
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to encode request: %w", err)
	}

	// Send request to master
	url := fmt.Sprintf("%s%s", u.masterAddr, common.MasterUploadMetadataPath)
	httpReq, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := u.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("master returned %d: %s", resp.StatusCode, string(body))
	}

	// Decode response
	var metaResp common.UploadMetadataResponse
	if err := json.NewDecoder(resp.Body).Decode(&metaResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &metaResp, nil
}

// uploadChunkToNode uploads a chunk to a specific node.
func (u *Uploader) uploadChunkToNode(nodeAddr string, chunkID common.ChunkID, fileID common.FileID, index int, data []byte) error {
	// Create a multipart-like request:
	// First, send metadata, then the chunk data

	// For simplicity, we'll send a JSON metadata object followed by the binary data
	// We'll use a custom approach: send JSON in a custom header and data in body

	// Ensure nodeAddr has a scheme
	if !strings.HasPrefix(nodeAddr, "http://") && !strings.HasPrefix(nodeAddr, "https://") {
		nodeAddr = "http://" + nodeAddr
	}

	url := fmt.Sprintf("%s%s?%s=%s", nodeAddr, common.NodeStoreChunkPath, common.QueryParamChunkID, chunkID)

	// Create request with chunk data as body
	httpReq, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Send metadata in headers (simple approach for Phase 1)
	httpReq.Header.Set("Content-Type", "application/octet-stream")
	httpReq.Header.Set("X-Chunk-ID", string(chunkID))
	httpReq.Header.Set("X-File-ID", string(fileID))
	httpReq.Header.Set("X-Chunk-Index", fmt.Sprintf("%d", index))
	httpReq.Header.Set("X-Chunk-Size", fmt.Sprintf("%d", len(data)))

	// Create a client with timeout
	client := &http.Client{
		Timeout: common.DefaultRPCTimeout,
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("node returned %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// UploadWithOptions uploads a file with custom options.
type UploadOptions struct {
	ChunkSizeBytes    int64
	ReplicationFactor int
}

// UploadWithOpts uploads a file with custom options.
func (u *Uploader) UploadWithOpts(filePath string, opts UploadOptions) error {
	// Read file
	fileData, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	// Get file info
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("failed to stat file: %w", err)
	}

	fileName := fileInfo.Name()
	fileSizeBytes := fileInfo.Size()

	// Request chunk placement from master
	metaReq := common.UploadMetadataRequest{
		Filename:          fileName,
		FileSizeBytes:     fileSizeBytes,
		ChunkSizeBytes:    opts.ChunkSizeBytes,
		ReplicationFactor: opts.ReplicationFactor,
	}

	metaResp, err := u.requestUploadMetadata(metaReq)
	if err != nil {
		return fmt.Errorf("failed to get upload metadata from master: %w", err)
	}

	fmt.Printf("Uploading file: %s (%d bytes)\n", fileName, fileSizeBytes)
	fmt.Printf("  File ID: %s\n", metaResp.FileID)
	fmt.Printf("  Chunks: %d x %d bytes\n", metaResp.ChunkCount, metaResp.ChunkSize)

	// Upload each chunk
	for i, placement := range metaResp.Chunks {
		// Extract chunk data
		start := int64(i) * metaResp.ChunkSize
		end := start + metaResp.ChunkSize
		if end > fileSizeBytes {
			end = fileSizeBytes
		}

		chunkData := fileData[start:end]

		fmt.Printf("  Uploading chunk %d/%d (%d bytes) to %d nodes...\n",
			i+1, metaResp.ChunkCount, len(chunkData), len(placement.NodeAddrs))

		// Upload to all replica nodes
		successCount := 0
		for j, nodeAddr := range placement.NodeAddrs {
			if err := u.uploadChunkToNode(nodeAddr, placement.ChunkID, metaResp.FileID, i, chunkData); err != nil {
				fmt.Printf("    Replica %d/%d: ✗ failed: %v\n", j+1, len(placement.NodeAddrs), err)
			} else {
				fmt.Printf("    Replica %d/%d: ✓ uploaded\n", j+1, len(placement.NodeAddrs))
				successCount++
			}
		}

		if successCount == 0 {
			return fmt.Errorf("failed to upload chunk %d to any node", i)
		}
	}

	fmt.Printf("Upload complete: %s\n", fileName)
	return nil
}
