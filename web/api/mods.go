package api

import (
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/pufferpanel/pufferpanel/v3/config"
	"github.com/pufferpanel/pufferpanel/v3/mods"
	"github.com/pufferpanel/pufferpanel/v3/response"
)

func registerMods(g *gin.RouterGroup) {
	g.Handle("GET", "/search", searchMods)
	g.Handle("OPTIONS", "/search", response.CreateOptions("GET"))

	g.Handle("GET", "/:provider/:projectId/versions", getModVersions)
	g.Handle("OPTIONS", "/:provider/:projectId/versions", response.CreateOptions("GET"))
}

func getModProvider(name string) (mods.Provider, error) {
	switch name {
	case "", "modrinth":
		return mods.NewModrinth(), nil
	case "curseforge":
		apiKey := config.CurseForgeApiKey.Value()
		if apiKey == "" {
			apiKey = os.Getenv("CURSEFORGE_API_KEY")
		}
		return mods.NewCurseForge(apiKey, 0), nil
	default:
		return nil, fmt.Errorf("unsupported mod provider: %s", name)
	}
}

func searchMods(c *gin.Context) {
	provider, err := getModProvider(c.Query("provider"))
	if response.HandleError(c, err, http.StatusBadRequest) {
		return
	}

	limit, _ := strconv.Atoi(c.Query("limit"))
	results, err := provider.Search(c.Query("q"), c.Query("loader"), c.Query("version"), limit)
	if response.HandleError(c, err, http.StatusBadGateway) {
		return
	}

	c.JSON(http.StatusOK, gin.H{"mods": results})
}

func getModVersions(c *gin.Context) {
	provider, err := getModProvider(c.Param("provider"))
	if response.HandleError(c, err, http.StatusBadRequest) {
		return
	}

	versions, err := provider.Versions(c.Param("projectId"), c.Query("loader"), c.Query("version"))
	if response.HandleError(c, err, http.StatusBadGateway) {
		return
	}

	c.JSON(http.StatusOK, gin.H{"versions": versions})
}
