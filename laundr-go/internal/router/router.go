package router

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"laundr-go/internal/handlers"
	"laundr-go/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/render"
)

// templateRegistry stores per-page template sets
type templateRegistry struct {
	templates map[string]*template.Template
}

// Instance returns a render.HTML instance for the given template name
func (t *templateRegistry) Instance(name string, data interface{}) render.Render {
	return render.HTML{
		Template: t.templates[name],
		Name:     "base",
		Data:     data,
	}
}

// loadTemplates creates per-page template sets
func loadTemplates() *templateRegistry {
	funcMap := template.FuncMap{
		"sub": func(a, b int) int { return a - b },
		"add": func(a, b int) int { return a + b },
		"deref": func(p *int) int {
			if p == nil {
				return 0
			}
			return *p
		},
		"derefFloat": func(p *float64) float64 {
			if p == nil {
				return 0
			}
			return *p
		},
		"seq": func(n int) []int {
			s := make([]int, n)
			for i := range s {
				s[i] = i
			}
			return s
		},
		"slice": func(s string, start, end int) string {
			if start >= len(s) {
				return ""
			}
			if end > len(s) {
				end = len(s)
			}
			return s[start:end]
		},
		"serviceEmoji": func(name string) string {
			emojis := map[string]string{
				"Daily Kiloan":          "🧺",
				"Cuci & Setrika":        "♨️",
				"Laundry Sepatu":        "👟",
				"Laundry Tas":           "🎒",
				"Laundry Karpet":        "🏰",
				"Laundry Gorden":        "🪟",
				"Laundry Stroller":      "🛒",
				"Laundry Boneka":        "🧸",
				"Laundry Bed Cover":     "🛏️",
				"Laundry Sprei":         "🧣",
				"Laundry Sarung Bantal": "🛌",
			}
			if e, ok := emojis[name]; ok {
				return e
			}
			return "👕"
		},
	}

	basePath := filepath.Join("templates", "layouts", "base.html")

	// Page templates that extend the base layout
	pageFiles := map[string]string{
		"home.html":           filepath.Join("templates", "pages", "home.html"),
		"tracking.html":       filepath.Join("templates", "pages", "tracking.html"),
		"dashboard.html":      filepath.Join("templates", "pages", "dashboard.html"),
		"reviews.html":        filepath.Join("templates", "pages", "reviews.html"),
		"vouchers.html":       filepath.Join("templates", "pages", "vouchers.html"),
		"addresses.html":      filepath.Join("templates", "pages", "addresses.html"),
		"login.html":          filepath.Join("templates", "auth", "login.html"),
		"register.html":       filepath.Join("templates", "auth", "register.html"),
		"admin_index.html":    filepath.Join("templates", "admin", "index.html"),
		"admin_vouchers.html": filepath.Join("templates", "admin", "vouchers.html"),
	}

	// Standalone templates (no base layout)
	standaloneFiles := map[string]string{
		"invoice.html": filepath.Join("templates", "pages", "invoice.html"),
		"error.html":   filepath.Join("templates", "pages", "error.html"),
	}

	registry := &templateRegistry{
		templates: make(map[string]*template.Template),
	}

	// Parse page templates with base layout
	for name, pagePath := range pageFiles {
		t, err := template.New("").Funcs(funcMap).ParseFiles(basePath, pagePath)
		if err != nil {
			log.Fatalf("Error parsing template %s: %v", name, err)
		}
		registry.templates[name] = t
	}

	// Parse standalone templates
	for name, pagePath := range standaloneFiles {
		t, err := template.New(name).Funcs(funcMap).ParseFiles(pagePath)
		if err != nil {
			log.Fatalf("Error parsing standalone template %s: %v", name, err)
		}
		registry.templates[name] = t
	}

	return registry
}

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Load templates using custom renderer
	r.HTMLRender = loadTemplates()

	// Serve static files
	r.Static("/static", "./static")

	// Method override middleware
	r.Use(func(c *gin.Context) {
		if c.Request.Method == "POST" {
			method := c.Query("_method")
			if method == "" {
				method = c.PostForm("_method")
			}
			if method != "" {
				c.Request.Method = strings.ToUpper(method)
			}
		}
		c.Next()
	})

	// PUBLIC ROUTES
	public := r.Group("/")
	public.Use(middleware.OptionalAuthMiddleware())
	{
		public.GET("/", handlers.GetHome)
		public.GET("/tracking", handlers.GetTracking)
		public.GET("/reviews", handlers.GetReviews)
		public.GET("/vouchers", handlers.GetVouchers)
		public.POST("/voucher/check", handlers.CheckVoucher)
	}

	// AUTH ROUTES
	r.GET("/login", handlers.ShowLogin)
	r.POST("/login", handlers.Login)
	r.GET("/register", handlers.ShowRegister)
	r.POST("/register", handlers.Register)
	r.POST("/logout", handlers.Logout)

	// AUTHENTICATED ROUTES
	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware())
	{
		auth.GET("/dashboard", handlers.GetDashboard)
		auth.POST("/transaction", handlers.CreateOrder)
		auth.POST("/tracking/cancel/:id", handlers.CancelOrder)
		auth.GET("/tracking/print/:id", handlers.DownloadInvoice)
		auth.POST("/tracking/paid/:id", handlers.MarkAsPaid)
		auth.POST("/review", handlers.StoreReview)
		auth.GET("/profile/addresses", handlers.GetAddresses)
		auth.POST("/profile/addresses", handlers.StoreAddress)
		auth.PUT("/profile/addresses/:id", handlers.UpdateAddress)
		auth.DELETE("/profile/addresses/:id", handlers.DeleteAddress)
		auth.POST("/profile/addresses/:id/default", handlers.SetDefaultAddress)
		auth.POST("/notifications/mark-all-read", handlers.MarkAllNotificationsRead)
		auth.POST("/notifications/:id/read", handlers.MarkNotificationAsRead)
	}

	// ADMIN ROUTES
	admin := r.Group("/admin")
	admin.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())
	{
		admin.GET("/", handlers.AdminDashboard)
		admin.PATCH("/transaction/:id", handlers.UpdateOrderStatus)
		admin.PATCH("/transaction/:id/payment", handlers.UpdatePaymentStatus)
		admin.GET("/export", handlers.ExportReport)
		admin.GET("/vouchers", handlers.AdminVouchers)
		admin.POST("/vouchers", handlers.CreateVoucher)
		admin.PUT("/vouchers/:id", handlers.UpdateVoucher)
		admin.DELETE("/vouchers/:id", handlers.DeleteVoucher)
	}

	// API ROUTES
	r.POST("/api/midtrans/callback", handlers.MidtransCallback)

	// 404
	r.NoRoute(func(c *gin.Context) {
		c.HTML(http.StatusNotFound, "error.html", gin.H{"title": "Not Found", "message": "Halaman tidak ditemukan"})
	})

	return r
}
