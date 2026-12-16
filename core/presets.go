package core

import (
	_ "embed"
	"encoding/json"
	"slices"
)

type Preset struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Group   string   `json:"group"`
	Folders []string `json:"folders"`
	Titles  []string `json:"titles"`
	Makers  []string `json:"makers"`
	Skip    []string `json:"skip"`
	Sites   []string `json:"sites"`
}

//go:embed presets.json
var presetsJSON []byte

var Presets = func() []Preset {
	var list []Preset
	if err := json.Unmarshal(presetsJSON, &list); err != nil {
		panic(err)
	}
	return list
}()

func FindPreset(id string) (Preset, bool) {
	i := slices.IndexFunc(Presets, func(p Preset) bool { return p.ID == id })
	if i < 0 {
		return Preset{}, false
	}
	return Presets[i], true
}

func (s Settings) presetSites() []string {
	var sites []string
	for _, app := range s.Apps {
		if p, ok := FindPreset(app.Preset); ok {
			sites = append(sites, p.Sites...)
		}
	}
	return sites
}
