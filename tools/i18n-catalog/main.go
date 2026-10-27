// Command i18n-catalog builds the reviewed static directory. It parses source
// only: it never imports/starts a service, connects to a database, or calls HTTP.
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"git.utapp.cn/das-go/internal/pkg/i18n"
	"git.utapp.cn/das-go/tools/i18n-catalog/scanner"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("i18n-catalog", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", "repository root")
	output := flags.String("output", embeddedRelativePath, "manifest path relative to root; .gz uses deterministic compression")
	check := flags.Bool("check", false, "compare with existing manifest without writing")
	service := flags.String("service", "", "select one service JSON manifest")
	allServices := flags.Bool("all-services", false, "select all six service JSON manifests")
	outputDir := flags.String("output-dir", "output/i18n-catalogs", "manifest export directory, relative to root unless absolute")
	buildRevision := flags.String("build-revision", "", "build/source revision recorded in exported service manifests")
	update := flags.Bool("update", false, "validate and safely replace embedded catalog and selected service manifests")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", flags.Args())
	}
	if *service != "" && *allServices {
		return fmt.Errorf("-service and -all-services are mutually exclusive")
	}
	if *update {
		if *service == "" && !*allServices {
			return fmt.Errorf("-update requires -service or -all-services")
		}
		if *output != embeddedRelativePath {
			return fmt.Errorf("-update uses the fixed embedded catalog; custom -output is only supported by legacy mode")
		}
		services := []string{*service}
		if *allServices {
			services = i18n.CatalogServiceCodes()
		}
		return runCatalogUpdate(*root, *outputDir, services, *buildRevision, *check, stdout, scanner.Scan)
	}
	catalog, err := scanner.Scan(*root)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(catalog, "", "  ")
	if err != nil {
		return err
	}
	if *service != "" || *allServices {
		var runtimeCatalog i18n.Catalog
		if err := json.Unmarshal(data, &runtimeCatalog); err != nil {
			return err
		}
		destination := *outputDir
		if !filepath.IsAbs(destination) {
			destination = filepath.Join(*root, destination)
		}
		services := []string{*service}
		if *allServices {
			services = i18n.CatalogServiceCodes()
		}
		if err := exportServiceManifests(&runtimeCatalog, services, *buildRevision, destination, *check); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "service manifests=%d directory=%s checked=%v\n", len(services), destination, *check)
		return nil
	}
	data = append(data, '\n')
	if filepath.Ext(*output) == ".gz" {
		var packed bytes.Buffer
		writer, err := gzip.NewWriterLevel(&packed, gzip.BestCompression)
		if err != nil {
			return err
		}
		if _, err := writer.Write(data); err != nil {
			return err
		}
		if err := writer.Close(); err != nil {
			return err
		}
		data = packed.Bytes()
	}
	destination := filepath.Join(*root, *output)
	if *check {
		existing, err := os.ReadFile(destination)
		if err != nil || string(existing) != string(data) {
			return fmt.Errorf("catalog differs from current source; regenerate and review")
		}
	} else if err := os.WriteFile(destination, data, 0644); err != nil {
		return err
	}
	counts := map[string]int{}
	fields := 0
	for _, route := range catalog.Routes {
		counts[route.ServiceCode]++
		fields += len(route.Fields)
	}
	fmt.Fprintf(stdout, "routes=%d fields=%d services=%v\n", len(catalog.Routes), fields, counts)
	return nil
}
