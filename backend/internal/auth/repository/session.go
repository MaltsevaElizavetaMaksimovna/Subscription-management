// Package repository (auth) — PostgreSQL-реализация domain.SessionRepository.
package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"subscriptions_analyze/internal/auth/domain"
	"subscriptions_analyze/internal/platform/database"
)

// cleanupLockKey — ключ advisory-блокировки фоновой очистки (общий для всех реплик).
const cleanupLockKey int64 = 0x5355425343525542 // "SUBSCRUB"

type sessionRepo struct{ db database.Executor }

// NewSessionRepository создаёт репозиторий refresh-сессий.
func NewSessionRepository(db database.Executor) domain.SessionRepository { return &sessionRepo{db: db} }

func mapErr(err error) error { return database.MapErr(err, domain.ErrNotFound, domain.ErrNotFound) }

const sessionCols = `id, family_id, user_id, token_hash, parent_id, user_agent, ip, family_created_at,
	created_at, used_at, expires_at, absolute_expires_at, revoked_at, COALESCE(revoke_reason, '')`

func (r *sessionRepo) LockUser(ctx context.Context, userID uuid.UUID) error {
	_, err := r.db.DB(ctx).Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1::text, 0))`, userID.String())
	return err
}

func (r *sessionRepo) Create(ctx context.Context, s *domain.Session) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	_, err := r.db.DB(ctx).Exec(ctx, `
		INSERT INTO refresh_sessions
			(id, family_id, user_id, token_hash, parent_id, user_agent, ip, family_created_at,
			 created_at, expires_at, absolute_expires_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		s.ID, s.FamilyID, s.UserID, s.TokenHash, s.ParentID, s.UserAgent, s.IP, s.FamilyCreatedAt,
		s.CreatedAt, s.ExpiresAt, s.AbsoluteExpiresAt)
	return mapErr(err)
}

func (r *sessionRepo) GetByHashForUpdate(ctx context.Context, tokenHash []byte) (*domain.Session, error) {
	var s domain.Session
	err := r.db.DB(ctx).QueryRow(ctx,
		`SELECT `+sessionCols+` FROM refresh_sessions WHERE token_hash = $1 FOR UPDATE`, tokenHash,
	).Scan(&s.ID, &s.FamilyID, &s.UserID, &s.TokenHash, &s.ParentID, &s.UserAgent, &s.IP,
		&s.FamilyCreatedAt, &s.CreatedAt, &s.UsedAt, &s.ExpiresAt, &s.AbsoluteExpiresAt,
		&s.RevokedAt, &s.RevokeReason)
	if err != nil {
		return nil, mapErr(err)
	}
	return &s, nil
}

func (r *sessionRepo) MarkUsed(ctx context.Context, id uuid.UUID, at time.Time) error {
	tag, err := r.db.DB(ctx).Exec(ctx,
		`UPDATE refresh_sessions SET used_at = $2 WHERE id = $1 AND used_at IS NULL`, id, at)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// Активная «голова» семьи: не использована, не отозвана, не истекла.
const activeHead = `used_at IS NULL AND revoked_at IS NULL AND expires_at > $2 AND absolute_expires_at > $2`

func (r *sessionRepo) ActiveFamilies(ctx context.Context, userID uuid.UUID, now time.Time) ([]domain.FamilyRef, error) {
	rows, err := r.db.DB(ctx).Query(ctx, `
		SELECT family_id, family_created_at FROM refresh_sessions
		WHERE user_id = $1 AND `+activeHead+`
		ORDER BY family_created_at, family_id`, userID, now)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	var out []domain.FamilyRef
	for rows.Next() {
		var f domain.FamilyRef
		if err := rows.Scan(&f.ID, &f.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *sessionRepo) ListActive(ctx context.Context, userID uuid.UUID, now time.Time) ([]domain.SessionInfo, error) {
	rows, err := r.db.DB(ctx).Query(ctx, `
		SELECT family_id, family_created_at, created_at, user_agent, ip FROM refresh_sessions
		WHERE user_id = $1 AND `+activeHead+`
		ORDER BY created_at DESC, family_id`, userID, now)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	var out []domain.SessionInfo
	for rows.Next() {
		var s domain.SessionInfo
		if err := rows.Scan(&s.ID, &s.CreatedAt, &s.LastUsedAt, &s.UserAgent, &s.IP); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *sessionRepo) RevokeFamily(ctx context.Context, familyID uuid.UUID, reason string, at time.Time) (int64, error) {
	tag, err := r.db.DB(ctx).Exec(ctx, `
		UPDATE refresh_sessions SET revoked_at = $2, revoke_reason = $3
		WHERE family_id = $1 AND revoked_at IS NULL`, familyID, at, reason)
	if err != nil {
		return 0, mapErr(err)
	}
	return tag.RowsAffected(), nil
}

func (r *sessionRepo) RevokeUserFamily(ctx context.Context, userID, familyID uuid.UUID, reason string, at time.Time) error {
	tag, err := r.db.DB(ctx).Exec(ctx, `
		UPDATE refresh_sessions SET revoked_at = $3, revoke_reason = $4
		WHERE family_id = $1 AND user_id = $2 AND revoked_at IS NULL`, familyID, userID, at, reason)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *sessionRepo) RevokeAllByUser(ctx context.Context, userID uuid.UUID, except *uuid.UUID, reason string, at time.Time) ([]uuid.UUID, error) {
	rows, err := r.db.DB(ctx).Query(ctx, `
		UPDATE refresh_sessions SET revoked_at = $2, revoke_reason = $3
		WHERE user_id = $1 AND revoked_at IS NULL AND ($4::uuid IS NULL OR family_id <> $4::uuid)
		RETURNING family_id`, userID, at, reason, except)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	seen := map[uuid.UUID]bool{}
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out, rows.Err()
}

func (r *sessionRepo) TryCleanupLock(ctx context.Context) (bool, error) {
	var ok bool
	err := r.db.DB(ctx).QueryRow(ctx, `SELECT pg_try_advisory_xact_lock($1)`, cleanupLockKey).Scan(&ok)
	return ok, err
}

func (r *sessionRepo) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	tag, err := r.db.DB(ctx).Exec(ctx, `DELETE FROM refresh_sessions WHERE expires_at < $1`, before)
	if err != nil {
		return 0, mapErr(err)
	}
	return tag.RowsAffected(), nil
}
