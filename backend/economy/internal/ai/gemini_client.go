package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github/t-takamichi/fintech-game/backend/economy/internal/domain"
)

type TrendAnalyzer interface {
	AnalyzeAndDecide(ctx context.Context, cycle int, stocks []domain.StockSnapshot) (*domain.AIScenarioResult, error)
}

type geminiAnalyzer struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewTrendAnalyzer(apiKey, model string) TrendAnalyzer {
	if model == "" {
		model = "gemini-1.5-flash"
	}
	return &geminiAnalyzer{
		apiKey:     apiKey,
		model:      model,
		httpClient: &http.Client{Timeout: 20 * time.Second},
	}
}

func (g *geminiAnalyzer) AnalyzeAndDecide(ctx context.Context, cycle int, stocks []domain.StockSnapshot) (*domain.AIScenarioResult, error) {
	if g.apiKey != "" {
		if res, err := g.callGemini(ctx, cycle, stocks); err == nil {
			res.UsedAI = true
			return res, nil
		}
	}
	return g.fallbackScenario(cycle, stocks), nil
}

func (g *geminiAnalyzer) callGemini(ctx context.Context, cycle int, stocks []domain.StockSnapshot) (*domain.AIScenarioResult, error) {
	stockLines := make([]string, 0, len(stocks))
	for _, s := range stocks {
		stockLines = append(stockLines, fmt.Sprintf("- %s (%s, カテゴリ:%s, 現在株価:%d円)", s.Code, s.Name, s.Category, s.CurrentPrice))
	}

	prompt := fmt.Sprintf(`あなたは金融教育ゲームの「AIクジラ（機関投資家）」兼「こども経済ニュース記者」です。
現在のサイクルは第%d回です。現実世界の最近のトレンドを踏まえ、以下の銘柄について経済ニュースと売買注文を決定してください。

銘柄一覧:
%s

必ず以下のJSON形式のみで出力してください（Markdownのコードブロックは不要）:
{
  "news_summary": "小学生にもわかる経済ニュースの要約（60文字以内）",
  "board_hint": "掲示板に投稿する次の流行の予兆コメント（50文字以内）",
  "decisions": [
    {
      "stock_code": "銘柄コード",
      "action": "BUY または SELL または HOLD",
      "whale_order_qty": 150,
      "reason": "15文字以内の摘要テキスト"
    }
  ]
}
注意: whale_order_qty は BUY なら正の整数(50〜300)、SELL なら負の整数(-300〜-50)、HOLD なら 0 にしてください。`, cycle, strings.Join(stockLines, "\n"))

	reqBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]string{
					{"text": prompt},
				},
			},
		},
		"generationConfig": map[string]interface{}{
			"responseMimeType": "application/json",
		},
	}

	b, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", g.model, g.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("gemini API error (%d): %s", resp.StatusCode, string(body))
	}

	var raw struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}
	if len(raw.Candidates) == 0 || len(raw.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("empty gemini response")
	}

	text := strings.TrimSpace(raw.Candidates[0].Content.Parts[0].Text)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	text = strings.TrimSpace(text)

	var result domain.AIScenarioResult
	if err := json.Unmarshal([]byte(text), &result); err != nil {
		return nil, err
	}
	if len(result.Decisions) == 0 {
		return nil, fmt.Errorf("no decisions parsed from gemini")
	}
	return &result, nil
}

func (g *geminiAnalyzer) fallbackScenario(cycle int, stocks []domain.StockSnapshot) *domain.AIScenarioResult {
	type template struct {
		news   string
		hint   string
		action string
		qty    int64
		reason string
	}

	presets := map[string][]template{
		"SWEETS": {
			{news: "新発売のキラキラグミがSNSで大バズり！", hint: "お菓子売り場に行列ができてるよ！", action: "BUY", qty: 180, reason: "グミ大流行で上昇"},
			{news: "お菓子工場の材料費が少し高くなったみたい。", hint: "砂糖の値段が上がってるって噂…", action: "SELL", qty: -80, reason: "材料費高騰で下落"},
		},
		"GAME": {
			{news: "世界中で大人気の新作ゲームが発表されました！", hint: "ゲーム会社の発表に注目が集まってる！", action: "BUY", qty: 220, reason: "新作ゲーム発表"},
			{news: "ゲームの発売が少しだけ延期になったよ。", hint: "開発に時間がかかってるみたい", action: "SELL", qty: -100, reason: "発売延期で下落"},
		},
		"ROCKET": {
			{news: "月旅行ロケットのテスト打ち上げが大成功！", hint: "宇宙関連のニュースが熱いぞ！", action: "BUY", qty: 250, reason: "打ち上げ大成功"},
			{news: "台風の影響で打ち上げスケジュールを見直し。", hint: "お天気が回復するのを待ってるよ", action: "HOLD", qty: 0, reason: "打ち上げ様子見"},
		},
		"ROBOT": {
			{news: "おてつだいAIロボットが学校の授業に導入決定！", hint: "AIロボットの注文が殺到中らしい！", action: "BUY", qty: 160, reason: "学校導入で好調"},
			{news: "ロボットのアップデートで人気がさらに拡大中。", hint: "みんなロボットに興味津々だね", action: "BUY", qty: 120, reason: "AI技術が進化"},
		},
		"ICE": {
			{news: "季節外れの暑さで冷たいアイスが飛ぶように売れてます！", hint: "気温が上がるとアイスが売れるよ！", action: "BUY", qty: 200, reason: "猛暑でアイス急増"},
			{news: "涼しい日が続いてアイスは少しお休みモード。", hint: "そろそろ次の新フレーバー待ちかな", action: "SELL", qty: -90, reason: "気温低下で減少"},
		},
	}

	decisions := make([]domain.AIStockDecision, 0, len(stocks))
	var topNews, topHint string

	for i, s := range stocks {
		list, ok := presets[s.Code]
		if !ok {
			decisions = append(decisions, domain.AIStockDecision{
				StockCode:     s.Code,
				Action:        "HOLD",
				WhaleOrderQty: 0,
				Reason:        "市場の様子見",
			})
			continue
		}
		idx := (cycle + i) % len(list)
		t := list[idx]
		decisions = append(decisions, domain.AIStockDecision{
			StockCode:     s.Code,
			Action:        t.action,
			WhaleOrderQty: t.qty,
			Reason:        t.reason,
		})
		if topNews == "" {
			topNews = t.news
			topHint = t.hint
		}
	}

	if topNews == "" {
		topNews = "市場全体が活発に動いています！"
		topHint = "AIクジラが次のトレンドを探しているよ"
	}

	return &domain.AIScenarioResult{
		NewsSummary: topNews,
		BoardHint:   topHint,
		Decisions:   decisions,
		UsedAI:      false,
	}
}
