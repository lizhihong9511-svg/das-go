// i18n-migrate performs an explicit offline copy into the dedicated i18n store.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"git.utapp.cn/das-go/internal/pkg/i18n"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	source := flag.String("source", "", "existing config SQLite file (opened read-only)")
	target := flag.String("target", "", "empty dedicated i18n SQLite file; parent directory must exist")
	offline := flag.Bool("offline", false, "acknowledge all i18n writers are stopped and remain stopped until cutover")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	result, err := i18n.TransferSQLite(ctx, i18n.TransferOptions{SourcePath: *source, TargetPath: *target, Offline: *offline})
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}
