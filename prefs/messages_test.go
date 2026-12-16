package prefs

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestEveryMessageHasEnglish(t *testing.T) {
	literal := regexp.MustCompile(`"[^"\n]*[А-Яа-яЁё][^"\n]*"`)
	checked := 0
	for _, pattern := range []string{"../*.go", "../core/*.go", "../system/*.go"} {
		files, _ := filepath.Glob(pattern)
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			source, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			for line := range strings.Lines(string(source)) {
				if strings.Contains(line, "prefs.T(") {
					continue
				}
				for _, text := range literal.FindAllString(line, -1) {
					checked++
					if left := english.Replace(text); literal.MatchString(left) {
						t.Errorf("%s: %s", filepath.Base(file), left)
					}
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no messages found")
	}
}
