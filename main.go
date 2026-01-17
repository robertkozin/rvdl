package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"github.com/robertkozin/rvdl/internal/rerr"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

var (
	primaryDomain = "reddit.localhost"
	shortDomain   = "redd.localhost"
	dataRoot      = "/var/lib/rvdl/data"
	mediaRoot     = "/srv"
	mediaFS       *os.Root
	dataFS        *os.Root
)

func main() {
	ctx := context.Background()
	if err := run(ctx); err != nil {
		debug := rerr.SlogDebugValue(err)
		slog.Error("run", slog.String("error", err.Error()), slog.Attr{"debug", debug})
	}
}

func run(ctx context.Context) (err error) {
	if err = setupDirs(); err != nil {
		return rerr.Wrap(err, "setting up dirs")
	}

	ListenAndServe(ctx, http.HandlerFunc(serveHTTP))

	return nil
}

func setupDirs() (err error) {
	err = os.MkdirAll(mediaRoot, 0755)
	if err != nil {
		return rerr.Wrap(err, "creating mediaItem directory")
	}

	err = os.MkdirAll(dataRoot, 0755)
	if err != nil {
		return rerr.Wrap(err, "creating data directory")
	}

	mediaFS, err = os.OpenRoot(mediaRoot)
	if err != nil {
		return rerr.Wrap(err, "opening mediaItem root", mediaRoot)
	}

	dataFS, err = os.OpenRoot(dataRoot)
	if err != nil {
		return rerr.Wrap(err, "opening data root", dataRoot)
	}

	return nil
}

func serveHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/":
		fmt.Fprintln(w, "Hello, world!")
	case "/favicon.ico":
		http.NotFound(w, r)
	default:
		for _, prefix := range commonSpamPrefix {
			if strings.HasPrefix(r.URL.Path, prefix) {
				w.Header().Set("Cache-Control", "public, max-age=3600")
				http.NotFound(w, r)
				return
			}
		}
		for _, suffix := range commonSpamSuffix {
			if strings.HasSuffix(r.URL.Path, suffix) {
				w.Header().Set("Cache-Control", "public, max-age=3600")
				http.NotFound(w, r)
				return
			}
		}

		if err := handle(w, r); err != nil {
			code := rerr.FirstIntTagOr(err, "status_code", 500)
			http.Error(w, rerr.DebugString(err), code)
		}
	}
}

var (
	commonSpamPrefix = []string{
		"/.vscode", "/ftp", "/sftp", "/.git", "/wp-", "/admin", "/sites",
	}
	commonSpamSuffix = []string{
		".php", ".xml",
	}
)

func convertToRedditLink(host, path, domain, shortDomain string) string {
	if strings.HasPrefix(path, "/https://") {
		return strings.TrimPrefix(path, "/")
	}

	host = strings.Replace(host, domain, "reddit.com", 1)
	host = strings.Replace(host, shortDomain, "redd.it", 1)
	return "https://" + host + path
}

func convertPermalink(permalink, extension string) string {
	return fmt.Sprintf("https://www.reddit.com%s%s", strings.TrimSuffix(permalink, "/"), extension)
}

var StatusCode = rerr.IntTag("status_code")
var Friendly = rerr.StringTag("friendly")

func handle(res http.ResponseWriter, req *http.Request) (err error) {

	// convert to reddit url

	url := convertToRedditLink(req.Host, req.URL.String(), primaryDomain, shortDomain)

	kind, id := match(url)

	// todo
	item := coalesceLookup(kind, id)

	// todo: if err

	res.Header().Set("Content-Type", item.mime)
	// todo: cache headers

	http.ServeFileFS(res, req, mediaFS.FS(), item.filename)
	return nil
}

func slow(url, kind, id string) {
	post, err := fetchPost(kind, id)
	if err != nil {
		return rerr.Wrap(err, "fetching post", kind, id)
	}

	mediaKind, mediaURL := parsePostForMedia(post)
	if mediaKind == "" {
		return rerr.New("no mediaItem found in post", id, kind, url, post)
	}

	mediaMime, mediaExt := mimeForKind(mediaKind) // maybe return above
	filename := id + mediaExt

	permalink := convertPermalink(post.Permalink, mediaExt)

	if url != permalink {
		fmt.Printf("redirecting: %s -> %s\n", url, permalink)
		redirect := strings.Replace(permalink, "reddit.com", primaryDomain, 1)
		http.Redirect(res, req, redirect, http.StatusFound)
		return nil
	}
	// mime type even???

	err = downloadMedia(mediaKind, mediaURL, mediaFS, filename, mediaMime)
	if err != nil {
		return rerr.Wrap(err, "downloading mediaItem", kind, id, mediaKind, mediaURL)
	}
}

func ListenAndServe(ctx context.Context, handler http.Handler) {
	var (
		host, port, addr string
		stop, cancel     context.CancelFunc
		ok               bool
	)

	ctx, stop = signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	if host, ok = os.LookupEnv("HOST"); !ok {
		host = "0.0.0.0"
	}
	if port, ok = os.LookupEnv("PORT"); !ok {
		port = "8080"
	}
	addr = net.JoinHostPort(host, port)

	server := &http.Server{Addr: addr, Handler: handler}

	go func() {
		slog.Info("listening http", "address", server.Addr)
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("listening http", "address", server.Addr, "error", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx := context.Background()
	shutdownCtx, cancel = context.WithTimeout(shutdownCtx, 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutting http server down", "address", server.Addr, "error", err)
	}
	slog.Info("done listening http", "address", server.Addr)
}

func getEnv(key, fallback string) string {
	return cmp.Or(os.Getenv(key), fallback)
}
