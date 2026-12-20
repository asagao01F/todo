import type { Todo } from '../types/todo'

// props（親から受け取る値）の型。コンポーネント名 + Props と名付ける。
type TodoItemProps = {
  todo: Todo
}

// ISO 8601 の文字列を「2026/06/30 21:00」のような表示用の文字列に変換する
// （ブラウザのタイムゾーンで表示される。UTC の 12:00 は日本時間では 21:00）
function formatDateTime(iso: string): string {
  return new Date(iso).toLocaleString('ja-JP', {
    dateStyle: 'short',
    timeStyle: 'short',
  })
}

// TODO 1件を表示するコンポーネント。
// 受け取った todo を表示するだけで、自分では状態（state）を持たない。
function TodoItem({ todo }: TodoItemProps) {
  return (
    <li>
      <span>{todo.completed ? '✅' : '⬜'}</span> <strong>{todo.title}</strong>
      {/* && : 左側が truthy（空文字でない）ときだけ右側を描画する */}
      {todo.description && <p>{todo.description}</p>}
      <p>期限: {formatDateTime(todo.dueDate)}</p>
    </li>
  )
}

export default TodoItem
