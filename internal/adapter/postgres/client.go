package postgres

import (
	"context"
	"errors"
	"fmt"
	"log"
	"testtask/internal/models"
	"time"

	"testtask/internal/configs"
	_ "testtask/migrations"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
)

type Client struct {
	pool *pgxpool.Pool
}

func NewClient(ctx context.Context, config configs.Config) (*Client, error) {

	strConn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		config.User,
		config.Password,
		config.Host,
		config.Port,
		config.Database,
	)

	pool, err := pgxpool.New(ctx, strConn)
	if err != nil {
		log.Fatalf("can't connect to db: %v", err.Error())
	}

	ctxPing, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = pool.Ping(ctxPing)
	if err != nil {
		return nil, fmt.Errorf("no ping to db, err: %v", err.Error())
	}

	cfg, err := pgx.ParseConfig(strConn)
	if err != nil {
		return nil, fmt.Errorf("can't connect to db: %v", err.Error())
	}

	db := stdlib.OpenDB(*cfg)
	if err = goose.Up(db, "migrations"); err != nil {
		return nil, fmt.Errorf("error exec migrations db: %v", err.Error())
	}
	defer db.Close()

	return &Client{
		pool: pool,
	}, nil
}

func (c *Client) Close() {
	c.pool.Close()
	return
}

const tableName = "wallet"

func (c *Client) Create(ctx context.Context, wallet models.Wallet) error {
	const fn = "Insert"

	query := fmt.Sprintf(`
		INSERT INTO %s 
		(wallet_id, amount, operation_type)
		VALUES ($1, $2, $3);`,
		tableName,
	)

	_, err := c.pool.Exec(ctx, query, wallet.ID, wallet.Amount, wallet.OperationType)
	if err != nil {
		return fmt.Errorf("error creating wallet - %s: %v", fn, err)
	}

	return nil
}

func (c *Client) Update(ctx context.Context, wallet models.Wallet) error {
	const fn = "Update"

	getQuery := fmt.Sprintf(`
		UPDATE %s
		SET amount = $2, operation_type = $3
		WHERE wallet_id = $1;`,
		tableName)

	tx, err := c.pool.Begin(ctx)

	_, err = c.pool.Exec(ctx, getQuery, wallet.ID, wallet.Amount, wallet.OperationType)
	if err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("error updating wallet - %s: %v", fn, err)
	}

	return nil
}

func (c *Client) GetByID(ctx context.Context, uuid uuid.UUID) (*models.Wallet, error) {
	const fn = "GetByID"

	query := fmt.Sprintf(`
		SELECT wallet_id, amount, operation_type
		FROM %s
		WHERE wallet_id = $1;`,
		tableName,
	)

	var wallet models.Wallet
	err := c.pool.QueryRow(ctx, query, uuid).Scan(
		&wallet.ID,
		&wallet.Amount,
		&wallet.OperationType,
	)

	if errors.As(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("invalid id, %v", err)
	} else if err != nil {
		return nil, fmt.Errorf("error getting wallet, %v", err)
	}

	return &wallet, nil
}
