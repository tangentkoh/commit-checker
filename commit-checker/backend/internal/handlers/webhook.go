package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"commit-guardian/backend/internal/database"
	"commit-guardian/backend/internal/models"
	"commit-guardian/backend/internal/services"

	"github.com/labstack/echo/v4"
)

type WebhookHandler struct {
	aiService *services.AIService
}

func NewWebhookHandler(aiService *services.AIService) *WebhookHandler {
	return &WebhookHandler{aiService: aiService}
}

// 🛡️ GitHub Webhook 署名検証関数
func verifySignature(secret string, body []byte, signature string) bool {
	if signature == "" || secret == "" {
		return true // シークレット未設定時はスキップ（テスト・ローカル用）
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expectedMAC := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expectedMAC), []byte(signature))
}

func (h *WebhookHandler) HandleGitHubWebhook(c echo.Context) error {
	event := c.Request().Header.Get("X-GitHub-Event")
	if event != "push" {
		return c.JSON(http.StatusOK, map[string]string{"message": "Event ignored"})
	}

	// 🛡️ リクエストボディの読み込みとHMAC署名検証
	bodyBytes, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Failed to read body"})
	}

	secret := os.Getenv("GITHUB_WEBHOOK_SECRET")
	signature := c.Request().Header.Get("X-Hub-Signature-256")
	if !verifySignature(secret, bodyBytes, signature) {
		fmt.Println("🚨 [Security Alert] 不正なWebhook署名を検知してブロックしました！")
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid signature"})
	}

	// 読み込んだボディを Go 標準の encoding/json でパース
	var payload models.GitHubPushPayload
	if err := json.Unmarshal(bodyBytes, &payload); err != nil {
		fmt.Printf("⚠️ JSON Unmarshal Error: %v\n", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid payload"})
	}

	username := "test-user"
	if payload.Pusher != nil && payload.Pusher.Name != "" {
		username = payload.Pusher.Name
	}

	repoName := "my-awesome-app"
	if payload.Repository != nil && payload.Repository.Name != "" {
		repoName = payload.Repository.Name
	}

	lastCommitMsg := "進捗の更新"
	if len(payload.Commits) > 0 {
		// 🎯 送信された配列の最後のコミットメッセージを取得
		lastCommitMsg = payload.Commits[len(payload.Commits)-1].Message
	}

	var lastPushedAt time.Time = time.Now()
	if database.DB != nil {
		// 前回の最終コミット時刻を取得（全ユーザーの最新から判定）
		_ = database.DB.QueryRow("SELECT created_at FROM commits ORDER BY created_at DESC LIMIT 1").Scan(&lastPushedAt)
	}

	elapsedMinutes := int(time.Since(lastPushedAt).Minutes())

	// 🎯 デモ用：感情切り替え間隔（0~5分: dere, 5~10分: tsun, 10~15分: akire, 15分~: anshun）
	emotionalStatus := "dere"
	if elapsedMinutes > 15 {
		emotionalStatus = "anshun"
	} else if elapsedMinutes > 10 {
		emotionalStatus = "akire"
	} else if elapsedMinutes > 5 {
		emotionalStatus = "tsun"
	}

	// 1. 模擬Pushのヘッダー指定があれば最優先
	personality := c.Request().Header.Get("X-Personality")

	// 2. 実Push時は、画面で最後に選択されたグローバル性格を取得
	if personality == "" && database.DB != nil {
		personality = database.GetCurrentPersonality()
	}

	// 3. 万が一取得できない場合のフォールバック
	if personality == "" {
		personality = "tsundere"
	}

	// 【デバッグ用】もし特定の性格で固定テストしたい場合は、以下の1行のコメントアウトを解除
	// personality = "british"

	aiMessage := h.aiService.GenerateMessage(personality, emotionalStatus, lastCommitMsg, elapsedMinutes)

	fmt.Printf("\n[🚀 Verified Webhook Processed!]\n  User: %s | Repo: %s\n  Commit: %s\n  Elapsed: %d mins\n  AI (%s/%s): %s\n",
		username, repoName, lastCommitMsg, elapsedMinutes, personality, emotionalStatus, aiMessage)

	if database.DB != nil {
		_, _ = database.DB.Exec("INSERT INTO commits (github_username, message) VALUES ($1, $2)", username, lastCommitMsg)
		_, _ = database.DB.Exec("INSERT INTO ai_logs (github_username, emotional_status, personality, message, repo_name) VALUES ($1, $2, $3, $4, $5)", username, emotionalStatus, personality, aiMessage, repoName)
		_, _ = database.DB.Exec("UPDATE users SET affection_score = LEAST(100, affection_score + 10)")
	}

	return c.JSON(http.StatusOK, map[string]string{
		"status":     "success",
		"ai_message": aiMessage,
	})
}