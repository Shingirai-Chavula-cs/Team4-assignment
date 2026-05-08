package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/Shingirai-Chavula-cs/NET-401-Team4/backend/pkg/common"
	"github.com/Shingirai-Chavula-cs/NET-401-Team4/backend/pkg/master"
)

func main() {
	// Parse command-line flags
	addr := flag.String("addr", common.DefaultMasterAddr, "Address to listen on (e.g., :8080)")
	replicationFactor := flag.Int("replicas", common.DefaultReplicationFactor, "Default replication factor")
	chunkSize := flag.Int64("chunk-size", common.DefaultChunkSizeBytes, "Default chunk size in bytes")

	flag.Parse()

	// Validate flags
	if *replicationFactor < common.MinReplicationFactor || *replicationFactor > common.MaxReplicationFactor {
		log.Fatalf("invalid replication factor: must be %d-%d", common.MinReplicationFactor, common.MaxReplicationFactor)
	}

	if *chunkSize <= 0 {
		log.Fatalf("chunk size must be positive")
	}

	// Create and start master server
	fmt.Printf("=========================================\n")
	fmt.Printf("Distributed File System (DFS) - Master\n")
	fmt.Printf("=========================================\n")
	fmt.Printf("Address: %s\n", *addr)
	fmt.Printf("Replication Factor: %d\n", *replicationFactor)
	fmt.Printf("Chunk Size: %d bytes (%d MB)\n", *chunkSize, *chunkSize/(1024*1024))
	fmt.Printf("=========================================\n\n")

	server := master.NewServer(*addr, *replicationFactor, *chunkSize)

	if err := server.Start(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
