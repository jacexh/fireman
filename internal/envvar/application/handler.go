package application

import (
	"context"
	"errors"
	"time"

	"github.com/samber/oops"

	"github.com/jacexh/fireman/internal/envvar/domain"
)

var (
	ErrKeyAlreadyExists = errors.New("environment variable key already exists")
	ErrEnvVarNotFound   = errors.New("environment variable not found")
	ErrForbidden        = errors.New("not authorized to access this resource")
)

// --- Create ---

type CommandCreateEnvVarHandler struct {
	repo      domain.Repository
	queryRepo QueryRepository
}

func NewCommandCreateEnvVarHandler(repo domain.Repository, qr QueryRepository) *CommandCreateEnvVarHandler {
	return &CommandCreateEnvVarHandler{repo: repo, queryRepo: qr}
}

func (h *CommandCreateEnvVarHandler) Handle(ctx context.Context, cmd *CommandCreateEnvVar) (*EnvVarDTO, error) {
	scope, err := domain.NewScope(cmd.Scope)
	if err != nil {
		return nil, err
	}

	exists, err := h.queryRepo.ExistsByUserIDAndKey(ctx, cmd.UserID, cmd.Key)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if exists {
		return nil, ErrKeyAlreadyExists
	}

	ev, err := domain.NewEnvVariable(cmd.UserID, cmd.Key, cmd.Value, scope)
	if err != nil {
		return nil, err
	}

	if err := h.repo.Save(ctx, ev); err != nil {
		return nil, oops.Wrap(err)
	}

	return &EnvVarDTO{
		ID:          ev.ID,
		Key:         ev.Key,
		MaskedValue: "••••••••",
		Scope:       ev.Scope.String(),
		CreatedAt:   ev.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   ev.UpdatedAt.Format(time.RFC3339),
	}, nil
}

// --- Update ---

type CommandUpdateEnvVarHandler struct {
	repo domain.Repository
}

func NewCommandUpdateEnvVarHandler(repo domain.Repository) *CommandUpdateEnvVarHandler {
	return &CommandUpdateEnvVarHandler{repo: repo}
}

func (h *CommandUpdateEnvVarHandler) Handle(ctx context.Context, cmd *CommandUpdateEnvVar) error {
	ev, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return ErrEnvVarNotFound
		}
		return oops.Wrap(err)
	}

	if ev.UserID != cmd.UserID {
		return ErrForbidden
	}

	if err := ev.UpdateValue(cmd.Value); err != nil {
		return err
	}

	scope, err := domain.NewScope(cmd.Scope)
	if err != nil {
		return err
	}
	ev.UpdateScope(scope)

	return h.repo.Save(ctx, ev)
}

// --- Delete ---

type CommandDeleteEnvVarHandler struct {
	repo domain.Repository
}

func NewCommandDeleteEnvVarHandler(repo domain.Repository) *CommandDeleteEnvVarHandler {
	return &CommandDeleteEnvVarHandler{repo: repo}
}

func (h *CommandDeleteEnvVarHandler) Handle(ctx context.Context, cmd *CommandDeleteEnvVar) error {
	ev, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return ErrEnvVarNotFound
		}
		return oops.Wrap(err)
	}

	if ev.UserID != cmd.UserID {
		return ErrForbidden
	}

	return h.repo.Delete(ctx, cmd.ID)
}

// --- List (Query) ---

type QueryListEnvVarsHandler struct {
	queryRepo QueryRepository
}

func NewQueryListEnvVarsHandler(qr QueryRepository) *QueryListEnvVarsHandler {
	return &QueryListEnvVarsHandler{queryRepo: qr}
}

func (h *QueryListEnvVarsHandler) Handle(ctx context.Context, q *QueryListEnvVars) ([]*EnvVarDTO, error) {
	return h.queryRepo.ListByUserID(ctx, q.UserID)
}
