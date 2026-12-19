package usecase

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"testing"
	"time"

	"todo/base/model"
	"todo/base/repository"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupMockRepository(t *testing.T) (repository.PostgresTodoRepository, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatalf("failed to open a stub database connection: %v", err)
	}

	mock.ExpectPing()

	dialer := postgres.New(postgres.Config{
		Conn:                 db,
		PreferSimpleProtocol: true,
	})

	gormDB, err := gorm.Open(dialer, &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm db: %v", err)
	}

	repo := repository.NewPostgresTodoRepository(gormDB)
	return *repo, mock
}

// 1. CreateTodo のテスト
func TestTodoUsecase_CreateTodo(t *testing.T) {
	ctx := context.Background()

	t.Run("成功: バリデーションを通過し、TODOが正常に作成されること", func(t *testing.T) {
		repo, mock := setupMockRepository(t)
		uc := NewTodoUsecase(&repo)

		title := "テストタスク"
		description := "詳細な説明文"

		mock.ExpectBegin()
		// 【修正】テーブル名を "todo" に変更し、全7カラムの引数に対応
		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "todo" ("account_id","title","description","is_completed","due_date","created_at","updated_at") VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING "id"`)).
			WithArgs(
				uint(1),          // account_id (デフォルト)
				title,            // title
				description,      // description
				false,            // is_completed
				sqlmock.AnyArg(), // due_date
				sqlmock.AnyArg(), // created_at
				sqlmock.AnyArg(), // updated_at
			).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uint(1)))
		mock.ExpectCommit()

		todo, err := uc.CreateTodo(ctx, title, description, &[]int64{1}[0], time.Now())

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if todo == nil {
			t.Fatal("expected todo not to be nil")
		}
		if todo.ID != 1 || todo.Title != title || todo.Description != description {
			t.Errorf("unexpected todo fields: %+v", todo)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("there were unfulfilled expectations: %s", err)
		}
	})

	t.Run("失敗: タイトルが空（空白のみ）の場合、バリデーションエラーになること", func(t *testing.T) {
		repo, _ := setupMockRepository(t)
		uc := NewTodoUsecase(&repo)

		todo, err := uc.CreateTodo(ctx, "   ", "説明文", &[]int64{1}[0], time.Now())

		if err == nil {
			t.Error("expected error, got nil")
		}
		if err.Error() != "todo title cannot be empty" {
			t.Errorf("expected validation error message, got: %v", err)
		}
		if todo != nil {
			t.Errorf("expected todo to be nil, got %+v", todo)
		}
	})

	t.Run("失敗: リポジトリ側(DB)でエラーが発生した場合、エラーがそのまま返ること", func(t *testing.T) {
		repo, mock := setupMockRepository(t)
		uc := NewTodoUsecase(&repo)

		mock.ExpectBegin()
		// 【修正】ここも期待するテーブル名を "todo" に変更
		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "todo"`)).
			WillReturnError(fmt.Errorf("db connection error"))
		mock.ExpectRollback()

		todo, err := uc.CreateTodo(ctx, "タイトル", "説明", &[]int64{1}[0], time.Now())

		if err == nil {
			t.Error("expected error, got nil")
		}
		if todo != nil {
			t.Errorf("expected todo to be nil, got %+v", todo)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("there were unfulfilled expectations: %s", err)
		}
	})
}

// 2. GetTodoByID のテスト
func TestTodoUsecase_GetTodoByID(t *testing.T) {
	ctx := context.Background()

	t.Run("成功: レコードが存在する場合、データが返ること", func(t *testing.T) {
		repo, mock := setupMockRepository(t)
		uc := NewTodoUsecase(&repo)

		targetID := uint(10)
		now := time.Now()

		// 【修正】テーブル名を "todo" に変更
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "todo" WHERE "todo"."id" = $1 ORDER BY "todo"."id" LIMIT $2`)).
			WithArgs(targetID, 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", "title", "description", "due_date", "created_at"}).
				AddRow(targetID, "既存タスク", "既存の説明", now, now))

		todo, err := uc.GetTodoByID(ctx, targetID)

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if todo == nil || todo.ID != targetID || todo.Title != "既存タスク" {
			t.Errorf("unexpected result: %+v", todo)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("there were unfulfilled expectations: %s", err)
		}
	})

	t.Run("失敗: レコードが存在しない場合（リポジトリがnilを返した場合）、todo not found エラーになること", func(t *testing.T) {
		repo, mock := setupMockRepository(t)
		uc := NewTodoUsecase(&repo)

		targetID := uint(999)

		// 【修正】テーブル名を "todo" に変更
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "todo" WHERE "todo"."id" = $1`)).
			WithArgs(targetID, 1).
			WillReturnError(gorm.ErrRecordNotFound)

		todo, err := uc.GetTodoByID(ctx, targetID)

		if err == nil {
			t.Error("expected error, got nil")
		}
		if err.Error() != "todo not found" {
			t.Errorf("expected 'todo not found' error, got: %v", err)
		}
		if todo != nil {
			t.Errorf("expected todo to be nil, got %+v", todo)
		}
	})
}

// fakeTodoRepository は TodoRepository を満たすテスト用のフェイクです。
// Update / Delete のロジックを DB を介さずに検証するために使います。
type fakeTodoRepository struct {
	findByIDFn func(ctx context.Context, id uint) (*model.Todo, error)
	updateFn   func(ctx context.Context, todo *model.Todo) error
	deleteFn   func(ctx context.Context, id uint) (bool, error)

	updateCalled bool
}

func (f *fakeTodoRepository) Create(ctx context.Context, todo *model.Todo) error {
	return errors.New("not implemented")
}

func (f *fakeTodoRepository) FindByID(ctx context.Context, id uint) (*model.Todo, error) {
	return f.findByIDFn(ctx, id)
}

func (f *fakeTodoRepository) FindAll(ctx context.Context, accountId *int64) ([]*model.Todo, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeTodoRepository) Update(ctx context.Context, todo *model.Todo) error {
	f.updateCalled = true
	return f.updateFn(ctx, todo)
}

func (f *fakeTodoRepository) Delete(ctx context.Context, id uint) (bool, error) {
	return f.deleteFn(ctx, id)
}

func ptr[T any](v T) *T { return &v }

func TestTodoUsecase_UpdateTodo(t *testing.T) {
	originalDue := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	newDue := time.Date(2026, 7, 1, 18, 0, 0, 0, time.UTC)
	errDB := errors.New("db connection error")

	existing := func() *model.Todo {
		return &model.Todo{
			ID:          1,
			Title:       "元のタイトル",
			Description: "元の説明",
			IsCompleted: false,
			DueDate:     originalDue,
		}
	}

	tests := []struct {
		name        string
		input       TodoUpdateInput
		findByIDFn  func(ctx context.Context, id uint) (*model.Todo, error)
		updateFn    func(ctx context.Context, todo *model.Todo) error
		want        *model.Todo
		wantErr     error
		wantUpdated bool
	}{
		{
			name:  "成功: 完了状態だけを指定すると、他の項目は元の値のまま残ること",
			input: TodoUpdateInput{Completed: ptr(true)},
			want: &model.Todo{
				ID: 1, Title: "元のタイトル", Description: "元の説明", IsCompleted: true, DueDate: originalDue,
			},
			wantUpdated: true,
		},
		{
			name: "成功: すべての項目を指定すると、すべて上書きされること",
			input: TodoUpdateInput{
				Title:       ptr("新しいタイトル"),
				Description: ptr(""),
				DueDate:     &newDue,
				Completed:   ptr(true),
			},
			want: &model.Todo{
				ID: 1, Title: "新しいタイトル", Description: "", IsCompleted: true, DueDate: newDue,
			},
			wantUpdated: true,
		},
		{
			name:    "失敗: タイトルが空白のみの場合、DBに触れずに ErrEmptyTodoTitle を返すこと",
			input:   TodoUpdateInput{Title: ptr("   ")},
			wantErr: ErrEmptyTodoTitle,
		},
		{
			name:  "失敗: 対象が存在しない場合、ErrTodoNotFound を返すこと",
			input: TodoUpdateInput{Completed: ptr(true)},
			findByIDFn: func(ctx context.Context, id uint) (*model.Todo, error) {
				return nil, nil
			},
			wantErr: ErrTodoNotFound,
		},
		{
			name:  "失敗: 取得時にDBエラーが起きた場合、エラーをラップして返すこと",
			input: TodoUpdateInput{Completed: ptr(true)},
			findByIDFn: func(ctx context.Context, id uint) (*model.Todo, error) {
				return nil, errDB
			},
			wantErr: errDB,
		},
		{
			name:  "失敗: 更新時にDBエラーが起きた場合、エラーをラップして返すこと",
			input: TodoUpdateInput{Completed: ptr(true)},
			updateFn: func(ctx context.Context, todo *model.Todo) error {
				return errDB
			},
			wantErr:     errDB,
			wantUpdated: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeTodoRepository{
				findByIDFn: tt.findByIDFn,
				updateFn:   tt.updateFn,
			}
			if repo.findByIDFn == nil {
				repo.findByIDFn = func(ctx context.Context, id uint) (*model.Todo, error) {
					if id != 1 {
						return nil, nil
					}
					return existing(), nil
				}
			}
			if repo.updateFn == nil {
				repo.updateFn = func(ctx context.Context, todo *model.Todo) error { return nil }
			}
			uc := NewTodoUsecase(repo)

			got, err := uc.UpdateTodo(context.Background(), 1, tt.input)

			assert.Equal(t, tt.wantUpdated, repo.updateCalled)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTodoUsecase_DeleteTodo(t *testing.T) {
	errDB := errors.New("db connection error")

	tests := []struct {
		name     string
		deleteFn func(ctx context.Context, id uint) (bool, error)
		wantErr  error
	}{
		{
			name: "成功: 削除できた場合、nil を返すこと",
			deleteFn: func(ctx context.Context, id uint) (bool, error) {
				return true, nil
			},
		},
		{
			name: "失敗: 対象が存在しない場合、ErrTodoNotFound を返すこと",
			deleteFn: func(ctx context.Context, id uint) (bool, error) {
				return false, nil
			},
			wantErr: ErrTodoNotFound,
		},
		{
			name: "失敗: DBエラーが起きた場合、エラーをラップして返すこと",
			deleteFn: func(ctx context.Context, id uint) (bool, error) {
				return false, errDB
			},
			wantErr: errDB,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewTodoUsecase(&fakeTodoRepository{deleteFn: tt.deleteFn})

			err := uc.DeleteTodo(context.Background(), 1)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
		})
	}
}
