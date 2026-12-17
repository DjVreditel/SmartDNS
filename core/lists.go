package core

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"time"
)

var (
	errNotListURL = errors.New("Нужна ссылка https:// на список сайтов")
	errNoDownload = errors.New("Не удалось скачать список. Проверьте ссылку")
	listClient    = &http.Client{Timeout: 90 * time.Second}
)

func ListURL(text string) bool {
	u, err := url.Parse(text)
	return err == nil && len(text) <= 500 && u.Scheme == "https" && u.Host != "" && u.User == nil
}

func FetchList(ctx context.Context, link string) (string, error) {
	if !ListURL(link) {
		return "", errNotListURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return "", errNotListURL
	}
	res, err := listClient.Do(req)
	if err != nil {
		return "", errNoDownload
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", errNoDownload
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, listLimit+1))
	if err != nil {
		return "", errNoDownload
	}
	if len(data) > listLimit {
		return "", errors.New("Файл больше 16 МБ")
	}
	return string(data), nil
}

func (e *Engine) refreshLists(ctx context.Context) {
	if !e.fetching.TryLock() {
		return
	}
	defer e.fetching.Unlock()
	if e.retry == nil {
		e.retry = map[string]time.Time{}
	}
	e.mu.RLock()
	mode := e.cfg.Settings.ListUpdate
	every := mode.every()
	if e.launched.Swap(false) && mode == ListsOnLaunch {
		every = time.Hour
	}
	var due []Rule
	for _, r := range e.cfg.Settings.Rules {
		if every > 0 && r.URL != "" && time.Since(time.UnixMilli(r.Updated)) > every && time.Now().After(e.retry[r.ID]) {
			due = append(due, r)
		}
	}
	e.mu.RUnlock()
	for _, r := range due {
		text, err := FetchList(ctx, r.URL)
		if err == nil {
			_, err = e.SetList(r.ID, r.URL, text)
		}
		if err != nil {
			e.retry[r.ID] = time.Now().Add(30 * time.Minute)
		}
	}
}

func (e *Engine) RefreshLists() {
	e.launched.Store(true)
	e.nudge()
}

func (u ListUpdate) every() time.Duration {
	if u == "" {
		u = ListsDaily
	}
	d, _ := time.ParseDuration(string(u))
	return d
}
