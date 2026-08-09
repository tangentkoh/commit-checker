package models

import "time"

type GitHubPushPayload struct {
	Ref        string          `json:"ref"`
	Repository *RepoInfo       `json:"repository,omitempty"`
	Pusher     *PusherInfo     `json:"pusher,omitempty"`
	Commits    []CommitPayload `json:"commits"`
}

type RepoInfo struct {
	Name string `json:"name"`
}

type PusherInfo struct {
	Name string `json:"name"`
}

type CommitPayload struct {
	ID        string    `json:"id"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

// 経過時間と人間が読みやすい文字列を追加
type StatusResponse struct {
	Username          string    `json:"username"`
	AffectionScore    int       `json:"affection_score"`
	EmotionalStatus   string    `json:"emotional_status"`
	LatestMessage     string    `json:"latest_message"`
	LastPushedAt      time.Time `json:"last_pushed_at"`
	MinutesSincePush  int       `json:"minutes_since_push"`   // 経過分数
	TimeFormatted     string    `json:"time_formatted"`       // 例: "15分ぶり", "3時間20分ぶり"
	Personality       string    `json:"personality"`
}