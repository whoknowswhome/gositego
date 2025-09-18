package config

import (
    "database/sql"
    "fmt"
    "log"
    "os"
    
    _ "github.com/lib/pq"
)

type Config struct {
    DBHost     string
    DBPort     string
    DBUser     string
    DBPassword string
    DBName     string
    XMPPDomain string
    XMPPPassword string
    AdminPGPKey string
}

func Load() *Config {
    return &Config{
        DBHost:       getEnv("DB_HOST", "localhost"),
        DBPort:       getEnv("DB_PORT", "5432"),
        DBUser:       getEnv("DB_USER", "torstart_user"),
        DBPassword:   getEnv("DB_PASSWORD", "your_password"),
        DBName:       getEnv("DB_NAME", "torstart_db"),
        XMPPDomain:   getEnv("XMPP_DOMAIN", "torstart.link"),
        XMPPPassword: getEnv("XMPP_PASSWORD", "bot_password"),
        AdminPGPKey:  getEnv("ADMIN_PGP_KEY", ""),
    }
}

func InitDB(cfg *Config) *sql.DB {
    dbinfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)
    
    db, err := sql.Open("postgres", dbinfo)
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    
    if err = db.Ping(); err != nil {
        log.Fatal("Database ping failed:", err)
    }
    
    log.Println("Database connected successfully")
    return db
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}
