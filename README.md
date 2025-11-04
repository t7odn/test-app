# Shift Management Application

シフト作成・管理アプリケーション

## 技術スタック

- **Backend**: Go (Golang)
- **Frontend**: TypeScript + React + Vite

## プロジェクト構成

```
.
├── backend/        # Golang バックエンド
│   ├── main.go
│   ├── handlers/
│   ├── models/
│   └── *_test.go
└── frontend/       # TypeScript フロントエンド
    ├── src/
    └── tests/
```

## セットアップ

### バックエンド

```bash
cd backend
go mod download
go run main.go
```

### フロントエンド

```bash
cd frontend
npm install
npm run dev
```

## テスト実行

### バックエンド

```bash
cd backend
go test ./...
```

### フロントエンド

```bash
cd frontend
npm test
```
