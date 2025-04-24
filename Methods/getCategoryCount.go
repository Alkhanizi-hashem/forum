package Methods

import "fmt"

func getCategoryCounts() map[int]int {
	counts := make(map[int]int)

	rows, err := db.Query("SELECT category_id, COUNT(*) FROM posts GROUP BY category_id")
	if err != nil {
		fmt.Println("Error fetching category counts:", err)
		return counts
	}
	defer rows.Close()

	var categoryID, count int
	for rows.Next() {
		err = rows.Scan(&categoryID, &count)
		if err != nil {
			fmt.Println("Error scanning category count:", err)
			continue
		}
		counts[categoryID] = count
	}
	return counts
}
