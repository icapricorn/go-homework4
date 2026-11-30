======================================================================
Blog API
======================================================================

基于 Go + Gin + GORM 的分层架构博客系统 REST API，遵循经典 MVC 分层模式。

======================================================================
功能特性
======================================================================

* 用户认证：注册、登录，密码使用 bcrypt 加密存储
* JWT 授权：登录后签发 JWT，受保护接口需携带 Authorization: Bearer <token>
* 文章管理：创建、读取（列表/详情）、更新、删除（仅作者可改删）
* 评论功能：已登录用户可评论，支持获取某篇文章的所有评论
* 统一错误处理：统一响应结构，返回合适的 HTTP 状态码
* 日志记录：请求日志 + panic 恢复，方便调试维护
* 优雅关闭：监听系统信号，安全关闭 HTTP 服务

======================================================================
技术栈
======================================================================

* Gin                : HTTP Web 框架
* GORM               : ORM 框架
* SQLite             : 数据库（可替换为 MySQL/PostgreSQL）
* golang-jwt/jwt/v5  : JWT 认证
* bcrypt             : 密码加密
* logrus             : 日志库

======================================================================
快速开始
======================================================================

[环境要求]
- Go 1.21+
- Windows / macOS / Linux

[下载依赖]
$ go mod tidy

[运行项目]
$ go run main.go

服务默认启动在 http://localhost:8080。
首次启动会自动创建 blog.db（SQLite）并迁移表结构。

[环境变量（可选）]
变量名       : JWT_SECRET
说明         : JWT 签名密钥
默认值       : your_secret_key_change_me_in_production

生产环境务必设置 JWT_SECRET：

Linux/macOS 下执行：
$ export JWT_SECRET="a-very-long-random-secret"

Windows PowerShell 下执行：
$env:JWT_SECRET="a-very-long-random-secret"

======================================================================
API 文档
======================================================================

基础路径：/api/v1

[公开接口（无需认证）]
方法  路径                        说明
--------------------------------------------------------------
POST  /api/v1/auth/register       用户注册
POST  /api/v1/auth/login          用户登录，返回 JWT
GET   /api/v1/posts               获取文章列表
GET   /api/v1/posts/:id           获取文章详情
GET   /api/v1/posts/:id/comments  获取文章所有评论

[认证接口（需 Header 携带 Authorization: Bearer {token}）]
方法  路径                        说明
--------------------------------------------------------------
GET   /api/v1/me                  获取当前登录用户信息
POST  /api/v1/posts               创建文章
PUT   /api/v1/posts/:id           更新文章（仅作者）
DELETE /api/v1/posts/:id          删除文章（仅作者）
POST  /api/v1/posts/:id/comments  发表评论

[请求与响应示例]

1. 用户注册：
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"secret123","email":"alice@example.com"}'

2. 用户登录：
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"secret123"}'

登录成功响应：
{
  "code": 200,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "user": {
      "id": 1,
      "username": "alice",
      "email": "alice@example.com"
    }
  }
}

3. 获取当前用户信息（认证）：
curl http://localhost:8080/api/v1/me \
  -H "Authorization: Bearer 你的token"

4. 创建文章（认证）：
curl -X POST http://localhost:8080/api/v1/posts \
  -H "Authorization: Bearer 你的token" \
  -H "Content-Type: application/json" \
  -d '{"title":"Hello","content":"My first post"}'

5. 发表评论（认证）：
curl -X POST http://localhost:8080/api/v1/posts/1/comments \
  -H "Authorization: Bearer 你的token" \
  -H "Content-Type: application/json" \
  -d '{"content":"Great post!"}'

6. 获取文章列表（公开）：
curl http://localhost:8080/api/v1/posts

[统一响应结构]
{
  "code": 200,
  "message": "success",
  "data": {}
}

错误响应：
{
  "code": 401,
  "message": "Invalid or expired token"
}

[状态码说明]
200 : 成功
201 : 创建成功
400 : 请求参数错误
401 : 未认证或 Token 无效
403 : 无权限（非作者操作）
404 : 资源不存在
409 : 资源冲突（用户名或邮箱已存在）
500 : 服务器内部错误

======================================================================
PowerShell 测试示例
======================================================================
使用 Invoke-RestMethod，可自动解析 JSON 并提取 Token。

$base = "http://localhost:8080/api/v1"

# 1. 注册
Invoke-RestMethod -Uri "$base/auth/register" -Method Post `
    -ContentType "application/json" `
    -Body (@{ username = "alice"; password = "secret123"; email = "alice@example.com" } | ConvertTo-Json)

# 2. 登录并提取 token
$loginResp = Invoke-RestMethod -Uri "$base/auth/login" -Method Post `
    -ContentType "application/json" `
    -Body (@{ username = "alice"; password = "secret123" } | ConvertTo-Json)

$token = $loginResp.data.token
$headers = @{ Authorization = "Bearer $token" }

# 3. 创建文章
$newPost = Invoke-RestMethod -Uri "$base/posts" -Method Post `
    -Headers $headers -ContentType "application/json" `
    -Body (@{ title = "Hello"; content = "My first post" } | ConvertTo-Json)
$postId = $newPost.data.ID

# 4. 文章列表
Invoke-RestMethod -Uri "$base/posts" -Method Get

# 5. 发表评论
Invoke-RestMethod -Uri "$base/posts/$postId/comments" -Method Post `
    -Headers $headers -ContentType "application/json" `
    -Body (@{ content = "Great post!" } | ConvertTo-Json)

# 6. 获取评论
Invoke-RestMethod -Uri "$base/posts/$postId/comments" -Method Get

======================================================================
数据模型
======================================================================

[User 表]
ID        : uint   主键
Username  : string 用户名（唯一）
Password  : string 密码（bcrypt 加密，JSON 不输出）
Email     : string 邮箱（唯一）

[Post 表]
ID        : uint   主键
Title     : string 标题
Content   : string 内容
UserID    : uint   作者 ID
CreatedAt : time   创建时间
UpdatedAt : time   更新时间

[Comment 表]
ID        : uint   主键
Content   : string 评论内容
UserID    : uint   评论者 ID
PostID    : uint   所属文章 ID
CreatedAt : time   创建时间

======================================================================
安全说明
======================================================================

* 密码使用 bcrypt 加密存储，不返回给客户端
* JWT 默认有效期 24 小时
* 生产环境需替换 JWT_SECRET，建议使用 32 位以上随机字符串
* 文章更新或删除会校验作者身份，防止越权
* 删除文章时使用事务，级联删除该文章下的评论

======================================================================
常见问题 (FAQ)
======================================================================

Q: 启动时报 panic: ':postId' ... conflicts with existing wildcard ':id' ？
A: Gin 的路由树不允许同一路径前缀下出现两个不同名的通配符。
   请将评论路由的 :postId 统一改为 :id，并同步修改 Handler 中的 
   c.Param("postId") 改为 c.Param("id")。

Q: PowerShell 里 curl 参数报错？
A: PowerShell 把 curl 作为 Invoke-WebRequest 别名，请改用 curl.exe，
   或直接用 Invoke-RestMethod（推荐）。

Q: 如何切换到 MySQL？
A: 修改 config/config.go 中的 gorm.Open，替换为以下代码：

import "gorm.io/driver/mysql"

dsn := "user:pass@tcp(127.0.0.1:3306)/blog?charset=utf8mb4&parseTime=True&loc=Local"
DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})