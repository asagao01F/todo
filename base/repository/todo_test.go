package repository

import (
	"context"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert" // go get github.com/stretchr/testify をしておくと便利です（標準の t.Errorf でも可）
	"regexp"
	"testing"
	"time"
	"todo/base/model"
)

// Create メソッドの単体テスト
func TestPostgresTodoRepository_Create(t *testing.T) {
	// モックDBの初期化
	db, mock := SetupTestDB()
	repo := NewPostgresTodoRepository(db)

	ctx := context.Background()
	now := time.Now()

	// テスト対象のデータ
	todo := &model.Todo{
		AccountId:   &[]int64{1}[0],
		Title:       "テストタスク",
		Description: "これは単体テストです",
		IsCompleted: false,
	}

	// 【期待する挙動の設定】
	// GORMが内部で発行する INSERT クエリと、その結果返ってくるダミーのID（1）を定義します
	// ※GORMのINSERTは「INSERT INTO "todo" ...」となるため、正規表現でマッチさせます
	mock.ExpectBegin() // トランザクションの開始を期待
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "todo"`)).
		WithArgs(todo.AccountId, todo.Title, todo.Description, todo.IsCompleted, todo.DueDate, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(uint(1), now, now))
	mock.ExpectCommit() // トランザクションのコミットを期待

	// 【実行】
	err := repo.Create(ctx, todo)

	// 【検証】
	assert.NoError(t, err)
	assert.Equal(t, uint(1), todo.ID) // 自動採番されたID（1）が構造体にセットされているか

	// すべての期待したクエリが予定通り実行されたかチェック
	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// FindByID メソッドの単体テスト（正常系と異常系）
func TestPostgresTodoRepository_FindByID(t *testing.T) {
	db, mock := SetupTestDB()
	repo := NewPostgresTodoRepository(db)
	ctx := context.Background()

	t.Run("正常にTODOが取得できる場合", func(t *testing.T) {
		expectedID := uint(1)

		// SELECTクエリが走り、1行のデータが返ってくることを期待
		rows := sqlmock.NewRows([]string{"id", "account_id", "title", "description", "is_completed"}).
			AddRow(expectedID, uint(100), "テストタイトル", "詳細", false)

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "todo" WHERE "todo"."id" = $1`)).
			WithArgs(expectedID, 1). // Firstを使用するためLIMIT 1の1が含まれる
			WillReturnRows(rows)

		// 実行
		todo, err := repo.FindByID(ctx, expectedID)

		// 検証
		assert.NoError(t, err)
		assert.NotNil(t, todo)
		assert.Equal(t, expectedID, todo.ID)
		assert.Equal(t, "テストタイトル", todo.Title)
	})

	t.Run("データが存在しない場合（nilを返す設計の検証）", func(t *testing.T) {
		targetID := uint(999)

		// データが空（0行）で返ってくることを期待
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "todo" WHERE "todo"."id" = $1`)).
			WithArgs(targetID, 1).
			WillReturnRows(sqlmock.NewRows([]string{}))

		// 実行
		todo, err := repo.FindByID(ctx, targetID)

		// 検証（リポジトリの設計通り、エラーにならず nil が返ってくるか）
		assert.NoError(t, err)
		assert.Nil(t, todo)
	})

	// すべての期待値の検証
	err := mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// Update メソッドの単体テスト
func TestPostgresTodoRepository_Update(t *testing.T) {
	db, mock := SetupTestDB()
	repo := NewPostgresTodoRepository(db)
	ctx := context.Background()

	todo := &model.Todo{
		ID:          1,
		AccountId:   &[]int64{1}[0],
		Title:       "更新後タイトル",
		Description: "更新後の説明",
		IsCompleted: true,
		DueDate:     time.Date(2026, 7, 1, 18, 0, 0, 0, time.UTC),
		CreatedAt:   time.Date(2026, 6, 20, 1, 0, 0, 0, time.UTC),
	}

	// Save は主キー付きの構造体に対して全カラムの UPDATE を発行します
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "todo" SET "account_id"=$1,"title"=$2,"description"=$3,"is_completed"=$4,"due_date"=$5,"created_at"=$6,"updated_at"=$7 WHERE "id" = $8`)).
		WithArgs(todo.AccountId, todo.Title, todo.Description, todo.IsCompleted, todo.DueDate, todo.CreatedAt, sqlmock.AnyArg(), todo.ID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err := repo.Update(ctx, todo)

	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Delete メソッドの単体テスト
func TestPostgresTodoRepository_Delete(t *testing.T) {
	tests := []struct {
		name         string
		rowsAffected int64
		execErr      error
		wantDeleted  bool
		wantErr      bool
	}{
		{name: "削除できた場合、true を返す", rowsAffected: 1, wantDeleted: true},
		{name: "対象が存在しない場合、エラーにせず false を返す", rowsAffected: 0, wantDeleted: false},
		{name: "DBエラーの場合、エラーを返す", execErr: errors.New("db connection error"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := SetupTestDB()
			repo := NewPostgresTodoRepository(db)

			mock.ExpectBegin()
			exec := mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM "todo" WHERE "todo"."id" = $1`)).
				WithArgs(uint(1))
			if tt.execErr != nil {
				exec.WillReturnError(tt.execErr)
				mock.ExpectRollback()
			} else {
				exec.WillReturnResult(sqlmock.NewResult(0, tt.rowsAffected))
				mock.ExpectCommit()
			}

			deleted, err := repo.Delete(context.Background(), 1)

			if tt.wantErr {
				assert.ErrorIs(t, err, tt.execErr)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.wantDeleted, deleted)
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
