package mods

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type VintageStory struct {
	Client *http.Client
}

func NewVintageStory() *VintageStory {
	return &VintageStory{
		Client: &http.Client{Timeout: 15 * time.Second},
	}
}

func (v *VintageStory) Name() string {
	return "vintagestory"
}

func (v *VintageStory) doJSON(endpoint string, out interface{}) error {
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "PufferPanel-Custom/3.0")

	resp, err := v.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("vintagestory api returned status %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (v *VintageStory) Search(query, loader, gameVersion string, limit int) ([]ModResult, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	var raw struct {
		Mods []struct {
			ModID     int      `json:"modid"`
			Name      string   `json:"name"`
			Summary   string   `json:"summary"`
			Author    string   `json:"author"`
			Logo      string   `json:"logo"`
			Downloads int      `json:"downloads"`
			URLAlias  string   `json:"urlalias"`
			ModIDStrs []string `json:"modidstrs"`
		} `json:"mods"`
	}

	if err := v.doJSON("https://mods.vintagestory.at/api/mods", &raw); err != nil {
		return nil, err
	}

	q := strings.ToLower(strings.TrimSpace(query))
	results := make([]ModResult, 0, limit)
	for _, m := range raw.Mods {
		if q != "" &&
			!strings.Contains(strings.ToLower(m.Name), q) &&
			!strings.Contains(strings.ToLower(m.Author), q) &&
			!strings.Contains(strings.ToLower(m.Summary), q) {
			continue
		}
		id := fmt.Sprintf("%d", m.ModID)
		results = append(results, ModResult{
			ID:          id,
			Slug:        m.URLAlias,
			Title:       m.Name,
			Description: m.Summary,
			Author:      m.Author,
			IconURL:     m.Logo,
			Downloads:   m.Downloads,
			Provider:    "vintagestory",
		})
		if len(results) >= limit {
			break
		}
	}
	return results, nil
}

func (v *VintageStory) Versions(projectID, loader, gameVersion string) ([]ModVersion, error) {
	var raw struct {
		Mod struct {
			Releases []struct {
				ReleaseID  int      `json:"releaseid"`
				MainFile   string   `json:"mainfile"`
				FileName   string   `json:"filename"`
				ModVersion string   `json:"modversion"`
				Tags       []string `json:"tags"`
			} `json:"releases"`
		} `json:"mod"`
	}

	endpoint := fmt.Sprintf("https://mods.vintagestory.at/api/mod/%s", url.PathEscape(projectID))
	if err := v.doJSON(endpoint, &raw); err != nil {
		return nil, err
	}

	gv := strings.TrimSpace(gameVersion)
	versions := make([]ModVersion, 0, len(raw.Mod.Releases))
	for _, r := range raw.Mod.Releases {
		if gv != "" && len(r.Tags) > 0 {
			matched := false
			for _, tag := range r.Tags {
				if strings.HasPrefix(tag, gv) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		versions = append(versions, ModVersion{
			ID:            fmt.Sprintf("%d", r.ReleaseID),
			Name:          r.FileName,
			VersionNumber: r.ModVersion,
			GameVersions:  r.Tags,
			FileName:      r.FileName,
			DownloadURL:   r.MainFile,
		})
	}
	return versions, nil
}
