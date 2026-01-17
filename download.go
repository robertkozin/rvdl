package main

import (
	"bytes"
	"fmt"
	"github.com/robertkozin/rvdl/internal/rerr"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

func downloadMedia(kind, url string, root *os.Root, filename string, mime string) error {
	switch kind {
	case kindDash, kindVideo:
		return downloadMpdFromURL(url, root, filename)
	case kindMP4:

	case kindGif:
		// idk
	}

	return nil
}

func downloadFile(url string, root *os.Root, filename string, mime string) error {
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("Accept", mime)

	resp, err := httpDo(req)
	if err != nil {
		return rerr.Wrap(err, "requesting file to download", url)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return rerr.New("expecting 200 status code", url, resp.Status, resp.Header)
	}

	file, err := root.OpenFile(filename, os.O_TRUNC|os.O_WRONLY|os.O_CREATE, os.ModePerm)
	if err != nil {
		return rerr.Wrap(err, "opening file for download", url)
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	if err != nil {
		return rerr.Wrap(err, "copying file to download", url)
	}

	return nil
}

//func downloadDashFromID(id string, root *os.Root) error {
//	url := fmt.Sprintf("https://v.redd.it/%s/DASHPlaylist.mpd", id, id)
//	downloadMpdFromURL(id, url, root)
//	return nil
//}

func downloadMpdFromURL(url string, root *os.Root, filename string) error {
	manifest, err := fetchMpdManifest(url)
	if err != nil {
		return rerr.Wrap(err, "fetching mpd manifest")
	}

	videourl, audiourl := parseBestStreamsFromMpd(manifest, url)

	args := []string{
		"-i", videourl,
		"-codec", "copy",
		"-f", "mp4",
		filepath.Join(root.Name(), filename),
	}
	if audiourl != "" {
		args = append([]string{"-i", audiourl}, args...)
	}

	err = Ffmpeg(args...)
	if err != nil {
		return rerr.Wrap(err, "downloading mpd with ffmpeg")
	}

	return nil
}

func downloadGifFromID(id string) error {
	url := fmt.Sprintf("https://i.redd.it/%s.gif", id)
	return downloadGifFromURL(url)
}

func downloadGifFromURL(url string) error {
	// downloadMedia mediaItem
	return nil
}

func downloadVideo() {}

func downloadGif() {}

func Ffmpeg(arg ...string) error {
	arg = append(
		arg,
		"-hide_banner",
		"-user_agent", userAgent,
		"-loglevel", "error",
		"-movflags", "faststart",
		"-y",
	)
	cmd := exec.Command("ffmpeg", arg...)

	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf

	err := cmd.Run()
	if err != nil {
		return rerr.Wrap(err, "running ffmpeg", cmd.String(), buf.String())
	}

	return nil
}
