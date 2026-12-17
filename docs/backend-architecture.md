# バックエンド構成・API仕様ドキュメント

本ドキュメントは、[README.md](../README.md) の要件に基づいて実装されたバックエンド全体のアーキテクチャ、サービス間の役割分担、API一覧、およびローカルでの起動・テスト手順をまとめたものです。

---

## 1. サービス構成（マイクロサービス）

既存の `backend/bank` および `backend/account` のモジュール分割方針に合わせ、責務ごとに以下の4サービスで構成しています。

| サービス名 | ディレクトリ | デフォルトポート | 主な責務 |
| :--- | :--- | :--- | :--- |
| **Bank** | `backend/bank` | `8080` | 普通口座（マイナス残高対応）、初期ローン・複利利息、信用スコア管理、不変な通帳履歴（`transactions`）、整合性検算 |
| **Account** | `backend/account` | `8081` | プレイヤー登録・ログイン、ゲームサイクル状態管理、Bank 口座開設・初期ローンの連携、リプレイ制御 |
| **Stock** | `backend/stock` | `8082` | 銘柄マスタ、株価履歴、保有株管理・ポートフォリオ評価、株の売買、2サイクル終了時の全株強制決済・返済・精算 |
| **Economy** | `backend/economy` | `8083` | AI経済エンジン（Gemini API / フォールバックによるニュース要約・AIクジラ注文・価格決定）、定期バッチ、掲示板 |

### システム連携図

```mermaid
flowchart LR
    Client["フロントエンド / クライアント"]
    Account["Account Service (8081)"]
    Bank["Bank Service (8080)"]
    Stock["Stock Service (8082)"]
    Economy["Economy Service (8083)"]
    DB[("PostgreSQL (bank_db)")]
    Gemini["Gemini API (任意)"]

    Client --> Account
    Client --> Bank
    Client --> Stock
    Client --> Economy

    Account -->|"口座開設・初期ローン"| Bank
    Stock -->|"BUY / SELL / REPAYMENT / SETTLE"| Bank
    Economy -->|"注文集計・株価更新・強制決済"| Stock
    Economy -->|"利息加算・ターン進行"| Bank
    Economy -->|"サイクル進行同期"| Account
    Economy -.->|"トレンド解析"| Gemini

    Bank --- DB
    Account --- DB
    Stock --- DB
    Economy --- DB
```

### マイクロサービス分割と統合の選択肢

- **現在の構成（4サービス分割）**
  - 既存の `backend/bank` と `backend/account` が独立した `go.mod` を持ち、内部 HTTP API で連携する前提（[desing.md](../backend/bank/design/銀行/desing.md)）に沿った構成です。
  - 銀行の不変元帳（`bank`）と株式取引（`stock`）、AIバッチ（`economy`）の責務とトランザクション境界を明確に分離できます。
- **小規模運用・プロトタイプ向けに統合する場合の選択肢**
  - **市場系統合案**: `stock` と `economy` を1つのサービスに統合すると、売買注文の集計・株価更新・バッチ処理が単一プロセス・同一 DB トランザクション内で完結します。
  - **モジュラーモノリス案**: 4サービスを単一プロセス・単一ポートにまとめ、内部パッケージとして分離することで、サービス間 HTTP 通信やポート管理を省けます。

---

## 2. ゲームサイクルと処理フロー

```mermaid
sequenceDiagram
    participant P as プレイヤー
    participant A as Account (8081)
    participant B as Bank (8080)
    participant S as Stock (8082)
    participant E as Economy (8083)

    P->>A: POST /api/account/register
    A->>B: 口座開設 (スコア3) & 初期ローン (100万円)
    A-->>P: 登録完了 (ACTIVE, Cycle 0)

    P->>S: POST /api/stock/buy (銘柄・数量)
    S->>B: 買付代金引き落とし (type: BUY)
    S-->>P: 注文完了

    Note over E: 3日ごと（または手動）にバッチ1回目実行
    E->>S: 未集計注文取得 & 株価更新
    E->>B: 利息加算 (10%) & ターン進行
    E->>A: アクティブプレイヤーを Cycle 1 へ

    Note over E: バッチ2回目実行（2サイクル終了）
    E->>S: 株価更新 & 全保有株の強制売却
    S->>B: 売却入金 -> ローン返済 (REPAYMENT) -> 最終精算 (SETTLE)
    B-->>B: 純資産に応じて信用スコア更新 (1で凍結)
```

---

## 3. 主要 API エンドポイント一覧

### Bank Service (`:8080`)
- `GET /api/bank/account/:id/status` — 口座残高・負債・純資産・信用スコア・凍結状態の取得
- `GET /api/bank/account/:id/history` — 通帳の取引履歴一覧取得
- `PATCH /api/bank/account/:id/history/print` — 通帳記帳演出完了（`is_printed = true`）の更新
- `POST /internal/bank-accounts/create` — 口座新規作成
- `POST /internal/bank-accounts/initialize` — 初期ローン（1,000,000円）実行
- `POST /internal/bank-accounts/transaction/execute` — 資金移動（`BUY` / `SELL` / `REPAYMENT` 等、べき等性キー対応）
- `POST /internal/bank-accounts/restart` — 口座を初期状態（ローン100万円・指定スコア・凍結解除）に再作成。台帳には `RESTART` 取引で残高を0に戻した記録を残す
- `POST /internal/bank-accounts/settle` — 最終精算・信用スコア更新
- `POST /internal/bank-accounts/batch/interest` — 複利利息（10%）加算バッチ
- `POST /internal/bank-accounts/batch/advance-turn` — ターン進行バッチ
- `POST /internal/bank-accounts/batch/reconcile` — 口座残高と取引履歴総和の整合性検算バッチ

### Account Service (`:8081`)
- `POST /api/account/register` — プレイヤー登録（銀行口座作成・初期ローン自動実行）
- `POST /api/account/login` — ログイン
- `GET /api/account/:subject_id` — プレイヤー情報＋銀行ステータス取得
- `POST /api/account/:subject_id/replay` — 精算後（またはゲームオーバー時）の次の冒険。毎回、銀行口座をローン100万円・信用スコア3にリスタートし、`attempt` と `best_net_asset` を記録する。投資の途中は拒否
- `POST /internal/account/:subject_id/advance-cycle` — 個別プレイヤーのサイクル進行
- `POST /internal/account/batch/advance-cycle` — アクティブプレイヤー一括サイクル進行

### Stock Service (`:8082`)
- `GET /api/stock/stocks` — 銘柄一覧・現在株価・`city_level` 取得
- `GET /api/stock/stocks/:code` — 銘柄詳細・株価履歴取得
- `GET /api/stock/portfolio/:subject_id` — 保有株・リアルタイム評価額・損益取得
- `POST /api/stock/buy` — 株式購入
- `POST /api/stock/sell` — 株式売却
- `POST /internal/stock/orders/consume-pending` — 未集計のユーザー注文需給サマリ取得
- `POST /internal/stock/prices/update` — 株価・履歴一括更新
- `POST /internal/stock/liquidate/:subject_id` — 個別ユーザーの強制売却・ローン返済・精算
- `POST /internal/stock/liquidate-all` — 全保有ユーザーの強制売却・ローン返済・精算
- `POST /internal/stock/holdings/reset/:subject_id` — 新しい冒険の開始時に保有株を破棄（売却代金なし。account サービスのリプレイから呼ばれる）

### Economy Service (`:8083`)
- `GET /api/economy/news` — AI経済ニュース・株価変動履歴一覧
- `GET /api/board/posts` — 掲示板投稿一覧（プレイヤー投稿＋AIクジラのヒント）
- `POST /api/board/posts` — 掲示板への新規投稿
- `POST /internal/economy/batch/run` — AI経済エンジンバッチの手動実行

---

## 4. Docker Compose での一括起動（推奨）

ルートの `docker-compose.yml` を使用すると、PostgreSQL・マイグレーション・バックエンド4サービス・フロントエンドを一括で起動できます。

```bash
# 全サービスをビルド＆起動
docker compose up -d --build
```

起動後、ブラウザで `http://localhost:5173` にアクセスするとゲーム画面が開きます。

> [!TIP]
> ローカル環境でポート `8080` や `5432` が別プロセスと競合する場合は、環境変数でホスト側のポートを変更して起動できます。
> ```bash
> BANK_PORT=18080 DB_PORT=15432 docker compose up -d --build
> ```

停止する場合:
```bash
docker compose down
```

---

## 5. ローカル環境での個別起動・テスト手順

### 4.1 PostgreSQL の起動とマイグレーション

```bash
cd backend/bank
docker compose up -d db
make migrate-up
```

### 4.2 全サービスのユニットテスト・ビルド

```bash
cd backend
make test
make build
```

ビルドされたバイナリは `backend/bin/`（`bank`, `account`, `stock`, `economy`）に出力されます。

### 4.3 E2E 統合フローテスト

4サービスを起動した状態で、`test/test_full_backend.sh` を実行すると、登録から強制決済・通帳記帳・掲示板までの一連のフローを検証できます。

```bash
# 例: ポートを指定して起動する場合
PORT=18080 ./backend/bin/bank &
PORT=18081 BANK_API_URL=http://localhost:18080 ./backend/bin/account &
PORT=18082 BANK_API_URL=http://localhost:18080 ./backend/bin/stock &
PORT=18083 BANK_API_URL=http://localhost:18080 ACCOUNT_API_URL=http://localhost:18081 STOCK_API_URL=http://localhost:18082 ./backend/bin/economy &

BANK_URL=http://localhost:18080 \
ACCOUNT_URL=http://localhost:18081 \
STOCK_URL=http://localhost:18082 \
ECONOMY_URL=http://localhost:18083 \
bash test/test_full_backend.sh
```

### 4.4 主な環境変数

| 変数名 | 対象サービス | デフォルト値 | 説明 |
| :--- | :--- | :--- | :--- |
| `PORT` | 全サービス | `8080`〜`8083` | 待受ポート番号 |
| `DATABASE_URL` | 全サービス | `postgres://bank_user:bank_pass@localhost:5432/bank_db?sslmode=disable` | PostgreSQL 接続文字列 |
| `BANK_API_URL` | account / stock / economy | `http://localhost:8080` | Bank サービスの URL |
| `STOCK_API_URL` | economy | `http://localhost:8082` | Stock サービスの URL |
| `ACCOUNT_API_URL` | economy | `http://localhost:8081` | Account サービスの URL |
| `GEMINI_API_KEY` | economy | 未設定 | 設定時は Gemini API でニュース・AI注文を生成（未設定時はフォールバック） |
| `GEMINI_MODEL` | economy | `gemini-1.5-flash` | 使用する Gemini モデル名 |
| `ECONOMY_BATCH_INTERVAL_HOURS` | economy | 未設定 | 設定時（例: `72`）に指定時間ごとに経済バッチを自動実行 |
