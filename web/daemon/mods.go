package daemon

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pufferpanel/pufferpanel/v3/response"
)

func installMod(c *gin.Context) {
	server := getServerFromGin(c)

	var body struct {
		TargetDir string `json:"targetDir"`
		FileName  string `json:"fileName"`
		URL       string `json:"url"`
	}
	if err := c.BindJSON(&body); err != nil {
		response.HandleError(c, err, http.StatusBadRequest)
		return
	}

	if body.URL == "" || (!strings.HasPrefix(body.URL, "https://") && !strings.HasPrefix(body.URL, "http://")) {
		response.HandleError(c, fmt.Errorf("invalid download url"), http.StatusBadRequest)
		return
	}

	targetDir := strings.Trim(strings.TrimSpace(body.TargetDir), "/")
	if targetDir == "" {
		targetDir = "mods"
	}
	if strings.Contains(targetDir, "..") {
		response.HandleError(c, fmt.Errorf("invalid target directory"), http.StatusBadRequest)
		return
	}

	fileName := filepath.Base(strings.TrimSpace(body.FileName))
	if fileName == "" || fileName == "." || fileName == "/" {
		response.HandleError(c, fmt.Errorf("invalid file name"), http.StatusBadRequest)
		return
	}

	fm := server.GetFileServer()
	if err := fm.Mkdir(targetDir, 0755); err != nil {
		response.HandleError(c, err, http.StatusInternalServerError)
		return
	}

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Get(body.URL)
	if err != nil {
		response.HandleError(c, err, http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		response.HandleError(c, fmt.Errorf("download failed with status %d", resp.StatusCode), http.StatusBadGateway)
		return
	}

	destPath := filepath.Join(targetDir, fileName)
	f, err := fm.OpenFile(destPath, 0x242, 0644) // O_WRONLY|O_CREATE|O_TRUNC
	if err != nil {
		response.HandleError(c, err, http.StatusInternalServerError)
		return
	}
	defer f.Close()

	if _, err := f.ReadFrom(resp.Body); err != nil {
		response.HandleError(c, err, http.StatusInternalServerError)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"installed": destPath,
	})
}
