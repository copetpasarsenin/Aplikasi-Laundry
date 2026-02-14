package main

import (
	"fmt"
	"log"

	"laundr-go/internal/config"
	"laundr-go/internal/database"
	"laundr-go/internal/models"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	config.LoadConfig()
	database.ConnectDatabase()

	fmt.Println("🌱 Seeding database...")

	// ============ ADMIN USER ============
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)

	admin := models.User{
		Name:     "Admin Chingu",
		Email:    "admin@chingu.com",
		Password: string(hashedPassword),
		Role:     "admin",
		Phone:    "08123456789",
		Address:  "Chingu HQ",
	}

	result := database.DB.Where("email = ?", admin.Email).FirstOrCreate(&admin)
	if result.RowsAffected > 0 {
		fmt.Println("  ✅ Admin user created: admin@chingu.com / password")
	} else {
		fmt.Println("  ℹ️  Admin user already exists")
	}

	// ============ DEMO USER ============
	demoPassword, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	demo := models.User{
		Name:     "User Demo",
		Email:    "user@demo.com",
		Password: string(demoPassword),
		Role:     "user",
		Phone:    "08987654321",
	}
	result = database.DB.Where("email = ?", demo.Email).FirstOrCreate(&demo)
	if result.RowsAffected > 0 {
		fmt.Println("  ✅ Demo user created: user@demo.com / password")
	} else {
		fmt.Println("  ℹ️  Demo user already exists")
	}

	// ============ SERVICES ============
	services := []models.Service{
		{Name: "Daily Kiloan", Price: 7000, Unit: "kg", Description: "Laundry harian cuci kering reguler"},
		{Name: "Cuci & Setrika", Price: 10000, Unit: "kg", Description: "Cuci bersih + setrika rapi"},
		{Name: "Laundry Sepatu", Price: 35000, Unit: "pasang", Description: "Cuci sepatu segala jenis"},
		{Name: "Laundry Tas", Price: 40000, Unit: "pcs", Description: "Cuci tas kulit, kanvas, dll"},
		{Name: "Laundry Karpet", Price: 15000, Unit: "m²", Description: "Cuci karpet segala ukuran"},
		{Name: "Laundry Gorden", Price: 12000, Unit: "m²", Description: "Cuci gorden bersih & wangi"},
		{Name: "Laundry Stroller", Price: 150000, Unit: "unit", Description: "Cuci stroller bayi deep clean"},
		{Name: "Laundry Boneka", Price: 20000, Unit: "pcs", Description: "Cuci boneka segala ukuran"},
		{Name: "Laundry Bed Cover", Price: 35000, Unit: "pcs", Description: "Cuci bed cover & selimut"},
		{Name: "Laundry Sprei", Price: 15000, Unit: "pcs", Description: "Cuci sprei bersih & wangi"},
		{Name: "Laundry Sarung Bantal", Price: 5000, Unit: "pcs", Description: "Cuci sarung bantal & guling"},
	}

	for _, s := range services {
		database.DB.Where("name = ?", s.Name).FirstOrCreate(&s)
	}
	fmt.Printf("  ✅ %d services seeded\n", len(services))

	// ============ SAMPLE VOUCHER ============
	voucher := models.Voucher{
		Code:          "DISKON10",
		DiscountType:  "percent",
		DiscountValue: 10,
		MinOrder:      20000,
		IsActive:      true,
	}

	// Set valid dates
	database.DB.Exec("INSERT INTO vouchers (code, discount_type, discount_value, min_order, is_active, valid_from, valid_until, created_at, updated_at) VALUES (?, ?, ?, ?, ?, NOW(), DATE_ADD(NOW(), INTERVAL 1 YEAR), NOW(), NOW()) ON DUPLICATE KEY UPDATE code=code",
		voucher.Code, voucher.DiscountType, voucher.DiscountValue, voucher.MinOrder, voucher.IsActive)
	fmt.Println("  ✅ Sample voucher created: DISKON10")

	fmt.Println("")
	fmt.Println("🎉 Seeding complete!")
	fmt.Println("")
	fmt.Println("📋 Login credentials:")
	fmt.Println("   Admin: admin@chingu.com / password")
	fmt.Println("   User:  user@demo.com / password")

	log.Println("✅ Done!")
}
