package handlers

import (
    "database/sql"
    "net/http"
    "torstart/models"
    
    "github.com/gin-gonic/gin"
)

func IndexHandler(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Get all active sites
        rows, err := db.Query("SELECT id, name, subdomain, description, category FROM sites WHERE is_active = true ORDER BY name")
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
            rows.Scan(&site.ID, &site.Name, &site.Subdomain, &site.Description, &site.Category)
            sites = append(sites, site)
        }
        
        c.HTML(http.StatusOK, "index.html", gin.H{
            "sites": sites,
            "title": "TorStart - Onion Directory",
        })
    }
}

// Middleware to ensure requests come only through Tor (for admin panel)
func TorOnlyMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Check if request comes from Tor (simplified)
        realIP := c.GetHeader("X-Real-IP")
        if realIP != "127.0.0.1" {
            c.AbortWithStatus(http.StatusForbidden)
            return
        }
        c.Next()
    }
}
