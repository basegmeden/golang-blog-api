package user

import (
	"context"

	"golang-blog-api/internal/common"
)

// Repository interface defines the contract for user data operations
type RepositoryInterface interface {
	Create(ctx context.Context, user *common.User) error
	GetByID(ctx context.Context, id int64) (*common.User, error)
	GetByUsername(ctx context.Context, username string) (*common.User, error)
	GetByEmail(ctx context.Context, email string) (*common.User, error)
	Update(ctx context.Context, user *common.User) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int) ([]*common.User, error)
	ExistsByUsername(ctx context.Context, username string) (bool, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}

// Ensure Repository implements RepositoryInterface
var _ RepositoryInterface = (*Repository)(nil)
