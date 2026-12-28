package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const path = "last_id.txt"
const defaultLastId = 10300

func Challenges() {
	id, err := readIntFromFile(path)
	if err != nil {
		log.Fatal(err)
	}

	start := id + 1
	end := id + 20
	slog.Info(fmt.Sprintf("Checking challenges from %d to %d:\n\n", start, end))
	count := 0
	for i := start; i <= end; i++ {
		count += checkChallenge(i)
	}

	if count > 0 {
		fmt.Println("")
		slog.Info(fmt.Sprintf("Done! Found %d new challenges.\n", count))
	} else {
		slog.Info("Done! Not found any new challenges.\n")
	}

}

func readIntFromFile(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return 0, err
		}

		slog.Info(fmt.Sprintf("Creating file %s with default value %v", path, defaultLastId))
		return writeIntToFile(path, defaultLastId)
	}
	// Convert the byte slice to a string, trim whitespace, and convert to int
	return strconv.Atoi(strings.TrimSpace(string(data)))
}

func writeIntToFile(path string, data int) (int, error) {
	// fmt.Printf("Creating new file %s with default value of: %v\n", path, data)
	content := []byte(strconv.Itoa(data))
	if writeErr := os.WriteFile(path, content, 0o600); writeErr != nil {
		return 0, writeErr
	}
	return data, nil
}

var titleRegex = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

func checkChallenge(id int) int {
	req, err := http.NewRequest(http.MethodGet, "https://www.strava.com/challenges/"+strconv.Itoa(id), nil)
	if err != nil {
		panic(err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	if resp.Request.URL.String() == "https://www.strava.com/challenges" {
		return 0
	}

	// look for title (challenge name) in body
	matches := titleRegex.FindSubmatch(body)
	if len(matches) > 1 {
		title := strings.ReplaceAll(strings.TrimSpace(string(matches[1])), " - Strava Challenges", "")
		fmt.Printf("https://www.strava.com/challenges/%v - %s\n", id, title)
		writeIntToFile(path, id)
		return 1
	}
	return 0
}
