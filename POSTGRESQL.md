# PostgreSQL使用指南

## 前提条件

1. **启动PostgreSQL容器**（如果还没启动）：
```bash
docker-compose up -d
```

2. **确认容器运行**：
```bash
docker ps
```

应该看到 `sql-comparison-postgres` 容器在运行。

## 连接信息

- **主机**: localhost
- **端口**: 5432
- **用户**: testuser
- **密码**: testpass
- **数据库**: testdb
- **连接字符串**: `postgres://testuser:testpass@localhost:5432/testdb?sslmode=disable`

## 运行PostgreSQL版本

```bash
go run main_pg.go
```

## 与SQLite版本的差异

### Schema差异

| SQLite | PostgreSQL |
|--------|------------|
| `INTEGER PRIMARY KEY AUTOINCREMENT` | `SERIAL PRIMARY KEY` |
| `TEXT` | `VARCHAR(255)` 或 `TEXT` |
| `DATETIME` | `TIMESTAMP` |

### 参数占位符

- **SQLite**: 使用 `?` 占位符
- **PostgreSQL**: 使用 `$1, $2, $3...` 占位符

但使用ORM库（GORM、Bun、Ent）时，这些差异会被自动处理。

## 各库的PostgreSQL支持

### 1. sqlx
- 使用 `github.com/lib/pq` 驱动
- 需要手动写PostgreSQL兼容的SQL
- 使用 `InitSchemaPG()` 方法初始化schema

### 2. GORM
- 使用 `gorm.io/driver/postgres` 驱动
- 自动处理SQL差异
- `AutoMigrate` 自动适配PostgreSQL

### 3. Bun
- 使用 `github.com/uptrace/bun/dialect/pgdialect`
- 自动处理SQL差异
- 原生支持PostgreSQL特性

### 4. Ent
- 使用 `entgo.io/ent/dialect` 的PostgreSQL方言
- 代码生成时自动适配
- 类型安全的事务支持

## 测试连接

可以使用psql测试连接：

```bash
docker exec -it sql-comparison-postgres psql -U testuser -d testdb
```

或者使用连接字符串：

```bash
psql postgres://testuser:testpass@localhost:5432/testdb
```

## 清理数据

如果需要清理所有数据重新开始：

```sql
DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS users;
```

或者直接删除并重建容器：

```bash
docker-compose down -v
docker-compose up -d
```


