package handlers

import (
	"net/http"
	"time"

	"laundr-go/internal/config"
	"laundr-go/internal/database"
	"laundr-go/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// ShowLogin renders the login page
func ShowLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{
		"title": "Login - Laundr App",
	})
}

// ShowRegister renders the register page
func ShowRegister(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", gin.H{
		"title": "Register - Laundr App",
	})
}

// Register handles user registration
func Register(c *gin.Context) {
	name := c.PostForm("name")
	email := c.PostForm("email")
	password := c.PostForm("password")
	passwordConfirm := c.PostForm("password_confirmation")

	// Validation
	if name == "" || email == "" || password == "" {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "Semua field harus diisi",
			"title": "Register - Laundr App",
		})
		return
	}

	if password != passwordConfirm {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "Password tidak cocok",
			"title": "Register - Laundr App",
		})
		return
	}

	if len(password) < 8 {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "Password minimal 8 karakter",
			"title": "Register - Laundr App",
		})
		return
	}

	// Check if email exists
	var existingUser models.User
	if err := database.DB.Where("email = ?", email).First(&existingUser).Error; err == nil {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "Email sudah terdaftar",
			"title": "Register - Laundr App",
		})
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "register.html", gin.H{
			"error": "Terjadi kesalahan",
			"title": "Register - Laundr App",
		})
		return
	}

	// Create user
	user := models.User{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
		Role:     "user",
	}

	if err := database.DB.Create(&user).Error; err != nil {
		c.HTML(http.StatusInternalServerError, "register.html", gin.H{
			"error": "Gagal membuat akun",
			"title": "Register - Laundr App",
		})
		return
	}

	// Auto login after register
	tokenString := generateJWT(user.ID, user.Role)
	c.SetCookie("token", tokenString, 3600*24*7, "/", "", false, true) // 7 days

	c.Redirect(http.StatusFound, "/dashboard")
}

// Login handles user login
func Login(c *gin.Context) {
	email := c.PostForm("email")
	password := c.PostForm("password")

	if email == "" || password == "" {
		c.HTML(http.StatusBadRequest, "login.html", gin.H{
			"error": "Email dan password harus diisi",
			"title": "Login - Laundr App",
		})
		return
	}

	// Find user
	var user models.User
	if err := database.DB.Where("email = ?", email).First(&user).Error; err != nil {
		c.HTML(http.StatusBadRequest, "login.html", gin.H{
			"error": "Email atau password salah",
			"title": "Login - Laundr App",
		})
		return
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		c.HTML(http.StatusBadRequest, "login.html", gin.H{
			"error": "Email atau password salah",
			"title": "Login - Laundr App",
		})
		return
	}

	// Generate JWT
	tokenString := generateJWT(user.ID, user.Role)
	c.SetCookie("token", tokenString, 3600*24*7, "/", "", false, true) // 7 days

	// Redirect based on role
	if user.IsAdmin() {
		c.Redirect(http.StatusFound, "/admin")
	} else {
		c.Redirect(http.StatusFound, "/dashboard")
	}
}

// Logout clears the auth cookie
func Logout(c *gin.Context) {
	c.SetCookie("token", "", -1, "/", "", false, true)
	c.Redirect(http.StatusFound, "/login")
}

// generateJWT creates a JWT token
func generateJWT(userID uint, role string) string {
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(7 * 24 * time.Hour).Unix(), // 7 days
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(config.AppConfig.JWTSecret))
	return tokenString
}
