package cluster

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/nzneit/rollproof/internal/config"
)

// credentialsName is the name of the kubelet's credentials file in the run's folder.
const credentialsName = "node-credentials.json"

// kubeletCredentials is where the kubelet of every node reads its credentials file (section 9).
const kubeletCredentials = "/var/lib/kubelet/config.json"

// Credentials returns the kubelet's credentials file for the nodes, by decision 9: for
// each entry with a username, its host as written and the base64 of
// USERNAME:PASSWORD. Entries without credentials are left out; nil when no
// entry has any. The error is a file that cannot be encoded.
func Credentials(regs []config.Registry) ([]byte, error) {
	if !hasCredentials(regs) {
		return nil, nil
	}
	type auth struct {
		Auth string `json:"auth"`
	}
	auths := map[string]auth{}
	for _, r := range regs {
		if r.Username != "" {
			auths[r.Host] = auth{Auth: base64.StdEncoding.EncodeToString([]byte(r.Username + ":" + r.Password))}
		}
	}
	b, err := json.MarshalIndent(map[string]map[string]auth{"auths": auths}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode the nodes' credentials file: %w", err)
	}
	return append(b, '\n'), nil
}

// hasCredentials reports whether an entry has a username, and so whether Credentials gives a file.
func hasCredentials(regs []config.Registry) bool {
	return slices.ContainsFunc(regs, func(r config.Registry) bool { return r.Username != "" })
}
