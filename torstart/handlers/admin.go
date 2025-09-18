package handlers

import (
    "database/sql"
    "net/http"
    "strconv"
    "torstart/models"
    "torstart/services"
    
    "github.com/gin-gonic/gin"
)

func AdminPanelHandler(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Get all sites for admin management
        rows, err := db.Query("SELECT id, name, subdomain, description, category, admin_xmpp, is_active FROM sites ORDER BY name")
        if err != nil {
            c.HTML(http.StatusInternalServerError, "error.html", gin.H{
                "error": "Database error",
            })
            return
        }
        defer rows.Close()
        
        var sites []models.Site
        for rows.Next() {
            var site models.Site
            rows.Scan(&site.ID, &site.Name, &site.Subdomain, &site.Description, &site.Category, &site.AdminXMPP, &site.IsActive)
            sites = append(sites, site)
        }
        
        c.HTML(http.StatusOK, "admin.html", gin.H{
            "sites": sites,
            "title": "TorStart Admin Panel",
        })
    }
}

func CreateSiteHandler(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        var req struct {
            Name        string `json:"name" form:"name"`
            Subdomain   string `json:"subdomain" form:"subdomain"`
            Description string `json:"description" form:"description"`
            Category    string `json:"category" form:"category"`
            AdminPGP    string `json:"admin_pgp" form:"admin_pgp"`
            AdminXMPP   string `json:"admin_xmpp" form:"admin_xmpp"`
        }
        
        if err := c.ShouldBind(&req); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
            return
        }
        
        // Insert new site
        _, err := db.Exec(
            "INSERT INTO sites (name, subdomain, description, category, admin_pgp_key, admin_xmpp) VALUES ($1, $2, $3, $4, $5, $6)",
            req.Name, req.Subdomain, req.Description, req.Category, req.AdminPGP, req.AdminXMPP,
        )
        
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create site"})
            return
        }
        
        c.JSON(http.StatusOK, gin.H{"message": "Site created successfully"})
    }
}

func UpdateSiteHandler(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        siteID, _ := strconv.Atoi(c.Param("id"))
        
        var req struct {
            Name        string `json:"name" form:"name"`
            Description string `json:"description" form:"description"`
            Category    string `json:"category" form:"category"`
            AdminPGP    string `json:"admin_pgp" form:"admin_pgp"`
            AdminXMPP   string `json:"admin_xmpp" form:"admin_xmpp"`
            IsActive    bool   `json:"is_active" form:"is_active"`
        }
        
        if err := c.ShouldBind(&req); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
            return
        }
        
        // Update site
        _, err := db.Exec(
            "UPDATE sites SET name = $1, description = $2, category = $3, admin_pgp_key = $4, admin_xmpp = $5, is_active = $6, updated_at = CURRENT_TIMESTAMP WHERE id = $7",
            req.Name, req.Description, req.Category, req.AdminPGP, req.AdminXMPP, req.IsActive, siteID,
        )
        
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update site"})
            return
        }
        
        c.JSON(http.StatusOK, gin.H{"message": "Site updated successfully"})
    }
}

func AddURLHandler(db *sql.DB, xmppService *services.XMPPService) gin.HandlerFunc {
    return func(c *gin.Context) {
        siteID, _ := strconv.Atoi(c.Param("id"))
        
        var req struct {
            URL         string `json:"url" form:"url"`
            Description string `json:"description" form:"description"`
        }
        
        if err := c.ShouldBind(&req); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
            return
        }
        
        // Insert URL
        _, err := db.Exec(
            "INSERT INTO onion_urls (site_id, url, description) VALUES ($1, $2, $3)",
            siteID, req.URL, req.Description,
        )
        
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add URL"})
            return
        }
        
        // Notify subscribers
        xmppService.NotifySubscribers(siteID, "New URL added: "+req.URL)
        
        c.JSON(http.StatusOK, gin.H{"message": "URL added successfully"})
    }
}

func DeleteURLHandler(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        siteID, _ := strconv.Atoi(c.Param("id"))
        urlID, _ := strconv.Atoi(c.Param("url_id"))
        
        // Delete URL
        _, err := db.Exec("DELETE FROM onion_urls WHERE id = $1 AND site_id = $2", urlID, siteID)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete URL"})
            return
        }
        
        c.JSON(http.StatusOK, gin.H{"message": "URL deleted successfully"})
    }
}

func PublishNewsHandler(db *sql.DB, xmppService *services.XMPPService) gin.HandlerFunc {
    return func(c *gin.Context) {
        siteID, _ := strconv.Atoi(c.Param("id"))
        
        var req struct {
            Title   string `json:"title" form:"title"`
            Content string `json:"content" form:"content"`
        }
        
        if err := c.ShouldBind(&req); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
            return
        }
        
        // Insert news
        _, err := db.Exec(
            "INSERT INTO news (site_id, title, content, author_type) VALUES ($1, $2, $3, 'admin')",
            siteID, req.Title, req.Content,
        )
        
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to publish news"})
            return
        }
        
        // Notify subscribers
        xmppService.NotifySubscribers(siteID, "News: "+req.Title)
        
        c.JSON(http.StatusOK, gin.H{"message": "News published successfully"})
    }
}

func DeleteSiteHandler(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        siteID, _ := strconv.Atoi(c.Param("id"))
        
        // Soft delete (set inactive)
        _, err := db.Exec("UPDATE sites SET is_active = false WHERE id = $1", siteID)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete site"})
            return
        }
        
        c.JSON(http.StatusOK, gin.H{"message": "Site deleted successfully"})
    }
}
