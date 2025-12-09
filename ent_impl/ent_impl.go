package ent_impl

import (
	"context"
	"fmt"
	"sql-comparison/ent"
	"sql-comparison/ent/post"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
)

type EntImpl struct {
	client *ent.Client
	ctx    context.Context
}

func NewEntImpl(dbPath string) (*EntImpl, error) {
	drv, err := entsql.Open(dialect.SQLite, dbPath)
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	client := ent.NewClient(ent.Driver(drv))
	return &EntImpl{
		client: client,
		ctx:    context.Background(),
	}, nil
}

func (e *EntImpl) InitSchema() error {
	return e.client.Schema.Create(e.ctx)
}

// CreateUser 创建用户
func (e *EntImpl) CreateUser(name, email string) (*ent.User, error) {
	return e.client.User.Create().
		SetName(name).
		SetEmail(email).
		Save(e.ctx)
}

// GetUser 查询用户
func (e *EntImpl) GetUser(id int) (*ent.User, error) {
	u, err := e.client.User.Get(e.ctx, id)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return u, err
}

// UpdateUser 更新用户
func (e *EntImpl) UpdateUser(id int, name, email string) error {
	u, err := e.client.User.UpdateOneID(id).
		SetName(name).
		SetEmail(email).
		Save(e.ctx)
	if err != nil {
		return err
	}
	if u == nil {
		return fmt.Errorf("用户不存在")
	}
	return nil
}

// DeleteUser 删除用户（级联删除文章）
func (e *EntImpl) DeleteUser(id int) error {
	err := e.client.User.DeleteOneID(id).Exec(e.ctx)
	if ent.IsNotFound(err) {
		return fmt.Errorf("用户不存在")
	}
	return err
}

// CreatePost 创建文章
func (e *EntImpl) CreatePost(userID int, title, content string) (*ent.Post, error) {
	return e.client.Post.Create().
		SetUserID(userID).
		SetTitle(title).
		SetContent(content).
		Save(e.ctx)
}

// GetUserWithPosts 查询用户及其所有文章（关联查询）
func (e *EntImpl) GetUserWithPosts(userID int) (*ent.User, []*ent.Post, error) {
	u, err := e.client.User.Get(e.ctx, userID)
	if ent.IsNotFound(err) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}

	posts, err := e.client.Post.Query().
		Where(post.UserID(userID)).
		Order(ent.Desc(post.FieldCreatedAt)).
		All(e.ctx)
	if err != nil {
		return nil, nil, err
	}

	return u, posts, nil
}

// TransactionExample 事务示例：创建用户并创建文章
func (e *EntImpl) TransactionExample(name, email, title, content string) (*ent.User, *ent.Post, error) {
	tx, err := e.client.Tx(e.ctx)
	if err != nil {
		return nil, nil, err
	}
	defer func() {
		if v := recover(); v != nil {
			tx.Rollback()
			panic(v)
		}
	}()

	u, err := tx.User.Create().
		SetName(name).
		SetEmail(email).
		Save(e.ctx)
	if err != nil {
		tx.Rollback()
		return nil, nil, err
	}

	p, err := tx.Post.Create().
		SetUserID(u.ID).
		SetTitle(title).
		SetContent(content).
		Save(e.ctx)
	if err != nil {
		tx.Rollback()
		return nil, nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}

	return u, p, nil
}

func (e *EntImpl) Close() error {
	return e.client.Close()
}

// NewEntImplPG 创建PostgreSQL版本的Ent实现
func NewEntImplPG(connStr string) (*EntImpl, error) {
	drv, err := entsql.Open(dialect.Postgres, connStr)
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	client := ent.NewClient(ent.Driver(drv))
	return &EntImpl{
		client: client,
		ctx:    context.Background(),
	}, nil
}
