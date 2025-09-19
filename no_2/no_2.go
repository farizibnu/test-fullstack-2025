package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

type User struct {
	Realname string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func main() {
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   0,
	})

	app := fiber.New()

	app.Post("/login", func(c *fiber.Ctx) error {
		username := c.FormValue("username")
		password := c.FormValue("password")

		key := "login_" + username
		val, err := rdb.Get(ctx, key).Result()
		if err != nil {
			return c.Status(401).SendString("Username tidak ditemukan")
		}

		var user User
		if err := json.Unmarshal([]byte(val), &user); err != nil {
			return c.Status(500).SendString("Data error")
		}

		h := sha1.New()
		h.Write([]byte(password))
		hashed := hex.EncodeToString(h.Sum(nil))

		if hashed != user.Password {
			return c.Status(401).SendString("Password salah")
		}

		return c.SendString("Login sukses, selamat datang " + user.Realname)
	})

	log.Fatal(app.Listen(":3000"))
}
