package main

import (
	"TempConv/chapter4/ex4.13/movie"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	keyFlag := flag.String("key", "", "OMDb API key")
	titleFlag := flag.String("t", "", "Movie title")
	yearFlag := flag.String("y", "", "Year of release")
	typeFlag := flag.String("type", "", "movie, series, episode")
	idFlag := flag.String("id", "", "IMDb ID")

	flag.Parse()

	apiKey := getAPIKey(*keyFlag)

	client := movie.NewClient(apiKey)

	params := buildParams(*titleFlag, *yearFlag, *typeFlag, *idFlag)

	mov, err := client.GetMovie(params)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found: %s (%s)\n", mov.Title, mov.Year)

	if err := downloadPoster(mov); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Poster saved successfully.")
}

func getAPIKey(flagKey string) string {
	if flagKey != "" {
		return flagKey
	}
	envKey := os.Getenv("OMDb_API_KEY")
	if envKey == "" {
		log.Fatal("OMDb API key not provided")
	}
	return envKey
}

func buildParams(title, year, typ, id string) url.Values {
	params := url.Values{}

	if id != "" {
		params.Set("i", id)
		return params
	}

	if title == "" {
		log.Fatal("You must specify -t(title) with optional parameters -y(year), -type(series, movie, episode)" +
			" or -id " +
			"and -key(and the key, if it was not imported earlier into the environment)")
	}

	params.Set("t", title)

	if year != "" {
		params.Set("y", year)
	}

	if typ != "" {
		params.Set("type", typ)
	}

	return params
}

func downloadPoster(m *movie.Movie) error {
	if m.Poster == "" || m.Poster == "N/A" {
		return fmt.Errorf("poster not available")
	}

	resp, err := http.Get(m.Poster)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad poster response: %s", resp.Status)
	}

	if err := os.MkdirAll("posters", 0755); err != nil {
		return err
	}

	filename := sanitize(m.Title + "_" + m.Year)

	ext := filepath.Ext(m.Poster)
	fullPath := filepath.Join("posters", filename+ext)

	if _, err := os.Stat(fullPath); err == nil {
		return fmt.Errorf("file already exists: %s", fullPath)
	}

	file, err := os.Create(fullPath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	return err
}
func sanitize(name string) string {
	re := regexp.MustCompile(`[<>:"/\\|?*]+`)
	return strings.TrimSpace(re.ReplaceAllString(name, ""))
}
