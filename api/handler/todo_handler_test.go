package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"todo/base/model"
	"todo/base/usecase"
)

// 1. Usecaseのインターフェースを満たすテスト用のモック構造体を定義
type mockTodoUsecase struct {
	// テストケースごとに期待する戻り値を外からコントロールするためのフィールド
	fakeCreateTodoFn    func(ctx context.Context, title string, description string, accountId *int64, dueDate time.Time) (*model.Todo, error)
	fakeGetTodoByIDFn   func(ctx context.Context, id uint) (*model.Todo, error)
	fakeFetchTodoListFn func(ctx context.Context, accountId *int64) ([]*model.Todo, error)
	fakeUpdateTodoFn    func(ctx context.Context, id uint, input usecase.TodoUpdateInput) (*model.Todo, error)
	fakeDeleteTodoFn    func(ctx context.Context, id uint) error
}

func (m *mockTodoUsecase) CreateTodo(ctx context.Context, title string, description string, accountId *int64, dueDate time.Time) (*model.Todo, error) {
	return m.fakeCreateTodoFn(ctx, title, description, accountId, dueDate)
}

func (m *mockTodoUsecase) GetTodoByID(ctx context.Context, id uint) (*model.Todo, error) {
	return m.fakeGetTodoByIDFn(ctx, id)
}

func (m *mockTodoUsecase) FetchTodoList(ctx context.Context, accountId *int64) ([]*model.Todo, error) {
	return m.fakeFetchTodoListFn(ctx, accountId)
}

func (m *mockTodoUsecase) UpdateTodo(ctx context.Context, id uint, input usecase.TodoUpdateInput) (*model.Todo, error) {
	return m.fakeUpdateTodoFn(ctx, id, input)
}

func (m *mockTodoUsecase) DeleteTodo(ctx context.Context, id uint) error {
	return m.fakeDeleteTodoFn(ctx, id)
}

// -----------------------------------------------------------------------------
// CreateTodo (POST /todos) のテスト
// -----------------------------------------------------------------------------
func TestTodoHandler_CreateTodo(t *testing.T) {
	t.Run("成功: 正しいリクエストが送られた場合、201 Createdと作成データを返すこと", func(t *testing.T) {
		// モックの振る舞いを定義
		mockUc := &mockTodoUsecase{
			fakeCreateTodoFn: func(ctx context.Context, title string, description string, accountId *int64, dueDate time.Time) (*model.Todo, error) {
				return &model.Todo{
					ID:          123,
					AccountId:   accountId,
					Title:       title,
					Description: description,
					IsCompleted: false,
					CreatedAt:   time.Now(),
					DueDate:     dueDate,
				}, nil
			},
		}
		handler := NewTodoHandler(mockUc)

		// 擬似リクエストボディの作成
		desc := "テスト詳細"
		now := time.Now()
		reqBody := CreateTodoRequest{
			Title:       "テストタスク",
			Description: &desc,
			AccountId:   &[]int64{1}[0],
			DueDate:     now,
		}
		bodyBytes, _ := json.Marshal(reqBody)

		req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBuffer(bodyBytes))
		rec := httptest.NewRecorder()

		handler.CreateTodo(rec, req)

		// ステータスコードの検証
		if rec.Code != http.StatusCreated {
			t.Errorf("expected status 201, got %d", rec.Code)
		}

		// レスポンスボディの検証
		var res TodoResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}

		if res.Id != 123 || res.Title != "テストタスク" || *res.Description != "テスト詳細" || res.Completed != false {
			t.Errorf("unexpected response: %+v", res)
		}
	})

	t.Run("失敗: 不正なJSON形式データが送られた場合、400 Bad Requestを返すこと", func(t *testing.T) {
		mockUc := &mockTodoUsecase{} // 内部の関数は呼ばれないので空でOK
		handler := NewTodoHandler(mockUc)

		// 壊れたJSONデータを送信
		req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBufferString("{invalid-json"))
		rec := httptest.NewRecorder()

		handler.CreateTodo(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rec.Code)
		}

		var res ErrorResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &res)
		if res.Message != "不正なリクエスト形式です" {
			t.Errorf("unexpected error message: %s", res.Message)
		}
	})

	t.Run("失敗: dueDateが省略された場合、panicせず400 Bad Requestを返すこと", func(t *testing.T) {
		mockUc := &mockTodoUsecase{} // Usecase は呼ばれないので空でOK
		handler := NewTodoHandler(mockUc)

		req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBufferString(`{"title": "期限なしタスク"}`))
		rec := httptest.NewRecorder()

		handler.CreateTodo(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rec.Code)
		}

		var res ErrorResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &res)
		if res.Message != "dueDate は必須です" {
			t.Errorf("unexpected error message: %s", res.Message)
		}
	})

	t.Run("失敗: Usecase側でエラー（保存失敗など）が起きた場合、500 Internal Server Errorを返すこと", func(t *testing.T) {
		mockUc := &mockTodoUsecase{
			fakeCreateTodoFn: func(ctx context.Context, title string, description string, accountId *int64, dueDate time.Time) (*model.Todo, error) {
				return nil, errors.New("database breakdown")
			},
		}
		handler := NewTodoHandler(mockUc)

		now := time.Now()

		reqBody := CreateTodoRequest{Title: "エラータスク", AccountId: &[]int64{1}[0], DueDate: now}
		bodyBytes, _ := json.Marshal(reqBody)

		req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBuffer(bodyBytes))
		rec := httptest.NewRecorder()

		handler.CreateTodo(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("expected status 500, got %d", rec.Code)
		}

		var res ErrorResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &res)
		if res.Message != "データの保存に失敗しました" || res.Details == nil || (*res.Details)[0] != "database breakdown" {
			t.Errorf("unexpected error response: %+v", res)
		}
	})
}

// -----------------------------------------------------------------------------
// GetTodoById (GET /todos/{id}) のテスト
// -----------------------------------------------------------------------------
func TestTodoHandler_GetTodoById(t *testing.T) {
	t.Run("成功: 存在するIDが指定された場合、200 OKと該当データを返すこと", func(t *testing.T) {
		targetID := uint(456)
		dueDate := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
		mockUc := &mockTodoUsecase{
			fakeGetTodoByIDFn: func(ctx context.Context, id uint) (*model.Todo, error) {
				if id != targetID {
					return nil, errors.New("wrong id passed to mock")
				}
				return &model.Todo{
					ID:          id,
					Title:       "取得できたタスク",
					Description: "説明書き",
					IsCompleted: true,
					DueDate:     dueDate,
					CreatedAt:   time.Now(),
				}, nil
			},
		}
		handler := NewTodoHandler(mockUc)

		req := httptest.NewRequest(http.MethodGet, "/todos/456", nil)
		rec := httptest.NewRecorder()

		// 第3引数に最初からパース済みのIDを渡す(openapi-generatorの定義に準拠)
		handler.GetTodoById(rec, req, int64(targetID))

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}

		var res TodoResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}

		if res.Id != int64(targetID) || res.Title != "取得できたタスク" || res.Completed != true {
			t.Errorf("unexpected response: %+v", res)
		}
		if !res.DueDate.Equal(dueDate) {
			t.Errorf("expected dueDate %v, got %v", dueDate, res.DueDate)
		}
	})

	t.Run("失敗: Usecaseがエラー（データ不在）を返した場合、404 Not Foundを返すこと", func(t *testing.T) {
		mockUc := &mockTodoUsecase{
			fakeGetTodoByIDFn: func(ctx context.Context, id uint) (*model.Todo, error) {
				return nil, errors.New("not found in db")
			},
		}
		handler := NewTodoHandler(mockUc)

		req := httptest.NewRequest(http.MethodGet, "/todos/999", nil)
		rec := httptest.NewRecorder()

		handler.GetTodoById(rec, req, 999)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected status 404, got %d", rec.Code)
		}

		var res ErrorResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &res)
		if res.Message != "指定されたタスクが見つかりません" {
			t.Errorf("unexpected error message: %s", res.Message)
		}
	})
}

// -----------------------------------------------------------------------------
// UpdateTodo (PATCH /todos/{id}) のテスト
// -----------------------------------------------------------------------------
func TestTodoHandler_UpdateTodo(t *testing.T) {
	dueDate := time.Date(2026, 7, 1, 18, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		id          int64
		body        string
		updateFn    func(ctx context.Context, id uint, input usecase.TodoUpdateInput) (*model.Todo, error)
		wantStatus  int
		wantMessage string
		check       func(t *testing.T, res TodoResponse)
	}{
		{
			name: "成功: 指定した項目だけがUsecaseに渡り、200 OKと更新後のデータを返すこと",
			id:   7,
			body: `{"completed": true, "dueDate": "2026-07-01T18:00:00Z"}`,
			updateFn: func(ctx context.Context, id uint, input usecase.TodoUpdateInput) (*model.Todo, error) {
				if id != 7 {
					return nil, errors.New("wrong id passed to mock")
				}
				if input.Title != nil || input.Description != nil {
					return nil, errors.New("omitted fields must be nil")
				}
				if input.Completed == nil || !*input.Completed || input.DueDate == nil || !input.DueDate.Equal(dueDate) {
					return nil, errors.New("specified fields were not passed")
				}
				return &model.Todo{
					ID:          id,
					Title:       "既存タスク",
					Description: "既存の説明",
					IsCompleted: true,
					DueDate:     *input.DueDate,
					CreatedAt:   time.Now(),
				}, nil
			},
			wantStatus: http.StatusOK,
			check: func(t *testing.T, res TodoResponse) {
				if res.Id != 7 || res.Title != "既存タスク" || !res.Completed || !res.DueDate.Equal(dueDate) {
					t.Errorf("unexpected response: %+v", res)
				}
				if res.Description == nil || *res.Description != "既存の説明" {
					t.Errorf("unexpected description: %v", res.Description)
				}
			},
		},
		{
			name:        "失敗: 不正なJSONの場合、400を返すこと",
			id:          7,
			body:        `{invalid-json`,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "不正なリクエスト形式です",
		},
		{
			name:        "失敗: IDが0以下の場合、400を返すこと",
			id:          0,
			body:        `{"completed": true}`,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "IDは1以上の整数で指定してください",
		},
		{
			name: "失敗: タイトルが空の場合、400を返すこと",
			id:   7,
			body: `{"title": " "}`,
			updateFn: func(ctx context.Context, id uint, input usecase.TodoUpdateInput) (*model.Todo, error) {
				return nil, usecase.ErrEmptyTodoTitle
			},
			wantStatus:  http.StatusBadRequest,
			wantMessage: "タイトルは空にできません",
		},
		{
			name: "失敗: 対象が存在しない場合、404を返すこと",
			id:   999,
			body: `{"completed": true}`,
			updateFn: func(ctx context.Context, id uint, input usecase.TodoUpdateInput) (*model.Todo, error) {
				return nil, fmt.Errorf("wrapped: %w", usecase.ErrTodoNotFound)
			},
			wantStatus:  http.StatusNotFound,
			wantMessage: "指定されたタスクが見つかりません",
		},
		{
			name: "失敗: Usecaseでその他のエラーが起きた場合、500を返すこと",
			id:   7,
			body: `{"completed": true}`,
			updateFn: func(ctx context.Context, id uint, input usecase.TodoUpdateInput) (*model.Todo, error) {
				return nil, errors.New("database breakdown")
			},
			wantStatus:  http.StatusInternalServerError,
			wantMessage: "TODOの更新に失敗しました",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewTodoHandler(&mockTodoUsecase{fakeUpdateTodoFn: tt.updateFn})

			req := httptest.NewRequest(http.MethodPatch, "/todos/1", bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()

			handler.UpdateTodo(rec, req, tt.id)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d (body: %s)", tt.wantStatus, rec.Code, rec.Body.String())
			}

			if tt.wantMessage != "" {
				var res ErrorResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
					t.Fatalf("failed to unmarshal error response: %v", err)
				}
				if res.Message != tt.wantMessage {
					t.Errorf("expected message %q, got %q", tt.wantMessage, res.Message)
				}
			}

			if tt.check != nil {
				var res TodoResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
					t.Fatalf("failed to unmarshal response: %v", err)
				}
				tt.check(t, res)
			}
		})
	}
}

// -----------------------------------------------------------------------------
// DeleteTodo (DELETE /todos/{id}) のテスト
// -----------------------------------------------------------------------------
func TestTodoHandler_DeleteTodo(t *testing.T) {
	tests := []struct {
		name        string
		id          int64
		deleteFn    func(ctx context.Context, id uint) error
		wantStatus  int
		wantMessage string
	}{
		{
			name: "成功: 削除できた場合、204 No Contentでボディなしを返すこと",
			id:   5,
			deleteFn: func(ctx context.Context, id uint) error {
				if id != 5 {
					return errors.New("wrong id passed to mock")
				}
				return nil
			},
			wantStatus: http.StatusNoContent,
		},
		{
			name:        "失敗: IDが0以下の場合、400を返すこと",
			id:          -1,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "IDは1以上の整数で指定してください",
		},
		{
			name: "失敗: 対象が存在しない場合、404を返すこと",
			id:   999,
			deleteFn: func(ctx context.Context, id uint) error {
				return usecase.ErrTodoNotFound
			},
			wantStatus:  http.StatusNotFound,
			wantMessage: "指定されたタスクが見つかりません",
		},
		{
			name: "失敗: Usecaseでその他のエラーが起きた場合、500を返すこと",
			id:   5,
			deleteFn: func(ctx context.Context, id uint) error {
				return errors.New("database breakdown")
			},
			wantStatus:  http.StatusInternalServerError,
			wantMessage: "TODOの削除に失敗しました",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewTodoHandler(&mockTodoUsecase{fakeDeleteTodoFn: tt.deleteFn})

			req := httptest.NewRequest(http.MethodDelete, "/todos/1", nil)
			rec := httptest.NewRecorder()

			handler.DeleteTodo(rec, req, tt.id)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d (body: %s)", tt.wantStatus, rec.Code, rec.Body.String())
			}

			if tt.wantStatus == http.StatusNoContent && rec.Body.Len() != 0 {
				t.Errorf("expected empty body, got %q", rec.Body.String())
			}

			if tt.wantMessage != "" {
				var res ErrorResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
					t.Fatalf("failed to unmarshal error response: %v", err)
				}
				if res.Message != tt.wantMessage {
					t.Errorf("expected message %q, got %q", tt.wantMessage, res.Message)
				}
			}
		})
	}
}
