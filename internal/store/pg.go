package store

import (
	"context"
	"database/sql" // Go's standard way to talk to any database
	"time"

	// the driver: teaches database/sql to speak PostgreSQL
	// _ = we never call it by name, we only need it to be loaded
	_ "github.com/jackc/pgx/v5/stdlib"
)

// PG keeps orders in PostgreSQL
type PG struct {
	db *sql.DB // not one connection, but a pool of them
}

// NewPG prepares the connection pool
func NewPG(url string) (*PG, error) {
	db, err := sql.Open("pgx", url) // only checks the address; does not connect yet
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)                  // never more than 10 connections at once
	db.SetConnMaxLifetime(30 * time.Minute) // replace old connections now and then
	return &PG{db: db}, nil
}

// Create saves one order
func (p *PG) Create(ctx context.Context, item string) (Order, error) {
	o := Order{Item: item}
	// $1 is a gap that the driver fills safely with item
	// RETURNING gives back what the database chose for us
	err := p.db.QueryRowContext(ctx,
		`INSERT INTO orders (item) VALUES ($1) RETURNING id, status`, item,
	).Scan(&o.ID, &o.Status) // Scan copies the columns into our variables
	return o, err
}

// List returns all orders, oldest first
func (p *PG) List(ctx context.Context) ([]Order, error) {
	rows, err := p.db.QueryContext(ctx, `SELECT id, item, status FROM orders ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close() // give the connection back to the pool

	list := []Order{} // empty, not nil: becomes [] in JSON, not null
	for rows.Next() { // one row at a time
		var o Order
		if err := rows.Scan(&o.ID, &o.Item, &o.Status); err != nil {
			return nil, err
		}
		list = append(list, o)
	}
	return list, rows.Err() // did the loop end because of a problem?
}

// Ping checks that the database answers
func (p *PG) Ping(ctx context.Context) error {
	return p.db.PingContext(ctx)
}
