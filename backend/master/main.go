package main 

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

type Node struct {
	ID   string
	Addr string
	Last time.Time
}

type Chunk struct {
	ID    string
	Nodes []string
}

type FileMeta struct {
	Name   string
	Chunks []Chunk
}

var (
	nodes    = make(map[string]*Node)
	files    = make(map[string]FileMeta)
	mu       sync.Mutex
	replicas = 2
)

// HEARTBEAT
func heartbeatHandler(w http.ResponseWriter, r *http.Request) {
	var n Node
	json.NewDecoder(r.Body).Decode(&n)

	mu.Lock()
	defer mu.Unlock()

	n.Last = time.Now()
	nodes[n.ID] = &n

	w.Write([]byte("ok"))
}

// UPLOAD (returns chunk placement)
func uploadHandler(w http.ResponseWriter, r *http.Request) {
	filename := r.URL.Query().Get("name")
	chunkCount := 3 // fixed for demo

	mu.Lock()
	defer mu.Unlock()

	var chunks []Chunk
	for i := 0; i < chunkCount; i++ {
		chunkID := fmt.Sprintf("%s-%d", filename, i)
		selected := pickNodes()

		chunks = append(chunks, Chunk{
			ID:    chunkID,
			Nodes: selected,
		})
	}

	files[filename] = FileMeta{Name: filename, Chunks: chunks}

	json.NewEncoder(w).Encode(chunks)
}

// DOWNLOAD (returns chunk locations)
func downloadHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	mu.Lock()
	defer mu.Unlock()

	meta, ok := files[name]
	if !ok {
		http.Error(w, "not found", 404)
		return
	}

	json.NewEncoder(w).Encode(meta.Chunks)
}

// pick random nodes
func pickNodes() []string {
	var list []string
	for _, n := range nodes {
		list = append(list, n.Addr)
	}

	if len(list) == 0 {
		return []string{}
	}

	var res []string
	for i := 0; i < replicas && i < len(list); i++ {
		res = append(res, list[rand.Intn(len(list))])
	}
	return res
}

// failure detection
func monitor() {
	for {
		time.Sleep(5 * time.Second)

		mu.Lock()
		for id, n := range nodes {
			if time.Since(n.Last) > 10*time.Second {
				fmt.Println("Node dead:", id)
				delete(nodes, id)
			}
		}
		mu.Unlock()
	}
}

func main() {
	http.HandleFunc("/heartbeat", heartbeatHandler)
	http.HandleFunc("/upload", uploadHandler)
	http.HandleFunc("/download", downloadHandler)

	go monitor()

	fmt.Println("Master running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
