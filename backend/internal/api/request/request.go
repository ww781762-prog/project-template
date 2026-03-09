package request

// 在此目录下定义各业务模块的请求参数结构体
// 使用 binding tag 进行参数校验
//
// 示例：
//
//	type CreateUserRequest struct {
//	    Username string `json:"username" binding:"required,min=3,max=50"`
//	    Password string `json:"password" binding:"required,min=8,max=100"`
//	    Email    string `json:"email" binding:"required,email"`
//	}
