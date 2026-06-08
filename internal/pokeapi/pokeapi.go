package pokeapi

import (
	"net/http"
	"time"
	"github.com/SomeGuyOnTheWeb650/pokedex_bootdev_project/internal/pokecache"
	"fmt"
	"io"
)
type Client struct {
	cache 	   pokecache.Cache
	httpClient http.Client
}

func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		cache: pokecache.NewCache(cacheInterval),
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}

func (c Client) ClientGet(url *string) ([]byte, error) {
	value, ok := c.cache.Get(*url)
	if ok {
		fmt.Println("Pulling from the cache!")
		return value, nil
	}
	res, err := c.httpClient.Get(*url)
		if err != nil {
			return nil, fmt.Errorf("map command response error: %v", err)
		}
		
	
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading io.Reader: %v", err)
		}
	c.cache.Add(*url, data)
	return data, nil
	}

