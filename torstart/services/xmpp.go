package services

import (
    "context"
    "database/sql"
    "fmt"
    "log"
    "math/rand"
    "strconv"
    "strings"
    "time"
    "torstart/config"
    "torstart/models"
    
    "mellium.im/xmpp"
    "mellium.im/xmpp/jid"
    "mellium.im/xmpp/stanza"
)

type XMPPService struct {
    cfg *config.Config
    db  *sql.DB
    sessions map[string]*AdminSession // Active admin sessions
}

type AdminSession struct {
    SiteID    int
    XMPPJID   string
    ExpiresAt time.Time
    Token     string
}

func NewXMPPService(cfg *config.Config, db *sql.DB) *XMPPService {
    return &XMPPService{
        cfg: cfg,
        db:  db,
        sessions: make(map[string]*AdminSession),
    }
}

func (xs *XMPPService) Start() {
    // Start admin bot (adminbot@torstart.link)
    go xs.startAdminBot()
    
    // Start updates bot (updates@torstart.link)  
    go xs.startUpdatesBot()
    
    // Start OTP bot (otp@torstart.link)
    go xs.startOTPBot()
    
    log.Println("XMPP bots started")
}

func (xs *XMPPService) startAdminBot() {
    botJID, _ := jid.Parse("adminbot@" + xs.cfg.XMPPDomain)
    
    session, err := xmpp.DialClientSession(
        context.Background(),
        botJID,
        xmpp.StartTLS(true),
        xmpp.SASL("", xs.cfg.XMPPPassword),
    )
    if err != nil {
        log.Printf("Admin bot connection failed: %v", err)
        return
    }
    defer session.Close()
    
    log.Println("Admin bot connected")
    
    // Handle incoming messages
    for {
        start, err := session.Receive()
        if err != nil {
            log.Printf("Admin bot receive error: %v", err)
            continue
        }
        
        if msg := start.Start; msg.Name.Local == "message" {
            var message stanza.Message
            if err := session.DecodeElement(&message, &start); err != nil {
                continue
            }
            
            response := xs.handleAdminCommand(message.From.String(), message.Body)
            xs.sendMessage(session, message.From, response)
        }
    }
}

func (xs *XMPPService) handleAdminCommand(from, body string) string {
    parts := strings.Fields(strings.TrimSpace(body))
    if len(parts) == 0 {
        return "Available commands: /start, /choose <number>, /publishnews <title> | <content>, /addurl <url> <description>"
    }
    
    command := parts[0]
    
    switch command {
    case "/start":
        return xs.listSitesForAdmin(from)
        
    case "/choose":
        if len(parts) < 2 {
            return "Usage: /choose <site_number>"
        }
        siteNum, _ := strconv.Atoi(parts[1])
        return xs.chooseSite(from, siteNum)
        
    case "/publishnews":
        if len(parts) < 3 {
            return "Usage: /publishnews <title> | <content>"
        }
        content := strings.Join(parts[1:], " ")
        return xs.publishNews(from, content)
        
    case "/addurl":
        if len(parts) < 3 {
            return "Usage: /addurl <onion_url> <description>"
        }
        return xs.addURL(from, parts[1], strings.Join(parts[2:], " "))
        
    default:
        return "Unknown command. Use /start to see available commands."
    }
}

func (xs *XMPPService) listSitesForAdmin(from string) string {
    rows, err := xs.db.Query("SELECT id, name FROM sites WHERE is_active = true ORDER BY name")
    if err != nil {
        return "Database error"
    }
    defer rows.Close()
    
    var sites []string
    sites = append(sites, "Available sites:")
    
    i := 1
    for rows.Next() {
        var id int
        var name string
        rows.Scan(&id, &name)
        sites = append(sites, fmt.Sprintf("%d) %s", i, name))
        i++
    }
    
    sites = append(sites, "\nUse /choose <number> to select a site")
    return strings.Join(sites, "\n")
}

func (xs *XMPPService) chooseSite(from string, siteNum int) string {
    // Get site by number
    rows, err := xs.db.Query("SELECT id, name, admin_xmpp, admin_pgp_key FROM sites WHERE is_active = true ORDER BY name LIMIT 1 OFFSET $1", siteNum-1)
    if err != nil {
        return "Database error"
    }
    defer rows.Close()
    
    if !rows.Next() {
        return "Invalid site number"
    }
    
    var siteID int
    var name, adminXMPP, adminPGPKey string
    rows.Scan(&siteID, &name, &adminXMPP, &adminPGPKey)
    
    // Check if this user is authorized for this site
    if adminXMPP != from {
        return "You are not authorized to manage this site. PGP verification required."
    }
    
    // Create admin session (1 hour timeout)
    token := xs.generateToken()
    session := &AdminSession{
        SiteID:    siteID,
        XMPPJID:   from,
        ExpiresAt: time.Now().Add(1 * time.Hour),
        Token:     token,
    }
    
    xs.sessions[from] = session
    
    // Store in database
    _, err = xs.db.Exec(
        "INSERT INTO admin_sessions (site_id, xmpp_address, session_token, expires_at) VALUES ($1, $2, $3, $4)",
        siteID, from, token, session.ExpiresAt,
    )
    
    return fmt.Sprintf("Site '%s' selected. Session valid for 1 hour.\nAvailable commands:\n/publishnews <title> | <content>\n/addurl <onion_url> <description>", name)
}

func (xs *XMPPService) publishNews(from, content string) string {
    session, exists := xs.sessions[from]
    if !exists || time.Now().After(session.ExpiresAt) {
        return "Session expired. Use /start and /choose to select a site first."
    }
    
    parts := strings.Split(content, " | ")
    if len(parts) < 2 {
        return "Usage: /publishnews <title> | <content>"
    }
    
    title := parts[0]
    newsContent := parts[1]
    
    // Insert news
    _, err := xs.db.Exec(
        "INSERT INTO news (site_id, title, content, author_type) VALUES ($1, $2, $3, 'site_owner')",
        session.SiteID, title, newsContent,
    )
    
    if err != nil {
        return "Failed to publish news"
    }
    
    // Notify subscribers
    xs.notifySubscribers(session.SiteID, fmt.Sprintf("News: %s", title))
    
    return fmt.Sprintf("News published successfully: '%s'", title)
}

func (xs *XMPPService) addURL(from, url, description string) string {
    session, exists := xs.sessions[from]
    if !exists || time.Now().After(session.ExpiresAt) {
        return "Session expired. Use /start and /choose to select a site first."
    }
    
    // Validate onion URL
    if !strings.HasSuffix(url, ".onion") {
        return "Invalid onion URL. Must end with .onion"
    }
    
    // Insert URL
    _, err := xs.db.Exec(
        "INSERT INTO onion_urls (site_id, url, description) VALUES ($1, $2, $3)",
        session.SiteID, url, description,
    )
    
    if err != nil {
        return "Failed to add URL (may already exist)"
    }
    
    // Notify subscribers
    xs.notifySubscribers(session.SiteID, fmt.Sprintf("New URL added: %s", url))
    
    return fmt.Sprintf("URL added successfully: %s", url)
}

func (xs *XMPPService) startUpdatesBot() {
    botJID, _ := jid.Parse("updates@" + xs.cfg.XMPPDomain)
    
    session, err := xmpp.DialClientSession(
        context.Background(),
        botJID,
        xmpp.StartTLS(true),
        xmpp.SASL("", xs.cfg.XMPPPassword),
    )
    if err != nil {
        log.Printf("Updates bot connection failed: %v", err)
        return
    }
    defer session.Close()
    
    log.Println("Updates bot connected")
    
    for {
        start, err := session.Receive()
        if err != nil {
            continue
        }
        
        if msg := start.Start; msg.Name.Local == "message" {
            var message stanza.Message
            if err := session.DecodeElement(&message, &start); err != nil {
                continue
            }
            
            response := xs.handleUpdatesCommand(message.From.String(), message.Body)
            xs.sendMessage(session, message.From, response)
        }
    }
}

func (xs *XMPPService) handleUpdatesCommand(from, body string) string {
    parts := strings.Fields(strings.TrimSpace(body))
    if len(parts) == 0 {
        return "Commands: /sites, /select <number>"
    }
    
    command := parts[0]
    
    switch command {
    case "/sites":
        return xs.listSitesForUser()
        
    case "/select":
        if len(parts) < 2 {
            return "Usage: /select <site_number>"
        }
        siteNum, _ := strconv.Atoi(parts[1])
        return xs.showSiteURLs(siteNum)
        
    default:
        return "Unknown command. Use /sites to list sites or /select <number> to view URLs."
    }
}

func (xs *XMPPService) listSitesForUser() string {
    rows, err := xs.db.Query("SELECT id, name, description FROM sites WHERE is_active = true ORDER BY name")
    if err != nil {
        return "Database error"
    }
    defer rows.Close()
    
    var sites []string
    sites = append(sites, "Available sites:")
    
    i := 1
    for rows.Next() {
        var id int
        var name, description string
        rows.Scan(&id, &name, &description)
        sites = append(sites, fmt.Sprintf("%d) %s - %s", i, name, description))
        i++
    }
    
    return strings.Join(sites, "\n")
}

func (xs *XMPPService) showSiteURLs(siteNum int) string {
    // Get site
    var siteID int
    var siteName string
    err := xs.db.QueryRow("SELECT id, name FROM sites WHERE is_active = true ORDER BY name LIMIT 1 OFFSET $1", siteNum-1).Scan(&siteID, &siteName)
    if err != nil {
        return "Invalid site number"
    }
    
    // Get URLs
    rows, err := xs.db.Query("SELECT url, description FROM onion_urls WHERE site_id = $1 ORDER BY created_at", siteID)
    if err != nil {
        return "Database error"
    }
    defer rows.Close()
    
    var urls []string
    urls = append(urls, fmt.Sprintf("URLs for %s:", siteName))
    
    for rows.Next() {
        var url, description string
        rows.Scan(&url, &description)
        urls = append(urls, fmt.Sprintf("• %s - %s", url, description))
    }
    
    if len(urls) == 1 {
        urls = append(urls, "No URLs available")
    }
    
    return strings.Join(urls, "\n")
}

func (xs *XMPPService) startOTPBot() {
    botJID, _ := jid.Parse("otp@" + xs.cfg.XMPPDomain)
    
    session, err := xmpp.DialClientSession(
        context.Background(),
        botJID,
        xmpp.StartTLS(true),
        xmpp.SASL("", xs.cfg.XMPPPassword),
    )
    if err != nil {
        log.Printf("OTP bot connection failed: %v", err)
        return
    }
    defer session.Close()
    
    log.Println("OTP bot connected")
    
    // OTP bot just waits to send verification codes (called by other functions)
    select {} // Keep alive
}

func (xs *XMPPService) SendOTP(xmppAddress, code string) error {
    botJID, _ := jid.Parse("otp@" + xs.cfg.XMPPDomain)
    toJID, _ := jid.Parse(xmppAddress)
    
    session, err := xmpp.DialClientSession(
        context.Background(),
        botJID,
        xmpp.StartTLS(true),
        xmpp.SASL("", xs.cfg.XMPPPassword),
    )
    if err != nil {
        return err
    }
    defer session.Close()
    
    message := fmt.Sprintf("TorStart verification code: %s\nThis code expires in 5 minutes.", code)
    xs.sendMessage(session, toJID, message)
    
    return nil
}

func (xs *XMPPService) notifySubscribers(siteID int, message string) {
    rows, err := xs.db.Query("SELECT xmpp_address FROM subscribers WHERE site_id = $1 AND is_verified = true", siteID)
    if err != nil {
        return
    }
    defer rows.Close()
    
    var siteName string
    xs.db.QueryRow("SELECT name FROM sites WHERE id = $1", siteID).Scan(&siteName)
    
    fullMessage := fmt.Sprintf("[%s] %s", siteName, message)
    
    for rows.Next() {
        var xmppAddr string
        rows.Scan(&xmppAddr)
        
        // Send notification (simplified - would need proper XMPP session)
        go xs.sendNotification(xmppAddr, fullMessage)
    }
}

func (xs *XMPPService) sendNotification(to, message string) {
    // Implementation for sending notifications to subscribers
    // Would create temporary XMPP session and send message
}

func (xs *XMPPService) sendMessage(session *xmpp.Session, to jid.JID, body string) {
    msg := stanza.Message{
        To:   to,
        Type: stanza.ChatMessage,
        Body: body,
    }
    
    session.Encode(msg)
}

func (xs *XMPPService) generateToken() string {
    const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
    token := make([]byte, 32)
    for i := range token {
        token[i] = chars[rand.Intn(len(chars))]
    }
    return string(token)
}

func (xs *XMPPService) GenerateOTP() string {
    return fmt.Sprintf("%06d", rand.Intn(1000000))
}
