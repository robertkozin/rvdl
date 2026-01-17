package main

import "net/url"

func parsePostForMedia(p *RedditPost) string {
	if p.Media.RedditVideo.DashUrl != "" {
		return p.Media.RedditVideo.DashUrl
	} else if len(p.CrossPostParentList) > 0 && p.CrossPostParentList[0].Media.RedditVideo.DashUrl != "" {
		return p.CrossPostParentList[0].Media.RedditVideo.DashUrl
	} else if p.Preview.RedditVideoPreview.DashUrl != "" {
		return p.Preview.RedditVideoPreview.DashUrl
	}

	if len(p.Preview.Images) > 0 && p.Preview.Images[0].Variants.Mp4.Source.URL != "" {
		return p.Preview.Images[0].Variants.Mp4.Source.URL
	}

	return ""
}

func mimeForKind(kind string) (mime string, ext string) {
	switch kind {
	case kindDash:
		return "video/mp4", ".mp4"
	case kindVideo:
		return "video/mp4", ".mp4"
	case kindMP4:
		return "video/mp4", ".mp4"
	case kindGif:
		return "image/gif", ".gif"
	case kindJpeg:
		return "image/jpeg", ".jpeg"
	default:
		return "", ""
	}
}

type RedditListing struct {
	Data struct {
		Children []struct {
			Data RedditPost `json:"data"`
		} `json:"children"`
	} `json:"data"`
}

type RedditPost struct {
	URL       string `json:"url"`
	Permalink string `json:"permalink"`
	Media     struct {
		RedditVideo RedditVideo `json:"reddit_video"`
	} `json:"secure_media"`
	Preview struct {
		RedditVideoPreview RedditVideo `json:"reddit_video_preview"`
		Images             []struct {
			Variants struct {
				Mp4 struct {
					Source struct {
						URL string `json:"url"`
					} `jsonPermalink:"source"`
				} `json:"mp4"`
			} `json:"variants"`
		} `json:"images"`
	} `json:"preview"`
	CrossPostParentList []struct {
		Media struct {
			RedditVideo RedditVideo `json:"reddit_video"`
		} `json:"secure_media"`
	} `json:"crosspost_parent_list"`
}

type RedditVideo struct {
	DashUrl string `json:"dash_url"`
}

func parseBestStreamsFromMpd(mpd *RedditMpd, baseURL string) (videoUrl string, audioUrl string) {
	videoBandwidth, audioBandwidth := 0, 0
	mimeVideo, mimeAudio := "video/mp4", "audio/mp4"

	for _, adapt := range mpd.Period.AdaptationSet {
		for _, repr := range adapt.Representation {
			if (adapt.MimeType == mimeAudio || repr.MimeType == mimeAudio) && repr.Bandwidth > audioBandwidth {
				audioUrl = repr.BaseURL
				audioBandwidth = repr.Bandwidth
			} else if (adapt.MimeType == mimeVideo || repr.MimeType == mimeVideo) && repr.Bandwidth > videoBandwidth {
				videoUrl = repr.BaseURL
				videoBandwidth = repr.Bandwidth
			}
		}
	}

	if videoUrl != "" {
		videoUrl = UrlResolveRelative(baseURL, videoUrl)
	}
	if audioUrl != "" {
		audioUrl = UrlResolveRelative(baseURL, audioUrl)
	}

	return
}

func UrlResolveRelative(base string, ref string) string {
	baseUrl, _ := url.Parse(base)
	refUrl, _ := url.Parse(ref)
	return baseUrl.ResolveReference(refUrl).String()
}

type RedditMpd struct {
	Period struct {
		AdaptationSet []struct {
			MimeType       string `xml:"mimeType,attr"`
			Representation []struct {
				Bandwidth int    `xml:"bandwidth,attr"`
				MimeType  string `xml:"mimeType,attr"`
				BaseURL   string `xml:"BaseURL"`
			} `xml:"Representation"`
		} `xml:"AdaptationSet"`
	} `xml:"Period"`
}
