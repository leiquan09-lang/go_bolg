# Go-Blog 后端服务

基于 Gin + GORM + JWT + MySQL 构建的简易博客系统，提供用户注册/登录、文章 CRUD、评论、JWT 鉴权等接口。

---

## 运行环境

- Go 1.21+
- MySQL 5.7/8.0（本地或 Docker 均可）
- 可选：make（使用 Makefile 时）

---

## 一、克隆代码

```bash
git clone https://github.com/leiquan09-lang/go_bolg.git
cd go_bolg
```

## 二、创建数据库

```sql
CREATE DATABASE go_blog CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

## 三、配置数据库连接

在代码中设置 DSN（示例）：

```go
dsn := "your_mysql_user:your_mysql_pwd@tcp(127.0.0.1:3306)/go_blog?charset=utf8mb4&parseTime=True&loc=Local"
```

## 四、安装依赖

```bash
go mod tidy
```

## 五、启动服务

```bash
go run main.go
```

看到日志：

```
[GIN-debug] Listening and serving HTTP on :8080
```

服务已启动，默认端口 8080。

## 六、快速验证

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/api/register` | 注册（JSON：`username/password/email`） |
| POST | `/api/login` | 登录（返回 JWT） |
| GET | `/api/posts` | 文章列表 |
| POST | `/api/posts` | 发表文章（需 Header：`Authorization: <JWT>`） |

> 提示：当前中间件读取 `Authorization` 的完整值作为令牌，无需 `Bearer` 前缀。

## 七、生产环境小贴士

1. 关闭 debug 日志：

   ```bash
   export GIN_MODE=release
   ```

2. 设置可信代理（在 `main.go` 里）：

   ```go
   r.SetTrustedProxies([]string{"127.0.0.1"})
   ```

## 八、常见问题

| 现象 | 解决 |
| --- | --- |
| `Data truncated for column 'email'` | 清空 `users` 表或把超长 email 截断 |
| `conflicts with existing wildcard` | 保证路由参数名一致（全用 `:id` 或全用 `:postID`） |

## 九、项目结构

```
go_bolg/
├── controllers/     # 业务接口
├── models/          # GORM 模型
├── routes/          # 路由注册
├── middleware/      # JWT & 错误处理
├── utils/           # 密码加密、JWT 签发
├── logger/          # Zap 日志
└── main.go          # 入口
```









