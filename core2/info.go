package core2

import (
	"errors"
	"net/http"
	"strings"
)

type VideoInfo struct {
	VideoId string `json:"id"`

	Permalink string `json:"permalink"`

	VideoType string `json:"video_type"`
	VideoUrl  string `json:"video_url"`
	AudioUrl  string `json:"audio_url"`
}

func FromPost(id string) (*VideoInfo, error) {
	info := &VideoInfo{
		VideoId:   id,
		VideoType: VideoTypeNone,
	}

	p, err := GetPostFromId(id)
	if err != nil {
		return info, nil
	}

	info.Permalink = "https://www." + Domain + strings.TrimSuffix(p.Permalink, "/") + ".mp4"

	if p.Media.RedditVideo.DashUrl != "" {
		info.VideoType = VideoTypeDash
		info.VideoUrl, info.AudioUrl = VideoAudioFromMpd(p.Media.RedditVideo.DashUrl)
	} else if len(p.CrossPostParentList) > 0 && p.CrossPostParentList[0].Media.RedditVideo.DashUrl != "" {
		info.VideoType = VideoTypeDash
		info.VideoUrl, info.AudioUrl = VideoAudioFromMpd(p.CrossPostParentList[0].Media.RedditVideo.DashUrl)
	} else if p.Preview.RedditVideoPreview.DashUrl != "" {
		info.VideoType = VideoTypeDash
		info.VideoUrl, info.AudioUrl = VideoAudioFromMpd(p.Preview.RedditVideoPreview.DashUrl)
	} else if len(p.Preview.Images) > 0 && p.Preview.Images[0].Variants.Mp4.Source.URL != "" {
		info.VideoType = VideoTypeMp4
		info.VideoUrl = p.Preview.Images[0].Variants.Mp4.Source.URL
	} //else if id = FindId(p.URL); id.IdType != VideoIdRedditPost && id.IdType != VideoIdNone  {
	//	return InfoFromId(id)
	//}

	if info.VideoType == VideoTypeDash && info.VideoUrl == "" {
		info.VideoType = VideoIdNone
	}

	return info, nil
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

func GetPostFromId(id string) (*RedditPost, error) {
	data := reddit.V{"id": "t3_" + id.Id}
	var res RedditListing

	err := redditClient.Get("/api/info", data, &res)
	if err != nil {
		return nil, err
	}

	if len(res.Data.Children) <= 0 {
		return nil, errors.New("post not found")
	}

	return &(res.Data.Children[0].Data), nil
}

func FromVideo(id *VideoId) (*VideoInfo, error) {
	info := &VideoInfo{
		VideoId:   id,
		VideoType: VideoTypeNone,
	}

	videoUrl, audioUrl := VideoAudioFromMpd("https://v.redd.it/" + id.Id + "/DASHPlaylist.mpd")
	if videoUrl == "" {
		return info, nil
	}

	info.Permalink = "https://v." + ShortDomain + "/" + id.Id + ".mp4"
	info.VideoType = VideoTypeDash
	info.VideoUrl = videoUrl
	info.AudioUrl = audioUrl

	return info, nil
}

func FromGif(id *VideoId) (*VideoInfo, error) {
	info := &VideoInfo{
		VideoId:   id,
		VideoType: VideoTypeNone,
	}

	videoUrl := "https://i.redd.it/" + id.Id + ".gif"

	if res, err := http.Head(videoUrl); err != nil || res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "image/gif" {
		return info, nil
	}

	info.VideoId = id
	info.Permalink = "https://i." + ShortDomain + "/" + id.Id + ".mp4"
	info.VideoType = VideoTypeGif
	info.VideoUrl = videoUrl

	return info, nil
}
