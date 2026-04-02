package application

import (
	"context"
	"errors"

	"github.com/go-jimu/components/mediator"
	"github.com/samber/oops"

	"github.com/jacexh/fireman/internal/user/domain"
)

var (
	ErrEmailAlreadyExists    = errors.New("email already registered")
	ErrUsernameAlreadyExists = errors.New("username already taken")
	ErrInvalidCredentials    = errors.New("invalid email or password")
)

// --- Register ---

type CommandRegisterUserHandler struct {
	repo      domain.Repository
	queryRepo QueryRepository
	tokenSvc  TokenService
}

func NewCommandRegisterUserHandler(
	repo domain.Repository,
	queryRepo QueryRepository,
	tokenSvc TokenService,
) *CommandRegisterUserHandler {
	return &CommandRegisterUserHandler{repo: repo, queryRepo: queryRepo, tokenSvc: tokenSvc}
}

func (h *CommandRegisterUserHandler) Handle(ctx context.Context, cmd *CommandRegisterUser) (*UserTokenDTO, error) {
	exists, err := h.queryRepo.ExistsByEmail(ctx, cmd.Email)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if exists {
		return nil, ErrEmailAlreadyExists
	}

	exists, err = h.queryRepo.ExistsByUsername(ctx, cmd.Username)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if exists {
		return nil, ErrUsernameAlreadyExists
	}

	user, err := domain.NewUser(cmd.Username, cmd.Email, cmd.Password)
	if err != nil {
		return nil, err
	}

	if err := h.repo.Save(ctx, user); err != nil {
		return nil, oops.Wrap(err)
	}

	if m := mediator.Default(); m != nil {
		user.Events.Raise(m)
	}

	token, err := h.tokenSvc.Generate(user.ID)
	if err != nil {
		return nil, oops.Wrap(err)
	}

	return &UserTokenDTO{
		UserID:   user.ID,
		Username: user.Username,
		Email:    user.Email.String(),
		Token:    token,
	}, nil
}

// --- Login ---

type CommandLoginHandler struct {
	repo     domain.Repository
	tokenSvc TokenService
}

func NewCommandLoginHandler(repo domain.Repository, tokenSvc TokenService) *CommandLoginHandler {
	return &CommandLoginHandler{repo: repo, tokenSvc: tokenSvc}
}

func (h *CommandLoginHandler) Handle(ctx context.Context, cmd *CommandLogin) (*UserTokenDTO, error) {
	email, err := domain.NewEmail(cmd.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	user, err := h.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if !user.PasswordHash.Verify(cmd.Password) {
		return nil, ErrInvalidCredentials
	}

	token, err := h.tokenSvc.Generate(user.ID)
	if err != nil {
		return nil, oops.Wrap(err)
	}

	return &UserTokenDTO{
		UserID:   user.ID,
		Username: user.Username,
		Email:    user.Email.String(),
		Token:    token,
	}, nil
}
