package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"hima-reports/internal/adapters/localfiles"
	"hima-reports/internal/application"
)

func main() {
	layout := flag.String("layout", "", "path to a local form or report-tree template fixture")
	data := flag.String("data", "", "path to a local report data or query response fixture")
	format := flag.String("format", "csv", "csv, xlsx or pdf")
	out := flag.String("out", "", "development output directory")
	flag.Parse()
	if *layout == "" || *data == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "required: -layout -data -out; offline fixture mode only")
		os.Exit(2)
	}
	ext, err := localfiles.Extension(*format)
	if err != nil {
		fail(err)
	}
	lb, err := readLimited(*layout, 2<<20)
	if err != nil {
		fail(err)
	}
	db, err := readLimited(*data, 32<<20)
	if err != nil {
		fail(err)
	}
	b, err := application.RenderFixture(lb, db, *format)
	if err != nil {
		fail(err)
	}
	path, err := localfiles.WriteFixture(*out, "report."+ext, b)
	if err != nil {
		fail(err)
	}
	fmt.Println(path)
}
func fail(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(1) }

func readLimited(path string, max int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, fmt.Errorf("fixture exceeds %d bytes", max)
	}
	return b, nil
}
