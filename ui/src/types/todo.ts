// TODO 1件分の型。openapi.yaml の TodoResponse に合わせている。
// API にないフィールドは足さないこと（型と実際のレスポンスがずれる原因になる）。
export type Todo = {
  id: number
  title: string
  // openapi.yaml で required に入っていないので省略可能（?）にしている
  description?: string
  completed: boolean
  // 日時は ISO 8601 形式の文字列で届く（例: "2026-06-30T12:00:00Z"）
  createdAt: string
  dueDate: string
}
