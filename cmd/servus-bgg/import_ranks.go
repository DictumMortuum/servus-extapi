package main

import (
	"fmt"
	"os"

	"github.com/DictumMortuum/servus-extapi/pkg/bgg"
	"github.com/DictumMortuum/servus-extapi/pkg/model"
	"github.com/urfave/cli/v2"
)

func importRanks(c *cli.Context) error {
	path := c.String("file")
	if path == "" {
		return fmt.Errorf("--file required")
	}

	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	rows, err := bgg.ParseBrowseBoardgameHTML(f)
	if err != nil {
		return err
	}

	dryRun := c.Bool("dry-run")
	fmt.Printf("parsed %d ranked games from %s\n", len(rows), path)
	if dryRun {
		for _, row := range rows {
			fmt.Printf("%d\t%d\t%s\n", row.Rank, row.ID, row.Name)
		}
		return nil
	}

	m := &model.Map{Internal: make(map[string]any), Headers: make(map[string]string)}
	db, err := m.GetGorm()
	if err != nil {
		return err
	}
	defer m.Close()

	result, err := bgg.ApplyBrowseRanks(db, rows)
	if err != nil {
		return err
	}
	fmt.Printf("cleared rank on %d rows\n", result.Cleared)
	fmt.Printf("updated rank on %d existing games, inserted %d new rows\n", result.Updated, result.Inserted)
	return nil
}