package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Skill struct {
	ID       string `yaml:"id"`
	Name     string `yaml:"name"`
	Repo     string `yaml:"repo"`
	Path     string `yaml:"path"`
	Category string `yaml:"category"`
}

type env struct {
	skills []Skill
	token  string
	client *http.Client
}

func newEnv() (*env, error) {
	b, err := os.ReadFile("data/skills.yaml")
	if err != nil {
		return nil, err
	}
	var skills []Skill
	if err := yaml.Unmarshal(b, &skills); err != nil {
		return nil, fmt.Errorf("data/skills.yaml: %w", err)
	}
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		out, err := exec.Command("gh", "auth", "token").Output()
		if err != nil {
			return nil, fmt.Errorf("no GITHUB_TOKEN and `gh auth token` failed: %w", err)
		}
		token = strings.TrimSpace(string(out))
	}
	return &env{skills: skills, token: token, client: &http.Client{Timeout: 30 * time.Second}}, nil
}

const userAgent = "fde-skills directory (https://fde-skills.com)"

// get fetches a URL. GitHub API calls carry the token; other hosts never see it.
func (e *env) get(url string) ([]byte, int, error) {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", userAgent)
	if strings.HasPrefix(url, "https://api.github.com/") {
		req.Header.Set("Authorization", "Bearer "+e.token)
	}
	res, err := e.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	return b, res.StatusCode, err
}

func (e *env) getJSON(url string, v any) error {
	b, code, err := e.get(url)
	if err != nil {
		return err
	}
	if code != 200 {
		return fmt.Errorf("%s: HTTP %d", url, code)
	}
	return json.Unmarshal(b, v)
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func now() string { return time.Now().UTC().Format("2006-01-02T15:04:05.000Z") }
