package blog

import (
	"context"

	"golang-blog-api/internal/common"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, blog *common.Blog) error {
	return r.db.WithContext(ctx).Create(blog).Error
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*common.Blog, error) {
	var blog common.Blog
	err := r.db.WithContext(ctx).Preload("Author").First(&blog, id).Error
	if err != nil {
		return nil, err
	}
	return &blog, nil
}

func (r *Repository) GetBySlug(ctx context.Context, slug string) (*common.Blog, error) {
	var blog common.Blog
	err := r.db.WithContext(ctx).Preload("Author").Where("slug = ?", slug).First(&blog).Error
	if err != nil {
		return nil, err
	}
	return &blog, nil
}

func (r *Repository) Update(ctx context.Context, blog *common.Blog) error {
	return r.db.WithContext(ctx).Save(blog).Error
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&common.Blog{}, id).Error
}

func (r *Repository) List(ctx context.Context, limit, offset int, status string) ([]*common.Blog, error) {
	var blogs []*common.Blog
	query := r.db.WithContext(ctx).Preload("Author")
	
	if status != "" {
		query = query.Where("status = ?", status)
	}
	
	err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&blogs).Error
	return blogs, err
}

func (r *Repository) ListByAuthor(ctx context.Context, authorID int64, limit, offset int) ([]*common.Blog, error) {
	var blogs []*common.Blog
	err := r.db.WithContext(ctx).Where("author_id = ?", authorID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&blogs).Error
	return blogs, err
}

func (r *Repository) Search(ctx context.Context, query string, limit, offset int) ([]*common.Blog, error) {
	var blogs []*common.Blog
	err := r.db.WithContext(ctx).Preload("Author").Where("title ILIKE ? OR content ILIKE ?", "%"+query+"%", "%"+query+"%").Order("created_at DESC").Limit(limit).Offset(offset).Find(&blogs).Error
	return blogs, err
}

func (r *Repository) IncrementViewCount(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Model(&common.Blog{}).Where("id = ?", id).UpdateColumn("view_count", gorm.Expr("view_count + ?", 1)).Error
}

func (r *Repository) ExistsBySlug(ctx context.Context, slug string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&common.Blog{}).Where("slug = ?", slug).Count(&count).Error
	return count > 0, err
}
