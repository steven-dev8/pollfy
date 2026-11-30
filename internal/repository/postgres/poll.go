package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"pollfy/internal/domain"
	"pollfy/internal/service"
)

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) Create(ctx context.Context, p *domain.Poll) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `INSERT INTO polls (id, question, type, anonymous, allow_multiple, expires_at, admin_hash, timezone)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING created_at`, p.ID, p.Question, p.Type, p.Anonymous, p.AllowMultiple, p.ExpiresAt, p.AdminHash, p.Timezone).Scan(&p.CreatedAt)
		if err != nil {
			return err
		}
		for i, o := range p.Options {
			var text *string
			if p.Type == "text" {
				text = &o.Text
			}
			_, err = tx.Exec(ctx, `INSERT INTO poll_options (id,poll_id,type,position,text,starts_at,ends_at) VALUES ($1,$2,$3,$4,$5,$6,$7)`, o.ID, p.ID, p.Type, i, text, o.StartsAt, o.EndsAt)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

type locked struct {
	tx   pgx.Tx
	poll domain.Poll
	now  time.Time
}

func (r *Repository) WithPoll(ctx context.Context, id string, fn func(service.LockedPoll) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		l := &locked{tx: tx}
		p := &l.poll
		err := tx.QueryRow(ctx, `SELECT id,question,type,anonymous,allow_multiple,expires_at,closed_at,created_at,admin_hash,timezone
			FROM polls WHERE id=$1 FOR UPDATE`, id).Scan(&p.ID, &p.Question, &p.Type, &p.Anonymous, &p.AllowMultiple, &p.ExpiresAt, &p.ClosedAt, &p.CreatedAt, &p.AdminHash, &p.Timezone)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		// Read the database clock AFTER waiting for the lock, not transaction start.
		if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&l.now); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id,COALESCE(text,''),starts_at,ends_at FROM poll_options WHERE poll_id=$1 ORDER BY position`, id)
		if err != nil {
			return err
		}
		p.Options = []domain.Option{}
		for rows.Next() {
			var o domain.Option
			if err = rows.Scan(&o.ID, &o.Text, &o.StartsAt, &o.EndsAt); err != nil {
				rows.Close()
				return err
			}
			p.Options = append(p.Options, o)
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return err
		}
		return fn(l)
	})
}

func (l *locked) Poll() domain.Poll { return l.poll }
func (l *locked) Now() time.Time    { return l.now }

func (l *locked) PreviousVote(ctx context.Context, browser string) (*domain.Vote, error) {
	if browser == "" {
		return nil, nil
	}
	var v domain.Vote
	err := l.tx.QueryRow(ctx, `SELECT id,option_id,name FROM votes WHERE poll_id=$1 AND browser_id=$2 ORDER BY id DESC LIMIT 1`, l.poll.ID, browser).Scan(&v.ID, &v.OptionID, &v.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &v, err
}

func (l *locked) SaveVote(ctx context.Context, browser, option string, name *string) (domain.Vote, error) {
	var v domain.Vote
	err := l.tx.QueryRow(ctx, `INSERT INTO votes (poll_id,option_id,browser_id,allow_multiple,anonymous,name)
		SELECT id,$2,$3,allow_multiple,anonymous,$4 FROM polls
		WHERE id=$1 AND closed_at IS NULL AND (expires_at IS NULL OR expires_at > clock_timestamp())
		ON CONFLICT (poll_id,browser_id) WHERE NOT allow_multiple
		DO UPDATE SET option_id=EXCLUDED.option_id,name=EXCLUDED.name,updated_at=clock_timestamp()
		RETURNING id,option_id,name`, l.poll.ID, option, browser, name).Scan(&v.ID, &v.OptionID, &v.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, domain.ErrClosed
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return v, domain.ErrInvalid
	}
	return v, err
}

func (l *locked) Results(ctx context.Context) (domain.Results, error) {
	out := domain.Results{PollID: l.poll.ID, Options: make([]domain.OptionResult, 0, len(l.poll.Options))}
	rows, err := l.tx.Query(ctx, `SELECT o.id,count(v.id),COALESCE(array_agg(v.name ORDER BY v.id) FILTER (WHERE v.name IS NOT NULL),ARRAY[]::text[])
		FROM poll_options o LEFT JOIN votes v ON v.poll_id=o.poll_id AND v.option_id=o.id
		WHERE o.poll_id=$1 GROUP BY o.id,o.position ORDER BY o.position`, l.poll.ID)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var count int64
		var names []string
		if err = rows.Scan(&id, &count, &names); err != nil {
			return out, err
		}
		o := domain.OptionResult{Option: l.poll.Options[len(out.Options)], Count: count}
		if !l.poll.Anonymous {
			o.Names = &names
		}
		out.Options = append(out.Options, o)
		out.Total += count
	}
	return out, rows.Err()
}

func (l *locked) Close(ctx context.Context) error {
	_, err := l.tx.Exec(ctx, `UPDATE polls SET closed_at=COALESCE(closed_at,clock_timestamp()) WHERE id=$1`, l.poll.ID)
	return err
}
