package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/FanSoftLab/mdman/locales"
)

const (
	maxPicture = 20 << 20
	// Pictures are kept as pixels up to remotePixels bytes, and as the files they
	// came in up to remoteFiles, not to be fetched again.
	remotePixels  = 128 << 20
	remoteFiles   = 64 << 20
	remoteAtOnce  = 6
	remoteTimeout = 20 * time.Second
)

var errPrivate = &said{locales.ErrPrivate}

// remoteImages loads pictures from the web and keeps them, for all documents.
type remoteImages struct {
	client *http.Client
	slots  chan struct{}

	mu    sync.Mutex
	kept  map[string]*remoteImage
	clock int // goes up with each use
}

// remoteImage is a picture kept. It has no src once its pixels are let go.
type remoteImage struct {
	data []byte
	src  ui.ImageSource
	size int // of the pixels, in bytes
	used int // the clock at its last use
}

func newRemoteImages(allow func(netip.Addr) bool) *remoteImages {
	// A document must not reach the services of this computer and its network.
	dialer := &net.Dialer{Timeout: 10 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		at, err := netip.ParseAddrPort(address)
		if err != nil {
			return err
		}
		if !allow(at.Addr().Unmap()) {
			return errPrivate
		}

		return nil
	}}

	return &remoteImages{
		client: &http.Client{
			Timeout:   remoteTimeout,
			Transport: &http.Transport{DialContext: dialer.DialContext, ForceAttemptHTTP2: true, IdleConnTimeout: 30 * time.Second},
		},
		slots: make(chan struct{}, remoteAtOnce),
		kept:  map[string]*remoteImage{},
	}
}

func isPublic(ip netip.Addr) bool {
	return ip.IsGlobalUnicast() && !ip.IsPrivate()
}

func isRemote(address string) bool {
	u, err := url.Parse(address)

	return err == nil && (strings.EqualFold(u.Scheme, "https") || strings.EqualFold(u.Scheme, "http"))
}

// load returns the picture at address. It is safe on any goroutine.
func (r *remoteImages) load(address string) (ui.ImageSource, error) {
	r.slots <- struct{}{}
	defer func() { <-r.slots }()

	src, data := r.recall(address)
	if src != nil {
		return src, nil
	}
	if data == nil {
		var err error
		if data, err = r.fetch(address); err != nil {
			return nil, err
		}
	}
	src, err := ui.DecodeImage(data)
	if err != nil {
		return nil, err
	}
	w, h := sourceSize(src)
	if w <= 0 || h <= 0 {
		return nil, errNotPicture
	}
	size := len(data)
	if _, ok := src.(*ui.Bitmap); ok {
		size = int(w) * int(h) * 4
	}
	r.keep(address, &remoteImage{data: data, src: src, size: size})

	return src, nil
}

// recall returns what is kept of a picture: itself, or its file.
func (r *remoteImages) recall(address string) (ui.ImageSource, []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.kept[address]
	if p == nil {
		return nil, nil
	}
	r.clock++
	p.used = r.clock

	return p.src, p.data
}

// keep adds a picture, and lets those go that were not used the longest.
func (r *remoteImages) keep(address string, p *remoteImage) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clock++
	p.used = r.clock
	r.kept[address] = p

	pixels, files := 0, 0
	for _, k := range r.kept {
		files += len(k.data)
		if k.src != nil {
			pixels += k.size
		}
	}
	oldest := func(of func(*remoteImage) bool) (at string) {
		for a, k := range r.kept {
			if k != p && of(k) && (at == "" || k.used < r.kept[at].used) {
				at = a
			}
		}

		return at
	}
	for pixels > remotePixels {
		at := oldest(func(k *remoteImage) bool { return k.src != nil })
		if at == "" {
			break // the new one alone: it shows
		}
		pixels -= r.kept[at].size
		r.kept[at].src = nil
	}
	for files > remoteFiles {
		at := oldest(func(*remoteImage) bool { return true })
		if at == "" {
			break
		}
		files -= len(r.kept[at].data)
		delete(r.kept, at)
	}
}

func (r *remoteImages) fetch(address string) ([]byte, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; mdman)")
	req.Header.Set("Accept", "image/svg+xml,image/png,image/jpeg,image/gif;q=0.9,*/*;q=0.1")
	res, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", address, res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxPicture+1))
	if err == nil && len(data) > maxPicture {
		err = &said{func() string { return locales.ErrTooBig(maxPicture >> 20) }}
	}

	return data, err
}
