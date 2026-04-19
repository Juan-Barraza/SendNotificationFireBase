package main

import (
	"context"
	"log"
	"os"
	"strings"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"google.golang.org/api/option"
)

type NotificationRequest struct {
	Token        string `json:"token"`
	Notification struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	} `json:"notification"`
	Android struct {
		Priority string            `json:"priority"`
		Data     map[string]string `json:"data"`
	} `json:"android"`
}

var messagingClient *messaging.Client

func main() {
	ctx := context.Background()
	var opt option.ClientOption

	if creds := os.Getenv("FIREBASE_CREDENTIALS"); creds != "" {
		creds = strings.ReplaceAll(creds, "\\n", "\n")
		opt = option.WithCredentialsJSON([]byte(creds))
	} else {
		opt = option.WithCredentialsFile("serviceAccountKey.json")
	}

	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		log.Fatalf("Error initializing Firebase: %v", err)
	}

	messagingClient, err = app.Messaging(ctx)
	if err != nil {
		log.Fatalf("Error getting Messaging client: %v", err)
	}

	server := fiber.New()
	server.Use(cors.New())

	server.Post("/notifications", sendNotification)

	log.Fatal(server.Listen(":3000"))
}

func sendNotification(c fiber.Ctx) error {
	var req NotificationRequest
	if err := c.Bind().Body(&req); err != nil {
		log.Printf("Error parsing body: %v", err)
		return c.Status(400).JSON(fiber.Map{"msg": "Invalid request"})
	}

	log.Printf("Token recibido: %s", req.Token)
	log.Printf("Token length: %d", len(req.Token))
	log.Printf("Notification: title=%s body=%s", req.Notification.Title, req.Notification.Body)

	message := &messaging.Message{
		Token: req.Token,
		Notification: &messaging.Notification{
			Title: req.Notification.Title,
			Body:  req.Notification.Body,
		},
		Android: &messaging.AndroidConfig{
			Priority: req.Android.Priority,
			Data:     req.Android.Data,
		},
	}

	result, err := messagingClient.Send(context.Background(), message)
	if err != nil {
		log.Printf("FCM error: %v", err)
		return c.Status(500).JSON(fiber.Map{
			"msg":   "Internal server error",
			"extra": err.Error(),
		})
	}

	return c.JSON(fiber.Map{"msg": "Notification sent", "result": result})
}
