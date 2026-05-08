package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// splitFileIntoThreeFiles splits a file into 3 chunk files.
func splitFileIntoThreeFiles(filename string) error {
	// Open the original file
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// Read file contents
	data, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	fileSize := len(data)
	chunkSize := fileSize / 3
	remainder := fileSize % 3

	// Get filename without extension
	ext := filepath.Ext(filename)
	baseName := strings.TrimSuffix(filename, ext)

	start := 0

	for i := 0; i < 3; i++ {
		end := start + chunkSize

		// Add leftover bytes to the last chunk
		if i == 2 {
			end += remainder
		}

		chunkData := data[start:end]

		// Create chunk filename
		chunkFileName := fmt.Sprintf("%s_chunk%d%s", baseName, i+1, ext)

		// Write chunk to file
		err := os.WriteFile(chunkFileName, chunkData, 0644)
		if err != nil {
			return err
		}

		fmt.Printf("Created: %s\n", chunkFileName)

		start = end
	}

	return nil
}

func main() {
	err := splitFileIntoThreeFiles("example.txt")
	if err != nil {
		fmt.Println("Error:", err)
	}
}
