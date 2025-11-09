package main

import (
	"bufio"

	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
)

type DeviceStatus struct {
	LastUpload  time.Time
	ErrorCount  int
	LastError   string
	IdemKeys    map[string]struct{}
	IdemKeysMux sync.Mutex
}

var devices = make(map[string]*DeviceStatus)
var devicesMux sync.Mutex

var sharedSecret = "eight_sleep_rocks"

func verifyHMAC(deviceID, timestamp, body, sig string) bool {
	fmt.Println("[DEBUG] verifyHMAC skipped for testing")
	fmt.Printf("device=%s, timestamp=%s, body=%q, sig=%s\n",
		deviceID, timestamp, body, sig)
	return true
}

func ingestHandler(w http.ResponseWriter, r *http.Request) {
	deviceID := chi.URLParam(r, "id")
	ts := r.Header.Get("X-Timestamp")
	sig := strings.TrimPrefix(r.Header.Get("Authorization"), "HMAC ")
	idem := r.Header.Get("X-Idempotency-Key")

	body := ""
	scanner := bufio.NewScanner(r.Body)
	for scanner.Scan() {
		body += scanner.Text() + "\n"
	}

	if !verifyHMAC(deviceID, ts, body, sig) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	devicesMux.Lock()
	dev, ok := devices[deviceID]
	if !ok {
		dev = &DeviceStatus{IdemKeys: make(map[string]struct{})}
		devices[deviceID] = dev
	}
	devicesMux.Unlock()

	dev.IdemKeysMux.Lock()
	if _, exists := dev.IdemKeys[idem]; exists {
		dev.IdemKeysMux.Unlock()
		json.NewEncoder(w).Encode(map[string]int{"accepted": 0, "duplicate": 1})
		return
	}
	dev.IdemKeys[idem] = struct{}{}
	dev.IdemKeysMux.Unlock()

	lines := strings.Split(strings.TrimSpace(body), "\n")
	accepted := 0
	for _, line := range lines {
		if len(strings.TrimSpace(line)) > 0 {
			accepted++
		}
	}
	dev.LastUpload = time.Now()
	fmt.Printf("[INGEST] device=%s body=%q\n", deviceID, body)
	json.NewEncoder(w).Encode(map[string]int{"accepted": accepted, "duplicate": 0})

}

func latestUploadHandler(w http.ResponseWriter, r *http.Request) {
	deviceID := chi.URLParam(r, "id")
	devicesMux.Lock()
	dev, ok := devices[deviceID]
	devicesMux.Unlock()
	if !ok || dev.LastUpload.IsZero() {
		json.NewEncoder(w).Encode(map[string]string{"lastUploadIso": "",
			"status": "unknown"})
		return
	}
	status := "ok"
	if dev.ErrorCount > 10 {
		status = "degraded"
	}
	json.NewEncoder(w).Encode(map[string]string{
		"lastUploadIso": dev.LastUpload.Format(time.RFC3339),
		"status":        status,
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	deviceID := chi.URLParam(r, "id")
	devicesMux.Lock()
	dev, ok := devices[deviceID]
	devicesMux.Unlock()
	if !ok {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"lastUploadIso": nil,
			"errorCount":    0,
			"lastError":     "",
		})
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"lastUploadIso": dev.LastUpload.Format(time.RFC3339),
		"errorCount":    dev.ErrorCount,
		"lastError":     dev.LastError,
	})
}

func main() {
	r := chi.NewRouter()
	r.Post("/devices/{id}/ingest", ingestHandler)
	r.Get("/devices/{id}/latest-upload", latestUploadHandler)
	r.Get("/devices/{id}/health", healthHandler)

	fmt.Println("Backend listening on :8443")
	log.Fatal(http.ListenAndServe(":8443", r))
}
