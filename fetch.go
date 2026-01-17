package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"github.com/robertkozin/rvdl/internal/rerr"
	"io"
	"net/http"
	"net/http/cookiejar"
	"runtime/debug"
	"sync"
	"time"
)

var httpClient *http.Client
var cookieJar *cookiejar.Jar
var userAgent string

func init() {
	cookieJar, _ = cookiejar.New(nil)

	httpClient = &http.Client{
		Transport: http.DefaultTransport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Timeout: 10 * time.Second,
		Jar:     cookieJar,
	}

	shortHash := "unknown"
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				if len(setting.Value) >= 7 {
					shortHash = setting.Value[:7]
				}
				break
			}
		}
	}

	// TODO: more generic user agent
	userAgent = fmt.Sprintf("go:rvdl:%s (by /u/GOOD_AID_RECKER)", shortHash)
}

func fetchMediaWrapper(url string) {
}

func fetchMedia(url, kind, id string) (media *mediaItem, err error) {
	media = &mediaItem{
		t:    time.Now(),
		kind: kind,
		id:   id,
		url:  url,
	}

	switch kind {
	case kindVideo:
		id, err = fetchPostIDFromVideo(id)
		if err != nil {
			return nil, rerr.Wrap(err, "fetching post id for video", url, kind, id)
		}
		kind = kindPost
		fallthrough
	case kindPost:
		var post *RedditPost
		post, err = lookupRedditPost(id)
		if err != nil {
			return nil, rerr.Wrap(err, "fetching post", url, kind, id)
		}
		mediaLink := parsePostForMedia(post)
		fetchMediaWrapper()

	case kindDash:
		media.permalink = "https://v.redd.it/" + id + ".mp4"
		fetchMpdManifest(url)
		parseBestStreamsFromMpd()
		// Do fetching of mpd here????!!!!!
		media.ext = ".mp4"
		media.mime = "video/mp4"
	case kindGif:
		media.permalink = "https://i.redd.it/" + id + ".gif"
		media.ext = ".gif"
		media.mime = "image/gif"
	}

	return nil, nil
}

func lookupRedditPost(postID string) (*RedditPost, error) {
	url := fmt.Sprintf("https://www.reddit.com/by_id/t3_%s.json?raw_json=1&limit=1", postID)
	resp, err := httpGet(url)
	if err != nil {
		return nil, rerr.Wrap(err, "http get post by id", url)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, rerr.New("expecting 200 status code", url, resp.Status, resp.Header)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, rerr.Wrap(err, "reading post body", url, resp.Status, resp.Header)
	}

	var listing RedditListing
	if err := json.Unmarshal(body, &listing); err != nil {
		return nil, rerr.Wrap(err, "unmarshalling into listing", url, resp.Status, resp.Header, body)
	}

	if len(listing.Data.Children) == 0 {
		return nil, rerr.New("expecting a post", url, resp.Status, resp.Header, body)
	}

	return &listing.Data.Children[0].Data, nil
}

func fetchPostIDFromVideo(videoID string) (string, error) {
	url := fmt.Sprintf("https://www.reddit.com/video/%s", videoID)
	resp, err := httpGet(url)
	if err != nil {
		return "", rerr.Wrap(err, "fetching reddit video redirect", url)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 300 && resp.StatusCode > 399 {
		return "", rerr.New("expecting 3xx status code", url, resp.StatusCode)
	}

	redirect := resp.Header.Get("Location")

	kind, id := match(redirect)
	if kind != kindPost {
		return "", rerr.New("expecting redirect to reddit post", kind, id, redirect)
	}

	return id, nil
}

func fetchMpdManifest(url string) (*RedditMpd, error) {
	resp, err := httpGet(url)
	if err != nil {
		return nil, rerr.Wrap(err, "http get mpd url", url)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, rerr.New("expecting 200 status code", url, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, rerr.Wrap(err, "reading mpd body")
	}

	var mpd RedditMpd
	if err := xml.Unmarshal(body, &mpd); err != nil {
		return nil, rerr.Wrap(err, "unmarshalling mpd body", string(body))
	}

	return &mpd, nil
}

func httpGet(url string) (*http.Response, error) {
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	return httpDo(req)
}

func httpDo(req *http.Request) (*http.Response, error) {
	req.Header.Set("User-Agent", userAgent)
	return httpClient.Do(req)
}

type postCache struct {
	posts map[string]*RedditPost
	mu    sync.Mutex
}

// https://www.reddit.com/comments/1l06emt.json
// https://www.reddit.com/by_id/t3_1l06emt.json
