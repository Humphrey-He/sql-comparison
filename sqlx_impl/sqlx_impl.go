package sqlx_impl

import (
	"database/sql"
	"fmt"
	"sql-comparison/models"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
)

type SQLXImpl struct {
	db *sqlx.DB
}

func NewSQLXImpl(dbPath string) (*SQLXImpl, error) {
	db, err := sqlx.Connect("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	return &SQLXImpl{db: db}, nil
}

func (s *SQLXImpl) InitSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT UNIQUE NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS posts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		content TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_posts_user_id ON posts(user_id);
	`
	_, err := s.db.Exec(schema)
	return err
}

// CreateUser 创建用户
func (s *SQLXImpl) CreateUser(user *models.User) error {
	result, err := s.db.Exec(`INSERT INTO users (name, email) VALUES (?, ?)`, user.Name, user.Email)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = id
	return s.db.Get(user, "SELECT * FROM users WHERE id = ?", id)
}

// GetUser 查询用户
func (s *SQLXImpl) GetUser(id int64) (*models.User, error) {
	var user models.User
	err := s.db.Get(&user, "SELECT * FROM users WHERE id = ?", id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &user, err
}

// UpdateUser 更新用户
func (s *SQLXImpl) UpdateUser(user *models.User) error {
	query := `UPDATE users SET name = ?, email = ? WHERE id = ?`
	result, err := s.db.Exec(query, user.Name, user.Email, user.ID)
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
func (s *SQLXImpl) DeleteUser(id int64) error {
	result, err := s.db.Exec("DELETE FROM users WHERE id = ?", id)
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
func (s *SQLXImpl) CreatePost(post *models.Post) error {
	result, err := s.db.Exec(`INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)`, post.UserID, post.Title, post.Content)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	post.ID = id
	return s.db.Get(post, "SELECT * FROM posts WHERE id = ?", id)
}

// GetUserWithPosts 查询用户及其所有文章（关联查询）
func (s *SQLXImpl) GetUserWithPosts(userID int64) (*models.UserWithPosts, error) {
	var user models.User
	err := s.db.Get(&user, "SELECT * FROM users WHERE id = ?", userID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var posts []models.Post
	err = s.db.Select(&posts, "SELECT * FROM posts WHERE user_id = ? ORDER BY created_at DESC", userID)
	if err != nil {
		return nil, err
	}

	return &models.UserWithPosts{
		User:  user,
		Posts: posts,
	}, nil
}

// TransactionExample 事务示例：创建用户并创建文章
func (s *SQLXImpl) TransactionExample(user *models.User, post *models.Post) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 创建用户
	result, err := tx.Exec("INSERT INTO users (name, email) VALUES (?, ?)", user.Name, user.Email)
	if err != nil {
		return err
	}
	userID, err := result.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = userID
	err = tx.Get(user, "SELECT * FROM users WHERE id = ?", userID)
	if err != nil {
		return err
	}

	// 创建文章
	post.UserID = user.ID
	result, err = tx.Exec("INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)", post.UserID, post.Title, post.Content)
	if err != nil {
		return err
	}
	postID, err := result.LastInsertId()
	if err != nil {
		return err
	}
	post.ID = postID
	err = tx.Get(post, "SELECT * FROM posts WHERE id = ?", postID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (s *SQLXImpl) Close() error {
	return s.db.Close()
}

// NewSQLXImplPG 创建PostgreSQL版本的SQLX实现
func NewSQLXImplPG(connStr string) (*SQLXImpl, error) {
	db, err := sqlx.Connect("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	return &SQLXImpl{db: db}, nil
}

// InitSchemaPG PostgreSQL版本的schema初始化
func (s *SQLXImpl) InitSchemaPG() error {
	schema := `
	DROP TABLE IF EXISTS posts;
	DROP TABLE IF EXISTS users;
	CREATE TABLE users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) UNIQUE NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE posts (
		id SERIAL PRIMARY KEY,
		user_id INTEGER NOT NULL,
		title VARCHAR(255) NOT NULL,
		content TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);
	CREATE INDEX idx_posts_user_id ON posts(user_id);
	`
	_, err := s.db.Exec(schema)
	return err
}
