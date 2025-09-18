package models

import "time"

type Site struct {
    ID          int       `json:"id" db:"id"`
    Name        string    `json:"name" db:"name"`
    Subdomain   string    `json:"subdomain" db:"subdomain"`
    Description string    `json:"description" db:"description"`
    AdminPGPKey string    `json:"admin_pgp_key" db:"admin_pgp_key"`
    AdminXMPP   string    `json:"admin_xmpp" db:"admin_xmpp"`
    Category    string    `json:"category" db:"category"`
    CreatedAt   time.Time `json:"created_at" db:"created_at"`
    UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
    IsActive    bool      `json:"is_active" db:"is_active"`
}

type OnionURL struct {
    ID                    int       `json:"id" db:"id"`
    SiteID               int       `json:"site_id" db:"site_id"`
    URL                  string    `json:"url" db:"url"`
    Description          string    `json:"description" db:"description"`
    IsVerified           bool      `json:"is_verified" db:"is_verified"`
    VerificationMessage  string    `json:"verification_message" db:"verification_message"`
    VerificationSignature string   `json:"verification_signature" db:"verification_signature"`
    CreatedAt            time.Time `json:"created_at" db:"created_at"`
    UpdatedAt            time.Time `json:"updated_at" db:"updated_at"`
}

type News struct {
    ID         int       `json:"id" db:"id"`
    SiteID     int       `json:"site_id" db:"site_id"`
    Title      string    `json:"title" db:"title"`
    Content    string    `json:"content" db:"content"`
    AuthorType string    `json:"author_type" db:"author_type"`
    CreatedAt  time.Time `json:"created_at" db:"created_at"`
    IsPublished bool     `json:"is_published" db:"is_published"`
}

type Subscriber struct {
    ID               int       `json:"id" db:"id"`
    SiteID          int       `json:"site_id" db:"site_id"`
    XMPPAddress     string    `json:"xmpp_address" db:"xmpp_address"`
    VerificationCode string    `json:"verification_code" db:"verification_code"`
    IsVerified      bool      `json:"is_verified" db:"is_verified"`
    SubscribedAt    time.Time `json:"subscribed_at" db:"subscribed_at"`
}
