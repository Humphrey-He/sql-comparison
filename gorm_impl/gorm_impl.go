package gorm_impl

import (
	"fmt"
	"sql-comparison/models"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type GORMImpl struct {
	db *gorm.DB
}

func NewGORMImpl(dbPath string) (*GORMImpl, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	return &GORMImpl{db: db}, nil
}

func (g *GORMImpl) InitSchema() error {
	return g.db.AutoMigrate(&models.User{}, &models.Post{})
}

// CreateUser 创建用户
func (g *GORMImpl) CreateUser(user *models.User) error {
	return g.db.Create(user).Error
}

// GetUser 查询用户
func (g *GORMImpl) GetUser(id int64) (*models.User, error) {
	var user models.User
	err := g.db.First(&user, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &user, err
}

// UpdateUser 更新用户
func (g *GORMImpl) UpdateUser(user *models.User) error {
	result := g.db.Model(&models.User{}).Where("id = ?", user.ID).Updates(user)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("用户不存在")
	}
	return nil
}

// DeleteUser 删除用户（级联删除文章）
func (g *GORMImpl) DeleteUser(id int64) error {
	result := g.db.Delete(&models.User{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("用户不存在")
	}
	return nil
}

// CreatePost 创建文章
func (g *GORMImpl) CreatePost(post *models.Post) error {
	return g.db.Create(post).Error
}

// GetUserWithPosts 查询用户及其所有文章（关联查询）
func (g *GORMImpl) GetUserWithPosts(userID int64) (*models.UserWithPosts, error) {
	var user models.User
	err := g.db.First(&user, userID).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var posts []models.Post
	err = g.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&posts).Error
	if err != nil {
		return nil, err
	}

	return &models.UserWithPosts{
		User:  user,
		Posts: posts,
	}, nil
}

// TransactionExample 事务示例：创建用户并创建文章
func (g *GORMImpl) TransactionExample(user *models.User, post *models.Post) error {
	return g.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		post.UserID = user.ID
		return tx.Create(post).Error
	})
}

func (g *GORMImpl) Close() error {
	sqlDB, err := g.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// NewGORMImplPG 创建PostgreSQL版本的GORM实现
func NewGORMImplPG(connStr string) (*GORMImpl, error) {
	db, err := gorm.Open(postgres.Open(connStr), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	return &GORMImpl{db: db}, nil
}
