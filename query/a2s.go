package query

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
	"time"
)

var a2sInfoHeader = []byte{
	0xFF, 0xFF, 0xFF, 0xFF,
	0x54, // 'T' = A2S_INFO
}

const a2sInfoPayload = "Source Engine Query\x00"

// A2SInfo queries a Source / Steam game server using the A2S_INFO UDP protocol.
// Handles the optional challenge-response (0x41) automatically.
func A2SInfo(ip string, port int) (Response, error) {
	addr := net.JoinHostPort(ip, fmt.Sprintf("%d", port))
	conn, err := net.DialTimeout("udp", addr, 3*time.Second)
	if err != nil {
		return Response{}, err
	}
	defer conn.Close()

	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		return Response{}, err
	}

	packet := append(append([]byte{}, a2sInfoHeader...), []byte(a2sInfoPayload)...)
	if _, err := conn.Write(packet); err != nil {
		return Response{}, err
	}

	buf := make([]byte, 1400)
	n, err := conn.Read(buf)
	if err != nil {
		return Response{}, err
	}
	if n < 5 {
		return Response{}, fmt.Errorf("a2s response too short")
	}

	// Challenge response (0x41)
	if buf[4] == 0x41 && n >= 9 {
		challenge := buf[5:9]
		retry := append(append([]byte{}, packet...), challenge...)
		if _, err := conn.Write(retry); err != nil {
			return Response{}, err
		}
		n, err = conn.Read(buf)
		if err != nil {
			return Response{}, err
		}
		if n < 6 {
			return Response{}, fmt.Errorf("a2s response too short after challenge")
		}
	}

	if buf[4] != 0x49 { // 'I' = S2A_INFO_SRC
		return Response{}, fmt.Errorf("unexpected a2s header: 0x%02x", buf[4])
	}

	return parseA2SInfo(buf[5:n])
}

func parseA2SInfo(data []byte) (Response, error) {
	r := bytes.NewReader(data)

	// Protocol version
	if _, err := r.ReadByte(); err != nil {
		return Response{}, err
	}

	name, err := readCString(r)
	if err != nil {
		return Response{}, err
	}
	mapName, err := readCString(r)
	if err != nil {
		return Response{}, err
	}
	// folder
	if _, err := readCString(r); err != nil {
		return Response{}, err
	}
	// game
	if _, err := readCString(r); err != nil {
		return Response{}, err
	}
	// app id (uint16)
	var appID uint16
	if err := binary.Read(r, binary.LittleEndian, &appID); err != nil {
		return Response{}, err
	}

	players, err := r.ReadByte()
	if err != nil {
		return Response{}, err
	}
	maxPlayers, err := r.ReadByte()
	if err != nil {
		return Response{}, err
	}

	// bots, server type, environment, visibility, vac
	skip := make([]byte, 5)
	_, _ = r.Read(skip)
	version, _ := readCString(r)

	return Response{
		Name:       name,
		Map:        mapName,
		NumPlayers: int(players),
		MaxPlayers: int(maxPlayers),
		Version:    version,
	}, nil
}

func readCString(r *bytes.Reader) (string, error) {
	var out []byte
	for {
		b, err := r.ReadByte()
		if err != nil {
			return "", err
		}
		if b == 0x00 {
			return string(out), nil
		}
		out = append(out, b)
	}
}
