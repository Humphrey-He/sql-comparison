package main

import (
	"fmt"
	"log"
	"os"
	"sql-comparison/bun_impl"
	"sql-comparison/ent_impl"
	"sql-comparison/gorm_impl"
	"sql-comparison/models"
	"sql-comparison/sqlx_impl"
)

func main() {
	// 清理旧数据库文件
	cleanupDBFiles()

	fmt.Println("=== Go SQL库对比：sqlx vs gorm vs ent vs bun ===")
	fmt.Println()

	// 测试sqlx
	fmt.Println("【1. SQLX 实现】")
	testSQLX()

	// 测试gorm
	fmt.Println("\n【2. GORM 实现】")
	testGORM()

	// 测试bun
	fmt.Println("\n【3. Bun 实现】")
	testBun()

	// 测试ent
	fmt.Println("\n【4. Ent 实现】")
	testEnt()

	fmt.Println("\n=== 对比完成 ===")
}

func cleanupDBFiles() {
	files := []string{
		"sqlx.db",
		"gorm.db",
		"bun.db",
		"ent.db",
	}
	for _, f := range files {
		os.Remove(f)
	}
}

func testSQLX() {
	impl, err := sqlx_impl.NewSQLXImpl("sqlx.db")
	if err != nil {
		log.Fatal(err)
	}
	defer impl.Close()

	if err := impl.InitSchema(); err != nil {
		log.Fatal(err)
	}

	// 创建用户
	user := &models.User{
		Name:  "张三",
		Email: "zhangsan@example.com",
	}
	if err := impl.CreateUser(user); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 创建用户: ID=%d, Name=%s\n", user.ID, user.Name)

	// 查询用户
	found, err := impl.GetUser(user.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 查询用户: %+v\n", found)

	// 更新用户
	user.Name = "张三（已更新）"
	if err := impl.UpdateUser(user); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 更新用户: Name=%s\n", user.Name)

	// 创建文章
	post := &models.Post{
		UserID:  user.ID,
		Title:   "我的第一篇文章",
		Content: "这是用sqlx创建的文章",
	}
	if err := impl.CreatePost(post); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 创建文章: ID=%d, Title=%s\n", post.ID, post.Title)

	// 关联查询
	userWithPosts, err := impl.GetUserWithPosts(user.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 关联查询: 用户有 %d 篇文章\n", len(userWithPosts.Posts))

	// 事务示例
	txUser := &models.User{Name: "事务用户", Email: "tx@example.com"}
	txPost := &models.Post{Title: "事务文章", Content: "在事务中创建"}
	if err := impl.TransactionExample(txUser, txPost); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 事务操作: 创建用户和文章成功\n")
}

func testGORM() {
	impl, err := gorm_impl.NewGORMImpl("gorm.db")
	if err != nil {
		log.Fatal(err)
	}
	defer impl.Close()

	if err := impl.InitSchema(); err != nil {
		log.Fatal(err)
	}

	// 创建用户
	user := &models.User{
		Name:  "李四",
		Email: "lisi@example.com",
	}
	if err := impl.CreateUser(user); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 创建用户: ID=%d, Name=%s\n", user.ID, user.Name)

	// 查询用户
	found, err := impl.GetUser(user.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 查询用户: %+v\n", found)

	// 更新用户
	user.Name = "李四（已更新）"
	if err := impl.UpdateUser(user); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 更新用户: Name=%s\n", user.Name)

	// 创建文章
	post := &models.Post{
		UserID:  user.ID,
		Title:   "我的第一篇文章",
		Content: "这是用gorm创建的文章",
	}
	if err := impl.CreatePost(post); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 创建文章: ID=%d, Title=%s\n", post.ID, post.Title)

	// 关联查询
	userWithPosts, err := impl.GetUserWithPosts(user.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 关联查询: 用户有 %d 篇文章\n", len(userWithPosts.Posts))

	// 事务示例
	txUser := &models.User{Name: "事务用户", Email: "tx@example.com"}
	txPost := &models.Post{Title: "事务文章", Content: "在事务中创建"}
	if err := impl.TransactionExample(txUser, txPost); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 事务操作: 创建用户和文章成功\n")
}

func testBun() {
	impl, err := bun_impl.NewBunImpl("bun.db")
	if err != nil {
		log.Fatal(err)
	}
	defer impl.Close()

	if err := impl.InitSchema(); err != nil {
		log.Fatal(err)
	}

	// 创建用户
	user := &models.User{
		Name:  "王五",
		Email: "wangwu@example.com",
	}
	if err := impl.CreateUser(user); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 创建用户: ID=%d, Name=%s\n", user.ID, user.Name)

	// 查询用户
	found, err := impl.GetUser(user.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 查询用户: %+v\n", found)

	// 更新用户
	user.Name = "王五（已更新）"
	if err := impl.UpdateUser(user); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 更新用户: Name=%s\n", user.Name)

	// 创建文章
	post := &models.Post{
		UserID:  user.ID,
		Title:   "我的第一篇文章",
		Content: "这是用bun创建的文章",
	}
	if err := impl.CreatePost(post); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 创建文章: ID=%d, Title=%s\n", post.ID, post.Title)

	// 关联查询
	userWithPosts, err := impl.GetUserWithPosts(user.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 关联查询: 用户有 %d 篇文章\n", len(userWithPosts.Posts))

	// 事务示例
	txUser := &models.User{Name: "事务用户", Email: "tx@example.com"}
	txPost := &models.Post{Title: "事务文章", Content: "在事务中创建"}
	if err := impl.TransactionExample(txUser, txPost); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 事务操作: 创建用户和文章成功\n")
}

func testEnt() {
	impl, err := ent_impl.NewEntImpl("ent.db")
	if err != nil {
		log.Fatal(err)
	}
	defer impl.Close()

	if err := impl.InitSchema(); err != nil {
		log.Fatal(err)
	}

	// 创建用户
	user, err := impl.CreateUser("赵六", "zhaoliu@example.com")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 创建用户: ID=%d, Name=%s\n", user.ID, user.Name)

	// 查询用户
	found, err := impl.GetUser(user.ID)
	if err != nil {
		log.Fatal(err)
	}
	if found != nil {
		fmt.Printf("✓ 查询用户: ID=%d, Name=%s, Email=%s\n", found.ID, found.Name, found.Email)
	}

	// 更新用户
	if err := impl.UpdateUser(user.ID, "赵六（已更新）", user.Email); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 更新用户: Name=赵六（已更新）\n")

	// 创建文章
	post, err := impl.CreatePost(user.ID, "我的第一篇文章", "这是用ent创建的文章")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 创建文章: ID=%d, Title=%s\n", post.ID, post.Title)

	// 关联查询
	u, posts, err := impl.GetUserWithPosts(user.ID)
	if err != nil {
		log.Fatal(err)
	}
	if u != nil {
		fmt.Printf("✓ 关联查询: 用户 %s 有 %d 篇文章\n", u.Name, len(posts))
	}

	// 事务示例
	txUser, txPost, err := impl.TransactionExample("事务用户", "tx@example.com", "事务文章", "在事务中创建")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✓ 事务操作: 创建用户(ID=%d)和文章(ID=%d)成功\n", txUser.ID, txPost.ID)
}
