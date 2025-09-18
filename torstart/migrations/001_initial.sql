-- migrations/001_initial.sql

CREATE DATABASE torstart_db;

-- Sites table
CREATE TABLE sites (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    subdomain VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    admin_pgp_key TEXT NOT NULL,
    admin_xmpp VARCHAR(200),
    category VARCHAR(50) DEFAULT 'general',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    is_active BOOLEAN DEFAULT true
);

-- Onion URLs table
CREATE TABLE onion_urls (
    id SERIAL PRIMARY KEY,
    site_id INTEGER REFERENCES sites(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    description TEXT,
    is_verified BOOLEAN DEFAULT false,
    verification_message TEXT,
    verification_signature TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- News table
CREATE TABLE news (
    id SERIAL PRIMARY KEY,
    site_id INTEGER REFERENCES sites(id) ON DELETE CASCADE,
    title VARCHAR(200) NOT NULL,
    content TEXT NOT NULL,
    author_type VARCHAR(20) DEFAULT 'site_owner',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    is_published BOOLEAN DEFAULT true
);

-- Subscribers table
CREATE TABLE subscribers (
    id SERIAL PRIMARY KEY,
    site_id INTEGER REFERENCES sites(id) ON DELETE CASCADE,
    xmpp_address VARCHAR(200) NOT NULL,
    verification_code VARCHAR(6),
    is_verified BOOLEAN DEFAULT false,
    subscribed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(site_id, xmpp_address)
);

-- Admin sessions for XMPP (1 hour timeout)
CREATE TABLE admin_sessions (
    id SERIAL PRIMARY KEY,
    site_id INTEGER REFERENCES sites(id) ON DELETE CASCADE,
    xmpp_address VARCHAR(200) NOT NULL,
    session_token VARCHAR(32) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Categories (simple)
INSERT INTO sites (name, subdomain, description, admin_pgp_key, category) VALUES
('Dread', 'dread', 'Reddit-style forum', 'PLACEHOLDER_PGP', 'forum'),
('DarkZone', 'darkzone', 'Marketplace', 'PLACEHOLDER_PGP', 'marketplace'),
('ImageGirl', 'imagegirl', 'Image hosting', 'PLACEHOLDER_PGP', 'service');
