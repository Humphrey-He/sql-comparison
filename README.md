# Go SQL库对比：sqlx vs gorm vs ent vs bun

这是一个简单但完备的SQL场景对比项目，使用相同的业务逻辑（用户-文章一对多关系）来对比四个主流Go数据库库。

## 场景设计

**核心数据模型：**
- `User`（用户）：id, name, email, created_at
- `Post`（文章）：id, user_id, title, content, created_at
- 关系：一个用户可以有多个文章（一对多）

**覆盖的操作：**
1. ✅ 创建（Create）
2. ✅ 查询（Read）
3. ✅ 更新（Update）
4. ✅ 删除（Delete）
5. ✅ 关联查询（Join/Relation Query）
6. ✅ 事务（Transaction）

## 四个库的特点

### 1. **sqlx** - 原生SQL增强
- **定位**：`database/sql`的增强版，保持SQL控制权
- **特点**：
  - 最小抽象，接近原生SQL
  - 结构体标签映射（`db`标签）
  - 支持命名参数和预编译语句
  - 性能最优，学习成本低
- **适用场景**：需要精确控制SQL、性能敏感、团队熟悉SQL

### 2. **GORM** - 全功能ORM
- **定位**：功能最全的Go ORM
- **特点**：
  - 自动迁移（AutoMigrate）
  - 链式API，代码简洁
  - 丰富的钩子（Hooks）和插件系统
  - 支持关联预加载、软删除等高级特性
- **适用场景**：快速开发、需要ORM便利性、复杂关联查询

### 3. **Ent** - 代码生成ORM
- **定位**：Facebook开源的代码生成ORM
- **特点**：
  - Schema定义，自动生成类型安全的代码
  - 编译时类型检查，减少运行时错误
  - 强大的查询构建器
  - 支持图遍历查询
- **适用场景**：大型项目、需要类型安全、复杂图关系

### 4. **Bun** - 轻量ORM
- **定位**：Uptrace开发的轻量级ORM
- **特点**：
  - 类似GORM但更轻量
  - 支持SQL构建器和原生SQL
  - 良好的PostgreSQL支持
  - 性能介于sqlx和GORM之间
- **适用场景**：需要ORM便利但不想太重、PostgreSQL项目

## 使用步骤

### 1. 安装依赖

```bash
go mod download
```

### 2. 生成Ent代码（仅Ent需要）

```bash
go generate ./ent
```

或者手动执行：

```bash
go run -mod=mod entgo.io/ent/cmd/ent generate ./ent/schema
```

### 3. 运行对比程序

```bash
go run main.go
```

## 代码结构

```
.
├── models.go              # 共享的数据模型
├── schema.sql             # SQL schema定义
├── main.go                # 主程序，运行所有对比
├── sqlx_impl/             # sqlx实现
│   └── sqlx_impl.go
├── gorm_impl/             # gorm实现
│   └── gorm_impl.go
├── bun_impl/              # bun实现
│   └── bun_impl.go
└── ent_impl/              # ent实现
    └── ent_impl.go
    └── schema/            # ent schema定义
        ├── user.go
        └── post.go
```

## 对比总结

| 特性 | sqlx | GORM | Ent | Bun |
|------|------|------|-----|-----|
| **学习曲线** | 低 | 中 | 高 | 中 |
| **性能** | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐ |
| **类型安全** | ⭐⭐⭐ | ⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ |
| **SQL控制** | ⭐⭐⭐⭐⭐ | ⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐ |
| **开发速度** | ⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐ |
| **代码生成** | ❌ | ❌ | ✅ | ❌ |
| **自动迁移** | ❌ | ✅ | ✅ | ✅ |

## Linus式评价

### 【核心判断】
✅ **值得做**：这是真实需求。选择数据库库是每个Go项目的关键决策。

### 【关键洞察】
- **数据结构**：四个库都用相同的数据结构，但表达方式不同
- **复杂度**：sqlx最直接，GORM最"魔法"，Ent最类型安全，Bun最平衡
- **风险点**：GORM的"魔法"可能导致性能问题；Ent需要代码生成步骤

### 【Linus式方案】
1. **如果团队熟悉SQL**：用sqlx，简单直接，性能最好
2. **如果要快速开发**：用GORM，但要注意N+1查询问题
3. **如果要类型安全**：用Ent，代码生成虽然多一步，但编译时就能发现错误
4. **如果要平衡**：用Bun，既有ORM便利，又保持SQL控制

**记住**：没有"最好"的库，只有"最适合"的库。根据你的团队、项目规模和性能要求选择。

