# todo-ui

todo API（リポジトリのルート）のフロントエンド。Vite + React + TypeScript。

コマンドはすべてこの `ui/` ディレクトリで実行します。

## 動かし方

```bash
npm install
npm run dev      # 開発サーバー（http://localhost:5173）
npm run build    # 型チェック + 本番ビルド（dist/ に出力）
npm run lint     # oxlint
```

## 構成

```
.
├── index.html          ブラウザが最初に読む HTML。<div id="root"> と main.tsx を読み込む
├── src/
│   ├── main.tsx        入口。#root に <App /> を描画する
│   └── App.tsx         ルートコンポーネント
├── public/             そのまま配信される静的ファイル
├── vite.config.ts      Vite の設定
└── tsconfig*.json      TypeScript の設定（app 用 / vite.config 用）
```
