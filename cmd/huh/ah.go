package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

const (
	AH_API_HELM_URL      = "https://artifacthub.io/api/v1/packages/helm/"
	AH_FRONTEND_HELM_URL = "https://artifacthub.io/packages/helm/"
)

// AHHelmID represents AH Helm package identifier
type AHHelmID struct {
	Org  string
	Name string
}

func (id AHHelmID) String() string {
	return id.Org + "/" + id.Name
}

func (id AHHelmID) Link() string {
	return AH_FRONTEND_HELM_URL + id.Org + "/" + id.Name
}
func (id AHHelmID) MarkdownLink() string {
	return fmt.Sprintf("[%s](%s)", id.String(), id.Link())
}

func AHHelmIDFromString(s string) (AHHelmID, error) {
	parts := strings.Split(s, "/")
	if len(parts) != 2 {
		return AHHelmID{}, fmt.Errorf("invalid AH Helm ID: %s", s)
	}
	return AHHelmID{
		Org:  parts[0],
		Name: parts[1],
	}, nil
}

// more details at https://artifacthub.io/docs/api/#/Packages/getHelmPackageDetails
type AHHelmResponse struct {
	Version                 string `json:"version"`
	AppVersion              string `json:"app_version"`
	LastUpdated             int    `json:"ts"`
	Deprecated              bool   `json:"deprecated"`
	ContainsSecurityUpdates bool   `json:"contains_security_updates"`
	// TODO: dependencies
}

func (resp AHHelmResponse) LastUpdatedTime() time.Time {
	return time.Unix(int64(resp.LastUpdated), 0)
}

func FetchAHHelmInfo(id AHHelmID) (AHHelmResponse, error) {
	url := AH_API_HELM_URL + id.Org + "/" + id.Name
	slog.Debug(fmt.Sprintf("Fetching AH Helm info from %s", url))
	resp, err := http.Get(url)
	if err != nil {
		return AHHelmResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return AHHelmResponse{}, fmt.Errorf("failed to fetch AH Helm info: %s", resp.Status)
	}

	var ahResp AHHelmResponse
	if err := json.NewDecoder(resp.Body).Decode(&ahResp); err != nil {
		return AHHelmResponse{}, err
	}
	slog.Debug(fmt.Sprintf("Got response code %d", resp.StatusCode))

	return ahResp, nil
}
