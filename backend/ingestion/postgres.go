package main

import (
	"database/sql"

	_ "github.com/lib/pq"
)

func insertCostSummary(db *sql.DB, date, service string, cost float64) error {
	query := `
	INSERT INTO cost_daily_summary (date, service, total_cost)
	VALUES ($1, $2, $3);
	`
	_, err := db.Exec(query, date, service, cost)
	return err
}
