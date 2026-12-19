// アプリの入口。index.html の <div id="root"> に React を描画する。
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import App from './App.tsx'

createRoot(document.getElementById('root')!).render(
  // StrictMode: 開発中だけ追加チェックを行う（本番の動作には影響しない）
  <StrictMode>
    <App />
  </StrictMode>,
)
