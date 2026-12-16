package core

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Mode string

const (
	Normal  Mode = "normal"
	Protect Mode = "protect"
	Lock    Mode = "lock"
)

func (m Mode) valid() bool { return m == Normal || m == Protect || m == Lock }

type Action string

const (
	Direct Action = "direct"
	Block  Action = "block"
)

func (a Action) valid() bool { return a == Direct || a == Block }

type Config struct {
	Link     string            `json:"link"`
	ServerIP string            `json:"serverIp"`
	On       bool              `json:"on"`
	Mode     Mode              `json:"mode"`
	Rules    map[string]Action `json:"rules"`
}

func LoadConfig(dir string) (Config, error) {
	c := Config{On: true, Mode: Protect, Rules: map[string]Action{}}
	data, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, err
	}
	if !c.Mode.valid() {
		c.Mode = Protect
	}
	if c.Rules == nil {
		c.Rules = map[string]Action{}
	}
	return c, nil
}

func (c Config) Save(dir string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(dir, "config.json"), data)
}

func writeFile(path string, data []byte) error {
	if err := os.WriteFile(path+".new", data, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}
