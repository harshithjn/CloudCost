package main

import (
	"database/sql"
	"fmt"
	"log"
)

func main() {
	postgresDSN := "postgres://cost_admin:cost_pass@localhost:5433/cost_optimizer?sslmode=disable"

	pg, err := sql.Open("postgres", postgresDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer pg.Close()

	rows, err := queryCostData("../../scripts/sample_cur.parquet")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var date, service string
		var cost float64

		if err := rows.Scan(&date, &service, &cost); err != nil {
			log.Fatal(err)
		}

		if err := insertCostSummary(pg, date, service, cost); err != nil {
			log.Fatal(err)
		}

		fmt.Println("Inserted:", date, service, cost)
	}

	fmt.Println("Billing ingestion completed")
}
