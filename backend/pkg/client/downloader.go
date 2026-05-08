package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Shingirai-Chavula-cs/NET-401-Team4/backend/pkg/common"
)

// Downloader handles file downloads from the DFS.
type Downloader struct {
	masterAddr string
	client     *http.Client
}

// NewDownloader creates a new Downloader.
func NewDownloader(masterAddr string) *Downloader {
	return &Downloader{
		masterAddr: masterAddr,
		client: &http.Client{
			Timeout: common.DefaultRPCTimeout,
		},
	}
}

// Download downloads a file from the DFS.
// It retrieves chunk locations from the master,
// downloads each chunk from an available node,
// and reconstructs the file locally.
func (d *Downloader) Download(filename string) error {
	// Request chunk locations from master
	metaReq := common.DownloadMetadataRequest{
		Filename: filename,
	}

	metaResp, err := d.requestDownloadMetadata(metaReq)
	if err != nil {
		return fmt.Errorf("failed to get download metadata from master: %w", err)
	}

	fmt.Printf("Downloading file: %s (%d bytes)\n", metaResp.Filename, metaResp.FileSizeBytes)
	fmt.Printf("  File ID: %s\n", metaResp.FileID)
	fmt.Printf("  Chunks: %d x %d bytes\n", metaResp.ChunkCount, metaResp.ChunkSize)

	// Download each chunk
	var fileData []byte

	for i, location := range metaResp.Chunks {
		fmt.Printf("  Downloading chunk %d/%d from %d replicas...\n",
			i+1, metaResp.ChunkCount, len(location.NodeAddrs))

		// Try each replica until one succeeds
		var chunkData []byte
		var lastErr error
		var success bool

		for j, nodeAddr := range location.NodeAddrs {
			chunkData, err = d.downloadChunkFromNode(nodeAddr, location.ChunkID)
			if err != nil {
				fmt.Printf("    Replica %d/%d: ✗ failed: %v\n", j+1, len(location.NodeAddrs), err)
				lastErr = err
				continue
			}

			// Verify size
			if int64(len(chunkData)) != location.SizeBytes {
				fmt.Printf("    Replica %d/%d: ✗ size mismatch (expected %d, got %d)\n",
					j+1, len(location.NodeAddrs), location.SizeBytes, len(chunkData))
				lastErr = fmt.Errorf("size mismatch")
				continue
			}

			fmt.Printf("    Replica %d/%d: ✓ downloaded\n", j+1, len(location.NodeAddrs))
			fileData = append(fileData, chunkData...)
			success = true
			break
		}

		// If all replicas failed, return error
		if !success {
			return fmt.Errorf("failed to download chunk %d from any replica: %w", i, lastErr)
		}
	}

	// Write reconstructed file to disk
	outputPath := fmt.Sprintf("downloaded_%s", metaResp.Filename)
	if err := os.WriteFile(outputPath, fileData, 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	// Verify file size
	if int64(len(fileData)) != metaResp.FileSizeBytes {
		return fmt.Errorf("size mismatch: expected %d, got %d", metaResp.FileSizeBytes, len(fileData))
	}

	fmt.Printf("Download complete: %s (saved to %s)\n", metaResp.Filename, outputPath)
	return nil
}

// requestDownloadMetadata requests chunk locations from the master.
func (d *Downloader) requestDownloadMetadata(req common.DownloadMetadataRequest) (*common.DownloadMetadataResponse, error) {
	// Encode request
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to encode request: %w", err)
	}

	// Send request to master
	url := fmt.Sprintf("%s%s", d.masterAddr, common.MasterDownloadMetadataPath)
	httpReq, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := d.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("master returned %d: %s", resp.StatusCode, string(body))
	}

	// Decode response
	var metaResp common.DownloadMetadataResponse
	if err := json.NewDecoder(resp.Body).Decode(&metaResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &metaResp, nil
}

// downloadChunkFromNode downloads a chunk from a specific node.
func (d *Downloader) downloadChunkFromNode(nodeAddr string, chunkID common.ChunkID) ([]byte, error) {
	// Ensure nodeAddr has a scheme
	if !strings.HasPrefix(nodeAddr, "http://") && !strings.HasPrefix(nodeAddr, "https://") {
		nodeAddr = "http://" + nodeAddr
	}

	url := fmt.Sprintf("%s%s?%s=%s", nodeAddr, common.NodeRetrieveChunkPath, common.QueryParamChunkID, chunkID)

	client := &http.Client{
		Timeout: common.DefaultRPCTimeout,
	}

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("node returned %d", resp.StatusCode)
	}

	// Read chunk data from response
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return data, nil
}

// DownloadWithRetry downloads a file with custom retry configuration.
type DownloadOptions struct {
	MaxRetries int
	RetryDelay time.Duration
	OutputPath string
}

// DownloadWithOpts downloads a file with custom options.
func (d *Downloader) DownloadWithOpts(filename string, opts DownloadOptions) error {
	if opts.MaxRetries <= 0 {
		opts.MaxRetries = 3
	}
	if opts.RetryDelay <= 0 {
		opts.RetryDelay = 1 * time.Second
	}
	if opts.OutputPath == "" {
		opts.OutputPath = fmt.Sprintf("downloaded_%s", filename)
	}

	// Request chunk locations from master
	metaReq := common.DownloadMetadataRequest{
		Filename: filename,
	}

	metaResp, err := d.requestDownloadMetadata(metaReq)
	if err != nil {
		return fmt.Errorf("failed to get download metadata from master: %w", err)
	}

	fmt.Printf("Downloading file: %s (%d bytes)\n", metaResp.Filename, metaResp.FileSizeBytes)
	fmt.Printf("  File ID: %s\n", metaResp.FileID)
	fmt.Printf("  Chunks: %d x %d bytes\n", metaResp.ChunkCount, metaResp.ChunkSize)

	// Download each chunk
	var fileData []byte

	for i, location := range metaResp.Chunks {
		fmt.Printf("  Downloading chunk %d/%d from %d replicas...\n",
			i+1, metaResp.ChunkCount, len(location.NodeAddrs))

		// Try each replica with retries
		var chunkData []byte
		var lastErr error
		var success bool

		for j, nodeAddr := range location.NodeAddrs {
			chunkData = nil // Reset for each replica
			for attempt := 0; attempt < opts.MaxRetries; attempt++ {
				chunkData, err = d.downloadChunkFromNode(nodeAddr, location.ChunkID)
				if err != nil {
					lastErr = err
					if attempt < opts.MaxRetries-1 {
						time.Sleep(opts.RetryDelay)
					}
					continue
				}

				// Verify size
				if int64(len(chunkData)) != location.SizeBytes {
					fmt.Printf("    Replica %d/%d (attempt %d): ✗ size mismatch\n",
						j+1, len(location.NodeAddrs), attempt+1)
					lastErr = fmt.Errorf("size mismatch")
					if attempt < opts.MaxRetries-1 {
						time.Sleep(opts.RetryDelay)
					}
					continue
				}

				fmt.Printf("    Replica %d/%d (attempt %d): ✓ downloaded\n",
					j+1, len(location.NodeAddrs), attempt+1)
				fileData = append(fileData, chunkData...)
				success = true
				break
			}

			if success {
				break
			}
		}

		// If all replicas failed, return error
		if !success {
			return fmt.Errorf("failed to download chunk %d from any replica: %w", i, lastErr)
		}
	}

	// Write reconstructed file to disk
	if err := os.WriteFile(opts.OutputPath, fileData, 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	// Verify file size
	if int64(len(fileData)) != metaResp.FileSizeBytes {
		return fmt.Errorf("size mismatch: expected %d, got %d", metaResp.FileSizeBytes, len(fileData))
	}

	fmt.Printf("Download complete: %s (saved to %s)\n", metaResp.Filename, opts.OutputPath)
	return nil
}
