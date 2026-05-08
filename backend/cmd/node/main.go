package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"

	"github.com/Shingirai-Chavula-cs/NET-401-Team4/backend/pkg/common"
	"github.com/Shingirai-Chavula-cs/NET-401-Team4/backend/pkg/node"
)

func main() {
	// Parse command-line flags
	nodeID := flag.String("id", "", "Node ID (required, e.g., node-1)")
	listenAddr := flag.String("listen", common.DefaultNodeAddr, "Address to listen on (e.g., :9001)")
	masterAddr := flag.String("master", "http://localhost:8080", "Master server address")
	dataDir := flag.String("data-dir", common.DefaultNodeDataDir, "Directory for chunk storage")
	capacity := flag.Int64("capacity", common.DefaultNodeCapacityBytes, "Storage capacity in bytes")

	flag.Parse()

	// Validate flags
	if *nodeID == "" {
		// Generate a random node ID if not provided
		*nodeID = fmt.Sprintf("node-%d", rand.Intn(100000))
	}

	if *capacity <= 0 {
		log.Fatalf("capacity must be positive")
	}

	// Create and start node server
	fmt.Printf("=========================================\n")
	fmt.Printf("Distributed File System (DFS) - Node\n")
	fmt.Printf("=========================================\n")
	fmt.Printf("Node ID: %s\n", *nodeID)
	fmt.Printf("Listen Address: %s\n", *listenAddr)
	fmt.Printf("Master Address: %s\n", *masterAddr)
	fmt.Printf("Data Directory: %s\n", *dataDir)
	fmt.Printf("Capacity: %d bytes (%d MB)\n", *capacity, *capacity/(1024*1024))
	fmt.Printf("=========================================\n\n")

	// Create and start node server
	server, err := node.NewServer(
		common.NodeID(*nodeID),
		*listenAddr,
		*masterAddr,
		*dataDir,
		*capacity,
	)

	if err != nil {
		log.Fatalf("failed to create node server: %v", err)
	}

	if err := server.Start(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
