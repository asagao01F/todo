package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"todo/base/model"
	"todo/base/usecase"
)

type TodoHandler struct {
	todoUsecase usecase.TodoUsecaseInterface
}

func NewTodoHandler(u usecase.TodoUsecaseInterface) *TodoHandler {
	return &TodoHandler{todoUsecase: u}
}

// -----------------------------------------------------------------------------
// 1. Create: POST /todos
// -----------------------------------------------------------------------------
func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var req CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "不正なリクエスト形式です", nil)
		return
	}

	// dueDate は必須。省略されると JSON デコード後はゼロ値になるため、ここで弾く
	if req.DueDate.IsZero() {
		h.respondWithError(w, http.StatusBadRequest, "dueDate は必須です", nil)
		return
	}

	var desc string
	if req.Description != nil {
		desc = *req.Description
	}

	// 【変更】ビジネスロジックとDB保存はUsecaseに丸投げする
	todo, err := h.todoUsecase.CreateTodo(r.Context(), req.Title, desc, req.AccountId, req.DueDate)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "データの保存に失敗しました", []string{err.Error()})
		return
	}

	// Usecaseから戻ってきた model.Todo を OpenAPIのレスポンス型に変換
	res := TodoResponse{
		Id:          int64(todo.ID),
		Title:       todo.Title,
		DueDate:     todo.DueDate,
		Description: req.Description,
		Completed:   todo.IsCompleted,
		CreatedAt:   todo.CreatedAt,
	}

	h.respondWithJSON(w, http.StatusCreated, res)
}

// -----------------------------------------------------------------------------
// 2. Read (List): GET /todos  ★新規追加
// -----------------------------------------------------------------------------
// ※ 第3引数の params には oapi-codegen によりクエリパラメータ（GetTodoListParams）が自動パースされて入ります
func (h *TodoHandler) GetTodoList(w http.ResponseWriter, r *http.Request, params GetTodoListParams) {
	// クエリパラメータからオプショナルな accountId を安全に抽出
	var accountId *int64
	if params.AccountId != nil {
		accountId = params.AccountId
	}

	// 【紐付け】Usecase 側に FetchTodoList(ctx, accountId) のような一覧取得メソッドがある想定です
	todos, err := h.todoUsecase.FetchTodoList(r.Context(), accountId)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "TODO一覧の取得に失敗しました", []string{err.Error()})
		return
	}

	// スライスが空だった場合に JSON で null ではなく [] を返却するための初期化
	res := make([]TodoResponse, 0, len(todos))

	// model.Todo のスライスを OpenAPI のレスポンス配列にマッピング
	for _, todo := range todos {
		// ループ内でのアドレス固定化と nil チェック対策
		todoItem := todo
		var descPtr *string
		if todoItem.Description != "" {
			descPtr = &todoItem.Description
		}

		res = append(res, TodoResponse{
			Id:          int64(todoItem.ID),
			Title:       todoItem.Title,
			Description: descPtr,
			Completed:   todoItem.IsCompleted,
			CreatedAt:   todoItem.CreatedAt,
			DueDate:     todoItem.DueDate,
		})
	}

	h.respondWithJSON(w, http.StatusOK, res)
}

// -----------------------------------------------------------------------------
// 2. Read (Single): GET /todos/{id}
// -----------------------------------------------------------------------------
func (h *TodoHandler) GetTodoById(w http.ResponseWriter, r *http.Request, id int64) {
	// 【変更】スタブを排し、Usecaseから本物のデータを取得する
	todo, err := h.todoUsecase.GetTodoByID(r.Context(), uint(id))
	if err != nil {
		// 簡易的に404エラー。必要に応じてエラー内容でステータスコードを分岐してください
		h.respondWithError(w, http.StatusNotFound, "指定されたタスクが見つかりません", []string{err.Error()})
		return
	}

	// OpenAPIレスポンス型へのマッピング（DueDate を含む全項目を詰める）
	h.respondWithJSON(w, http.StatusOK, toTodoResponse(todo))
}

// UpdateTodo は PATCH /todos/{id} を処理し、指定したIDのTODOを部分更新します。
func (h *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request, id int64) {
	if id <= 0 {
		h.respondWithError(w, http.StatusBadRequest, "IDは1以上の整数で指定してください", nil)
		return
	}

	var req UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "不正なリクエスト形式です", []string{err.Error()})
		return
	}

	todo, err := h.todoUsecase.UpdateTodo(r.Context(), uint(id), usecase.TodoUpdateInput{
		Title:       req.Title,
		Description: req.Description,
		DueDate:     req.DueDate,
		Completed:   req.Completed,
	})
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrTodoNotFound):
			h.respondWithError(w, http.StatusNotFound, "指定されたタスクが見つかりません", nil)
		case errors.Is(err, usecase.ErrEmptyTodoTitle):
			h.respondWithError(w, http.StatusBadRequest, "タイトルは空にできません", nil)
		default:
			h.respondWithError(w, http.StatusInternalServerError, "TODOの更新に失敗しました", []string{err.Error()})
		}
		return
	}

	h.respondWithJSON(w, http.StatusOK, toTodoResponse(todo))
}

// DeleteTodo は DELETE /todos/{id} を処理し、指定したIDのTODOを削除します。
// 成功時は 204 No Content を返します（ボディなし）。
func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request, id int64) {
	if id <= 0 {
		h.respondWithError(w, http.StatusBadRequest, "IDは1以上の整数で指定してください", nil)
		return
	}

	if err := h.todoUsecase.DeleteTodo(r.Context(), uint(id)); err != nil {
		if errors.Is(err, usecase.ErrTodoNotFound) {
			h.respondWithError(w, http.StatusNotFound, "指定されたタスクが見つかりません", nil)
			return
		}
		h.respondWithError(w, http.StatusInternalServerError, "TODOの削除に失敗しました", []string{err.Error()})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// toTodoResponse は model.Todo を OpenAPI のレスポンス型に変換します。
// 説明が空の場合は description を省略します。
func toTodoResponse(todo *model.Todo) TodoResponse {
	var desc *string
	if todo.Description != "" {
		d := todo.Description
		desc = &d
	}
	return TodoResponse{
		Id:          int64(todo.ID),
		Title:       todo.Title,
		Description: desc,
		Completed:   todo.IsCompleted,
		CreatedAt:   todo.CreatedAt,
		DueDate:     todo.DueDate,
	}
}

// -----------------------------------------------------------------------------
// 共通ヘルパー関数
// -----------------------------------------------------------------------------

func (h *TodoHandler) respondWithJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (h *TodoHandler) respondWithError(w http.ResponseWriter, status int, message string, details []string) {
	res := ErrorResponse{
		Message: message,
	}
	if details != nil {
		res.Details = &details
	}
	h.respondWithJSON(w, status, res)
}
