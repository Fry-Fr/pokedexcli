package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) ExploreLocation(locationName string) (ExploreLocationArea, error) {
	url := baseURL + "/location-area/" + locationName

	if val, ok := c.cache.Get(url); ok {
		locationArea := ExploreLocationArea{}
		err := json.Unmarshal(val, &locationArea)
		if err != nil {
			return ExploreLocationArea{}, err
		}

		return locationArea, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return ExploreLocationArea{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return ExploreLocationArea{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return ExploreLocationArea{}, fmt.Errorf("failed to fetch location area: %s", resp.Status)
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return ExploreLocationArea{}, err
	}
	locationArea := ExploreLocationArea{}
	err = json.Unmarshal(dat, &locationArea)
	if err != nil {
		return ExploreLocationArea{}, err
	}

	c.cache.Add(url, dat)
	return locationArea, nil
}
