package api

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pufferpanel/pufferpanel/v3/middleware"
	"github.com/pufferpanel/pufferpanel/v3/models"
	"github.com/pufferpanel/pufferpanel/v3/response"
	"github.com/pufferpanel/pufferpanel/v3/services"
)

const publicServersCacheTTL = 20 * time.Second

var publicServersCache struct {
	mu        sync.RWMutex
	servers   []PublicServerStatus
	expiresAt time.Time
}

type PublicServerStatus struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Type          string   `json:"type"`
	Icon          string   `json:"icon,omitempty"`
	Online        bool     `json:"online"`
	PlayersOnline int      `json:"playersOnline"`
	MaxPlayers    int      `json:"maxPlayers"`
	Version       string   `json:"version,omitempty"`
	Players       []string `json:"players,omitempty"`
}

type daemonQueryPayload struct {
	NumPlayers int      `json:"numPlayers"`
	MaxPlayers int      `json:"maxPlayers"`
	Version    string   `json:"version"`
	Players    []string `json:"players"`
}

func getPublicServers(c *gin.Context) {
	publicServersCache.mu.RLock()
	if time.Now().Before(publicServersCache.expiresAt) {
		cached := publicServersCache.servers
		publicServersCache.mu.RUnlock()
		c.JSON(http.StatusOK, gin.H{"servers": cached})
		return
	}
	publicServersCache.mu.RUnlock()

	db := middleware.GetDatabase(c)
	ns := &services.Node{DB: db}

	var servers []*models.Server
	if err := db.Preload("Node").Where("public = ?", true).Order("name").Find(&servers).Error; err != nil {
		response.HandleError(c, err, http.StatusInternalServerError)
		return
	}

	ts, err := services.NewTokenService()
	if response.HandleError(c, err, http.StatusInternalServerError) {
		return
	}
	token, err := ts.GenerateRequest()
	if response.HandleError(c, err, http.StatusInternalServerError) {
		return
	}

	headers := http.Header{}
	headers.Set("Authorization", "Bearer "+token)

	result := make([]PublicServerStatus, 0, len(servers))

	for _, s := range servers {
		if !fetchDaemonRunning(ns, s, headers) {
			continue
		}

		entry := PublicServerStatus{
			ID:     s.Identifier,
			Name:   s.Name,
			Type:   s.Type,
			Icon:   s.Icon,
			Online: true,
		}

		if q, ok := fetchDaemonQuery(ns, s, headers); ok {
			entry.PlayersOnline = q.NumPlayers
			entry.MaxPlayers = q.MaxPlayers
			entry.Version = q.Version
			entry.Players = q.Players
		}

		result = append(result, entry)
	}

	publicServersCache.mu.Lock()
	publicServersCache.servers = result
	publicServersCache.expiresAt = time.Now().Add(publicServersCacheTTL)
	publicServersCache.mu.Unlock()

	c.JSON(http.StatusOK, gin.H{"servers": result})
}

func fetchDaemonRunning(ns *services.Node, s *models.Server, headers http.Header) bool {
	resp, err := ns.CallNode(&s.Node, "GET", "/daemon/server/"+s.Identifier+"/status", nil, headers)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false
	}

	var status struct {
		Running bool `json:"running"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return false
	}
	return status.Running
}

func fetchDaemonQuery(ns *services.Node, s *models.Server, headers http.Header) (daemonQueryPayload, bool) {
	resp, err := ns.CallNode(&s.Node, "GET", "/daemon/server/"+s.Identifier+"/query", nil, headers)
	if err != nil {
		return daemonQueryPayload{}, false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return daemonQueryPayload{}, false
	}

	var payload map[string]daemonQueryPayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return daemonQueryPayload{}, false
	}

	for _, v := range payload {
		return v, true
	}
	return daemonQueryPayload{}, false
}
