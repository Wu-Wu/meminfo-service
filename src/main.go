package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// defaultPort is the port the service listens on unless PORT is set.
const defaultPort = "1027"

type MemInfo struct {
	Total int `json:"total"`
	Avail int `json:"avail"`
	Used  int `json:"used"`
}

func main() {
	port, err := resolvePort(os.Getenv("PORT"))
	if err != nil {
		log.Fatalf("PORT: %s", err)
	}

	log.Printf("starting the meminfo service on :%s", port) //nolint:gosec // G706: resolvePort canonicalizes the port to a plain number (1-65535), no log injection surface
	defer log.Printf("stopping the meminfo service")

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	router := http.NewServeMux()
	router.HandleFunc("GET /meminfo", meminfoHandler)

	srv := &http.Server{
		Addr:              net.JoinHostPort("", port),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		// with IdleTimeout unset, idle keep-alive connections are never
		// closed (measured with the pinned toolchain), so clients that
		// silently disappear leave them dangling; 90s stays comfortably
		// above typical polling intervals
		IdleTimeout: 90 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen error: %s", err)
		}
	}()

	<-done

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server shutdown failed: %s", err)
	}
}

func meminfoHandler(w http.ResponseWriter, r *http.Request) {
	f, err := os.Open("/node-meminfo")
	if err != nil {
		log.Printf("open /node-meminfo: %s", err)
		http.Error(w, "cannot read meminfo", http.StatusServiceUnavailable)
		return
	}
	defer func() {
		// read-only file: the close error carries nothing actionable
		_ = f.Close()
	}()

	mi, err := parseMeminfo(f)
	if err != nil {
		log.Printf("parse /node-meminfo: %s", err)
		http.Error(w, "cannot parse meminfo", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(mi); err != nil {
		log.Printf("write meminfo response: %s", err)
	}
}

// parseMeminfo reads a /proc/meminfo-formatted stream and returns the total,
// available and used memory in bytes. Both MemTotal and MemAvailable are
// required for a valid result.
func parseMeminfo(r io.Reader) (*MemInfo, error) {
	mi := &MemInfo{}
	var foundTotal, foundAvail bool

	s := bufio.NewScanner(r)
	for s.Scan() {
		if rest, ok := strings.CutPrefix(s.Text(), "MemTotal:"); ok {
			total, err := parseKiB(rest)
			if err != nil {
				return nil, fmt.Errorf("MemTotal: %w", err)
			}
			mi.Total = total
			foundTotal = true
		} else if rest, ok := strings.CutPrefix(s.Text(), "MemAvailable:"); ok {
			avail, err := parseKiB(rest)
			if err != nil {
				return nil, fmt.Errorf("MemAvailable: %w", err)
			}
			mi.Avail = avail
			foundAvail = true
		}
	}
	if err := s.Err(); err != nil {
		return nil, err
	}

	if !foundTotal {
		return nil, errors.New("MemTotal not found")
	}
	if !foundAvail {
		return nil, errors.New("MemAvailable not found")
	}
	mi.Used = mi.Total - mi.Avail

	return mi, nil
}

// meminfoKiBMax bounds a parsed kB value so the byte result stays inside int;
// real kernel values are many orders of magnitude below it.
const meminfoKiBMax = math.MaxInt64 / 1024

// parseKiB converts a " <n> kB" value as found in /proc/meminfo to bytes.
func parseKiB(value string) (int, error) {
	fields := strings.Fields(value)
	if len(fields) != 2 || fields[1] != "kB" {
		return 0, fmt.Errorf("unexpected value %q", value)
	}
	n, err := strconv.ParseUint(fields[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number %q", fields[0])
	}
	if n > meminfoKiBMax {
		return 0, fmt.Errorf("value %q out of range", fields[0])
	}
	//nolint:gosec // G115: n is bounded above, so n*1024 fits int64, and every Talos target platform is LP64 (int is 64-bit)
	return int(n * 1024), nil
}

// resolvePort normalizes the PORT environment variable, falling back to the
// default port when unset; the result is canonicalized, so e.g. "+080" binds
// port 80, not some literal variant of the input.
func resolvePort(raw string) (string, error) {
	if raw == "" {
		return defaultPort, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > 65535 {
		return "", fmt.Errorf("invalid value %q, want 1-65535", raw)
	}
	return strconv.Itoa(n), nil
}
