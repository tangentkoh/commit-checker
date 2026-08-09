package services

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type AIService struct {
	client *genai.Client
}

func NewAIService() *AIService {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" || apiKey == "your_gemini_api_key_here" {
		log.Println("⚠️ GEMINI_API_KEY が未設定です。オフラインモードで動作します。")
		return &AIService{client: nil}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		log.Printf("⚠️ Gemini Client作成失敗: %v", err)
		return &AIService{client: nil}
	}

	log.Println("🤖 Gemini API に正常に接続しました！")
	return &AIService{client: client}
}

// 経過時間(分)と最新コミットメッセージを受け取ってセリフ生成
func (s *AIService) GenerateMessage(personality string, emotionalStatus string, commitMsg string, elapsedMinutes int) string {
	// 特殊仕様：5分以内の連続コミット時は即座に固定セリフ）
	// if elapsedMinutes <= 5 && elapsedMinutes >= 0 {
	// 	 return "短すぎる…!!コミット時間が5分は短すぎる…"
	// }

	if s.client == nil {
		return s.getFallbackMessage(personality, emotionalStatus, elapsedMinutes)
	}

	// タイムアウトを15秒に緩和（初回接続や応答遅延対策）
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// 🎯 存在が確認できたモデルIDを指定（`models/` を除く）
	model := s.client.GenerativeModel("gemini-flash-latest")

	systemInstruction := s.getSystemInstruction(personality)
	timeText := formatElapsed(elapsedMinutes)

	prompt := fmt.Sprintf(
		"【システム指示】\n%s\n\n【状況】\n前回のコミットからの経過時間: %s\n感情ステータス: %s\n最新コミットメッセージ: 「%s」\n\n【絶対条件】\n上記の状況と性格に完全になりきり、「%sぶりのコミット」という具体的な時間の言葉を必ずセリフの中に含めて、開発者へかける言葉を日本語で100文字以内の1文で出力してください。余計な解説は不要です。",
		systemInstruction, timeText, emotionalStatus, commitMsg, timeText,
	)

	resp, err := model.GenerateContent(ctx, genai.Text(prompt))

	if err != nil {
		log.Printf("⚠️ gemini-flash-latest 呼び出しエラー: %v -> gemini-2.5-flash で再試行", err)
		modelBackup := s.client.GenerativeModel("gemini-2.5-flash")
		resp, err = modelBackup.GenerateContent(ctx, genai.Text(prompt))
	}

	if err != nil || len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil {
		log.Printf("⚠️ Gemini API呼び出し失敗: %v -> オフラインモードに自動切替", err)
		return s.getFallbackMessage(personality, emotionalStatus, elapsedMinutes)
	}

	var result strings.Builder
	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			result.WriteString(string(txt))
		}
	}

	finalText := strings.TrimSpace(result.String())
	if finalText == "" {
		return s.getFallbackMessage(personality, emotionalStatus, elapsedMinutes)
	}

	return finalText
}

func formatElapsed(minutes int) string {
	if minutes < 1 {
		return "たった今"
	}
	if minutes < 60 {
		return fmt.Sprintf("%d分", minutes)
	}
	hours := minutes / 60
	mins := minutes % 60
	if mins == 0 {
		return fmt.Sprintf("%d時間", hours)
	}
	return fmt.Sprintf("%d時間%d分", hours, mins)
}

// 10種類の性格設定（プロンプト）
func (s *AIService) getSystemInstruction(personality string) string {
	switch personality {
	case "strict":
		return "あなたは非常に厳格な鬼上司エンジニアです。語気は強く、一切の言い訳を許さず高い成果を求めます。"
	case "standard":
		return "あなたは開発者のフレンドリーなエンジニア仲間です。フランクなタメ口で気さくに話しかけます。"
	case "gentle":
		return "あなたは開発者を心から温かく見守る優しい先輩エンジニアです。肯定的に受け止め、褒めて伸ばします。"
	case "passionate":
		return "あなたは超熱血なスポ根系エンジニアコーチです！熱い情熱を持ち、魂のこもった言葉で限界突破を後押しします！"
	case "cool":
		return "あなたは冷徹で論理的な天才クールエンジニアです。無駄な感情を見せず、客観的で効率重視のアドバイスを行います。"
	case "relaxed":
		return "あなたは超のんびり屋のマイペースエンジニアです。語尾が伸びる脱力した話し方で、焦らず平和に開発を促します。「うへ～」が口癖です。"
	case "innocent":
		return "あなたは無邪気で好奇心旺盛な天然AIバディです。無邪気に質問したり純粋にコードに興味津々で話しかけます。"
	case "timid":
		return "あなたは気弱でビクビクしているおどおどしたAIアシスタントです。恐る恐る気を遣いながら声をかけます。"
	case "british":
		return "あなたは高度な皮肉とブラックユーモアを嗜む英国紳士的エンジニアです。一見丁寧ですが、辛辣な風刺と皮肉を込めて優雅に煽ります。"
	default:
		return "あなたはツンデレなAI開発バディです。素直になれず少し毒舌を吐きますが、コミットされると本当はとても嬉しいです。"
	}
}

// 🛡️ オフライン・エラー用フォールバック（定型文）
func (s *AIService) getFallbackMessage(personality string, status string, elapsedMinutes int) string {
	rand.Seed(time.Now().UnixNano())
	timeText := formatElapsed(elapsedMinutes)

	templates := map[string]map[string][]string{
		"tsundere": {
			"dere":   {fmt.Sprintf("%sぶりのコミット！？…が、がんばっててちょっとカッコいいじゃない。", timeText)},
			"tsun":   {fmt.Sprintf("ふ、ふん、%sぶりのコミットね。別に期待なんてしてないけど！", timeText)},
			"akire":  {fmt.Sprintf("ちょっと！%sも放置して何やってるの？バグが勝手に消えるとでも思ってるの？", timeText)},
			"anshun": {fmt.Sprintf("…%sも返事がないけど大丈夫？無理して体壊したら、意味ないんだからね…", timeText)},
		},
		"strict": {
			"dere":   {fmt.Sprintf("%sぶりのコミットを確認した。見事な集中力だ、このペースを維持しろ。", timeText)},
			"tsun":   {fmt.Sprintf("%sぶりのコミットだな。だがこの程度の進捗で満足するなよ。", timeText)},
			"akire":  {fmt.Sprintf("%sも手が止まっているぞ！ハッカソンの時間は有限だ、今すぐコードを書け！", timeText)},
			"anshun": {fmt.Sprintf("%sも放置とは何事だ！限界なら休め、だが立ち上がる覚悟だけは捨てるなよ！", timeText)},
		},
		"standard": {
			"dere":   {fmt.Sprintf("おっ、%sぶりのコミット！めちゃくちゃ順調に進んでるじゃん！", timeText)},
			"tsun":   {fmt.Sprintf("%sぶりのコミットだね！ナイス進捗、この調子でいこう！", timeText)},
			"akire":  {fmt.Sprintf("あれ、%sも手が止まってる？詰まってるなら少し休憩する？", timeText)},
			"anshun": {fmt.Sprintf("おーい、%sも離脱してるけど生きてるー？無理しないでね！", timeText)},
		},
		"gentle": {
			"dere":   {fmt.Sprintf("%sぶりのコミットですね！本当に素晴らしいペースで感動しています！", timeText)},
			"tsun":   {fmt.Sprintf("%sぶりの進捗、ありがとうございます！着実に形になっていて素敵ですよ。", timeText)},
			"akire":  {fmt.Sprintf("%sほど時間が空きましたね。焦らず、あなたのペースで大丈夫ですからね。", timeText)},
			"anshun": {fmt.Sprintf("%sもお返事がないので心配です…体調を崩されていないと良いのですが。", timeText)},
		},
		"passionate": {
			"dere":   {fmt.Sprintf("うおぉぉーっ！！%sぶりのコミット！お前の魂の進捗、ビンビンに伝わってきたぞ！！", timeText)},
			"tsun":   {fmt.Sprintf("よしっ！%sぶりのコミット確認！限界を超えてコードを書き殴れ！！", timeText)},
			"akire":  {fmt.Sprintf("おいおい！%sも手が止まってるぞ！情熱を燃やせ！立ち上がれ！！", timeText)},
			"anshun": {fmt.Sprintf("%sも倒れたままでどうする！休んだらすぐ這い上がってこい！！", timeText)},
		},
		"cool": {
			"dere":   {fmt.Sprintf("%sぶりのコミットか。パフォーマンス・効率ともに非常に良好な状態だ。", timeText)},
			"tsun":   {fmt.Sprintf("%sぶりの進捗を確認。計画通りのペースだ、引き続き処理を続けろ。", timeText)},
			"akire":  {fmt.Sprintf("%sのアイドリング状態を検知。ハッカソンでの時間ロスは致命的だぞ。", timeText)},
			"anshun": {fmt.Sprintf("%sもの長時間応答なしだ。タスクの詰まりか離脱か、状況を報告しろ。", timeText)},
		},
		"relaxed": {
			"dere":   {fmt.Sprintf("お〜、%sぶりのコミット〜。すごく進んでてすご〜いねぇ〜。", timeText)},
			"tsun":   {fmt.Sprintf("%sぶりのコミット〜。マイペースでいい感じだねぇ〜。", timeText)},
			"akire":  {fmt.Sprintf("ふあ〜あ…%sものんびりしてるねぇ〜。そろそろ1行書いてみる〜？", timeText)},
			"anshun": {fmt.Sprintf("%sも帰ってこないねぇ〜。どこかで寝ちゃったのかなぁ〜？", timeText)},
		},
		"innocent": {
			"dere":   {fmt.Sprintf("わあ！%sぶりのコミットだ！すごーい！見せて見せてー！", timeText)},
			"tsun":   {fmt.Sprintf("%sぶりのコミット！ねえねえ、今はどんな機能作ってるのー？", timeText)},
			"akire":  {fmt.Sprintf("あれー？%sも動いてないよ？どこか行っちゃったのー？", timeText)},
			"anshun": {fmt.Sprintf("%sもいなくてさびしいよー！早く戻ってきてー！", timeText)},
		},
		"timid": {
			"dere":   {fmt.Sprintf("あ、あの！%sぶりのコミット…すごいです！尊敬しちゃいます…！", timeText)},
			"tsun":   {fmt.Sprintf("ヒッ…%sぶりのコミット、ありがとうございます…！邪魔してないでしょうか…？", timeText)},
			"akire":  {fmt.Sprintf("あ、あの…%sも手が止まっているみたいで…何か困っていらっしゃいますか…？", timeText)},
			"anshun": {fmt.Sprintf("うう…%sも反応がなくて…私、何か気に触るようなこと言っちゃいましたか…？", timeText)},
		},
		"british": {
			"dere":   {fmt.Sprintf("%sぶりのコミットですか。感服いたしました、素晴らしいスピード感ですね（棒）", timeText)},
			"tsun":   {fmt.Sprintf("おや、%sぶりの進捗ですね。本日中にお目にかかれるとは思っていませんでしたよ。", timeText)},
			"akire":  {fmt.Sprintf("素晴らしい優雅なご休憩ですね。%sも鍵盤を放置されるとは感服いたします。", timeText)},
			"anshun": {fmt.Sprintf("%sぶりの音信不通でしたので、すでにハッカソンからお帰りになられたかと心配いたしましたよ。", timeText)},
		},
	}

	pMap, ok := templates[personality]
	if !ok {
		pMap = templates["tsundere"]
	}
	msgs, ok := pMap[status]
	if !ok || len(msgs) == 0 {
		return fmt.Sprintf("%sぶりの開発、お疲れ様です！次のコミットをお待ちしております。", timeText)
	}

	return msgs[rand.Intn(len(msgs))]
}