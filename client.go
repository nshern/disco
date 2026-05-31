package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	baseURL          = "https://api.discogs.com"
	defaultUserAgent = "disco/0.1 +https://github.com/nshern/disco"
)

type Client struct {
	http      *http.Client
	token     string
	userAgent string
}

func NewClient(token, userAgent string) *Client {
	if userAgent == "" {
		userAgent = defaultUserAgent
	}
	return &Client{
		http:      &http.Client{Timeout: 30 * time.Second},
		token:     token,
		userAgent: userAgent,
	}
}

// do issues a request and retries on 429 honoring Retry-After. The caller owns
// closing the body of the returned response.
func (c *Client) do(method, path string, query url.Values, body io.Reader) (*http.Response, error) {
	u := baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	for range 5 {
		req, err := http.NewRequest(method, u, body)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Discogs token="+c.token)
		req.Header.Set("User-Agent", c.userAgent)
		req.Header.Set("Accept", "application/json")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.http.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusTooManyRequests {
			return resp, nil
		}

		wait := parseRetryAfter(resp.Header.Get("Retry-After"))
		resp.Body.Close()
		if wait <= 0 {
			wait = 5 * time.Second
		}
		fmt.Printf("rate limited, sleeping %s\n", wait)
		time.Sleep(wait)
	}
	return nil, errors.New("rate-limited after 5 attempts")
}

func parseRetryAfter(h string) time.Duration {
	if h == "" {
		return 0
	}
	if secs, err := strconv.Atoi(h); err == nil {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(h); err == nil {
		return time.Until(t)
	}
	return 0
}

func decodeJSON(resp *http.Response, out any) error {
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("discogs %s: %s", resp.Status, string(b))
	}
	if out == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) Identity() (string, error) {
	resp, err := c.do(http.MethodGet, "/oauth/identity", nil, nil)
	if err != nil {
		return "", err
	}
	var id identityResp
	if err := decodeJSON(resp, &id); err != nil {
		return "", err
	}
	if id.Username == "" {
		return "", errors.New("empty username in identity response")
	}
	return id.Username, nil
}

// Wantlist returns the user's wantlist with basic release info.
func (c *Client) Wantlist(username string) ([]ReleaseDetail, error) {
	var out []ReleaseDetail
	page := 1
	for {
		q := url.Values{}
		q.Set("page", strconv.Itoa(page))
		q.Set("per_page", "100")
		resp, err := c.do(http.MethodGet, "/users/"+url.PathEscape(username)+"/wants", q, nil)
		if err != nil {
			return nil, err
		}
		var w wantsResp
		if err := decodeJSON(resp, &w); err != nil {
			return nil, err
		}
		for _, item := range w.Wants {
			out = append(out, releaseDetailFrom(item.ID, item.DateAdded, item.Rating, item.BasicInformation))
		}
		if page >= w.Pagination.Pages || w.Pagination.Pages == 0 {
			break
		}
		page++
	}
	return out, nil
}

// Collection returns the user's collection (folder 0 = all folders) with basic release info.
func (c *Client) Collection(username string) ([]ReleaseDetail, error) {
	var out []ReleaseDetail
	page := 1
	for {
		q := url.Values{}
		q.Set("page", strconv.Itoa(page))
		q.Set("per_page", "100")
		resp, err := c.do(http.MethodGet, "/users/"+url.PathEscape(username)+"/collection/folders/0/releases", q, nil)
		if err != nil {
			return nil, err
		}
		var col collectionResp
		if err := decodeJSON(resp, &col); err != nil {
			return nil, err
		}
		for _, r := range col.Releases {
			out = append(out, releaseDetailFrom(r.ID, r.DateAdded, r.Rating, r.BasicInformation))
		}
		if page >= col.Pagination.Pages || col.Pagination.Pages == 0 {
			break
		}
		page++
	}
	return out, nil
}

func releaseDetailFrom(id int, dateAdded string, rating int, bi basicInformation) ReleaseDetail {
	names := make([]string, 0, len(bi.Artists))
	for _, a := range bi.Artists {
		names = append(names, a.Name)
	}

	var format string
	if len(bi.Formats) > 0 {
		parts := append([]string{bi.Formats[0].Name}, bi.Formats[0].Descriptions...)
		format = strings.Join(parts, " ")
	}

	labels := make([]string, 0, len(bi.Labels))
	for _, l := range bi.Labels {
		if l.Catno != "" {
			labels = append(labels, l.Name+" ("+l.Catno+")")
		} else {
			labels = append(labels, l.Name)
		}
	}

	added := dateAdded
	if len(added) >= 10 {
		added = added[:10]
	}

	return ReleaseDetail{
		ReleaseID: id,
		Artist:    strings.Join(names, ", "),
		Title:     bi.Title,
		Year:      bi.Year,
		Format:    format,
		Label:     strings.Join(labels, ", "),
		Genre:     strings.Join(bi.Genres, ", "),
		Added:     added,
		Rating:    rating,
	}
}

func (c *Client) AddToWantlist(username string, releaseID int, notes string) error {
	path := fmt.Sprintf("/users/%s/wants/%d", url.PathEscape(username), releaseID)
	var body io.Reader
	if notes != "" {
		b, _ := json.Marshal(struct {
			Notes string `json:"notes"`
		}{Notes: notes})
		body = bytes.NewReader(b)
	}
	resp, err := c.do(http.MethodPut, path, nil, body)
	if err != nil {
		return err
	}
	return decodeJSON(resp, nil)
}

func (c *Client) DeleteFromWantlist(username string, releaseID int) error {
	path := fmt.Sprintf("/users/%s/wants/%d", url.PathEscape(username), releaseID)
	resp, err := c.do(http.MethodDelete, path, nil, nil)
	if err != nil {
		return err
	}
	return decodeJSON(resp, nil)
}

// AddToCollection adds a release to a collection folder. folderID <= 0 defaults to 1 (Uncategorized).
func (c *Client) AddToCollection(username string, releaseID, folderID int) error {
	if folderID <= 0 {
		folderID = 1
	}
	path := fmt.Sprintf("/users/%s/collection/folders/%d/releases/%d", url.PathEscape(username), folderID, releaseID)
	resp, err := c.do(http.MethodPost, path, nil, nil)
	if err != nil {
		return err
	}
	return decodeJSON(resp, nil)
}

// CollectionInstances returns folder+instance IDs for every copy of releaseID in the user's collection.
func (c *Client) CollectionInstances(username string, releaseID int) ([]collectionInstance, error) {
	var out []collectionInstance
	page := 1
	for {
		q := url.Values{}
		q.Set("page", strconv.Itoa(page))
		q.Set("per_page", "100")
		path := fmt.Sprintf("/users/%s/collection/releases/%d", url.PathEscape(username), releaseID)
		resp, err := c.do(http.MethodGet, path, q, nil)
		if err != nil {
			return nil, err
		}
		var col collectionResp
		if err := decodeJSON(resp, &col); err != nil {
			return nil, err
		}
		out = append(out, col.Releases...)
		if page >= col.Pagination.Pages || col.Pagination.Pages == 0 {
			break
		}
		page++
	}
	return out, nil
}

// DeleteFromCollection removes all instances of releaseID from the user's collection. Returns number removed.
func (c *Client) DeleteFromCollection(username string, releaseID int) (int, error) {
	instances, err := c.CollectionInstances(username, releaseID)
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, inst := range instances {
		path := fmt.Sprintf("/users/%s/collection/folders/%d/releases/%d/instances/%d",
			url.PathEscape(username), inst.FolderID, releaseID, inst.InstanceID)
		resp, err := c.do(http.MethodDelete, path, nil, nil)
		if err != nil {
			return removed, err
		}
		if err := decodeJSON(resp, nil); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}
