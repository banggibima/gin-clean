package repository

import (
	"context"

	"github.com/banggibima/gin-clean-boilerplate/internal/user/domain"
	"github.com/banggibima/gin-clean-boilerplate/pkg/errors"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresUserRepository struct {
	db *pgxpool.Pool
}

func NewPostgresUserRepository(db *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{
		db: db,
	}
}

func (r *PostgresUserRepository) FindAll(ctx context.Context) ([]domain.User, error) {
	rows, err := r.db.Query(
		ctx,
		`
		SELECT
			id,
			name,
			email,
			password,
			created_at,
			updated_at
		FROM users
		ORDER BY created_at DESC
		`,
	)

	if err != nil {
		return nil, errors.NewInfrastructureError(
			"failed to get users",
		)
	}

	defer rows.Close()

	users := make([]domain.User, 0)

	for rows.Next() {
		var user domain.User

		err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Password,
			&user.CreatedAt,
			&user.UpdatedAt,
		)

		if err != nil {
			return nil, errors.NewInfrastructureError(
				"failed scan user",
			)
		}

		users = append(users, user)
	}

	return users, nil
}

func (r *PostgresUserRepository) FindByID(
	ctx context.Context,
	id string,
) (*domain.User, error) {
	var user domain.User

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			name,
			email,
			password,
			created_at,
			updated_at
		FROM users
		WHERE id = $1
		LIMIT 1
		`,
		id,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, nil
	}

	return &user, nil
}

func (r *PostgresUserRepository) FindByEmail(
	ctx context.Context,
	email string,
) (*domain.User, error) {
	var user domain.User

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			name,
			email,
			password,
			created_at,
			updated_at
		FROM users
		WHERE email = $1
		LIMIT 1
		`,
		email,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, nil
	}

	return &user, nil
}

func (r *PostgresUserRepository) Create(
	ctx context.Context,
	user *domain.User,
) (*domain.User, error) {
	var createdUser domain.User

	err := r.db.QueryRow(
		ctx,
		`
		INSERT INTO users (
			id,
			name,
			email,
			password,
			created_at,
			updated_at
		)
		VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			$6
		)
		RETURNING
			id,
			name,
			email,
			password,
			created_at,
			updated_at
		`,
		user.ID,
		user.Name,
		user.Email,
		user.Password,
		user.CreatedAt,
		user.UpdatedAt,
	).Scan(
		&createdUser.ID,
		&createdUser.Name,
		&createdUser.Email,
		&createdUser.Password,
		&createdUser.CreatedAt,
		&createdUser.UpdatedAt,
	)

	if err != nil {
		return nil, errors.NewInfrastructureError(
			"failed to create user",
		)
	}

	return &createdUser, nil
}

func (r *PostgresUserRepository) Update(
	ctx context.Context,
	user *domain.User,
) (*domain.User, error) {
	var updatedUser domain.User

	err := r.db.QueryRow(
		ctx,
		`
		UPDATE users
		SET
			name = $1,
			email = $2,
			password = $3,
			updated_at = $4
		WHERE id = $5
		RETURNING
			id,
			name,
			email,
			password,
			created_at,
			updated_at
		`,
		user.Name,
		user.Email,
		user.Password,
		user.UpdatedAt,
		user.ID,
	).Scan(
		&updatedUser.ID,
		&updatedUser.Name,
		&updatedUser.Email,
		&updatedUser.Password,
		&updatedUser.CreatedAt,
		&updatedUser.UpdatedAt,
	)

	if err != nil {
		return nil, errors.NewInfrastructureError(
			"failed to update user",
		)
	}

	return &updatedUser, nil
}

func (r *PostgresUserRepository) Delete(
	ctx context.Context,
	id string,
) error {
	_, err := r.db.Exec(
		ctx,
		`
		DELETE FROM users
		WHERE id = $1
		`,
		id,
	)

	if err != nil {
		return errors.NewInfrastructureError(
			"failed to delete user",
		)
	}

	return nil
}
