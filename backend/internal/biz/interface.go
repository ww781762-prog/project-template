package biz

// 在此文件中定义数据层 Repository 接口
// 业务层通过接口依赖数据层，不依赖具体实现
//
// 示例：
//
//	type UserRepository interface {
//	    Create(ctx context.Context, user *model.User) error
//	    GetByID(ctx context.Context, id int64) (*model.User, error)
//	    Update(ctx context.Context, user *model.User) error
//	    Delete(ctx context.Context, id int64) error
//	    List(ctx context.Context, q *query.ListQuery) ([]*model.User, int64, error)
//	}
