package aoc


import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)


// FetchInput tries in order:
// 1) ./inputs/{year}/day{dd}.txt
// 2) If AOC_SESSION is set: GET https://adventofcode.com/{year}/day/{d}/input with session cookie
func FetchInput(ctx context.Context, year, day int) (string, error) {
	fname := filepath.Join("inputs", fmt.Sprintf("%d", year), fmt.Sprintf("day%02d.txt", day))
	if b, err := os.ReadFile(fname); err == nil { return string(b), nil }


	sess := os.Getenv("AOC_SESSION")
	if sess == "" { return "", errors.New("no local input and AOC_SESSION not set; put inputs in ./inputs/{year}/dayXX.txt or set AOC_SESSION") }


	url := fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", year, day)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	req.AddCookie(&http.Cookie{Name: "session", Value: sess})
	req.Header.Set("User-Agent", "advent-of-gode/0.1 (+github.com/you)")
	resp, err := http.DefaultClient.Do(req)
	if err != nil { return "", err }
	defer resp.Body.Close()
	if resp.StatusCode != 200 { return "", fmt.Errorf("fetch failed: %s", resp.Status) }
	b, _ := io.ReadAll(resp.Body)
	return string(b), nil
}