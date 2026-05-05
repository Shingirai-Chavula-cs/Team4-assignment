package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

var master = "http://localhost:8080"

type Chunk struct {
	ID    string
	Nodes []string
}

func upload(file string) {
	data, _ := os.ReadFile(file)

	// ask master
	resp, _ := http.Get(master + "/upload?name=" + file)
	var chunks []Chunk
	json.NewDecoder(resp.Body).Decode(&chunks)

	size := len(data) / len(chunks)

	for i, c := range chunks {
		start := i * size
		end := start + size
		if i == len(chunks)-1 {
			end = len(data)
		}

		chunkData := data[start:end]

		for _, node := range c.Nodes {
			http.Post(node+"/chunk?id="+c.ID, "application/octet-stream", bytes.NewBuffer(chunkData))
		}
	}

	fmt.Println("Uploaded:", file)
}

func download(file string) {
	resp, _ := http.Get(master + "/download?name=" + file)
	var chunks []Chunk
	json.NewDecoder(resp.Body).Decode(&chunks)

	var result []byte

	for _, c := range chunks {
		if len(c.Nodes) == 0 {
			continue
		}

		res, err := http.Get(c.Nodes[0] + "/get?id=" + c.ID)
		if err != nil {
			continue
		}

		data, _ := io.ReadAll(res.Body)
		result = append(result, data...)
	}

	os.WriteFile("downloaded_"+file, result, 0644)
	fmt.Println("Downloaded:", file)
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage:")
		fmt.Println("upload <file>")
		fmt.Println("download <file>")
		return
	}

	cmd := os.Args[1]
	file := os.Args[2]

	if cmd == "upload" {
		upload(file)
	} else if cmd == "download" {
		download(file)
	}
}
