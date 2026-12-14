package main

import (
	"github.com/DictumMortuum/servus-extapi/pkg/config"
	"github.com/urfave/cli/v2"

	"log"
	"os"
)

func main() {
	err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	app := &cli.App{
		Commands: []*cli.Command{
			{
				Name:   "sync",
				Action: sync,
			},
			{
				Name:   "cache",
				Action: cache,
			},
			{
				Name:   "guild",
				Action: guild,
			},
			{
				Name:  "import-ranks",
				Usage: "Clear all tboardgames.rank and set ranks from a saved BGG browse/boardgame HTML page",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "file",
						Aliases:  []string{"f"},
						Required: true,
					},
					&cli.BoolFlag{
						Name:  "dry-run",
						Usage: "Parse and print ranks without touching the database",
					},
				},
				Action: importRanks,
			},
			{
				Name:  "populate-auctions",
				Usage: "Upsert tevents auctions from the latest posts on the Greek BGG auction meta-thread",
				Flags: []cli.Flag{
					&cli.Int64Flag{
						Name:  "thread",
						Usage: "BGG thread id",
						Value: 519589,
					},
					&cli.IntFlag{
						Name:  "posts",
						Usage: "How many latest posts to scan",
						Value: 10,
					},
				},
				Action: populateAuctions,
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
