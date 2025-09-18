package handlers

import (
    "database/sql"
    "net/http"
    "strings"
    "torstart/models"
    "torstart/services"
    
    "github.com/gin-gonic/gin"
)

func SubdomainHandler(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        subdomain := c.Param("subdomain")
        if subdomain == "" {
            // Try to get subdomain from host header
            host := c.GetHeader("Host")
            if strings.Contains(host, ".torstart.link") {
                subdomain = strings.Split(host, ".")[0]
            }
        }
        
        if subdomain == "" {
            c.Redirect(http.StatusFound, "/")
            return
        }
        
        // Get site information
        var site models.Site
        err := db.QueryRow("SELECT id, name, subdomain, description FROM sites WHERE subdomain = $1 AND is_active = true", subdomain).
            Scan(&site.ID, &site.Name, &site.Subdomain, &site.Description)
        if err != nil {
            c.HTML(http.StatusNotFound, "error.html", gin.H{
                "error": "Site not found",
            })
            return
        }
        
        // Get onion URLs
        urlRows, err := db.Query("SELECT id, url, description, is_verified FROM onion_urls WHERE site_id = $1 ORDER BY created_at", site.ID)
        if err != nil {
            c.HTML(http.StatusInternalServerError, "error.html", gin.H{
                "error": "Database error",
            })
            return
        }
        defer urlRows.Close()
        
        var urls []models.OnionURL
        for urlRows.Next() {
            var url models.OnionURL
            urlRows.Scan(&url.ID, &url.URL, &url.Description, &url.IsVerified)
            urls = append(urls, url)
        }
        
        // Get recent news
        newsRows, err := db.Query("SELECT title, content, created_at FROM news WHERE site_id = $1 AND is_published = true ORDER BY created_at DESC LIMIT 5", site.ID)
        if err != nil {
            c.HTML(http.StatusInternalServerError, "error.html", gin.H{
                "error": "Database error",
            })
            return
        }
        defer newsRows.Close()
        
        var news []models.News
        for newsRows.Next() {
            var item models.News
            newsRows.Scan(&item.Title, &item.Content, &item.CreatedAt)
            news = append(news, item)
        }
        
        c.HTML(http.StatusOK, "subdomain.html", gin.H{
            "site":  site,
            "urls":  urls,
            "news":  news,
            "title": site.Name + " - TorStart",
        })
    }
}

func SubscribeHandler(db *sql.DB, xmppService *services.XMPPService) gin.HandlerFunc {
    return func(c *gin.Context) {
        var req struct {
            XMPP     string `json:"xmpp" form:"xmpp"`
            SiteID   int    `json:"site_id" form:"site_id"`
        }
        
        if err := c.ShouldBind(&req); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
            return
        }
        
        // Generate OTP
        code := xmppService.GenerateOTP()
        
        // Store subscription request
        _, err := db.Exec(
            "INSERT INTO subscribers (site_id, xmpp_address, verification_code, is_verified) VALUES ($1, $2, $3, false) ON CONFLICT (site_id, xmpp_address) DO UPDATE SET verification_code = $3, is_verified = false",
            req.SiteID, req.XMPP, code,
        )
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
            return
        }
        
        // Send OTP via XMPP
        if err := xmppService.SendOTP(req.XMPP, code); err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send verification code"})
            return
        }
        
        c.JSON(http.StatusOK, gin.H{
            "message": "Verification code sent to your XMPP address",
            "expires": "5 minutes",
        })
    }
}

func VerifySubscriptionHandler(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        var req struct {
            XMPP string `json:"xmpp" form:"xmpp"`
            Code string `json:"code" form:"code"`
        }
        
        if err := c.ShouldBind(&req); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
            return
        }
        
        // Verify code (5 minute expiry)
        var siteID int
        err := db.QueryRow(
            "SELECT site_id FROM subscribers WHERE xmpp_address = $1 AND verification_code = $2 AND created_at > NOW() - INTERVAL '5 minutes'",
            req.XMPP, req.Code,
        ).Scan(&siteID)
        
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or expired verification code"})
            return
        }
        
        // Mark as verified
        _, err = db.Exec("UPDATE subscribers SET is_verified = true WHERE xmpp_address = $1", req.XMPP)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify subscription"})
            return
        }
        
        c.JSON(http.StatusOK, gin.H{"message": "Subscription verified successfully"})
    }
}
