#!/bin/bash
set -e

ACCOUNT_URL="${ACCOUNT_URL:-http://localhost:8081}"
BANK_URL="${BANK_URL:-http://localhost:8080}"
STOCK_URL="${STOCK_URL:-http://localhost:8082}"
ECONOMY_URL="${ECONOMY_URL:-http://localhost:8083}"

USERNAME="player_$(date +%s)"

echo "=== 1. プレイヤー登録 (Account -> Bank Create & Initialize) ==="
REG_RES=$(curl -s -X POST "$ACCOUNT_URL/api/account/register" \
  -H "Content-Type: application/json" \
  -d "{\"username\": \"$USERNAME\", \"password\": \"pass1234\", \"display_name\": \"テスト太郎\"}")
echo "$REG_RES"

SUBJECT_ID=$(echo "$REG_RES" | python3 -c "import sys,json; print(json.load(sys.stdin)['player']['subject_id'])")
echo "Subject ID: $SUBJECT_ID"

echo "=== 2. 銀行口座ステータス確認 (100万円入金済み) ==="
curl -s "$BANK_URL/api/bank/account/$SUBJECT_ID/status"
echo ""

echo "=== 3. 銘柄一覧取得 ==="
curl -s "$STOCK_URL/api/stock/stocks" | python3 -c "import sys,json; data=json.load(sys.stdin); print([(s['code'], s['current_price']) for s in data])"

echo "=== 4. 株式購入 (SWEETS x 50, ROCKET x 20) ==="
curl -s -X POST "$STOCK_URL/api/stock/buy" \
  -H "Content-Type: application/json" \
  -d "{\"subject_id\": \"$SUBJECT_ID\", \"stock_code\": \"SWEETS\", \"quantity\": 50}"
echo ""
curl -s -X POST "$STOCK_URL/api/stock/buy" \
  -H "Content-Type: application/json" \
  -d "{\"subject_id\": \"$SUBJECT_ID\", \"stock_code\": \"ROCKET\", \"quantity\": 20}"
echo ""

echo "=== 5. ポートフォリオ確認 ==="
curl -s "$STOCK_URL/api/stock/portfolio/$SUBJECT_ID"
echo ""

echo "=== 6. 掲示板へ投稿 ==="
curl -s -X POST "$ECONOMY_URL/api/board/posts" \
  -H "Content-Type: application/json" \
  -d "{\"author_name\": \"テスト太郎\", \"stock_code\": \"ROCKET\", \"content\": \"ロケット株が上がりそう！\"}"
echo ""

echo "=== 7. AI経済エンジン バッチ1回目実行 ==="
curl -s -X POST "$ECONOMY_URL/internal/economy/batch/run" \
  -H "Content-Type: application/json" \
  -d '{"force_liquidate": false}'
echo ""

echo "=== 8. 変動後のポートフォリオ確認 ==="
curl -s "$STOCK_URL/api/stock/portfolio/$SUBJECT_ID"
echo ""

echo "=== 9. AI経済エンジン バッチ2回目実行 (強制決済・精算トリガー) ==="
curl -s -X POST "$ECONOMY_URL/internal/economy/batch/run" \
  -H "Content-Type: application/json" \
  -d '{"force_liquidate": true}'
echo ""

echo "=== 10. 最終銀行ステータス & 通帳履歴確認 ==="
curl -s "$BANK_URL/api/bank/account/$SUBJECT_ID/status"
echo ""
curl -s "$BANK_URL/api/bank/account/$SUBJECT_ID/history" | python3 -c "import sys,json; h=json.load(sys.stdin); print([(x['type'], x['amount'], x['description']) for x in h])"

echo "=== 11. ニュース & 掲示板確認 ==="
curl -s "$ECONOMY_URL/api/economy/news" | python3 -c "import sys,json; n=json.load(sys.stdin); print([(x['cycle'], x['news_summary']) for x in n])"
curl -s "$ECONOMY_URL/api/board/posts" | python3 -c "import sys,json; p=json.load(sys.stdin); print([(x['author_type'], x['content']) for x in p[:5]])"

echo "=== 全E2Eフロー完了 ==="
