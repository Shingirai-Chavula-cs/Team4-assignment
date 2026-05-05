package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

var (
	nodeID = fmt.Sprintf("node-%d", time.Now().UnixNano())
	addr   = "http://localhost:9001"
	master = "http://localhost:8080"
)

func storeChunk(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	data, _ := io.ReadAll(r.Body)
	os.WriteFile("./data/"+id, data, 0644)

	w.Write([]byte("stored"))
}

func getChunk(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	data, err := os.ReadFile("./data/" + id)
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}

	w.Write(data)
}

func heartbeat() {
	for {
		body := bytes.NewBuffer([]byte(fmt.Sprintf(`{"ID":"%s","Addr":"%s"}`, nodeID, addr)))
		http.Post(master+"/heartbeat", "application/json", body)

		time.Sleep(3 * time.Second)
	}
}

func main() {
	os.MkdirAll("./data", 0755)

	http.HandleFunc("/chunk", storeChunk)
	http.HandleFunc("/get", getChunk)

	go heartbeat()

	fmt.Println("Node running on :9001")
	log.Fatal(http.ListenAndServe(":9001", nil))
}
