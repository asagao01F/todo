import TodoList from './components/TodoList'
import type { Todo } from './types/todo'

// 動作確認用のダミーデータ。あとで GET /todos の結果に置き換える。
const dummyTodos: Todo[] = [
  {
    id: 1,
    title: '買い物に行く',
    description: '牛乳と卵を買う',
    completed: false,
    createdAt: '2026-06-20T01:10:36Z',
    dueDate: '2026-06-30T12:00:00Z',
  },
  {
    id: 2,
    title: 'レポートを提出する',
    completed: true,
    createdAt: '2026-06-21T09:00:00Z',
    dueDate: '2026-06-25T15:00:00Z',
  },
  {
    id: 3,
    title: '部屋の掃除',
    description: '本棚を整理する',
    completed: false,
    createdAt: '2026-06-22T20:30:00Z',
    dueDate: '2026-07-05T10:00:00Z',
  },
]

// 画面全体のルートコンポーネント。ここから少しずつ作っていく。
function App() {
  return (
    <main>
      <h1>TODO</h1>
      <TodoList todos={dummyTodos} />
    </main>
  )
}

export default App
