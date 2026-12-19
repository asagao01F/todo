package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"todo/base/model"
)

// TodoRepository は TodoUsecase が必要とする永続化処理のインターフェースです。
// repository.PostgresTodoRepository がこれを満たします。
type TodoRepository interface {
	Create(ctx context.Context, todo *model.Todo) error
	FindByID(ctx context.Context, id uint) (*model.Todo, error)
	FindAll(ctx context.Context, accountId *int64) ([]*model.Todo, error)
	Update(ctx context.Context, todo *model.Todo) error
	Delete(ctx context.Context, id uint) (bool, error)
}

type TodoUsecaseInterface interface {
	CreateTodo(ctx context.Context, title string, description string, accountId *int64, dueDate time.Time) (*model.Todo, error)
	GetTodoByID(ctx context.Context, id uint) (*model.Todo, error)
	FetchTodoList(ctx context.Context, accountId *int64) ([]*model.Todo, error)
	UpdateTodo(ctx context.Context, id uint, input TodoUpdateInput) (*model.Todo, error)
	DeleteTodo(ctx context.Context, id uint) error
}

// ErrTodoNotFound は指定されたTODOが存在しないことを表します。
var ErrTodoNotFound = errors.New("todo not found")

// ErrEmptyTodoTitle はTODOのタイトルが空（空白のみを含む）であることを表します。
var ErrEmptyTodoTitle = errors.New("todo title cannot be empty")

// TodoUpdateInput はTODOの部分更新の内容です。
// nil のフィールドは更新せず、元の値をそのまま残します。
type TodoUpdateInput struct {
	Title       *string
	Description *string
	DueDate     *time.Time
	Completed   *bool
}

type TodoUsecase struct {
	todoRepo TodoRepository
}

func NewTodoUsecase(todoRepo TodoRepository) *TodoUsecase {
	return &TodoUsecase{todoRepo: todoRepo}
}

// 1. CreateTodo: ビジネスロジックを伴うTODO作成
func (u *TodoUsecase) CreateTodo(ctx context.Context, title string, description string, accountId *int64, dueDate time.Time) (*model.Todo, error) {
	if strings.TrimSpace(title) == "" {
		return nil, ErrEmptyTodoTitle
	}

	todo := &model.Todo{
		Title:       title,
		Description: description,
		AccountId:   accountId,
		DueDate:     dueDate,
		// time.Now() などの生成やID自動採番は、UsecaseやDB（GORM）の責務にします
	}

	if err := u.todoRepo.Create(ctx, todo); err != nil {
		return nil, err
	}

	return todo, nil
}

// 2. GetTodoByID: 1件取得（スタブから本番用に切り替え可能に）
func (u *TodoUsecase) GetTodoByID(ctx context.Context, id uint) (*model.Todo, error) {
	todo, err := u.todoRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if todo == nil {
		return nil, ErrTodoNotFound
	}
	return todo, nil
}

// 3. FetchTodoList: 一覧取得（新規追加）
func (u *TodoUsecase) FetchTodoList(ctx context.Context, accountId *int64) ([]*model.Todo, error) {
	return u.todoRepo.FindAll(ctx, accountId)
}

// UpdateTodo は指定したIDのTODOを部分更新します。
// input で nil でない項目だけを上書きし、更新後のTODOを返します。
// 対象が存在しない場合は ErrTodoNotFound、タイトルが空の場合は ErrEmptyTodoTitle を返します。
func (u *TodoUsecase) UpdateTodo(ctx context.Context, id uint, input TodoUpdateInput) (*model.Todo, error) {
	if input.Title != nil && strings.TrimSpace(*input.Title) == "" {
		return nil, ErrEmptyTodoTitle
	}

	todo, err := u.todoRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch todo for update: %w", err)
	}
	if todo == nil {
		return nil, ErrTodoNotFound
	}

	if input.Title != nil {
		todo.Title = *input.Title
	}
	if input.Description != nil {
		todo.Description = *input.Description
	}
	if input.DueDate != nil {
		todo.DueDate = *input.DueDate
	}
	if input.Completed != nil {
		todo.IsCompleted = *input.Completed
	}

	if err := u.todoRepo.Update(ctx, todo); err != nil {
		return nil, fmt.Errorf("failed to update todo: %w", err)
	}
	return todo, nil
}

// DeleteTodo は指定したIDのTODOを削除します。
// 対象が存在しない場合は ErrTodoNotFound を返します。
func (u *TodoUsecase) DeleteTodo(ctx context.Context, id uint) error {
	deleted, err := u.todoRepo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete todo: %w", err)
	}
	if !deleted {
		return ErrTodoNotFound
	}
	return nil
}
