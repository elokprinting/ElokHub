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
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return fallback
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
