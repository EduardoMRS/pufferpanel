package query

import (
	"fmt"
	"strings"
)

type Response struct {
	NumPlayers int      `json:"numPlayers"`
	MaxPlayers int      `json:"maxPlayers"`
	Version    string   `json:"version,omitempty"`
	Map        string   `json:"map,omitempty"`
	Name       string   `json:"name,omitempty"`
	Players    []string `json:"players,omitempty"`
}

func Run(queryType, ip string, port int) (string, Response, error) {
	if port <= 0 {
		return "", Response{}, fmt.Errorf("port is required")
	}
	if ip == "" || ip == "0.0.0.0" {
		ip = "127.0.0.1"
	}

	switch strings.ToLower(queryType) {
	case "minecraft":
		res, err := Minecraft(ip, port)
		if err != nil {
			return "", Response{}, err
		}
		return "minecraft", Response{
			NumPlayers: res.NumPlayers,
			MaxPlayers: res.MaxPlayers,
			Version:    res.Version,
			Players:    res.Players,
		}, nil
	case "a2s", "source", "steam":
		res, err := A2SInfo(ip, port)
		if err != nil {
			return "", Response{}, err
		}
		return "a2s", res, nil
	default:
		return "", Response{}, fmt.Errorf("unsupported query type: %s", queryType)
	}
}
