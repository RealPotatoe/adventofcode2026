package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	toolName = "aoc2026-fetch"
	version  = "0.1"
	pause    = 2 * time.Second
)

func main() {
	force := flag.Bool("force", false, "Re-download existing inputs")
	year := flag.Int("year", 2026, "AoC year")
	flag.Parse()

	var missing []string
	for _, k := range []string{"AOC_SESSION", "AOC_CONTACT"} {
		if os.Getenv(k) == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		fail("missing environment variable(s): %s", strings.Join(missing, ", "))
	}

	session := os.Getenv("AOC_SESSION")
	userAgent := fmt.Sprintf("%s/%s (%s)", toolName, version, os.Getenv("AOC_CONTACT"))

	est := time.FixedZone("EST", -5*60*60) // challenges unlock at midnight EST
	client := &http.Client{Timeout: 15 * time.Second}
	fetched := false

	for day := 1; day <= 25; day++ {
		if time.Now().Before(time.Date(*year, time.December, day, 0, 0, 0, 0, est)) {
			break // not unlocked yet
		}
		path := filepath.Join("days", fmt.Sprintf("day%02d", day), "input.txt")
		if _, err := os.Stat(path); err == nil && !*force {
			continue
		}
		if fetched {
			fmt.Printf("waiting %s…\n", pause)
			time.Sleep(pause)
		}
		fetched = true

		req, _ := http.NewRequest("GET", fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", *year, day), nil)
		req.AddCookie(&http.Cookie{Name: "session", Value: session})
		req.Header.Set("User-Agent", userAgent)

		resp, err := client.Do(req)
		if err != nil {
			fail("day %d: %v", day, err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound {
			break
		}
		if resp.StatusCode != http.StatusOK {
			fail("day %d: HTTP %d (session cookie expired?)", day, resp.StatusCode)
		}
		if err != nil {
			fail("day %d: %v", day, err)
		}

		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			fail("%v", err)
		}
		if err := os.WriteFile(path, body, 0o644); err != nil {
			fail("%v", err)
		}
		fmt.Println("saved", path)
	}
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
