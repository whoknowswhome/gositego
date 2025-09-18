#!/bin/bash

# TorStart VPS Setup Script for Njalla
# Run as root

set -e

echo "🔧 Setting up TorStart on Njalla VPS..."

# Update system
apt update && apt upgrade -y

# Install required packages
apt install -y nginx postgresql postgresql-contrib tor prosody golang-go git certbot python3-certbot-nginx ufw fail2ban

# Create application user
useradd -m -s /bin/bash torstart
usermod -aG sudo torstart

# Configure PostgreSQL
sudo -u postgres createdb torstart_db
sudo -u postgres psql -c "CREATE USER torstart_user WITH PASSWORD 'your_secure_password';"
sudo -u postgres psql -c "GRANT ALL PRIVILEGES ON DATABASE torstart_db TO torstart_user;"

echo "✅ Database created"

# Configure Tor
cat > /etc/tor/torrc << EOF
# TorStart Configuration
SocksPort 9050
ControlPort 9051
HashedControlPassword 16:872860B76453A77D60CA2BB8C1A7042072093276A3D701AD684053EC4C

# Admin panel hidden service
HiddenServiceDir /var/lib/tor/torstart_admin/
HiddenServicePort 80 127.0.0.1:8081

# XMPP hidden service (optional)
HiddenServiceDir /var/lib/tor/torstart_xmpp/
HiddenServicePort 5222 127.0.0.1:5222
HiddenServicePort 5269 127.0.0.1:5269
EOF

systemctl restart tor
sleep 5

# Get onion addresses
ADMIN_ONION=$(cat /var/lib/tor/torstart_admin/hostname)
echo "🧅 Admin panel onion address: $ADMIN_ONION"

# Configure Prosody XMPP
cat > /etc/prosody/prosody.cfg.lua << EOF
-- TorStart XMPP Configuration
admins = { "admin@torstart.link" }

modules_enabled = {
    "roster"; "saslauth"; "tls"; "dialback"; "disco";
    "carbons"; "pep"; "private"; "blocklist"; "vcard4";
    "vcard_legacy"; "version"; "uptime"; "time"; "ping";
    "register"; "admin_adhoc"; "http";
}

allow_registration = false

ssl = {
    key = "/etc/prosody/certs/torstart.link.key";
    certificate = "/etc/prosody/certs/torstart.link.crt";
}

VirtualHost "torstart.link"
    authentication = "internal_hashed"

-- Bot accounts will be created manually
EOF

# Create XMPP bot accounts
prosodyctl adduser adminbot@torstart.link
prosodyctl adduser updates@torstart.link  
prosodyctl adduser otp@torstart.link

systemctl restart prosody

echo "✅ XMPP server configured"

# Configure Nginx
cat > /etc/nginx/sites-available/torstart << EOF
# Main site (clearnet)
server {
    listen 80;
    server_name torstart.link *.torstart.link;
    return 301 https://\$server_name\$request_uri;
}

server {
    listen 443 ssl http2;
    server_name torstart.link *.torstart.link;
    
    ssl_certificate /etc/letsencrypt/live/torstart.link/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/torstart.link/privkey.pem;
    
    # Security headers
    add_header X-Content-Type-Options nosniff;
    add_header X-Frame-Options DENY;
    add_header X-XSS-Protection "1; mode=block";
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains";
    add_header Referrer-Policy "strict-origin-when-cross-origin";
    
    # Rate limiting
    limit_req_zone \$binary_remote_addr zone=torstart:10m rate=10r/m;
    limit_req zone=torstart burst=20 nodelay;
    
    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
    }
}

# Admin panel (Tor-only)
server {
    listen 8081;
    server_name localhost;
    
    # Only allow local connections (Tor)
    allow 127.0.0.1;
    deny all;
    
    location / {
        proxy_pass http://127.0.0.1:8080/admin;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
    }
}
EOF

ln -sf /etc/nginx/sites-available/torstart /etc/nginx/sites-enabled/
rm -f /etc/nginx/sites-enabled/default
nginx -t && systemctl restart nginx

echo "✅ Nginx configured"

# Configure firewall
ufw default deny incoming
ufw default allow outgoing
ufw allow 22    # SSH
ufw allow 80    # HTTP
ufw allow 443   # HTTPS
ufw allow 5222  # XMPP
ufw allow 5269  # XMPP S2S
ufw --force enable

echo "✅ Firewall configured"

# Setup application directory
mkdir -p /opt/torstart
chown torstart:torstart /opt/torstart

# Create systemd service
cat > /etc/systemd/system/torstart.service << EOF
[Unit]
Description=TorStart Onion Directory
After=network.target postgresql.service

[Service]
Type=simple
User=torstart
Group=torstart
WorkingDirectory=/opt/torstart
ExecStart=/opt/torstart/torstart
Restart=always
RestartSec=5

Environment=GIN_MODE=release
Environment=DB_HOST=localhost
Environment=DB_PORT=5432
Environment=DB_USER=torstart_user
Environment=DB_PASSWORD=your_secure_password
Environment=DB_NAME=torstart_db
Environment=XMPP_DOMAIN=torstart.link
Environment=XMPP_PASSWORD=bot_password

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable torstart

echo "✅ Systemd service created"

echo "🎉 Setup complete!"
echo ""
echo "Next steps:"
echo "1. Get SSL certificate: certbot certonly --nginx -d torstart.link -d *.torstart.link"
echo "2. Deploy application code to /opt/torstart/"
echo "3. Run database migrations"
echo "4. Start service: systemctl start torstart"
echo ""
echo "Admin panel onion: $ADMIN_ONION"
echo "Change default passwords before going live!"
EOF

### scripts/deploy.sh (Deployment Script)
```bash
#!/bin/bash

# TorStart Deployment Script
# Run from your development machine

set -e

SERVER_IP="your.njalla.vps.ip"
SERVER_USER="torstart"

echo "🚀 Deploying TorStart..."

# Build application locally
echo "Building Go application..."
GOOS=linux GOARCH=amd64 go build -o torstart main.go

# Deploy to server
echo "Uploading files..."
scp torstart ${SERVER_USER}@${SERVER_IP}:/opt/torstart/
scp -r templates/ ${SERVER_USER}@${SERVER_IP}:/opt/torstart/
scp -r static/ ${SERVER_USER}@${SERVER_IP}:/opt/torstart/
scp migrations/001_initial.sql ${SERVER_USER}@${SERVER_IP}:/opt/torstart/

# Run migrations
echo "Running database migrations..."
ssh ${SERVER_USER}@${SERVER_IP} "cd /opt/torstart && psql postgresql://torstart_user:your_secure_password@localhost/torstart_db < 001_initial.sql"

# Restart service
echo "Restarting service..."
ssh ${SERVER_USER}@${SERVER_IP} "sudo systemctl restart torstart"

echo "✅ Deployment complete!"
