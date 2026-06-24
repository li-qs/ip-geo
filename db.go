package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/ip2location/ip2location-go"
)

var httpClient = &http.Client{
	Timeout: 10 * time.Minute,
}

type DBManager struct {
	mu  sync.RWMutex
	db4 *ip2location.DB
	db6 *ip2location.DB
	cfg *Config
}

func NewDBManager(cfg *Config) *DBManager {
	return &DBManager{cfg: cfg}
}

func (m *DBManager) Open() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := m.openDB4(); err != nil {
		log.Printf("WARN: IPv4 database not available: %v", err)
	}
	if err := m.openDB6(); err != nil {
		log.Printf("WARN: IPv6 database not available: %v", err)
	}
	return nil
}

func (m *DBManager) openDB4() error {
	if m.db4 != nil {
		m.db4.Close()
		m.db4 = nil
	}
	db, err := openDBSafe(m.cfg.Download.IPv4Path)
	if err != nil {
		return err
	}
	m.db4 = db
	return nil
}

func (m *DBManager) openDB6() error {
	if m.db6 != nil {
		m.db6.Close()
		m.db6 = nil
	}
	db, err := openDBSafe(m.cfg.Download.IPv6Path)
	if err != nil {
		return err
	}
	m.db6 = db
	return nil
}

func openDBSafe(path string) (*ip2location.DB, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if fi.Size() < 1024*1024 {
		return nil, fmt.Errorf("file too small to be a valid BIN database (%d bytes)", fi.Size())
	}

	var db *ip2location.DB
	func() {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("OpenDB panic: %v", r)
			}
		}()
		db, err = ip2location.OpenDB(path)
	}()
	if err != nil {
		return nil, err
	}
	return db, nil
}

func (m *DBManager) Query(ip string) (ip2location.IP2Locationrecord, error) {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return ip2location.IP2Locationrecord{}, fmt.Errorf("invalid ip address: %s", ip)
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	isV4 := parsed.To4() != nil

	if isV4 && m.db4 != nil {
		return m.db4.Get_all(ip)
	}
	if !isV4 && m.db6 != nil {
		return m.db6.Get_all(ip)
	}
	if isV4 && m.db6 != nil {
		return m.db6.Get_all(ip)
	}
	if !isV4 && m.db4 != nil {
		return m.db4.Get_all(ip)
	}

	return ip2location.IP2Locationrecord{}, fmt.Errorf("no database available for query")
}

func (m *DBManager) Update() error {
	if m.cfg.Download.Token == "" || m.cfg.Download.Token == "YOUR_TOKEN_HERE" {
		log.Println("No valid download token configured, skipping update")
		return nil
	}

	var lastErr error
	if err := m.downloadAndUpdate(m.cfg.Download.IPv4Code, m.cfg.Download.IPv4Path, true); err != nil {
		log.Printf("ERROR: IPv4 update failed: %v", err)
		lastErr = err
	}
	if err := m.downloadAndUpdate(m.cfg.Download.IPv6Code, m.cfg.Download.IPv6Path, false); err != nil {
		log.Printf("ERROR: IPv6 update failed: %v", err)
		lastErr = err
	}
	return lastErr
}

func (m *DBManager) downloadAndUpdate(code, path string, isV4 bool) error {
	url := fmt.Sprintf("https://www.ip2location.com/download/?token=%s&file=%s", m.cfg.Download.Token, code)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", "IPGeo/1.0")

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned status %d", resp.StatusCode)
	}

	zipData, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if len(zipData) < 1024 {
		return fmt.Errorf("downloaded file too small (%d bytes)", len(zipData))
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}

	binPath, err := extractBinFromZip(zipData, path)
	if err != nil {
		return fmt.Errorf("extract zip: %w", err)
	}

	log.Printf("Downloaded and saved: %s (%s)", binPath, formatBytes(int64(len(zipData))))

	m.mu.Lock()
	defer m.mu.Unlock()

	if isV4 {
		return m.openDB4()
	}
	return m.openDB6()
}

func extractBinFromZip(data []byte, destPath string) (string, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("open zip: %w", err)
	}

	for _, f := range reader.File {
		name := strings.ToLower(f.Name)
		if !strings.HasSuffix(name, ".bin") {
			continue
		}
		if strings.Contains(name, "__macosx") {
			continue
		}

		rc, err := f.Open()
		if err != nil {
			return "", fmt.Errorf("open zip entry: %w", err)
		}
		defer rc.Close()

		out, err := os.Create(destPath)
		if err != nil {
			return "", fmt.Errorf("create dest file: %w", err)
		}
		defer out.Close()

		if _, err := io.Copy(out, rc); err != nil {
			os.Remove(destPath)
			return "", fmt.Errorf("extract file: %w", err)
		}

		return destPath, nil
	}

	return "", fmt.Errorf("no .bin file found in zip")
}

func formatBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for n := n / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGT"[exp])
}

func (m *DBManager) StartUpdateScheduler() {
	go func() {
		time.Sleep(10 * time.Second)
		log.Println("Running initial data update check...")
		if err := m.Update(); err != nil {
			log.Printf("Initial update completed with errors: %v", err)
		}

		for {
			now := time.Now()
			next := time.Date(now.Year(), now.Month()+1, 1, 2, 0, 0, 0, now.Location())
			duration := next.Sub(now)
			log.Printf("Next data update at: %s (in %s)", next.Format("2006-01-02 15:04:05"), duration.Round(time.Second))
			time.Sleep(duration)

			log.Println("Running monthly data update...")
			if err := m.Update(); err != nil {
				log.Printf("Monthly update completed with errors: %v", err)
			}
		}
	}()
}

func (m *DBManager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.db4 != nil {
		m.db4.Close()
	}
	if m.db6 != nil {
		m.db6.Close()
	}
}
