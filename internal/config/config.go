package config

import "os"

type Config struct {
	Port      string
	DBPath    string
	JWTSecret string
}

func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "aduanfp.db"
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "aduanfp-super-secret-key-2026"
	}
	return Config{
		Port:      port,
		DBPath:    dbPath,
		JWTSecret: secret,
	}
}
