package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"news-reader/dailyrm/battery"
	"news-reader/model"
)

// Client talks to news-reader /eink routes.
type Client struct {
	mu    sync.Mutex
	base  string
	token string
	http  *http.Client
}

func New(server, token string) *Client {
	return &Client{
		base:  strings.TrimRight(server, "/"),
		token: token,
		http:  newHTTPClient(18 * time.Second),
	}
}

func newHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   4 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			ResponseHeaderTimeout: 12 * time.Second,
			IdleConnTimeout:       30 * time.Second,
		},
	}
}

func (c *Client) Set(server, token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.base = strings.TrimRight(server, "/")
	c.token = token
}

func (c *Client) snapshot() (string, string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.base, c.token
}

func (c *Client) do(method, path string, body any) (*http.Response, error) {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rdr = bytes.NewReader(b)
	}
	base, token := c.snapshot()
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	req, err := http.NewRequestWithContext(ctx, method, base+path, rdr)
	if err != nil {
		cancel()
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		cancel()
		return nil, err
	}
	resp.Body = &cancelBody{ReadCloser: resp.Body, cancel: cancel}
	return resp, nil
}

type cancelBody struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b *cancelBody) Close() error {
	err := b.ReadCloser.Close()
	b.cancel()
	return err
}

func batteryQuery() string {
	if n := battery.Percent(); n >= 0 {
		return fmt.Sprintf("&battery=%d", n)
	}
	return ""
}

func (c *Client) Home(category string, page int) (model.HomePage, error) {
	return c.loadHome(category, page, false, nil)
}

func (c *Client) HomeWithScreen(category string, page int, ids []int64) (model.HomePage, error) {
	return c.loadHome(category, page, true, ids)
}

func (c *Client) loadHome(category string, page int, screen bool, ids []int64) (model.HomePage, error) {
	path := fmt.Sprintf("/eink/home?page=%d%s", page, batteryQuery())
	if category != "" && category != "top" {
		path = fmt.Sprintf("/eink/category/%s?page=%d%s", category, page, batteryQuery())
	}
	if screen {
		path += "&screen=1"
		q := url.Values{}
		for _, id := range ids {
			q.Add("story", fmt.Sprint(id))
		}
		if len(ids) > 0 {
			path += "&" + q.Encode()
		}
	}
	resp, err := c.do(http.MethodGet, path, nil)
	if err != nil {
		return model.HomePage{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return model.HomePage{}, fmt.Errorf("home HTTP %d", resp.StatusCode)
	}
	var hp model.HomePage
	err = json.NewDecoder(resp.Body).Decode(&hp)
	return hp, err
}

func (c *Client) PNG(path string) ([]byte, error) {
	resp, err := c.do(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s HTTP %d", path, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 12<<20))
}

func (c *Client) HomeScreen(category string, page int) ([]byte, error) {
	if category != "" && category != "top" {
		return c.PNG(fmt.Sprintf("/eink/category/%s/screen?page=%d%s", category, page, batteryQuery()))
	}
	return c.PNG(fmt.Sprintf("/eink/home/screen?page=%d%s", page, batteryQuery()))
}

func (c *Client) WeatherScreen() ([]byte, error) {
	return c.PNG("/eink/weather/screen?" + strings.TrimPrefix(batteryQuery(), "&"))
}

func (c *Client) More() (MoreInfo, error) {
	resp, err := c.do(http.MethodGet, "/eink/more", nil)
	if err != nil {
		return MoreInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return MoreInfo{}, fmt.Errorf("more HTTP %d", resp.StatusCode)
	}
	var info MoreInfo
	err = json.NewDecoder(resp.Body).Decode(&info)
	return info, err
}

func (c *Client) MoreScreen() ([]byte, error) { return c.PNG("/eink/more/screen") }

// SetHomePin pins or unpins a category on the homepage bar.
func (c *Client) SetHomePin(slug string, pinned bool) error {
	resp, err := c.do(http.MethodPut, "/eink/home-pins", map[string]any{"slug": slug, "pinned": pinned})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("home pin HTTP %d", resp.StatusCode)
	}
	return nil
}

// MoreInfo is the extra-categories page metadata.
type MoreInfo struct {
	Hits []model.HitBox `json:"hits"`
}

func (c *Client) TeamScreen(id int64) (model.TeamScreen, error) {
	resp, err := c.do(http.MethodGet, fmt.Sprintf("/eink/teams/%d", id), nil)
	if err != nil {
		return model.TeamScreen{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return model.TeamScreen{}, fmt.Errorf("team HTTP %d", resp.StatusCode)
	}
	var screen model.TeamScreen
	err = json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&screen)
	return screen, err
}

// ArticleInfo is the tablet article page metadata, including hit boxes.
type ArticleInfo struct {
	Count    int            `json:"count"`
	Title    string         `json:"title"`
	ID       int64          `json:"id"`
	Language string         `json:"language"`
	Hits     []model.HitBox `json:"hits"`
}

func (c *Client) ArticlePages(id int64, font string) (ArticleInfo, error) {
	resp, err := c.do(http.MethodGet, fmt.Sprintf("/eink/articles/%d/pages?font=%s", id, font), nil)
	if err != nil {
		return ArticleInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ArticleInfo{}, fmt.Errorf("pages HTTP %d", resp.StatusCode)
	}
	var info ArticleInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return ArticleInfo{}, err
	}
	return info, nil
}

func (c *Client) ArticleScreen(id int64, page int, font string) ([]byte, error) {
	return c.PNG(fmt.Sprintf("/eink/articles/%d/pages/%d?font=%s", id, page, font))
}

// RefreshNews asks the server to poll feeds and rebuild the homepage.
func (c *Client) RefreshNews() error {
	base, token := c.snapshot()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/eink/refresh", nil)
	if err != nil {
		return err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("refresh HTTP %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) MarkRead(id int64, page int) error {
	resp, err := c.do(http.MethodPut, fmt.Sprintf("/eink/articles/%d/read", id), map[string]any{"page": page, "unread": false})
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func Pair(server, code, name, version string) (deviceID, token string, err error) {
	body, _ := json.Marshal(map[string]string{
		"code": code, "name": name, "model": "reMarkable 1.0", "firmware": "3.30", "agent_version": version,
	})
	client := newHTTPClient(8 * time.Second)
	resp, err := client.Post(strings.TrimRight(server, "/")+"/api/device/pair", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	var out struct {
		DeviceID string `json:"device_id"`
		Token    string `json:"token"`
		Error    string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", "", err
	}
	if resp.StatusCode != http.StatusOK {
		if out.Error == "" {
			out.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return "", "", fmt.Errorf("%s", out.Error)
	}
	return out.DeviceID, out.Token, nil
}
