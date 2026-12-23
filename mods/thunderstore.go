package mods

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Thunderstore struct {
	Community string
	Client    *http.Client
}

func NewThunderstore(community string) *Thunderstore {
	if community == "" {
		community = "valheim"
	}
	return &Thunderstore{
		Community: community,
		Client:    &http.Client{Timeout: 15 * time.Second},
	}
}

func (t *Thunderstore) Name() string {
	return "thunderstore"
}

type tsPackage struct {
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	Owner    string `json:"owner"`
	Versions []struct {
		Name          string   `json:"name"`
		FullName      string   `json:"full_name"`
		Description   string   `json:"description"`
		Icon          string   `json:"icon"`
		VersionNumber string   `json:"version_number"`
		DownloadURL   string   `json:"download_url"`
		Downloads     int      `json:"downloads"`
		FileSize      int64    `json:"file_size"`
		Dependencies  []string `json:"dependencies"`
	} `json:"versions"`
}

func (t *Thunderstore) fetchPackages() ([]tsPackage, error) {
	endpoint := fmt.Sprintf("https://thunderstore.io/c/%s/api/v1/package/", t.Community)
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "PufferPanel-Custom/3.0")

	resp, err := t.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("thunderstore api returned status %d", resp.StatusCode)
	}

	var pkgs []tsPackage
	if err := json.NewDecoder(resp.Body).Decode(&pkgs); err != nil {
		return nil, err
	}
	return pkgs, nil
}

func (t *Thunderstore) Search(query, loader, gameVersion string, limit int) ([]ModResult, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	pkgs, err := t.fetchPackages()
	if err != nil {
		return nil, err
	}

	q := strings.ToLower(strings.TrimSpace(query))
	results := make([]ModResult, 0, limit)
	for _, p := range pkgs {
		if len(p.Versions) == 0 {
			continue
		}
		latest := p.Versions[0]
		if q != "" &&
			!strings.Contains(strings.ToLower(p.Name), q) &&
			!strings.Contains(strings.ToLower(p.Owner), q) &&
			!strings.Contains(strings.ToLower(latest.Description), q) {
			continue
		}
		totalDownloads := 0
		for _, v := range p.Versions {
			totalDownloads += v.Downloads
		}
		results = append(results, ModResult{
			ID:          p.FullName,
			Slug:        p.FullName,
			Title:       p.Name,
			Description: latest.Description,
			Author:      p.Owner,
			IconURL:     latest.Icon,
			Downloads:   totalDownloads,
			Provider:    "thunderstore",
		})
		if len(results) >= limit {
			break
		}
	}
	return results, nil
}

func (t *Thunderstore) Versions(projectID, loader, gameVersion string) ([]ModVersion, error) {
	pkgs, err := t.fetchPackages()
	if err != nil {
		return nil, err
	}

	for _, p := range pkgs {
		if !strings.EqualFold(p.FullName, projectID) {
			continue
		}
		versions := make([]ModVersion, 0, len(p.Versions))
		for _, v := range p.Versions {
			versions = append(versions, ModVersion{
				ID:            v.FullName,
				Name:          v.Name,
				VersionNumber: v.VersionNumber,
				FileName:      v.FullName + ".zip",
				DownloadURL:   v.DownloadURL,
				FileSize:      v.FileSize,
			})
		}
		return versions, nil
	}
	return nil, fmt.Errorf("thunderstore package not found: %s", projectID)
}
