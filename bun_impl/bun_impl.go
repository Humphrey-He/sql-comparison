package bun_impl

import (
	"context"
	"database/sql"
	"fmt"
	"sql-comparison/models"

	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/dialect/sqlitedialect"
)

type BunImpl struct {
	db  *bun.DB
	ctx context.Context
}

func NewBunImpl(dbPath string) (*BunImpl, error) {
	sqldb, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	db := bun.NewDB(sqldb, sqlitedialect.New())
	return &BunImpl{
		db:  db,
		ctx: context.Background(),
	}, nil
}

func (b *BunImpl) InitSchema() error {
	_, err := b.db.NewCreateTable().Model((*models.User)(nil)).IfNotExists().Exec(b.ctx)
	if err != nil {
		return err
	}
	_, err = b.db.NewCreateTable().Model((*models.Post)(nil)).IfNotExists().Exec(b.ctx)
	return err
}

// CreateUser 创建用户
func (b *BunImpl) CreateUser(user *models.User) error {
	_, err := b.db.NewInsert().Model(user).Exec(b.ctx)
	return err
}

// GetUser 查询用户
func (b *BunImpl) GetUser(id int64) (*models.User, error) {
	user := new(models.User)
	err := b.db.NewSelect().Model(user).Where("id = ?", id).Scan(b.ctx)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}

// UpdateUser 更新用户
func (b *BunImpl) UpdateUser(user *models.User) error {
	result, err := b.db.NewUpdate().Model(user).Where("id = ?", user.ID).Exec(b.ctx)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("用户不存在")
	}
	return nil
}

// DeleteUser 删除用户（级联删除文章）
func (b *BunImpl) DeleteUser(id int64) error {
	result, err := b.db.NewDelete().Model((*models.User)(nil)).Where("id = ?", id).Exec(b.ctx)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("用户不存在")
	}
	return nil
}

// CreatePost 创建文章
func (b *BunImpl) CreatePost(post *models.Post) error {
	_, err := b.db.NewInsert().Model(post).Exec(b.ctx)
	return err
}

// GetUserWithPosts 查询用户及其所有文章（关联查询）
func (b *BunImpl) GetUserWithPosts(userID int64) (*models.UserWithPosts, error) {
	var user models.User
	err := b.db.NewSelect().Model(&user).Where("id = ?", userID).Scan(b.ctx)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var posts []models.Post
	err = b.db.NewSelect().Model(&posts).Where("user_id = ?", userID).Order("created_at DESC").Scan(b.ctx)
	if err != nil {
		return nil, err
	}

	return &models.UserWithPosts{
		User:  user,
		Posts: posts,
	}, nil
}

// TransactionExample 事务示例：创建用户并创建文章
func (b *BunImpl) TransactionExample(user *models.User, post *models.Post) error {
	return b.db.RunInTx(b.ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(user).Exec(ctx); err != nil {
			return err
		}
		post.UserID = user.ID
		_, err := tx.NewInsert().Model(post).Exec(ctx)
		return err
	})
}

func (b *BunImpl) Close() error {
	return b.db.Close()
}

// NewBunImplPG 创建PostgreSQL版本的Bun实现
func NewBunImplPG(connStr string) (*BunImpl, error) {
	sqldb, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	db := bun.NewDB(sqldb, pgdialect.New())
	return &BunImpl{
		db:  db,
		ctx: context.Background(),
	}, nil
}
