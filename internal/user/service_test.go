package user

import (
	"context"
	"testing"

	"golang-blog-api/internal/common"
)

// Mock repository for testing
type MockRepository struct {
	users  map[int64]*common.User
	nextID int64
}

// Ensure MockRepository implements RepositoryInterface
var _ RepositoryInterface = (*MockRepository)(nil)

func NewMockRepository() *MockRepository {
	return &MockRepository{
		users:  make(map[int64]*common.User),
		nextID: 1,
	}
}

func (m *MockRepository) Create(ctx context.Context, user *common.User) error {
	user.ID = m.nextID
	m.users[user.ID] = user
	m.nextID++
	return nil
}

func (m *MockRepository) GetByID(ctx context.Context, id int64) (*common.User, error) {
	if user, exists := m.users[id]; exists {
		return user, nil
	}
	return nil, nil
}

func (m *MockRepository) GetByUsername(ctx context.Context, username string) (*common.User, error) {
	for _, user := range m.users {
		if user.Username == username {
			return user, nil
		}
	}
	return nil, nil
}

func (m *MockRepository) GetByEmail(ctx context.Context, email string) (*common.User, error) {
	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, nil
}

func (m *MockRepository) Update(ctx context.Context, user *common.User) error {
	if _, exists := m.users[user.ID]; exists {
		m.users[user.ID] = user
		return nil
	}
	return nil
}

func (m *MockRepository) Delete(ctx context.Context, id int64) error {
	if _, exists := m.users[id]; exists {
		delete(m.users, id)
		return nil
	}
	return nil
}

func (m *MockRepository) List(ctx context.Context, limit, offset int) ([]*common.User, error) {
	var users []*common.User
	count := 0
	for _, user := range m.users {
		if count >= offset && len(users) < limit {
			users = append(users, user)
		}
		count++
	}
	return users, nil
}

func (m *MockRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	for _, user := range m.users {
		if user.Username == username {
			return true, nil
		}
	}
	return false, nil
}

func (m *MockRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	for _, user := range m.users {
		if user.Email == email {
			return true, nil
		}
	}
	return false, nil
}

func TestCreateUser(t *testing.T) {
	repo := NewMockRepository()
	service := NewService(repo)

	req := &CreateUserRequest{
		Username:  "testuser",
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "Test",
		LastName:  "User",
	}

	user, err := service.CreateUser(context.Background(), req)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if user.Username != req.Username {
		t.Errorf("Expected username %s, got %s", req.Username, user.Username)
	}

	if user.Email != req.Email {
		t.Errorf("Expected email %s, got %s", req.Email, user.Email)
	}

	if user.Role != "user" {
		t.Errorf("Expected role 'user', got %s", user.Role)
	}

	if !user.IsActive {
		t.Error("Expected user to be active")
	}
}

func TestCreateUserDuplicateUsername(t *testing.T) {
	repo := NewMockRepository()
	service := NewService(repo)

	// Create first user
	req1 := &CreateUserRequest{
		Username: "testuser",
		Email:    "test1@example.com",
		Password: "password123",
	}

	_, err := service.CreateUser(context.Background(), req1)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Try to create second user with same username
	req2 := &CreateUserRequest{
		Username: "testuser",
		Email:    "test2@example.com",
		Password: "password123",
	}

	_, err = service.CreateUser(context.Background(), req2)
	if err == nil {
		t.Error("Expected error for duplicate username")
	}
}

func TestGetUserByID(t *testing.T) {
	repo := NewMockRepository()
	service := NewService(repo)

	// Create a user first
	req := &CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	}

	createdUser, err := service.CreateUser(context.Background(), req)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Get user by ID
	user, err := service.GetUserByID(context.Background(), createdUser.ID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if user.ID != createdUser.ID {
		t.Errorf("Expected user ID %d, got %d", createdUser.ID, user.ID)
	}
}
