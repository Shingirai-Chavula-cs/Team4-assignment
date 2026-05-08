package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/Shingirai-Chavula-cs/NET-401-Team4/backend/pkg/client"
)

func main() {
	// Parse global flags
	masterAddr := flag.String("master", "http://localhost:8080", "Master server address")
	flag.Parse()

	args := flag.Args()

	if len(args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := args[0]
	target := args[1]

	fmt.Printf("=========================================\n")
	fmt.Printf("Distributed File System (DFS) - Client\n")
	fmt.Printf("=========================================\n")
	fmt.Printf("Master: %s\n", *masterAddr)
	fmt.Printf("Command: %s\n", command)
	fmt.Printf("Target: %s\n", target)
	fmt.Printf("=========================================\n\n")

	switch command {
	case "upload":
		if err := handleUpload(*masterAddr, target); err != nil {
			log.Fatalf("upload failed: %v", err)
		}

	case "download":
		if err := handleDownload(*masterAddr, target); err != nil {
			log.Fatalf("download failed: %v", err)
		}

	default:
		log.Fatalf("unknown command: %s", command)
	}
}

func handleUpload(masterAddr string, filePath string) error {
	// Check if file exists
	if _, err := os.Stat(filePath); err != nil {
		return fmt.Errorf("file not found: %s", filePath)
	}

	uploader := client.NewUploader(masterAddr)
	return uploader.Upload(filePath)
}

func handleDownload(masterAddr string, filename string) error {
	downloader := client.NewDownloader(masterAddr)
	return downloader.Download(filename)
}

func printUsage() {
	fmt.Printf(`
Distributed File System (DFS) Client

Usage:
  go run . [flags] <command> <target>

Commands:
  upload <filepath>   Upload a file to the DFS
  download <filename> Download a file from the DFS

Flags:
  -master string    Master server address (default "http://localhost:8080")

Examples:
  go run . -master http://master:8080 upload example.txt
  go run . -master http://master:8080 download example.txt
`)
}
