package bgg

import (
	"fmt"

	"gorm.io/gorm"
)

type ApplyBrowseRanksResult struct {
	Cleared  int64
	Updated  int64
	Inserted int64
}

func ApplyBrowseRanks(db *gorm.DB, rows []BrowseRankRow) (ApplyBrowseRanksResult, error) {
	var res ApplyBrowseRanksResult
	err := db.Transaction(func(tx *gorm.DB) error {
		rs := tx.Exec(`UPDATE tboardgames SET rank = NULL`)
		if rs.Error != nil {
			return rs.Error
		}
		res.Cleared = rs.RowsAffected

		for _, row := range rows {
			rs := tx.Exec(`UPDATE tboardgames SET rank = ?, updated_at = NOW() WHERE id = ?`, row.Rank, row.ID)
			if rs.Error != nil {
				return rs.Error
			}
			if rs.RowsAffected > 0 {
				res.Updated += rs.RowsAffected
				continue
			}
			name := row.Name
			if name == "" {
				name = fmt.Sprintf("BGG #%d", row.ID)
			}
			rs = tx.Exec(`
				INSERT INTO tboardgames (id, name, rank, updated_at, created_at)
				VALUES (?, ?, ?, NOW(), NOW())
			`, row.ID, name, row.Rank)
			if rs.Error != nil {
				return rs.Error
			}
			res.Inserted += rs.RowsAffected
		}
		return nil
	})
	return res, err
}