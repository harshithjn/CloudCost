package main

import (
	"database/sql"

	_ "github.com/marcboeker/go-duckdb"
)

func queryCostData(parquetFile string) (*sql.Rows, error) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		return nil, err
	}

	query := `
SELECT
  CAST(line_item_usage_start_date AS DATE) AS date,
  line_item_product_code AS service,
  SUM(line_item_unblended_cost) AS total_cost
FROM read_parquet(?)
GROUP BY 1, 2;
`

	return db.Query(query, parquetFile)
}
