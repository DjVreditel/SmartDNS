package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"smartdns-client/core"
)

const filterLists = "https://api.filterlists.com"

var readableSyntaxes = []int{1, 2, 16, 28, 36, 46, 47, 48, 54}

const (
	allowlistTag = 10
	hugeTag      = 36
)

type CatalogList struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	URL         string   `json:"url"`
	Home        string   `json:"home"`
	Huge        bool     `json:"huge"`
}

type rawList struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SyntaxIDs   []int  `json:"syntaxIds"`
	TagIDs      []int  `json:"tagIds"`
	HomeURL     string `json:"homeUrl"`
	ViewURLs    []struct {
		Segment int    `json:"segmentNumber"`
		Primary int    `json:"primariness"`
		URL     string `json:"url"`
	} `json:"viewUrls"`
}

type rawTag struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func (a *App) FilterLists() ([]CatalogList, error) {
	a.catalogMu.Lock()
	defer a.catalogMu.Unlock()
	if a.catalog != nil {
		return a.catalog, nil
	}
	ctx, cancel := context.WithTimeout(a.ctx, time.Minute)
	defer cancel()
	var lists []rawList
	var tags []rawTag
	if err := getJSON(ctx, filterLists+"/lists", &lists); err != nil {
		return nil, translated(err)
	}
	if err := getJSON(ctx, filterLists+"/tags", &tags); err != nil {
		return nil, translated(err)
	}
	a.catalog = readableLists(lists, tags)
	return a.catalog, nil
}

func readableLists(lists []rawList, tags []rawTag) []CatalogList {
	names := map[int]string{}
	for _, tag := range tags {
		names[tag.ID] = tag.Name
	}
	found := []CatalogList{}
	for _, l := range lists {
		if !slices.ContainsFunc(l.SyntaxIDs, func(id int) bool { return slices.Contains(readableSyntaxes, id) }) || slices.Contains(l.TagIDs, allowlistTag) {
			continue
		}
		link := ""
		for _, view := range l.ViewURLs {
			if view.Segment > 1 {
				link = ""
				break
			}
			if view.Primary == 1 && core.ListURL(view.URL) {
				link = view.URL
			}
		}
		if link == "" {
			continue
		}
		one := CatalogList{ID: l.ID, Name: strings.TrimSpace(l.Name), Description: strings.TrimSpace(l.Description), Tags: []string{}, URL: link, Home: l.HomeURL, Huge: slices.Contains(l.TagIDs, hugeTag)}
		for _, id := range l.TagIDs {
			if name, ok := names[id]; ok && id != hugeTag {
				one.Tags = append(one.Tags, name)
			}
		}
		found = append(found, one)
	}
	slices.SortFunc(found, func(x, y CatalogList) int { return strings.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name)) })
	return found
}

func getJSON(ctx context.Context, url string, into any) error {
	failed := errors.New("Каталог списков сейчас недоступен. Попробуйте позже")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return failed
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return failed
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 32<<20)).Decode(into) != nil {
		return failed
	}
	return nil
}
