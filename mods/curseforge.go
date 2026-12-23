package mods

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type CurseForge struct {
	APIKey string
	GameID int
	Client *http.Client
}

// NewCurseForge creates a CurseForge provider.
// gameID defaults to 432 (Minecraft) when 0.
func NewCurseForge(apiKey string, gameID int) *CurseForge {
	if gameID <= 0 {
		gameID = 432
	}
	return &CurseForge{
		APIKey: apiKey,
		GameID: gameID,
		Client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *CurseForge) Name() string {
	return "curseforge"
}

func (c *CurseForge) doJSON(endpoint string, out interface{}) error {
	apiKey := strings.TrimSpace(c.APIKey)
	if apiKey == "" {
		return fmt.Errorf("curseforge api key is not configured")
	}

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "PufferPanel-Custom/3.0")

	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("curseforge api returned status %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *CurseForge) Search(query, loader, gameVersion string, limit int) ([]ModResult, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	params := url.Values{}
	params.Set("gameId", strconv.Itoa(c.GameID))
	params.Set("searchFilter", query)
	params.Set("pageSize", strconv.Itoa(limit))
	if gameVersion != "" {
		params.Set("gameVersion", gameVersion)
		if modLoader := curseForgeLoaderType(loader); modLoader > 0 {
			params.Set("modLoaderType", strconv.Itoa(modLoader))
		}
	}

	var raw struct {
		Data []struct {
			ID            int    `json:"id"`
			Slug          string `json:"slug"`
			Name          string `json:"name"`
			Summary       string `json:"summary"`
			DownloadCount float64 `json:"downloadCount"`
			Logo          *struct {
				ThumbnailURL string `json:"thumbnailUrl"`
			} `json:"logo"`
			Authors []struct {
				Name string `json:"name"`
			} `json:"authors"`
		} `json:"data"`
	}

	if err := c.doJSON("https://api.curseforge.com/v1/mods/search?"+params.Encode(), &raw); err != nil {
		return nil, err
	}

	results := make([]ModResult, 0, len(raw.Data))
	for _, m := range raw.Data {
		author := ""
		if len(m.Authors) > 0 {
			author = m.Authors[0].Name
		}
		icon := ""
		if m.Logo != nil {
			icon = m.Logo.ThumbnailURL
		}
		results = append(results, ModResult{
			ID:          strconv.Itoa(m.ID),
			Slug:        m.Slug,
			Title:       m.Name,
			Description: m.Summary,
			Author:      author,
			IconURL:     icon,
			Downloads:   int(m.DownloadCount),
			Provider:    "curseforge",
		})
	}
	return results, nil
}

func (c *CurseForge) Versions(projectID, loader, gameVersion string) ([]ModVersion, error) {
	params := url.Values{}
	if gameVersion != "" {
		params.Set("gameVersion", gameVersion)
		if modLoader := curseForgeLoaderType(loader); modLoader > 0 {
			params.Set("modLoaderType", strconv.Itoa(modLoader))
		}
	}

	endpoint := fmt.Sprintf("https://api.curseforge.com/v1/mods/%s/files", url.PathEscape(projectID))
	if encoded := params.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}

	var raw struct {
		Data []struct {
			ID           int      `json:"id"`
			DisplayName  string   `json:"displayName"`
			FileName     string   `json:"fileName"`
			DownloadURL  string   `json:"downloadUrl"`
			FileLength   int64    `json:"fileLength"`
			GameVersions []string `json:"gameVersions"`
		} `json:"data"`
	}

	if err := c.doJSON(endpoint, &raw); err != nil {
		return nil, err
	}

	versions := make([]ModVersion, 0, len(raw.Data))
	for _, f := range raw.Data {
		if f.DownloadURL == "" {
			continue
		}
		versions = append(versions, ModVersion{
			ID:            strconv.Itoa(f.ID),
			Name:          f.DisplayName,
			VersionNumber: f.DisplayName,
			GameVersions:  f.GameVersions,
			FileName:      f.FileName,
			DownloadURL:   f.DownloadURL,
			FileSize:      f.FileLength,
		})
	}
	return versions, nil
}

func curseForgeLoaderType(loader string) int {
	switch loader {
	case "forge":
		return 1
	case "fabric":
		return 4
	case "quilt":
		return 5
	case "neoforge":
		return 6
	default:
		return 0
	}
}
