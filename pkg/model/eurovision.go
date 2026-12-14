package model

import (
	"fmt"
	"sort"
	"strconv"
	"time"
)

func eurovisionDefaultYear() int {
	return time.Now().Year()
}

func parseEurovisionYear(req *Map) (int, error) {
	yearRaw, _ := req.GetString("year")
	if yearRaw == "" {
		return eurovisionDefaultYear(), nil
	}
	year, err := strconv.Atoi(yearRaw)
	if err != nil {
		return 0, fmt.Errorf("invalid year")
	}
	return year, nil
}

func applyEurovisionYearDefault(year *int) {
	if year != nil && *year == 0 {
		*year = eurovisionDefaultYear()
	}
}

func ListEurovisionYears(req *Map, res *Map) error {
	DB, err := req.GetGorm()
	if err != nil {
		return err
	}

	type yearRow struct {
		Year int `gorm:"column:year"`
	}

	seen := map[int]struct{}{}
	add := func(rows []yearRow) {
		for _, r := range rows {
			if r.Year != 0 {
				seen[r.Year] = struct{}{}
			}
		}
	}

	var fromParticipations []yearRow
	if rs := DB.Model(&EurovisionParticipation{}).Distinct().Select("year").Find(&fromParticipations); rs.Error != nil {
		return rs.Error
	}
	add(fromParticipations)

	var fromVotes []yearRow
	if rs := DB.Model(&EurovisionVote{}).Distinct().Select("year").Find(&fromVotes); rs.Error != nil {
		return rs.Error
	}
	add(fromVotes)

	years := make([]int, 0, len(seen))
	for y := range seen {
		years = append(years, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(years)))

	if len(years) == 0 {
		years = []int{eurovisionDefaultYear()}
	}

	res.Set("data", years)
	return nil
}