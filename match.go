package main

import (
	"regexp"
	"strings"
)

const (
	kindVideo = "video"
	kindGif   = "gif"
	kindPost  = "post"
	kindDash  = "dash"
	kindMP4   = "mp4"
	kindJpeg  = "jpeg"
	kindPng   = "png"
)

var kindToExtension = map[string]string{
	kindVideo: ".mp4",
	kindGif:   ".gif",
	kindMP4:   ".mp4",
}

type pattern struct {
	kind    string
	pattern *regexp.Regexp
}

var matches = []pattern{
	mk(kindJpeg, `(?:preview|i).redd.it/{id}.jpeg`),
	mk(kindPng, `(?:preview|i).redd.it/{id}.png`),
	mk(kindDash, `v.redd.it/{id}/DASHPlaylist.mpd`),
	mk(kindVideo, `v.redd.it/{id}`),
	mk(kindVideo, `reddit.com/video/{id}`),
	mk(kindGif, `(?:preview|i).redd.it/{id}.gif`),
	mk(kindPost, `reddit.com/(?:r|u|user)/\w{2,}/comments/{id}`),
	mk(kindPost, `reddit.com/comments/{id}`),
	mk(kindPost, `reddit.com/{id}`),
	mk(kindPost, `redd.it/{id}`),
}

func mk(kind string, patt string) pattern {
	patt = strings.Replace(patt, ".", "\\.", 1)
	patt = strings.Replace(patt, "{id}", "([0-9a-z]+)", 1)
	return pattern{kind, regexp.MustCompile(patt)}
}

func match(url string) (string, string) {
	for _, m := range matches {
		if submatch := m.pattern.FindStringSubmatch(url); submatch != nil {
			return m.kind, submatch[1]
		}
	}
	return "", ""
}
