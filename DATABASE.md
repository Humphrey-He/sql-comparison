# 数据库选择指南

## 当前状态：SQLite（推荐）

项目默认使用SQLite，**完全够用**。SQLite支持：
- ✅ 所有CRUD操作
- ✅ 外键约束和级联删除
- ✅ 事务
- ✅ 索引
- ✅ 关联查询

**除非你需要测试以下特性，否则不需要换数据库：**
- 高并发（>1000并发连接）
- JSON类型和JSON查询
- 数组类型
- 窗口函数
- 全文搜索

## 如果确实需要PostgreSQL

### 1. 启动PostgreSQL（Docker）

```bash
docker-compose up -d
```

### 2. 连接字符串格式

PostgreSQL连接字符串：
```
postgres://testuser:testpass@localhost:5432/testdb?sslmode=disable
```

### 3. 需要修改的地方

每个实现需要：
- 更换driver（从sqlite3改为postgres）
- 更新连接字符串
- 调整SQL语法（主要是AUTOINCREMENT改为SERIAL）

## 为什么选PostgreSQL而不是MySQL？

1. **Bun专门为PostgreSQL优化** - Bun的作者就是PostgreSQL专家
2. **Go生态更青睐PostgreSQL** - 大多数Go项目用PostgreSQL
3. **功能更全** - JSON、数组、窗口函数等
4. **SQL标准支持更好** - 学习价值更高

## 如果必须用MySQL

MySQL也可以，但需要：
- 处理字符集问题（utf8mb4）
- 处理时区问题
- 处理自增ID的差异

**结论：对于这个对比项目，SQLite已经完美够用了。不要为了"看起来专业"而增加复杂度。**

