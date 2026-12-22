package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"github.com/uptrace/bun"
)

type UserRepository interface {
	CountUsers(ctx context.Context) (int, error)
	CountActiveAdmins(ctx context.Context) (int, error)
	ListUsers(ctx context.Context) ([]domain.User, error)
	CreateUser(ctx context.Context, user *domain.User) error
	FindByID(ctx context.Context, id domain.UUID) (*domain.User, error)
	FindByUsername(ctx context.Context, username string) (*domain.User, error)
	FindActiveByUsername(ctx context.Context, username string) (*domain.User, error)
	FindActiveByID(ctx context.Context, id domain.UUID) (*domain.User, error)
	UpdateUser(ctx context.Context, user *domain.User) error
	SetUserActive(ctx context.Context, userID domain.UUID, isActive bool) error
	UpdatePasswordHash(ctx context.Context, userID domain.UUID, passwordHash string) error
	CountSecurityQuestions(ctx context.Context, userID domain.UUID) (int, error)
	ListSecurityQuestions(ctx context.Context, userID domain.UUID) ([]domain.UserSecurityQuestion, error)
	ReplaceSecurityQuestions(ctx context.Context, userID domain.UUID, questions []domain.UserSecurityQuestion) error
}

type userRepository struct {
	db *bun.DB
}

func NewUserRepository(db *bun.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) CountUsers(ctx context.Context) (int, error) {
	var count int
	err := r.db.NewRaw("SELECT COUNT(1) FROM users").Scan(ctx, &count)
	return count, err
}

func (r *userRepository) CountActiveAdmins(ctx context.Context) (int, error) {
	var count int
	err := r.db.NewRaw("SELECT COUNT(1) FROM users WHERE is_active = 1 AND role = ?", domain.RoleAdmin).Scan(ctx, &count)
	return count, err
}

func (r *userRepository) ListUsers(ctx context.Context) ([]domain.User, error) {
	users := make([]domain.User, 0)
	err := r.db.NewSelect().
		Model(&users).
		OrderExpr("u.is_active DESC, CASE WHEN u.role = 'admin' THEN 0 ELSE 1 END ASC, u.username ASC").
		Scan(ctx)
	return users, err
}

func (r *userRepository) CreateUser(ctx context.Context, user *domain.User) error {
	now := time.Now().UTC()
	if user.ID.IsZero() {
		user.ID = domain.NewUUID()
	}
	if user.CreatedAt.IsZero() {
		user.CreatedAt = now
	}
	if user.UpdatedAt.IsZero() {
		user.UpdatedAt = now
	}
	_, err := r.db.NewInsert().Model(user).Exec(ctx)
	return err
}

func (r *userRepository) FindByID(ctx context.Context, id domain.UUID) (*domain.User, error) {
	user := new(domain.User)
	err := r.db.NewSelect().
		Model(user).
		Where("u.id = ?", id).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return user, nil
}

func (r *userRepository) FindByUsername(ctx context.Context, username string) (*domain.User, error) {
	user := new(domain.User)
	err := r.db.NewSelect().
		Model(user).
		Where("LOWER(u.username) = LOWER(?)", username).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return user, nil
}

func (r *userRepository) UpdateUser(ctx context.Context, user *domain.User) error {
	q := r.db.NewUpdate().
		Model((*domain.User)(nil)).
		Set("username = ?", user.Username).
		Set("full_name = ?", user.FullName).
		Set("role = ?", user.Role).
		Set("updated_at = ?", time.Now().UTC())
	if user.PasswordHash != "" {
		q = q.Set("password_hash = ?", user.PasswordHash)
	}
	res, err := q.Where("id = ?", user.ID).Exec(ctx)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *userRepository) SetUserActive(ctx context.Context, userID domain.UUID, isActive bool) error {
	res, err := r.db.NewUpdate().
		Model((*domain.User)(nil)).
		Set("is_active = ?", isActive).
		Set("updated_at = ?", time.Now().UTC()).
		Where("id = ?", userID).
		Exec(ctx)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *userRepository) FindActiveByUsername(ctx context.Context, username string) (*domain.User, error) {
	user := new(domain.User)
	err := r.db.NewSelect().
		Model(user).
		Where("u.username = ?", username).
		Where("u.is_active = 1").
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return user, nil
}

func (r *userRepository) FindActiveByID(ctx context.Context, id domain.UUID) (*domain.User, error) {
	user := new(domain.User)
	err := r.db.NewSelect().
		Model(user).
		Where("u.id = ?", id).
		Where("u.is_active = 1").
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return user, nil
}

func (r *userRepository) UpdatePasswordHash(ctx context.Context, userID domain.UUID, passwordHash string) error {
	res, err := r.db.NewUpdate().
		Model((*domain.User)(nil)).
		Set("password_hash = ?", passwordHash).
		Set("updated_at = ?", time.Now().UTC()).
		Where("id = ?", userID).
		Where("is_active = 1").
		Exec(ctx)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *userRepository) CountSecurityQuestions(ctx context.Context, userID domain.UUID) (int, error) {
	var count int
	err := r.db.NewRaw(
		"SELECT COUNT(1) FROM user_security_questions WHERE user_id = ?",
		userID,
	).Scan(ctx, &count)
	return count, err
}

func (r *userRepository) ListSecurityQuestions(ctx context.Context, userID domain.UUID) ([]domain.UserSecurityQuestion, error) {
	items := make([]domain.UserSecurityQuestion, 0, 3)
	err := r.db.NewSelect().
		Model(&items).
		Where("usq.user_id = ?", userID).
		OrderExpr("usq.question_order ASC").
		Scan(ctx)
	return items, err
}

func (r *userRepository) ReplaceSecurityQuestions(ctx context.Context, userID domain.UUID, questions []domain.UserSecurityQuestion) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().
			Model((*domain.UserSecurityQuestion)(nil)).
			Where("user_id = ?", userID).
			Exec(ctx); err != nil {
			return err
		}

		now := time.Now().UTC()
		for i := range questions {
			if questions[i].ID.IsZero() {
				questions[i].ID = domain.NewUUID()
			}
			questions[i].UserID = userID
			questions[i].QuestionOrder = i + 1
			questions[i].CreatedAt = now
			questions[i].UpdatedAt = now
			if _, err := tx.NewInsert().Model(&questions[i]).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}
