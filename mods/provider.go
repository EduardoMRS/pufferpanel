package mods

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type ModResult struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Author      string `json:"author"`
	IconURL     string `json:"iconUrl,omitempty"`
	Downloads   int    `json:"downloads"`
	Provider    string `json:"provider"`
}

type ModDependency struct {
	ProjectID      string `json:"projectId,omitempty"`
	VersionID      string `json:"versionId,omitempty"`
	DependencyType string `json:"dependencyType"`
}

type ModVersion struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	VersionNumber string          `json:"versionNumber"`
	GameVersions  []string        `json:"gameVersions"`
	Loaders       []string        `json:"loaders"`
	FileName      string          `json:"fileName"`
	DownloadURL   string          `json:"downloadUrl"`
	FileSize      int64           `json:"fileSize"`
	Dependencies  []ModDependency `json:"dependencies,omitempty"`
}

type Provider interface {
	Name() string
	Search(query, loader, gameVersion string, limit int) ([]ModResult, error)
	Versions(projectID, loader, gameVersion string) ([]ModVersion, error)
}

type Modrinth struct {
	Client *http.Client
}

func NewModrinth() *Modrinth {
	return &Modrinth{
		Client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (m *Modrinth) Name() string {
	return "modrinth"
}

func (m *Modrinth) doJSON(endpoint string, out interface{}) error {
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "PufferPanel-Custom/3.0")

	resp, err := m.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("modrinth api returned status %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func normalizeLoader(loader string) string {
	l := strings.ToLower(strings.TrimSpace(loader))
	switch l {
	case "forger", "minecraftforge", "minecraft-forge":
		return "forge"
	case "neoforger", "neo-forge":
		return "neoforge"
	default:
		return l
	}
}

func (m *Modrinth) Search(query, loader, gameVersion string, limit int) ([]ModResult, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	params := url.Values{}
	params.Set("query", query)
	params.Set("limit", fmt.Sprintf("%d", limit))

	loader = normalizeLoader(loader)
	gameVersion = strings.TrimSpace(gameVersion)

	var facets []string
	if loader != "" {
		facets = append(facets, fmt.Sprintf(`["categories:%s"]`, loader))
	}
	if gameVersion != "" {
		facets = append(facets, fmt.Sprintf(`["versions:%s"]`, gameVersion))
	}
	if len(facets) > 0 {
		joined := "["
		for i, f := range facets {
			if i > 0 {
				joined += ","
			}
			joined += f
		}
		joined += "]"
		params.Set("facets", joined)
	}

	var raw struct {
		Hits []struct {
			ProjectID   string `json:"project_id"`
			Slug        string `json:"slug"`
			Title       string `json:"title"`
			Description string `json:"description"`
			Author      string `json:"author"`
			IconURL     string `json:"icon_url"`
			Downloads   int    `json:"downloads"`
		} `json:"hits"`
	}

	if err := m.doJSON("https://api.modrinth.com/v2/search?"+params.Encode(), &raw); err != nil {
		return nil, err
	}

	results := make([]ModResult, 0, len(raw.Hits))
	for _, h := range raw.Hits {
		results = append(results, ModResult{
			ID:          h.ProjectID,
			Slug:        h.Slug,
			Title:       h.Title,
			Description: h.Description,
			Author:      h.Author,
			IconURL:     h.IconURL,
			Downloads:   h.Downloads,
			Provider:    "modrinth",
		})
	}
	return results, nil
}

func (m *Modrinth) Versions(projectID, loader, gameVersion string) ([]ModVersion, error) {
	loader = normalizeLoader(loader)
	gameVersion = strings.TrimSpace(gameVersion)

	params := url.Values{}
	if loader != "" {
		params.Set("loaders", fmt.Sprintf(`["%s"]`, loader))
	}
	if gameVersion != "" {
		params.Set("game_versions", fmt.Sprintf(`["%s"]`, gameVersion))
	}

	endpoint := fmt.Sprintf("https://api.modrinth.com/v2/project/%s/version", url.PathEscape(projectID))
	if encoded := params.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}

	var raw []struct {
		ID            string   `json:"id"`
		Name          string   `json:"name"`
		VersionNumber string   `json:"version_number"`
		GameVersions  []string `json:"game_versions"`
		Loaders       []string `json:"loaders"`
		Files         []struct {
			Filename string `json:"filename"`
			URL      string `json:"url"`
			Size     int64  `json:"size"`
			Primary  bool   `json:"primary"`
		} `json:"files"`
		Dependencies []struct {
			ProjectID      string `json:"project_id"`
			VersionID      string `json:"version_id"`
			DependencyType string `json:"dependency_type"`
		} `json:"dependencies"`
	}

	if err := m.doJSON(endpoint, &raw); err != nil {
		return nil, err
	}

	versions := make([]ModVersion, 0, len(raw))
	for _, v := range raw {
		if len(v.Files) == 0 {
			continue
		}
		file := v.Files[0]
		for _, f := range v.Files {
			if f.Primary {
				file = f
				break
			}
		}
		var deps []ModDependency
		for _, d := range v.Dependencies {
			if d.DependencyType == "required" && (d.ProjectID != "" || d.VersionID != "") {
				deps = append(deps, ModDependency{
					ProjectID:      d.ProjectID,
					VersionID:      d.VersionID,
					DependencyType: d.DependencyType,
				})
			}
		}

		versions = append(versions, ModVersion{
			ID:            v.ID,
			Name:          v.Name,
			VersionNumber: v.VersionNumber,
			GameVersions:  v.GameVersions,
			Loaders:       v.Loaders,
			FileName:      file.Filename,
			DownloadURL:   file.URL,
			FileSize:      file.Size,
			Dependencies:  deps,
		})
	}
	return versions, nil
}
