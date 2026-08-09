package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"commit-guardian/backend/internal/database"
	"commit-guardian/backend/internal/models"

	"github.com/labstack/echo/v4"
)

type StatusHandler struct{}

func NewStatusHandler() *StatusHandler {
	return &StatusHandler{}
}

// 🎯 性格変更をDBに即時保存するAPI
func (h *StatusHandler) UpdatePersonality(c echo.Context) error {
	var body struct {
		Personality string `json:"personality"`
	}
	if err := c.Bind(&body); err != nil || body.Personality == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	if database.DB != nil {
		_ = database.SetCurrentPersonality(body.Personality)
		_, _ = database.DB.Exec(`
			INSERT INTO users (github_username, affection_score, personality, updated_at)
			VALUES ('test-user', 50, $1, NOW())
			ON CONFLICT (github_username) DO UPDATE SET personality = EXCLUDED.personality, updated_at = NOW()`,
			body.Personality,
		)
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "success", "personality": body.Personality})
}

func (h *StatusHandler) ResetAffectionScore(c echo.Context) error {
	if database.DB != nil {
		_, _ = database.DB.Exec("UPDATE users SET affection_score = 0")
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "success", "affection_score": "0"})
}

func (h *StatusHandler) GetStatus(c echo.Context) error {
	username := c.QueryParam("username")
	if username == "" {
		username = "test-user"
	}
	repo := c.QueryParam("repo")

	var score int = 0
	dbPersonality := database.GetCurrentPersonality()

	if database.DB != nil {
		err := database.DB.QueryRow("SELECT affection_score FROM users LIMIT 1").Scan(&score)
		if err == sql.ErrNoRows {
			// 初期値を 0 でインサート
			_, _ = database.DB.Exec("INSERT INTO users (github_username, affection_score, personality) VALUES ($1, 0, $2)", username, dbPersonality)
		}
	}

	var latestMessage string
	var emotionalStatus string = "tsun"
	var lastPushedAt time.Time = time.Now()

	if database.DB != nil {
		var err error
		if repo != "" {
			err = database.DB.QueryRow(
				"SELECT message, emotional_status, created_at FROM ai_logs WHERE repo_name = $1 ORDER BY created_at DESC LIMIT 1",
				repo,
			).Scan(&latestMessage, &emotionalStatus, &lastPushedAt)
		} else {
			err = database.DB.QueryRow(
				"SELECT message, emotional_status, created_at FROM ai_logs ORDER BY created_at DESC LIMIT 1",
			).Scan(&latestMessage, &emotionalStatus, &lastPushedAt)
		}

		if err == sql.ErrNoRows || err != nil {
			latestMessage = "コミットを待っています！コードを書いてPushしてください！"
		}
	}

	elapsedMinutes := int(time.Since(lastPushedAt).Minutes())
	timeFormatted := formatTime(elapsedMinutes)

	return c.JSON(http.StatusOK, models.StatusResponse{
		Username:         username,
		AffectionScore:   score,
		EmotionalStatus:  emotionalStatus,
		LatestMessage:    latestMessage,
		LastPushedAt:     lastPushedAt,
		MinutesSincePush: elapsedMinutes,
		TimeFormatted:    timeFormatted,
		Personality:      dbPersonality,
	})
}

func formatTime(minutes int) string {
	if minutes < 1 {
		return "たった今"
	}
	if minutes < 60 {
		return fmt.Sprintf("%d分前", minutes)
	}
	hours := minutes / 60
	mins := minutes % 60
	if mins == 0 {
		return fmt.Sprintf("%d時間前", hours)
	}
	return fmt.Sprintf("%d時間%d分前", hours, mins)
}