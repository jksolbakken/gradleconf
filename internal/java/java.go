package java

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type javaVersionsReply struct {
	Items []struct {
		Version string `json:"releaseVersion"`
		JdkDetails struct {
			IsLts  bool `json:"isLts"`
		} `json:"jdkDetails"`
	} `json:"items"`
}

func FindLatestMajor() (string, error) {
	url := "https://java.oraclecloud.com/javaReleases"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	var allVersions javaVersionsReply
	err = json.Unmarshal(body, &allVersions)
	if err != nil {
		return "", err
	}
	return pickLatest(allVersions)
}

func pickLatest(versions javaVersionsReply) (string, error) {
	latest := -1
	for _, version := range versions.Items {
		major, err := strconv.Atoi(strings.Split(version.Version, ".")[0])
		if err != nil {
			return "", err
		}
		if major > latest && version.JdkDetails.IsLts{
			latest = major
		}
	}
	return strconv.Itoa(latest), nil
}
