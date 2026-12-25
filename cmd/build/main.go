// Command build: go run ./cmd/build -config support.json -out public
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	supportme "github.com/SORNISITH/support-me"
)

// main [Private]: writes the page to a folder.
func main() {
	log.SetFlags(0)
	config := flag.String("config", "support.json", "settings file")
	out := flag.String("out", "public", "output folder")
	flag.Parse()
	if err := run(*config, *out); err != nil {
		log.Fatal(err)
	}
}

// run [Private]: reads the settings and writes index.html.
func run(config, out string) error {
	file, err := os.Open(config)
	if err != nil {
		return err
	}
	defer file.Close()
	var c supportme.Config
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&c); err != nil {
		return fmt.Errorf("%s: %w", config, err)
	}
	// The pictures are next to the settings file.
	pictures := []*string{&c.KHQR}
	for i := range c.Banks {
		pictures = append(pictures, &c.Banks[i].Picture)
	}
	for _, picture := range pictures {
		if *picture != "" && !filepath.IsAbs(*picture) {
			*picture = filepath.Join(filepath.Dir(config), *picture)
		}
	}
	page, err := supportme.New(c).Render()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "index.html"), page, 0o644)
}
