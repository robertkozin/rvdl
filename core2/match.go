package core2

import "regexp"

const (
	videoID = "video"
	gifID   = "gif"
	postID  = "post"
)

// native video, native gif, post

var matches = []struct {
	idType  string
	pattern *regexp.Regexp
}{
	{videoID, regexp.MustCompile(`v.redd\.it/([0-9a-z]+)`)},
	{gifID, regexp.MustCompile(`(?:preview|i).redd\.it/([0-9a-z]+)\.gif`)},
	{postID, regexp.MustCompile(`reddit\.com/(?:r|u|user)/\S{2,}/comments/([0-9a-z]+)`)},
	{postID, regexp.MustCompile(`reddit\.com/comments/([0-9a-z]+)`)},
	{postID, regexp.MustCompile(`reddit\.com/([0-9a-z]+)`)},
	{postID, regexp.MustCompile(`redd\.it/([0-9a-z]+)`)},
}

func match(url string) (string, string) {
	for _, match := range matches {
		if submatch := match.pattern.FindStringSubmatch(url); submatch != nil {
			return match.idType, submatch[1]
		}
	}
	return "", ""
}
