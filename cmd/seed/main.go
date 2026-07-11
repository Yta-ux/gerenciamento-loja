package main

import (
	"context"
	"fmt"

	"github.com/yta-ux/gerenciamento-loja/database"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	dbPool, err := database.Connect()
	if err != nil {
		fmt.Println("Failed to connect to database:", err)
		return
	}
	defer dbPool.Close()

	ctx := context.Background()

	_, err = dbPool.Exec(ctx, "TRUNCATE TABLE item_orders, orders, products, clients CASCADE")
	if err != nil {
		fmt.Println("Failed to truncate tables:", err)
		return
	}

	pass1, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("Failed to hash password:", err)
		return
	}

	pass2, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("Failed to hash password:", err)
		return
	}

	clients := []struct {
		name         string
		email        string
		passwordHash string
	}{
		{"Italo Gustavo", "italo@example.com", string(pass1)},
		{"Maria Silva", "maria@example.com", string(pass2)},
	}

	for _, c := range clients {
		_, err = dbPool.Exec(ctx, "INSERT INTO clients (name, email, password_hash) VALUES ($1, $2, $3)", c.name, c.email, c.passwordHash)
		if err != nil {
			fmt.Println("Failed to insert client:", err)
			return
		}
	}

	products := []struct {
		name  string
		price float64
		stock int
	}{
		{"Teclado Mecanico RGB", 299.90, 50},
		{"Mouse Sem Fio Ergonomico", 149.90, 100},
		{"Monitor Gamer 27 144Hz", 1299.00, 15},
		{"Headset Bluetooth Noise Cancelling", 450.00, 30},
		{"Cadeira Gamer Reclinavel", 980.00, 10},
		{"Webcam Full HD 1080p", 189.90, 40},
		{"Microfone Condensador USB", 270.50, 25},
		{"Suporte Articulado para Monitor", 159.00, 60},
		{"Mousepad Speed Extra Grande", 79.90, 120},
		{"Placa de Video RTX 4060", 2200.00, 8},
		{"Processador Ryzen 7 5700X", 1150.00, 12},
		{"Memoria RAM DDR4 16GB (2x8GB)", 340.00, 80},
		{"SSD NVMe M.2 1TB", 389.90, 95},
		{"Fonte Semi-Modular 650W 80 Plus", 420.00, 35},
		{"Gabinete Mid-Tower Lateral Vidro", 280.00, 20},
		{"Water Cooler 240mm RGB", 399.00, 18},
		{"Hub USB-C 7 em 1", 119.90, 70},
		{"Carregador Rapido GaN 65W", 89.90, 150},
		{"Cabo HDMI 2.1 Trancado 2m", 49.90, 200},
		{"Roteador Wi-Fi 6 Mesh (Par)", 649.00, 22},
		{"Mesa Digitalizadora Basica", 220.00, 45},
		{"HD Externo Portatil 2TB", 450.00, 30},
		{"Caixa de Som Soundbar para PC", 179.90, 55},
		{"Filtro de Linha 8 Tomadas", 69.90, 110},
		{"Luminaria de Mesa Inteligente", 139.90, 40},
	}

	for _, p := range products {
		_, err = dbPool.Exec(ctx, "INSERT INTO products (name, price, stock) VALUES ($1, $2, $3)", p.name, p.price, p.stock)
		if err != nil {
			fmt.Println("Failed to insert product:", err)
			return
		}
	}

	fmt.Println("Database seeded successfully!")
}
