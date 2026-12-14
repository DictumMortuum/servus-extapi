package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/DictumMortuum/servus-extapi/pkg/config"
	"github.com/DictumMortuum/servus-extapi/pkg/db"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: apply-sql <path-to.sql>")
		os.Exit(1)
	}
	if err := config.Load(); err != nil {
		panic(err)
	}
	sqlDB, err := db.Database()
	if err != nil {
		panic(err)
	}
	defer sqlDB.Close()
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	for _, part := range strings.Split(string(raw), ";") {
		stmt := strings.TrimSpace(part)
		if stmt == "" {
			continue
		}
		if _, err := sqlDB.Exec(stmt); err != nil {
			panic(err)
		}
	}
	fmt.Printf("ok: applied %s\n", os.Args[1])
}