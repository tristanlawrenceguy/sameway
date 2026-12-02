package media

import (
	"context"
	"errors"
	"fmt"
	"log"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/relate"
)

// A file at a web address is kept like one added from this computer: the
// original, untouched, so music bought as a download or a recording
// someone published is in Sameway from its link. The address is asked
// for once the person shares it (server/share.go) or says yes to the
// assistant (chat/keep_link.go), with the client that never reaches this
// computer or its network; the file then arrives in the background,
// however large, and the log says if it could not.

// ErrIsPage is a link that answers with a web page, not a file.
var ErrIsPage = errors.New("that address is a web page, not a file")

// linkWait is how long a file may take to arrive.
const linkWait = 2 * time.Hour

// KeepLink asks for the file at link and answers its name as soon as the
// site has said what it is; the file is kept as it arrives, after.
func (s *Service) KeepLink(who records.Who, client *http.Client, link string) (name string, err error) {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		return "", errors.New("a web address starts with http:// or https://")
	}
	ctx, cancel := context.WithTimeout(context.Background(), linkWait)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Sameway; keeping a file someone asked for)")
	whole := *client
	whole.Timeout = 0 // the page reader gives up after seconds; a file takes what it takes
	res, err := whole.Do(req)
	if err != nil {
		cancel()
		return "", fmt.Errorf("%s could not be reached", u.Host)
	}
	kind, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	switch {
	case res.StatusCode != http.StatusOK:
		err = fmt.Errorf("%s answered %s", u.Host, strings.ToLower(http.StatusText(res.StatusCode)))
	case kind == "text/html" || kind == "application/xhtml+xml":
		err = ErrIsPage
	case res.ContentLength > MaxFile:
		err = errors.New("the file must be smaller than 4 GB")
	}
	if err != nil {
		res.Body.Close()
		cancel()
		return "", err
	}
	name = linkName(res, u, kind)
	go func() {
		defer cancel()
		defer res.Body.Close()
		rec, kept, err := s.KeepFile(who, res.Body, name, "", "From "+u.String())
		if err != nil {
			records.Record(s.app.Store, "system", records.Change{Action: "failed", Detail: "keeping " + name + " from " + u.Host + ": " + err.Error()})
			log.Printf("files: %s: %v", u, err)
		} else {
			s.ReadKept(rec.ID, name, kept, true)
			log.Printf("files: kept %s from %s at %s", name, u.Host, relate.Page(records.FileType, rec.ID))
		}
		s.Changed()
	}()
	return name, nil
}

// linkName is what to call a file from a link: the name the site gives
// it, else the last part of its address, with an ending from its type
// when it has none.
func linkName(res *http.Response, u *url.URL, kind string) string {
	name := ""
	if _, params, err := mime.ParseMediaType(res.Header.Get("Content-Disposition")); err == nil {
		name = params["filename"]
	}
	if name == "" {
		name, _ = url.PathUnescape(path.Base(u.Path))
	}
	name = path.Base(strings.ReplaceAll(name, `\`, "/"))
	if name == "" || name == "." || name == "/" {
		name = u.Host
	}
	if path.Ext(name) == "" {
		if exts, _ := mime.ExtensionsByType(kind); len(exts) > 0 {
			name += exts[0]
		}
	}
	return name
}
