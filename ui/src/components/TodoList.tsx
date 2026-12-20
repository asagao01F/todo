import type { Todo } from '../types/todo'
import TodoItem from './TodoItem'

type TodoListProps = {
  todos: Todo[]
}

// TODO の配列を受け取り、1件ずつ TodoItem で表示するコンポーネント。
function TodoList({ todos }: TodoListProps) {
  if (todos.length === 0) {
    return <p>TODOはありません</p>
  }

  return (
    <ul>
      {/* map で配列の要素を JSX に変換する。
          key は React が「どの要素が追加・削除・並べ替えされたか」を見分けるための目印。
          配列の index ではなく、変わらない一意な値（ここでは id）を使う。 */}
      {todos.map((todo) => (
        <TodoItem key={todo.id} todo={todo} />
      ))}
    </ul>
  )
}

export default TodoList
