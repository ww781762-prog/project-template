# 大型 Gin 项目开发规范与架构规则书

## 一、项目概览与技术选型

### 1.1 项目定位

本规则书旨在为大型企业级 Gin Web 应用项目建立统一的开发规范和架构标准。项目采用经典的**三层架构**（API 层 → 业务层 → 数据层）结合依赖注入模式，确保代码具有良好的可读性、可维护性和可扩展性。该架构设计支持从单体架构向微服务架构的平滑演进，在项目初期保持敏捷开发效率的同时，为未来的业务复杂增长预留充分的扩展空间。技术栈的选择遵循成熟稳定、社区活跃的原则，所有依赖项均需经过安全评估和性能验证。

核心框架采用 Gin Web Framework，其高性能、轻量级的特性使其成为构建高并发 RESTful API 服务的理想选择。配合 Go Modules 进行依赖管理，配合 Viper 进行配置管理，配合 Zap 进行日志管理，形成一套完整的后端技术生态。数据库访问层采用 GORM 或 Ent ORM，支持多种数据库后端，缓存层支持 Redis 分布式缓存，文档自动生成采用 Swagger 规范。

### 1.2 核心依赖清单

本项目的核心技术依赖及其版本要求如下所示。依赖版本锁定在 go.mod 文件中，所有更新必须经过团队讨论和测试验证后方可引入。引入新依赖时需要评估其维护状态、社区活跃度和安全漏洞历史，确保不会为项目引入潜在风险。生产环境依赖必须使用正式发布版本，禁止使用 SNAPSHOT 或预发布版本。


| 类别      | 依赖名称                               | 主要用途        | 备注                   |
| ------- | ---------------------------------- | ----------- | -------------------- |
| Web 框架  | github.com/gin-gonic/gin           | HTTP 路由与中间件 | 核心框架                 |
| 配置管理    | github.com/spf13/viper             | 多格式配置加载     | 支持 YAML/JSON/TOML    |
| 日志系统    | go.uber.org/zap                    | 结构化日志       | 配合 lumberjack 实现日志轮转 |
| 数据库 ORM | gorm.io/gorm                       | 数据库对象映射     | 支持 MySQL/PostgreSQL  |
| 文档生成    | github.com/swaggo/gin-swagger      | API 文档自动生成  | 配合 swag 工具使用         |
| 依赖注入    | github.com/google/wire             | 编译时依赖注入     | 代码生成方式，无运行时开销        |
| 参数校验    | github.com/go-playground/validator | 请求参数验证      | 配合 Gin 绑定使用          |
| 缓存层     | github.com/go-redis/redis/v8       | Redis 客户端   | 分布式缓存支持              |
| 单元测试    | github.com/golang/mock             | 接口模拟        | 配合 gomock 使用         |


## 二、目录结构规范

### 2.1 整体目录布局

项目目录结构严格遵循 **golang-standards/project-layout** 标准，同时根据大型项目的实际需求进行适度扩展。目录划分清晰界定私有代码与公共库的边界：internal 目录包含仅限本项目使用的私有业务代码，pkg 目录包含可被外部项目引用的公共工具库。这种划分方式既保证了代码的封装性，又为未来可能的模块复用提供了可能性。

目录结构的设计充分考虑了团队协作效率，每个团队成员可以快速定位自己负责的代码模块，同时也便于代码审查和问题排查。以下是项目根目录的完整结构说明：

```
my_gin_project/
├── cmd/                          # 程序入口目录
│   └── app_server/               # 主服务程序
│       ├── main.go                # 程序入口文件
│       ├── wire.go                # Wire 依赖注入定义
│       └── wire_gen.go            # 自动生成的依赖注入代码
├── configs/                      # 配置文件目录
│   ├── config.yaml                # 应用主配置
│   ├── config-dev.yaml            # 开发环境配置
│   ├── config-prod.yaml           # 生产环境配置
│   └── swagger.yaml               # Swagger UI 配置
├── internal/                      # 私有应用代码（不可被外部引用）
│   ├── api/                       # Controller/Handler 层
│   │   ├── v1/                   # API 版本分组
│   │   │   ├── user.go           # 用户相关接口
│   │   │   └── order.go          # 订单相关接口
│   │   ├── request/              # 请求参数结构体
│   │   │   ├── user_req.go       # 用户请求参数
│   │   │   └── order_req.go      # 订单请求参数
│   │   └── response/             # 响应结构体
│   │       ├── user_resp.go      # 用户响应结构
│   │       └── order_resp.go    # 订单响应结构
│   ├── biz/                       # Service/UseCase 层（核心业务逻辑）
│   │   ├── user.go               # 用户业务逻辑
│   │   ├── order.go              # 订单业务逻辑
│   │   └── interface.go          # 业务层接口定义
│   ├── data/                      # Repository 层（数据访问）
│   │   ├── model/                # 数据库模型
│   │   │   ├── user_model.go     # 用户数据库模型
│   │   │   └── order_model.go   # 订单数据库模型
│   │   ├── query/                # 数据库查询逻辑
│   │   │   ├── user_query.go    # 用户数据查询
│   │   │   └── order_query.go   # 订单数据查询
│   │   ├── cache/                # Redis 缓存逻辑
│   │   │   └── user_cache.go    # 用户缓存操作
│   │   └── repository.go         # 数据仓储接口定义
│   ├── middleware/                # Gin 中间件
│   │   ├── auth.go               # 认证中间件
│   │   ├── cors.go              # 跨域中间件
│   │   ├── logging.go           # 日志中间件
│   │   ├── recovery.go          #  panic 恢复中间件
│   │   └── tracing.go            # 链路追踪中间件
│   ├── server/                    # 服务器配置与初始化
│   │   ├── http.go              # HTTP 服务器配置
│   │   ├── grpc.go              # gRPC 服务器配置（如需要）
│   │   └── router.go            # 路由注册逻辑
│   └── pkg/                      # 内部共享包（仅限本项目使用）
│       ├── logger/               # 日志封装
│       ├── errors/               # 统一错误码定义
│       ├── utils/                # 通用工具函数
│       └── config/               # 配置封装
├── pkg/                           # 公共库（可被外部项目引用）
│   ├── logger/                   # 日志公共库
│   ├── errors/                   # 错误公共库
│   ├── utils/                    # 工具公共库
│   └── middleware/               # 中间件公共库
├── api/                           # API 定义文件
│   ├── openapi/                 # OpenAPI/Swagger 定义
│   └── protobuf/                 # Protobuf 定义文件
├── scripts/                       # 脚本文件
│   ├── build.sh                  # 构建脚本
│   ├── migrate.sh                # 数据库迁移脚本
│   └── swagger.sh                # Swagger 生成脚本
├── test/                          # 外部集成测试
│   ├── integration/              # 集成测试
│   └── e2e/                      # 端到端测试
├── migrations/                    # 数据库迁移文件
├── docs/                          # 项目文档
├── .golangci.yml                 # GolangCI Lint 配置
├── .gitignore                    # Git 忽略配置
├── Dockerfile                     # Docker 镜像构建文件
├── docker-compose.yml             # Docker Compose 编排文件
├── Makefile                       # 构建自动化脚本
├── go.mod                        # Go 模块依赖
├── go.sum                        # 依赖校验和
└── README.md                      # 项目说明文档
```

### 2.2 各目录职责说明

**cmd 目录** 作为程序入口目录，仅包含启动程序所需的最少量代码。main.go 文件负责初始化配置、初始化日志、初始化依赖注入、启动服务器等核心流程。wire.go 定义依赖注入关系，wire_gen.go 由 Wire 工具自动生成。禁止在 cmd 目录下包含业务逻辑代码，所有业务逻辑必须放在 internal 目录下。

**internal 目录** 是项目私有代码的核心区域，其中的代码禁止被外部包导入。api 目录处理 HTTP 协议相关逻辑，包括请求参数的绑定与校验、调用业务层、返回响应结果。biz 目录包含纯业务逻辑，不应出现任何 HTTP 相关的代码（如 Gin 的 Context），仅处理业务规则和业务流程。data 目录负责数据持久化，包括数据库操作、缓存操作、外部 API 调用等，其中 model 子目录存放数据库模型定义。middleware 目录包含所有 Gin 中间件，实现认证、授权、日志、限流等功能。server 目录负责 HTTP/gRPC 服务器的创建和配置。pkg 目录用于存放项目内部的共享工具包。

**pkg 目录** 存放可被外部项目引用的公共库。这些代码不包含任何业务逻辑，仅提供通用功能。创建新的公共包时需要经过团队评审，确保其通用性和稳定性。

## 三、分层架构规范

### 3.1 架构分层概述

本项目采用经典的三层架构结合依赖注入模式，从外到内依次为：接口层（API Handler）、业务层（Biz）、数据层（Data）。每一层都有明确的职责边界和依赖规则，层与层之间通过接口进行通信，实现松耦合设计。这种架构模式使得各层可以独立开发、独立测试，当业务需求变化时，只需要修改相应层的代码，不会对其他层造成影响。

依赖方向始终从外层指向内层：API 层依赖业务层，业务层依赖数据层，内层代码不知道外层的存在。这种依赖倒置原则是实现可测试性和可维护性的关键。业务层通过接口依赖数据层，这样可以使用 Mock 对象替代真实的数据源进行单元测试，提高测试效率和测试覆盖率。

### 3.2 API 层规范

API 层（也称为 Handler 层或 Controller 层）是整个系统的对外接口层，负责处理 HTTP 请求和响应。该层的核心职责包括：接收客户端请求、解析和绑定请求参数、参数校验、调用业务层处理业务逻辑、构造响应数据、返回 HTTP 响应。API 层应该非常薄，不应包含复杂的业务逻辑判断，也不应直接操作数据库。

**核心规则如下**：

第一，参数绑定必须使用强类型结构体。使用 Gin 提供的 ShouldBindJSON、ShouldBindQuery、ShouldBindUri 等方法将请求参数绑定到预先定义好的结构体。禁止在 Handler 方法内部直接使用 map[string]interface{} 接收参数，所有参数必须有明确的结构定义，这有助于参数校验和代码维护。请求参数结构体定义在 internal/api/request 目录下，响应结构体定义在 internal/api/response 目录下。

第二，禁止在 API 层直接操作数据库。API 层的代码中不应出现 gorm.DB、redis.Client 等数据访问对象，所有数据操作必须通过调用业务层的方法完成。如果发现需要在 API 层直接访问数据库，说明业务逻辑的划分存在问题，需要重新设计。

第三，API 层方法必须保持简洁。每个 API 方法的代码行数建议控制在 50 行以内，如果方法过长，应该将部分逻辑抽取到业务层。方法的标准结构为：绑定参数、校验参数、调用业务层、处理业务错误、返回响应。

```go
// 错误示例：API 层包含业务逻辑
func (h *UserHandler) CreateUser(c *gin.Context) {
    var req request.CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, response.Error(400, "参数错误"))
        return
    }
    // 错误：直接在 API 层判断密码强度
    if len(req.Password) < 8 {
        c.JSON(400, response.Error(400, "密码长度不足"))
        return
    }
    // 错误：直接在 API 层操作数据库
    user := &model.User{
        Username: req.Username,
        Password: req.Password, // 错误：未加密
    }
    h.db.Create(user)
    c.JSON(200, response.Success(user))
}

// 正确示例：API 层仅负责请求处理
func (h *UserHandler) CreateUser(c *gin.Context) {
    var req request.CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, response.Error(400, "参数错误"))
        return
    }

    ctx := c.Request.Context()
    user, err := h.userBiz.CreateUser(ctx, &req)
    if err != nil {
        handleBusinessError(c, err)
        return
    }

    c.JSON(200, response.Success(user))
}
```

第四，统一错误处理。API 层应该定义统一的错误处理函数，将业务层返回的错误转换为 HTTP 响应。错误处理函数需要区分不同类型的错误：参数错误返回 400 状态码，业务错误返回对应状态码和错误码，系统错误返回 500 状态码。

### 3.3 业务层规范

业务层（Biz 层）是整个应用的核心，包含了所有的业务逻辑和业务规则。该层不依赖任何 Web 框架，不处理 HTTP 协议，完全独立于外部世界，这使得业务逻辑可以独立于接口类型进行测试和复用。业务层通过接口与数据层通信，根据接口定义调用数据访问方法，获取所需数据，执行业务逻辑，最后返回结果。

**核心规则如下**：

第一，业务层是业务逻辑的唯一栖息地。所有与业务相关的逻辑，包括业务规则校验、业务流程编排、业务状态转换等，都必须放在业务层。业务层应该是项目中最复杂的代码区域，也是单元测试的重点区域。业务层的方法应该具有明确的业务语义，方法名应该反映业务操作，而不是技术实现。

第二，业务层依赖数据层接口，不依赖具体实现。业务层定义数据访问接口（如 UserRepository、OrderRepository），数据层实现这些接口。业务层通过接口调用数据操作，而不直接依赖具体的数据库实现。这种设计使得业务层可以独立于数据库进行测试，使用 Mock 对象替代真实的数据库操作。接口定义应该放在 internal/biz/interface.go 文件中。

第三，事务管理在业务层完成。当业务操作需要涉及多个数据库操作时，需要保证这些操作在同一个事务中执行。业务层负责事务的开始、提交和回滚。数据层提供事务支持，业务层决定何时使用事务。事务的边界应该与业务边界一致，不建议在 API 层管理事务。

```go
// 业务层接口定义示例
type UserRepository interface {
    Create(ctx context.Context, user *model.User) error
    GetByID(ctx context.Context, id int64) (*model.User, error)
    Update(ctx context.Context, user *model.User) error
    Delete(ctx context.Context, id int64) error
    List(ctx context.Context, query *Query) ([]*model.User, int64, error)
}

type OrderRepository interface {
    Create(ctx context.Context, order *model.Order) error
    GetByID(ctx context.Context, id int64) (*model.Order, error)
    UpdateStatus(ctx context.Context, id int64, status int) error
    ListByUserID(ctx context.Context, userID int64) ([]*model.Order, error)
}

// 业务层实现示例
type UserBiz struct {
    userRepo  UserRepository
    orderRepo OrderRepository
    logger    *zap.Logger
}

func (b *UserBiz) CreateUser(ctx context.Context, req *request.CreateUserRequest) (*response.UserResponse, error) {
    // 业务规则校验
    if err := b.validateCreateUserRequest(req); err != nil {
        return nil, err
    }

    // 密码加密
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        return nil, errors.WithCode(ErrInternal, "密码加密失败")
    }

    // 构建数据库模型
    user := &model.User{
        Username: req.Username,
        Password: string(hashedPassword),
        Email:    req.Email,
        Status:   model.UserStatusActive,
    }

    // 调用数据层
    if err := b.userRepo.Create(ctx, user); err != nil {
        return nil, errors.WithCode(ErrDatabase, "创建用户失败")
    }

    // 返回响应
    return &response.UserResponse{
        ID:       user.ID,
        Username: user.Username,
        Email:    user.Email,
    }, nil
}
```

第四，模型转换。业务层负责将请求参数结构体（Request）转换为数据库模型（Model），或者将数据库模型转换为响应结构体（Response）。转换逻辑可以放在业务层内部，也可以封装成单独的转换函数。整个项目只需要维护两类模型：Request/Response 用于 API 层的数据传输，Model 用于数据库交互。业务层完成这两类模型之间的相互转换。

### 3.4 数据层规范

数据层（Data 层）是整个系统与数据存储交互的入口，负责数据的持久化和读取。该层直接与数据库、缓存、外部 API 等数据源交互，执行具体的数据操作。数据层应该保持简单，只负责数据存取，不包含业务逻辑。数据层实现了业务层定义的接口，将业务层与具体的数据存储技术解耦。

**核心规则如下**：

第一，数据层实现业务层定义的接口。数据层通过实现业务层定义的 Repository 接口来提供数据访问能力。接口定义在业务层，具体实现放在数据层。这种依赖倒置的设计使得更换数据库实现（如从 MySQL 切换到 PostgreSQL）时不需要修改业务层代码。

第二，数据库模型统一定义在 internal/data/model 目录下。每个模型对应一张数据库表，模型结构体包含 GORM 标签用于数据库映射。业务层和数据层共用同一套 Model，不需要额外的模型转换层。这种方式简洁直观，减少了不必要的代码量和心智负担。

```go
// 数据库模型 - internal/data/model/user.go
type User struct {
    ID        int64          `gorm:"column:id;primaryKey;autoIncrement"`
    Username  string         `gorm:"column:username;uniqueIndex;not null"`
    Password  string         `gorm:"column:password;not null"`
    Email     string         `gorm:"column:email;index"`
    Status    int            `gorm:"column:status;default:1"`
    CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime"`
    UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime"`
    DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (User) TableName() string {
    return "users"
}
```

第三，缓存策略在数据层实现。数据层负责实现缓存逻辑，包括缓存的读取、写入和过期处理。缓存是数据层的一部分，业务层不需要关心数据是从数据库还是从缓存获取的。缓存键的命名应该统一规范，通常采用 "业务名:实体名:ID" 的格式。缓存过期时间应该在配置文件中统一管理，避免硬编码。

第四，禁止在数据层包含业务判断。数据层的代码应该只关注数据存取，不应包含任何业务规则判断。例如，不应该在数据层的查询方法中判断用户状态是否有效，这种逻辑应该由业务层在调用数据层之前完成。数据层的职责是准确、快速地存取数据，不负责解释数据含义。

## 四、代码开发规范

### 4.1 命名规范

良好的命名是代码可读性的基础。本项目的命名规范遵循 Go 语言社区的最佳实践，同时根据项目实际情况进行适当补充。所有命名应该具有描述性，能够清晰表达其含义，避免使用无意义的缩写和单字母变量（循环计数器除外）。

**包名规范**：包名应该使用小写字母，采用单数形式，不使用下划线或混合大小写。例如，使用 user 而不是 users，使用 order 而不是 order_service。包名应该与目录名保持一致。包名的长度应该控制在合理范围内，通常不超过两个单词。当包名过长时，应该考虑使用有意义的缩写。

**结构体命名**：结构体名称采用大写字母开头的驼峰命名法（帕斯卡命名），如 UserService、OrderController。结构体名称应该清晰表达其代表的业务概念，避免使用过于通用的名称。每个结构体应该有明确的职责，不应该设计出"万能结构体"。

**接口命名**：接口名称应该以动词开头，表明其行为能力，如 Reader、Writer、Creater。接口名称采用大写字母开头的驼峰命名法。当接口名称需要以 er 结尾时，应该使用标准的英语复数形式或动名词形式，如 UserRepository、UserService。需要注意的是，Go 语言接口的命名惯例与 Java 等语言有所不同，不强制要求以 I 开头。

**变量命名**：变量名称采用小写字母开头的驼峰命名法（驼峰命名），如 userName、orderList。对于导出的变量（包外可见），首字母大写；对于未导出的变量（包内可见），首字母小写。变量命名应该简洁但有意义，避免使用无意义的名称如 temp、tmp、data。循环中的计数器可以使用 i、j、k 等简短名称。

**常量命名**：常量名称全部大写，采用下划线分隔单词，如 MAX_RETRY_COUNT。也可以采用大写字母开头的驼峰命名法，如 MaxRetryCount。整个项目中应该统一使用一种常量命名风格。建议在同一个包内保持一致。枚举类型的常量可以使用类型前缀来分组，如 UserStatusActive、UserStatusInactive。

**函数命名**：函数名称采用大写字母开头的驼峰命名法（导出函数）或小写字母开头的驼峰命名法（未导出函数）。函数名称应该以动词开头，表明其操作行为，如 GetUserByID、CreateOrder。避免使用不明确的动词如 Process、Handle。

### 4.2 错误处理规范

错误处理是 Go 语言编程中的重要话题。Go 语言没有异常机制，而是通过返回值传递错误，这种设计要求开发者显式地处理每一个错误。本项目制定了统一的错误处理规范，确保错误能够被正确地传递、记录和处理。

**核心规则如下**：

第一，禁止使用 panic 和 recover 处理业务错误。panic 应该是程序遇到无法恢复的错误时才使用的最后手段，如配置文件缺失、必要的依赖不可用等。业务逻辑中的错误应该通过返回值传递，不应该触发 panic。recover 只能在特定的场景下使用，如中间件中捕获可能发生的 panic 并记录日志，不应该使用 recover 吞掉错误后继续正常执行。

第二，使用自定义错误包定义业务错误码。本项目定义统一的错误码系统，每个错误码都有明确的含义和对应的用户提示信息。错误码通常包含系统级错误码（如 1000-1999 表示系统错误）和业务级错误码（如 2000-2999 表示用户相关错误）。错误结构应该包含 Code（错误码）、Message（用户提示）和 Internal（内部错误，用于调试）。

```go
// 错误定义示例 - internal/pkg/errors/errors.go
var (
    ErrSuccess = NewError(0, "操作成功")

    // 系统级错误 1000-1999
    ErrInternal      = NewError(1000, "系统内部错误")
    ErrDatabase      = NewError(1001, "数据库操作失败")
    ErrCache         = NewError(1002, "缓存操作失败")
    ErrInvalidParam  = NewError(1003, "参数错误")
    ErrNotFound      = NewError(1004, "资源不存在")
    ErrUnauthorized  = NewError(1005, "未授权")
    ErrForbidden     = NewError(1006, "禁止访问")

    // 业务级错误 2000-2999
    ErrUserNotFound     = NewError(2000, "用户不存在")
    ErrUserAlreadyExist = NewError(2001, "用户已存在")
    ErrInvalidPassword  = NewError(2002, "密码错误")
    ErrOrderNotFound    = NewError(3000, "订单不存在")
    ErrOrderClosed      = NewError(3001, "订单已关闭")
)

type Error struct {
    Code    int    `json:"code"`
    Message string `json:"msg"`
    Err     error  `json:"-"`
}

func (e *Error) Error() string {
    return e.Message
}

func (e *Error) Unwrap() error {
    return e.Err
}

func NewError(code int, message string) *Error {
    return &Error{
        Code:    code,
        Message: message,
    }
}

func WithError(err error, code int, message string) *Error {
    return &Error{
        Code:    code,
        Message: message,
        Err:     err,
    }
}
```

第三，错误向上传递时使用 fmt.Errorf 包裹。当底层函数返回错误时，上层函数应该在返回新错误时使用 fmt.Errorf 和 %w 格式动词包裹底层错误，保留完整的错误链。错误消息应该描述在哪个层面发生了什么问题，而不是简单地将底层错误消息返回给用户。错误包裹的层次不应该过多，通常一到两层即可。

```go
// 错误传递示例
func (b *UserBiz) GetUserByID(ctx context.Context, id int64) (*model.User, error) {
    user, err := b.userRepo.GetByID(ctx, id)
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, errors.WithError(err, ErrUserNotFound.Code, ErrUserNotFound.Message)
        }
        b.logger.Error("查询用户失败",
            zap.Int64("user_id", id),
            zap.Error(err))
        return nil, errors.WithError(err, ErrDatabase.Code, "查询用户失败")
    }
    return user, nil
}
```

第四，统一错误响应格式。所有 API 错误响应应该遵循统一的格式，包括错误码、错误消息和追踪 ID。成功响应也应该遵循统一的格式，便于客户端处理。API 层负责将业务错误转换为 HTTP 响应码和响应体。

### 4.3 日志规范

日志是系统运行监控和问题排查的重要手段。本项目采用 Uber 的 Zap 日志库，结合 Lumberjack 实现日志的自动轮转。结构化日志是最佳实践，能够方便地进行日志搜索和分析。

**核心规则如下**：

第一，必须使用结构化日志。禁止使用 fmt.Printf 或 log.Println，应该使用 Zap 提供的结构化日志方法。结构化日志使用键值对格式，便于日志分析和检索。基本语法为 logger.Info("消息", zap.Int("id", id), zap.String("name", name))。键名应该使用小写字母开头的驼峰命名法，保持风格一致。

第二，所有日志必须包含 TraceID。TraceID 是请求追踪的关键标识，能够将一次请求的所有日志串联起来。TraceID 应该从 HTTP 请求的 Context 中获取，如果请求中没有，则生成一个新的 TraceID 并放入 Context。每个日志行都应该包含 TraceID 字段。

```go
// 日志记录示例
func (h *UserHandler) GetUser(c *gin.Context) {
    traceID := c.GetString("trace_id")
    if traceID == "" {
        traceID = uuid.New().String()
    }

    logger := h.logger.With(zap.String("trace_id", traceID))

    userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        logger.Warn("用户ID解析失败",
            zap.String("param", c.Param("id")),
            zap.Error(err))
        c.JSON(400, response.Error(400, "参数错误"))
        return
    }

    logger.Info("开始查询用户", zap.Int64("user_id", userID))

    user, err := h.userBiz.GetUserByID(c.Request.Context(), userID)
    if err != nil {
        logger.Error("查询用户失败", zap.Error(err))
        handleError(c, err)
        return
    }

    logger.Info("查询用户成功", zap.Int64("user_id", userID))
    c.JSON(200, response.Success(user))
}
```

第三，合理选择日志级别。Debug 级别用于开发环境，详细记录所有执行步骤和变量值，生产环境不应输出；Info 级别记录正常的业务流程和关键节点，如服务启动、接口调用、订单创建等；Warn 级别记录可恢复的异常或需要关注的预警信息，如重试成功、缓存未命中等；Error 级别记录导致操作失败的异常，需要配合报警通知相关人员。

第四，日志内容不包含敏感信息。禁止在日志中记录用户密码、Token、身份证号、银行卡号等敏感信息。如果需要记录用户身份，使用用户 ID 而不是用户名。日志文件应该设置合理的访问权限，防止未授权访问。生产环境的日志级别应设置为 Info 及以上，避免输出过多调试信息。

### 4.4 数据库操作规范

数据库是大多数应用的核心数据存储，数据库操作的质量直接影响应用的性能和稳定性。本项目在数据库操作方面制定了一系列规范，确保数据库访问的安全、高效和可维护。

**核心规则如下**：

第一，使用数据库迁移管理 schema 变更。禁止手动在生产数据库上执行 DDL 语句，所有数据库表结构变更必须通过迁移脚本管理。迁移文件应该包含 Up 和 Down 两个方法，Up 方法执行升级操作，Down 方法执行回滚操作。迁移文件应该有清晰的命名，如 20240101_create_users_table.go。建议使用专门的迁移工具如 golang-migrate 或 GORM 的 AutoMigrate 功能。

```go
// 迁移文件示例
func init() {
    migration.RegisterCreate("20240101_create_users_table", func(m * migrate.Migrator) {
        m.CreateTable("users", func(table *migrate.Table) {
            table.Column("id", migrate.ColumnTypeBigInt, migrate.PrimaryKey, migrate.AutoIncrement)
            table.Column("username", migrate.ColumnTypeVarchar, migrate.Length(50), migrate.Unique, migrate.NotNull)
            table.Column("password", migrate.ColumnTypeVarchar, migrate.Length(255), migrate.NotNull)
            table.Column("email", migrate.ColumnTypeVarchar, migrate.Length(100))
            table.Column("status", migrate.ColumnTypeInt, migrate.Default(1))
            table.Column("created_at", migrate.ColumnTypeTimestamp)
            table.Column("updated_at", migrate.ColumnTypeTimestamp)
            table.Column("deleted_at", migrate.ColumnTypeTimestamp)

            table.Index("idx_username", "username")
            table.Index("idx_email", "email")
            table.Index("idx_status", "status")
            table.Index("idx_created_at", "created_at")
        })
    })
}
```

第二，所有表必须包含审计字段。created_at 和 updated_at 字段用于记录数据的创建时间和最后更新时间，采用时间戳类型。如果使用逻辑删除，必须包含 deleted_at 字段（gorm.DeletedAt 类型）。这些字段由 GORM 自动管理，不需要在代码中手动设置。审计字段对于问题排查和数据一致性维护非常重要。

第三，合理使用索引。根据查询需求为高频查询字段创建索引。复合索引的字段顺序应该遵循最左前缀原则，将区分度高的字段放在前面。避免创建过多的索引，每个索引都会增加写操作的开销。使用 EXPLAIN 分析慢查询，根据分析结果优化索引。索引命名应该遵循统一规范，如 idx_table_column。

第四，使用预编译语句防止 SQL 注入。GORM 自动使用预编译语句，能够有效防止 SQL 注入攻击。禁止使用字符串拼接的方式构建 SQL 语句，禁止将用户输入直接嵌入 SQL 语句中。如果必须使用原生 SQL，使用 gorm.Exec 或 gorm.Raw 方法，并确保参数通过占位符传入。、


### 4.5 ORM 与原生 SQL 使用规范

在大型 Gin 项目中，数据库层的实现应该采用 **ORM 为主，原生 SQL 为辅** 的策略。这种混合方式能够在开发效率和性能之间取得最佳平衡。

**优先使用 GORM ORM**：对于约 90% 的数据库操作，应该使用 GORM 提供的 ORM 功能。标准 CRUD 操作（Create、Read、Update、Delete）、简单查询（单表查询、关联查询、预加载）、事务管理等场景都适合使用 GORM。使用 ORM 能够显著提升开发效率，代码更加简洁易读，同时自动处理 SQL 注入防护。

```go
// 使用 GORM 的标准示例 - internal/data/query/user_query.go
func (q *UserQuery) GetByID(ctx context.Context, id int64) (*model.User, error) {
    var user model.User
    err := q.db.WithContext(ctx).First(&user, id).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    return &user, err
}

func (q *UserQuery) List(ctx context.Context, query *ListQuery) ([]*model.User, int64, error) {
    var users []*model.User
    var total int64

    db := q.db.WithContext(ctx).Model(&model.User{})

    // 动态条件构建
    if query.Status != nil {
        db = db.Where("status = ?", *query.Status)
    }

    // 计数统计
    db.Count(&total)

    // 分页查询
    offset := (query.Page - 1) * query.PageSize
    err := db.Offset(offset).Limit(query.PageSize).Order("created_at DESC").Find(&users).Error

    return users, total, err
}
```

**适合使用原生 SQL 的场景**：在以下特定场景中，可以合理使用原生 SQL。复杂查询场景包括多表联合查询、复杂聚合查询、窗口函数等，GORM 难以优雅表达的 SQL。性能优化场景包括对极致性能有要求的查询，GORM 无法优化的 SQL。特定数据库功能场景包括使用特定数据库的方言特性，如 MySQL 的 JSON 函数、PostgreSQL 的数组类型等。

```go
// 复杂查询使用原生 SQL - internal/data/query/order_query.go
func (q *OrderQuery) GetUserOrderStats(ctx context.Context, userID int64) (*OrderStats, error) {
    sql := `
        SELECT
            COUNT(*) as total_orders,
            SUM(total_amount) as total_amount,
            AVG(total_amount) as avg_amount,
            MAX(created_at) as last_order_time
        FROM orders
        WHERE user_id = ? AND deleted_at IS NULL
    `

    var stats OrderStats
    err := q.db.WithContext(ctx).Raw(sql, userID).Scan(&stats).Error

    return &stats, err
}
```

**分层目录设计建议**：在实际项目中，可以采用分层目录设计来组织不同类型的数据库操作。

```
internal/data/
├── model/           # 数据库模型
├── query/           # GORM 查询逻辑
├── raw/            # 原生 SQL 查询
│   ├── user_raw.go
│   └── order_raw.go
├── cache/           # Redis 缓存
└── repository.go    # 统一接口暴露
```

**统一接口暴露**：无论使用 GORM 还是原生 SQL，都应该通过统一的 Repository 接口暴露给业务层。

```go
// 统一接口定义 - internal/biz/interface.go
type UserRepository interface {
    Create(ctx context.Context, user *model.User) error
    GetByID(ctx context.Context, id int64) (*model.User, error)
    GetByUsername(ctx context.Context, username string) (*model.User, error)
    List(ctx context.Context, query *ListQuery) ([]*model.User, int64, error)
    // 原生 SQL 方法
    GetUserOrderStats(ctx context.Context, userID int64) (*OrderStats, error)
}
```

**使用场景对照表**：

| 场景 | 推荐方式 | 选择原因 |
|------|----------|----------|
| 标准 CRUD 操作 | GORM | 开发效率高，代码简洁 |
| 单表简单查询 | GORM | 自动处理预编译、注入防护 |
| 关联查询 | GORM Preload/Joins | 简化关联逻辑 |
| 复杂统计报表 | 原生 SQL | GORM 难以表达复杂 SQL |
| 极致性能优化 | 原生 SQL | 减少 ORM 框架开销 |
| 特定数据库特性 | 原生 SQL | 充分利用数据库方言优势 |

**最佳实践总结**：保持代码一致性，复杂 SQL 应该封装在独立的文件中，并添加清晰的注释说明。原生 SQL 应该集中在 data/raw 包中管理，便于后续维护和性能调优。避免在业务层直接拼接 SQL 字符串，所有 SQL 操作必须通过数据层接口进行。
## 五、API 设计规范

### 5.1 RESTful API 设计原则

本项目的 API 设计遵循 RESTful 架构风格，使用标准的 HTTP 方法表达操作语义，URL 路径表示资源层级关系，HTTP 状态码表示请求结果。RESTful API 是一种被广泛采用的 Web API 设计模式，具有良好的可读性、可扩展性和标准性。

**资源命名规范**：资源名称使用小写字母，采用复数形式，如 users、orders、products。资源名称应该是名词，表示业务实体，而不是动词。资源层级应该扁平化，避免过深的嵌套关系，如 /users/123/orders/456 优于 /users/123/addresses/456/orders。如果资源之间的关系比较复杂，考虑使用查询参数来过滤和筛选。

**HTTP 方法使用规范**：GET 方法用于获取资源，应该是幂等的，多次执行不会产生副作用。POST 方法用于创建资源，每次执行都会创建新的资源。PUT 方法用于完整更新资源，客户端提供资源的完整表示。PATCH 方法用于部分更新资源，客户端只提供需要更新的字段。DELETE 方法用于删除资源，应该是幂等的。需要注意的是，POST 和 PUT/PATCH 在语义上有区别，POST 用于创建新资源，PUT/PATCH 用于更新已有资源。

**路径变量规范**：URL 中的路径变量使用冒号加变量名表示，如 /users/:id。路径变量的命名应该使用单数形式，如 :user_id 而不是 :users_id。路径变量应该是资源的主键或唯一标识。路径变量的值在 API 层需要进行了类型转换和校验。

```
# API 路径示例
GET    /api/v1/users              # 获取用户列表
POST   /api/v1/users              # 创建用户
GET    /api/v1/users/:id          # 获取用户详情
PUT    /api/v1/users/:id          # 完整更新用户
PATCH  /api/v1/users/:id          # 部分更新用户
DELETE /api/v1/users/:id          # 删除用户

GET    /api/v1/users/:id/orders   # 获取用户的订单列表
POST   /api/v1/users/:id/orders   # 为用户创建订单
```

### 5.2 统一响应格式

所有 API 响应应该遵循统一的格式，便于客户端进行解析和处理。响应体使用 JSON 格式，包含状态码、消息、数据和追踪ID 四个基本字段。这种统一的响应格式使得客户端可以统一处理成功和失败响应，简化了错误处理逻辑。

**响应结构定义**：

```go
// 通用响应结构
type Response struct {
    Code    int         `json:"code"`
    Message string      `json:"msg"`
    Data    interface{} `json:"data,omitempty"`
    TraceID string      `json:"trace_id,omitempty"`
}

// 成功响应
func Success(data interface{}) Response {
    return Response{
        Code:    0,
        Message: "success",
        Data:    data,
    }
}

// 分页响应
type PageResponse struct {
    List       interface{} `json:"list"`
    Total      int64       `json:"total"`
    Page       int         `json:"page"`
    PageSize   int         `json:"page_size"`
}

func SuccessPage(data interface{}, total int64, page, pageSize int) Response {
    return Response{
        Code: 0,
        Message: "success",
        Data: PageResponse{
            List:     data,
            Total:    total,
            Page:     page,
            PageSize: pageSize,
        },
    }
}

// 错误响应
func Error(code int, message string) Response {
    return Response{
        Code:    code,
        Message: message,
    }
}
```

**响应示例**：

成功响应示例：

```json
{
    "code": 0,
    "msg": "success",
    "data": {
        "id": 1,
        "username": "john",
        "email": "john@example.com"
    },
    "trace_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

分页列表响应示例：

```json
{
    "code": 0,
    "msg": "success",
    "data": {
        "list": [
            {"id": 1, "username": "john"},
            {"id": 2, "username": "jane"}
        ],
        "total": 100,
        "page": 1,
        "page_size": 10
    },
    "trace_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

错误响应示例：

```json
{
    "code": 2001,
    "msg": "用户已存在",
    "trace_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

### 5.3 参数校验规范

API 接收的参数必须进行严格的校验，确保数据的合法性和完整性。参数校验分为两个层次：框架级别的绑定校验和业务规则校验。框架级别的校验在 API 层完成，包括参数类型、必填项、格式等；业务规则校验在业务层完成，包括业务逻辑相关的规则。

**参数绑定校验**：使用 go-playground/validator 进行参数校验。在请求参数结构体上使用 tag 定义校验规则，如 required、email、min、max 等。常见的校验规则包括：required 表示必填字段；omitempty 表示可选字段；email 表示邮箱格式；min、max 表示数值或字符串长度范围；len 表示精确长度；oneof 表示枚举值范围。

```go
// 请求参数结构体示例
type CreateUserRequest struct {
    Username string `json:"username" binding:"required,min=3,max=50"`
    Password string `json:"password" binding:"required,min=8,max=100"`
    Email    string `json:"email" binding:"required,email"`
    Phone    string `json:"phone" binding:"omitempty,e164"`
    Status   int    `json:"status" binding:"omitempty,oneof=0 1 2"`
}

type UpdateUserRequest struct {
    Username string `json:"username" binding:"omitempty,min=3,max=50"`
    Email    string `json:"email" binding:"omitempty,email"`
    Phone    string `json:"phone" binding:"omitempty,e164"`
}

type ListQueryRequest struct {
    Page     int `json:"page" binding:"omitempty,min=1"`
    PageSize int `json:"page_size" binding:"omitempty,min=1,max=100"`
}
```

**校验错误处理**：参数校验失败时，Gin 会返回错误信息。API 层需要将框架级别的校验错误转换为统一的错误响应格式，隐藏内部实现细节，只返回用户友好的错误消息。业务层在接收到请求参数后，还需要进行业务规则校验，如用户名是否已存在、订单状态是否允许修改等。

### 5.4 API 文档规范

本项目使用 Swagger 自动生成 API 文档。所有 API 接口都必须添加 Swagger 注释，包括接口说明、请求参数、响应格式等信息。Swagger 文档是 API 开发者和消费者的重要参考，应该保持与代码的同步更新。

**Swagger 注释规范**：每个 API Handler 方法都需要添加 Swagger 注释，包括 @Summary（接口概述）、@Description（详细说明）、@Tags（接口分组）、@Accept、@Produce、@Param（参数定义）、@Success（成功响应）、@Failure（失败响应）等。

```go
// Swagger 注释示例
// @Summary 创建用户
// @Description 创建新用户，需要提供用户名、密码和邮箱
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param request body request.CreateUserRequest true "创建用户请求"
// @Success 200 {object} response.Response{data=response.UserResponse}
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
    // Handler 实现
}
```

生成 Swagger 文档的命令：

```bash
swag init -g cmd/app_server/main.go -o docs/swagger
```

启动服务后，可以通过访问 /swagger/index.html 查看 API 文档。

## 六、自动化与测试规范

### 6.1 代码质量检查

代码质量是项目可维护性的基础。本项目使用 golangci-lint 进行代码质量检查，涵盖代码风格、潜在错误、代码复杂度等多个维度。所有代码在提交前必须通过本地 linter 检查，CI 流程中也会强制执行 linter 检查。

**golangci-lint 配置**：项目根目录需要包含 .golangci.yml 配置文件。配置应该启用必要的 linter，包括 gofmt（代码格式）、goimports（导入排序）、errcheck（错误检查）、staticcheck（静态分析）、revive（代码风格）、govet（潜在错误检查）等。建议启用所有推荐的 linter，并根据项目实际情况调整配置。

```yaml
# .golangci.yml 配置示例
run:
  timeout: 5m
  tests: true

linters:
  enable:
    - gofmt
    - goimports
    - errcheck
    - staticcheck
    - revive
    - gosimple
    - govet
    - ineffassign
    - typecheck
    - unused
    - gosec

linters-settings:
  govet:
    check-shadowing: true
  errcheck:
    check-type-assertions: true
  revive:
    rules:
      - name: var-naming
      - name: package-comments
      - name: exported
  gosec:
    excludes:
      - G104

issues:
  exclude-use-default: false
  max-issues-per-linter: 0
  max-same-issues: 0
```

**检查命令**：

```bash
golangci-lint run ./...
```

### 6.2 测试策略

本项目采用分层测试策略，包括单元测试、集成测试和端到端测试。不同层次的测试关注点不同，覆盖的场景也不同。测试代码应该与生产代码具有相同的代码质量标准，同样需要遵循命名规范和代码规范。

**单元测试规范**：单元测试针对业务层（Biz 层）的纯业务逻辑进行测试。使用 gomock 模拟数据层依赖，实现对业务逻辑的独立测试。单元测试应该覆盖业务层的主要方法和边界条件。测试覆盖率是项目质量的重要指标，建议业务层代码覆盖率不低于 60%。

```go
// 单元测试示例
func TestUserBiz_CreateUser(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()

    mockUserRepo := NewMockUserRepository(ctrl)
    mockLogger := zap.NewNop()

    biz := NewUserBiz(mockUserRepo, mockLogger)

    req := &request.CreateUserRequest{
        Username: "testuser",
        Password: "password123",
        Email:    "test@example.com",
    }

    // 设置期望：调用 Create 方法，返回 nil 错误
    mockUserRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil).Times(1)

    // 执行测试
    resp, err := biz.CreateUser(context.Background(), req)

    // 断言结果
    assert.NoError(t, err)
    assert.NotNil(t, resp)
    assert.Equal(t, "testuser", resp.Username)
}
```

**集成测试规范**：集成测试针对数据层（Data 层）进行测试，验证数据库操作的正确性。集成测试需要连接真实的数据库，建议使用 Docker 容器或测试数据库。集成测试应该覆盖数据层的主要查询方法和数据转换逻辑。

**端到端测试规范**：端到端测试针对完整的 API 接口进行测试，验证整个请求-响应流程。端到端测试需要启动完整的应用服务，发送真实的 HTTP 请求，验证响应是否符合预期。端到端测试是最高层次的测试，也是成本最高的测试，应该选择核心业务流程进行端到端测试。

### 6.3 CI/CD 流程规范

持续集成和持续部署是现代软件开发的最佳实践。本项目应该建立自动化的 CI/CD 流程，确保代码质量、自动化测试和快速部署。CI/CD 流程应该在代码提交到主分支时自动触发。

**CI 流程步骤**：代码提交后，首先执行代码格式检查（gofmt、goimports）；然后执行静态代码分析（golangci-lint）；接着执行单元测试和覆盖率统计；最后执行构建（go build）。只有所有检查都通过，代码才能合并到主分支。

**CD 流程步骤**：代码合并到主分支后，自动触发 Docker 镜像构建流程；构建完成后将镜像推送到镜像仓库（如 Docker Hub、Harbor 或云厂商 Registry）；然后拉取镜像部署到测试环境，执行集成测试和端到端测试；测试通过后，部署到预发布环境进行最终验证；最后手动触发或自动部署到生产环境。所有环境统一使用 Docker 容器化部署，确保环境一致性。

## 七、配置与环境规范

### 7.1 配置文件规范

本项目使用 Viper 进行配置管理，支持多种配置文件格式（YAML、JSON、TOML）和环境变量覆盖。配置应该与代码分离，通过配置文件或环境变量传入。敏感信息如数据库密码、API 密钥等必须通过环境变量传入，禁止写在配置文件中。

**配置文件结构**：

```yaml
# config.yaml 示例
app:
  name: my-gin-project
  version: 1.0.0
  mode: dev  # dev, test, prod
  host: 0.0.0.0
  port: 8080

log:
  level: debug  # debug, info, warn, error
  format: json  # json, text
  output:
    console: true
    file:
      enabled: true
      path: ./logs/app.log
      max_size: 100
      max_backups: 30
      max_age: 7
      compress: true

database:
  driver: mysql
  host: localhost
  port: 3306
  database: myapp
  username: root
  password: ${DB_PASSWORD}  # 从环境变量读取
  charset: utf8mb4
  max_idle_conns: 10
  max_open_conns: 100
  conn_max_lifetime: 3600

redis:
  host: localhost
  port: 6379
  password: ${REDIS_PASSWORD}
  db: 0
  pool_size: 10

jwt:
  secret: ${JWT_SECRET}
  expire: 7200  # seconds

swag:
  host: localhost:8080
```

### 7.2 环境变量规范

敏感配置必须通过环境变量传入，配置文件中的敏感信息使用占位符。常见的环境变量包括数据库密码、Redis 密码、JWT 密钥、第三方 API 密钥等。环境变量命名应该遵循统一规范，使用下划线分隔的大写字母，如 DB_PASSWORD、REDIS_PASSWORD。

**环境变量加载**：Viper 支持自动从环境变量读取配置，配置键支持嵌套访问。在配置文件中使用 ${VAR_NAME} 语法引用环境变量，Viper 会自动替换为环境变量的值。建议为不同环境（开发、测试、生产）准备不同的环境变量文件，使用工具如 direnv 或 dotenv 管理。

## 八、Docker 部署规范

### 8.1 Dockerfile 规范

项目统一使用 Docker 进行容器化部署，所有环境（开发、测试、预发布、生产）必须通过 Docker 容器运行，确保环境一致性。Dockerfile 采用多阶段构建，减小最终镜像体积，提高安全性。

**标准 Dockerfile**：

```dockerfile
# 构建阶段
FROM golang:1.23-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/bin/server ./cmd/app_server

# 运行阶段
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app

COPY --from=builder /app/bin/server .
COPY --from=builder /app/configs ./configs

EXPOSE 8080

ENTRYPOINT ["./server"]
```

**Dockerfile 要求**：必须使用多阶段构建，构建阶段使用完整的 Go 镜像，运行阶段使用最小的 Alpine 镜像。构建时使用 `-ldflags="-w -s"` 去除调试信息以减小二进制体积。运行阶段只复制必要的文件（二进制文件和配置文件），不复制源代码。禁止在镜像中包含敏感信息，所有密钥和密码通过环境变量或挂载配置传入。

### 8.2 Docker Compose 规范

开发和测试环境使用 Docker Compose 编排服务，统一管理应用及其依赖（MySQL、Redis 等）。

**标准 docker-compose.yml**：

```yaml
version: "3.8"

services:
  app:
    build:
      context: .
      dockerfile: Dockerfile
    ports:
      - "8080:8080"
    depends_on:
      mysql:
        condition: service_healthy
      redis:
        condition: service_healthy
    environment:
      - APP_MODE=dev
      - DB_HOST=mysql
      - DB_PORT=3306
      - DB_DATABASE=myapp
      - DB_USERNAME=root
      - DB_PASSWORD=${DB_PASSWORD}
      - REDIS_HOST=redis
      - REDIS_PORT=6379
      - REDIS_PASSWORD=${REDIS_PASSWORD}
      - JWT_SECRET=${JWT_SECRET}
    volumes:
      - ./configs:/app/configs
    restart: unless-stopped
    networks:
      - app-network

  mysql:
    image: mysql:8.0
    environment:
      - MYSQL_ROOT_PASSWORD=${DB_PASSWORD}
      - MYSQL_DATABASE=myapp
      - MYSQL_CHARSET=utf8mb4
    ports:
      - "3306:3306"
    volumes:
      - mysql-data:/var/lib/mysql
      - ./migrations:/docker-entrypoint-initdb.d
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "localhost"]
      interval: 10s
      timeout: 5s
      retries: 3
    restart: unless-stopped
    networks:
      - app-network

  redis:
    image: redis:7-alpine
    command: redis-server --requirepass ${REDIS_PASSWORD}
    ports:
      - "6379:6379"
    volumes:
      - redis-data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "-a", "${REDIS_PASSWORD}", "ping"]
      interval: 10s
      timeout: 5s
      retries: 3
    restart: unless-stopped
    networks:
      - app-network

volumes:
  mysql-data:
  redis-data:

networks:
  app-network:
    driver: bridge
```

**Docker Compose 要求**：所有服务必须配置 `healthcheck`，确保依赖服务就绪后应用才启动。敏感信息通过 `.env` 文件传入环境变量，`.env` 文件必须加入 `.gitignore`，禁止提交到代码仓库。数据持久化使用命名卷（named volumes），避免数据随容器销毁丢失。所有服务应加入同一网络，通过服务名互相访问。

### 8.3 .dockerignore 规范

项目根目录必须包含 `.dockerignore` 文件，排除不必要的文件进入构建上下文，加快镜像构建速度。

```
.git
.gitignore
.env
*.md
docs/
test/
bin/
coverage.out
docker-compose.yml
.golangci.yml
```

### 8.4 镜像版本管理

Docker 镜像标签（tag）采用语义化版本号，格式为 `项目名:版本号`。开发环境使用 `latest` 标签，测试和生产环境必须使用具体版本号（如 `v1.2.3`）或 Git commit SHA。禁止在生产环境使用 `latest` 标签，避免版本不可追溯。推送镜像到仓库时，同时推送版本号标签和 `latest` 标签。

## 九、验收标准

### 9.1 代码提交前检查清单

开发人员在提交代码前必须确保以下检查项全部通过：

**编译检查**：`go build ./cmd/...` 命令执行无错误，无警告。确保代码能够成功编译是提交代码的最基本要求。如果代码无法编译，应该首先解决编译错误，而不是提交代码等待 CI 失败。

**Lint 检查**：`golangci-lint run ./...` 命令执行无警告。建议在提交前运行本地 linter 检查，避免 CI 流程因为代码风格问题失败。linter 检查应该作为开发流程的一部分，而不是被动的检查。

**单元测试**：业务层单元测试全部通过。运行 `go test ./internal/biz/...` 确保业务逻辑测试通过。如果业务逻辑发生变化或新增，需要同步更新或添加相应的测试用例。

### 9.2 服务启动检查

服务启动后应该进行以下健康检查：

**健康检查接口**：访问 /healthz 接口应返回 200 状态码和健康状态。健康检查接口应该检查关键依赖的连接状态，如数据库、Redis 等。如果任何关键依赖不可用，健康检查应该返回失败状态。

**Swagger 文档**：访问 /swagger/index.html 应能正常显示 API 文档。如果 Swagger 文档无法访问，可能是 swag 工具未执行或静态文件未正确配置。

### 9.3 性能基线要求

作为大型项目，需要关注以下性能指标：

**API 响应时间**：核心接口的 P95 响应时间应低于 200ms（不含网络延迟和数据库查询时间）。如果响应时间过长，需要分析瓶颈并进行优化。数据库查询优化、缓存策略、代码逻辑优化都是可能的优化方向。

**并发能力**：服务应能支撑预期的并发请求量。可以通过压力测试工具（如 wrk、vegeta）进行测试。并发能力的瓶颈可能出现在 CPU、内存、网络连接池、数据库连接池等多个方面，需要根据实际情况进行针对性优化。

## 附录：Makefile 常用命令

以下是项目常用的 Makefile 命令，可用于快速执行日常开发任务：

```makefile
.PHONY: build run test lint swag clean docker

# 构建二进制文件
build:
	go build -o bin/app_server ./cmd/app_server

# 运行开发服务器
run:
	go run ./cmd/app_server

# 运行单元测试
test:
	go test -v -coverprofile=coverage.out ./...

# 运行代码质量检查
lint:
	golangci-lint run ./...

# 生成 Swagger 文档
swag:
	swag init -g cmd/app_server/main.go -o docs/swagger

# 清理构建产物
clean:
	rm -rf bin/
	rm -f coverage.out

# 运行 golangci-lint 并自动修复
lint-fix:
	golangci-lint run --fix ./...

# 运行特定包的测试
test-unit:
	go test -v ./internal/biz/...

test-integration:
	go test -v ./internal/data/...

# Docker 镜像构建
docker-build:
	docker build -t app_server:latest .

# Docker Compose 启动（开发环境）
docker-up:
	docker-compose up -d

# Docker Compose 停止
docker-down:
	docker-compose down

# Docker Compose 查看日志
docker-logs:
	docker-compose logs -f app

# 运行所有检查（CI 流程）
ci: lint test build
```

