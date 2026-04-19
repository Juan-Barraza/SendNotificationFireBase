package main

import (
	"context"
	"fmt"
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

	projectID := os.Getenv("FIREBASE_PROJECT_ID")
	clientEmail := os.Getenv("FIREBASE_CLIENT_EMAIL")
	privateKey := strings.ReplaceAll(os.Getenv("FIREBASE_PRIVATE_KEY"), "\\n", "\n")
	clientID := os.Getenv("FIREBASE_CLIENT_ID")

	credJSON := fmt.Sprintf(`{
		"type": "service_account",
		"project_id": "%s",
		"private_key": "%s",
		"client_email": "%s",
		"client_id": "%s",
		"token_uri": "https://oauth2.googleapis.com/token"
	}`, projectID, strings.ReplaceAll(privateKey, "\n", "\\n"), clientEmail, clientID)

	opt := option.WithCredentialsJSON([]byte(credJSON))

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
