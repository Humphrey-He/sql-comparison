# 使用说明

## 快速开始

### 1. 安装依赖

```bash
go mod download
```

### 2. 生成Ent代码（必须）

Ent需要先生成代码才能使用。执行以下命令：

```bash
go generate ./ent
```

或者手动执行：

```bash
go run -mod=mod entgo.io/ent/cmd/ent generate ./ent/schema
```

这会在 `ent/` 目录下生成必要的代码文件。

### 3. 运行程序

```bash
go run main.go
```

程序会依次运行四个库的对比示例，每个库使用独立的SQLite数据库文件。

## 如果遇到问题

### Ent代码未生成

如果看到 `could not import sql-comparison/ent` 错误，说明Ent代码还未生成。请执行步骤2。

### SQLite驱动问题

如果遇到SQLite相关错误，确保已安装CGO支持（SQLite驱动需要CGO）。

Windows用户可能需要安装GCC（通过MinGW或TDM-GCC）。

## 各库的数据库文件

程序会创建以下数据库文件：
- `sqlx.db` - sqlx使用的数据库
- `gorm.db` - gorm使用的数据库
- `bun.db` - bun使用的数据库
- `ent.db` - ent使用的数据库

每次运行程序时会自动清理这些文件。

