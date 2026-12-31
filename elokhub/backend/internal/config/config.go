package config

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"os"
	"strings"
)

type Config struct {
	Port              string
	FrontendOrigin    string
	FrontendDistDir   string
	CommitteePasscode string
	JWTSecret         string
	DBPath            string
	UploadDir         string
	MaterialsDir      string
	PPTDir            string
	Venue3DDir        string
	AudioDir          string
	VideoDir          string
	SharedHostingMode bool
	// TrustedProxies lists reverse-proxy IPs/CIDRs whose X-Forwarded-For header
	// may be believed. Empty means the server is reached directly and the
	// client IP is the TCP remote address.
	TrustedProxies []string
}

func Load() *Config {
	loadDotEnv(".env")

	jwtSecret := getEnv("JWT_SECRET", "")
	if jwtSecret == "" || jwtSecret == "change-this-to-a-random-32-byte-secret-in-production" {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err == nil {
			jwtSecret = hex.EncodeToString(b)
		} else {
			jwtSecret = "elok2027-fallback-local-dev-secret-key-32b"
		}
	}

	return &Config{
		Port:              getEnv("PORT", "8080"),
		FrontendOrigin:    getEnv("FRONTEND_ORIGIN", "http://localhost:5173"),
		FrontendDistDir:   getEnv("FRONTEND_DIST_DIR", "../frontend/dist"),
		CommitteePasscode: getEnv("COMMITTEE_PASSCODE", "ELOK2027"),
		JWTSecret:         jwtSecret,
		DBPath:            getEnv("DB_PATH", "./storage/data/elok2027.db"),
		UploadDir:         getEnv("UPLOAD_DIR", "./storage/uploads/photos"),
		MaterialsDir:      getEnv("MATERIALS_DIR", "./storage/uploads/materials"),
		PPTDir:            getEnv("PPT_DIR", "./storage/uploads/ppt"),
		Venue3DDir:        getEnv("VENUE3D_DIR", "./storage/uploads/venue3d"),
		AudioDir:          getEnv("AUDIO_DIR", "./storage/uploads/audio"),
		VideoDir:          getEnv("VIDEO_DIR", "./storage/uploads/videos"),
		SharedHostingMode: parseBoolEnv("SHARED_HOSTING_MODE"),
		TrustedProxies:    splitList(getEnv("TRUSTED_PROXIES", "")),
	}
}

func parseBoolEnv(key string) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	return v == "true" || v == "1" || v == "yes" || v == "on"
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return fallback
}

func splitList(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if v := strings.TrimSpace(part); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		k := strings.TrimSpace(parts[0])
		v := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
		if _, exists := os.LookupEnv(k); !exists {
			_ = os.Setenv(k, v)
		}
	}
}
