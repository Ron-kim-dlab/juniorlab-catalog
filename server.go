package catalog

import (
	"context"
	"crypto/ed25519"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// This channel is independent of the launcher's /releases/latest endpoint.
// No download URL, executable name or command comes from a remote manifest.
//
//go:embed server-public.hex
var serverKey string

const ServerProduct = "kr.dlab.juniorlab7.server/windows-amd64/stable/1"
const ServerFile = "JuniorLabServer.exe"
const ServerIndex = "server.json"

type ServerBuild struct {
	Product string
	Version string
	Expires time.Time
	Exe     Asset
}
type SignedServer struct {
	Build     ServerBuild
	Signature []byte
}

func VerifyServer(raw []byte) (ServerBuild, error) {
	key, e := hex.DecodeString(strings.TrimSpace(serverKey))
	if e != nil {
		return ServerBuild{}, e
	}
	return verifyServer(raw, key)
}
func verifyServer(raw []byte, key ed25519.PublicKey) (ServerBuild, error) {
	var s SignedServer
	if len(raw) > MaxManifest || json.Unmarshal(raw, &s) != nil {
		return ServerBuild{}, errors.New("invalid server manifest")
	}
	b := s.Build
	msg, e := json.Marshal(b)
	if e != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, msg, s.Signature) {
		return ServerBuild{}, errors.New("invalid server signature")
	}
	hash, err := hex.DecodeString(b.Exe.SHA256)
	if b.Product != ServerProduct || VersionNumber(b.Version) <= 0 || !b.Expires.After(time.Now()) || b.Exe.Size <= 0 || b.Exe.Size > MaxApp || err != nil || len(hash) != 32 || hex.EncodeToString(hash) != b.Exe.SHA256 {
		return ServerBuild{}, errors.New("invalid or expired server release")
	}
	return b, nil
}

func GetServerIndex(ctx context.Context) ([]byte, error) {
	return get(ctx, catalogBase+"server/stable.json", MaxManifest)
}
func GetServerFile(ctx context.Context, raw []byte) ([]byte, error) {
	b, e := VerifyServer(raw)
	if e != nil {
		return nil, e
	}
	addr := fmt.Sprintf("%sjuniorlab-catalog/releases/download/server-v%s/%s", releaseBase, b.Version, ServerFile)
	data, e := get(ctx, addr, b.Exe.Size)
	if e != nil {
		return nil, e
	}
	if !b.Exe.Valid(data) {
		return nil, errors.New("server checksum mismatch")
	}
	return data, nil
}
