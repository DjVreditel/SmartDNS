package main

import (
	"encoding/json"
	"testing"
)

func TestReadableLists(t *testing.T) {
	var lists []rawList
	if err := json.Unmarshal([]byte(`[
		{"id":1,"name":"Ads","syntaxIds":[2],"tagIds":[2,36],"viewUrls":[{"segmentNumber":1,"primariness":1,"url":"https://a.example/ads.txt"},{"segmentNumber":1,"primariness":2,"url":"https://b.example/ads.txt"}]},
		{"id":2,"name":"Browser only","syntaxIds":[4],"tagIds":[2],"viewUrls":[{"segmentNumber":1,"primariness":1,"url":"https://a.example/ubo.txt"}]},
		{"id":3,"name":"Allow","syntaxIds":[2],"tagIds":[10],"viewUrls":[{"segmentNumber":1,"primariness":1,"url":"https://a.example/allow.txt"}]},
		{"id":4,"name":"Split","syntaxIds":[1],"tagIds":[],"viewUrls":[{"segmentNumber":1,"primariness":1,"url":"https://a.example/1.txt"},{"segmentNumber":2,"primariness":1,"url":"https://a.example/2.txt"}]},
		{"id":5,"name":"Plain http","syntaxIds":[1],"tagIds":[],"viewUrls":[{"segmentNumber":1,"primariness":1,"url":"http://a.example/hosts"}]}
	]`), &lists); err != nil {
		t.Fatal(err)
	}
	got := readableLists(lists, []rawTag{{2, "ads"}, {36, "huge"}})
	if len(got) != 1 || got[0].URL != "https://a.example/ads.txt" || !got[0].Huge || len(got[0].Tags) != 1 || got[0].Tags[0] != "ads" {
		t.Fatalf("got %+v", got)
	}
}
