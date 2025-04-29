package Methods

import (
	"fmt"
	"log"
)

func getCategoryCounts() map[int]int {
	counts := make(map[int]int)

	rows, err := db.Query(`
		SELECT category_id, COUNT(*)
		FROM posts
		GROUP BY category_id
	`)
	if err != nil {
		log.Fatal("Error fetching category counts:", err)
	}
	defer rows.Close()

	var categoryID, count int
	total := 0

	for rows.Next() {
		if err := rows.Scan(&categoryID, &count); err != nil {
			fmt.Println("Error scanning category count:", err)
			continue
		}
		counts[categoryID] = count
		total += count
	}

	counts[0] = total // 0 used for "All" in the template

	if err := rows.Err(); err != nil {
		log.Fatal("Error after iterating rows:", err)
	}

	return counts
}
