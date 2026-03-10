package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

type GitHubPushPayload struct {
	Ref        string `json:"ref"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
	Pusher struct {
		Name string `json:"name"`
	} `json:"pusher"`
}

func main() {
	http.HandleFunc("/push", handleWebhook)

	godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Listening on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Can't read body", http.StatusBadRequest)
		return
	}

	signature := r.Header.Get("X-Hub-Signature-256")
	if !isValidSignature(body, signature, os.Getenv("GITHUB_WEBHOOK_SECRET")) {
		http.Error(w, "Invalid signature", http.StatusUnauthorized)
		return
	}

	var payload GitHubPushPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	name := payload.Pusher.Name
	msg := fmt.Sprintf("*%s just pushed!*\n*Repo:* %s\n*Branch:* %s", name,
		payload.Repository.FullName, payload.Ref)

	sendToSlack(msg)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func isValidSignature(payload []byte, headerSignature string, secret string) bool {
	if headerSignature == "" {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	expectedMAC := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte("sha256="+expectedMAC), []byte(headerSignature))
}

func sendToSlack(text string) {
	slackURL := os.Getenv("SLACK_WEBHOOK_URL")
	if slackURL == "" {
		log.Println("Slack URL not set, skipping...")
		return
	}

	payload := map[string]string{"text": text}
	jsonBuf, _ := json.Marshal(payload)

	resp, err := http.Post(slackURL, "application/json", bytes.NewBuffer(jsonBuf))
	if err != nil {
		log.Printf("Error sending to Slack: %v\n", err)
		return
	}
	defer resp.Body.Close()
}
