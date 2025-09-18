package main

import (
    "log"
    "os"
    "torstart/config"
    "torstart/handlers"
    "torstart/services"
    
    "github.com/gin-gonic/gin"
)

func main() {
    // Load configuration
    cfg := config.Load()
    
    // Initialize database
    db := config.InitDB(cfg)
    defer db.Close()
    
    // Initialize XMPP service
    xmppService := services.NewXMPPService(cfg, db)
    go xmppService.Start() // Run XMPP bots in background
    
    // Initialize Gin router
    if os.Getenv("GIN_MODE") == "release" {
        gin.SetMode(gin.ReleaseMode)
    }
    
    r := gin.Default()
    r.LoadHTMLGlob("templates/*")
    r.Static("/static", "./static")
    
    // Main clearnet routes (read-only)
    r.GET("/", handlers.IndexHandler(db))
    
    // Subdomain routes
    r.GET("/site/:subdomain", handlers.SubdomainHandler(db))
    r.POST("/subscribe", handlers.SubscribeHandler(db, xmppService))
    r.POST("/verify-subscription", handlers.VerifySubscriptionHandler(db))
    
    // Admin panel routes (Tor-only, will be served on different port)
    admin := r.Group("/admin")
    admin.Use(handlers.TorOnlyMiddleware())
    admin.GET("/", handlers.AdminPanelHandler(db))
    admin.POST("/sites", handlers.CreateSiteHandler(db))
    admin.PUT("/sites/:id", handlers.UpdateSiteHandler(db))
    admin.POST("/sites/:id/urls", handlers.AddURLHandler(db, xmppService))
    admin.DELETE("/sites/:id/urls/:url_id", handlers.DeleteURLHandler(db))
    admin.POST("/sites/:id/news", handlers.PublishNewsHandler(db, xmppService))
    admin.DELETE("/sites/:id", handlers.DeleteSiteHandler(db))
    
    log.Printf("Starting TorStart on :8080")
    log.Fatal(r.Run(":8080"))
}
