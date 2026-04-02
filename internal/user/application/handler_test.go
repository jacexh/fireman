package application

import (
	"context"
	"testing"

	"github.com/jacexh/fireman/internal/user/domain"
)

// --- mock repository ---

type mockRepository struct {
	users map[string]*domain.User
}

func newMockRepository() *mockRepository {
	return &mockRepository{users: make(map[string]*domain.User)}
}

func (m *mockRepository) Get(ctx context.Context, id string) (*domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, domain.ErrConcurrentModification // simulate not found
	}
	return u, nil
}

func (m *mockRepository) GetByEmail(ctx context.Context, email domain.Email) (*domain.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, domain.ErrIncorrectPassword
}

func (m *mockRepository) Save(ctx context.Context, user *domain.User) error {
	m.users[user.ID] = user
	return nil
}

// --- mock query repository ---

type mockQueryRepository struct {
	emails    map[string]bool
	usernames map[string]bool
}

func newMockQueryRepository() *mockQueryRepository {
	return &mockQueryRepository{
		emails:    make(map[string]bool),
		usernames: make(map[string]bool),
	}
}

func (m *mockQueryRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	return m.emails[email], nil
}

func (m *mockQueryRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	return m.usernames[username], nil
}

// --- mock token service ---

type mockTokenService struct{}

func (m *mockTokenService) Generate(userID string) (string, error) {
	return "mock-jwt-token-" + userID, nil
}

// --- tests ---

func TestRegisterUser_Success(t *testing.T) {
	repo := newMockRepository()
	qr := newMockQueryRepository()
	ts := &mockTokenService{}
	h := NewCommandRegisterUserHandler(repo, qr, ts)

	dto, err := h.Handle(context.Background(), &CommandRegisterUser{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if dto.Username != "testuser" {
		t.Errorf("Username = %q, want %q", dto.Username, "testuser")
	}
	if dto.Token == "" {
		t.Error("expected non-empty token")
	}
}

func TestRegisterUser_DuplicateEmail(t *testing.T) {
	repo := newMockRepository()
	qr := newMockQueryRepository()
	qr.emails["test@example.com"] = true
	ts := &mockTokenService{}
	h := NewCommandRegisterUserHandler(repo, qr, ts)

	_, err := h.Handle(context.Background(), &CommandRegisterUser{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	})
	if err == nil {
		t.Error("expected error for duplicate email")
	}
}
