package dnsserver

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// Upstream — DNS so'rovini yuqori serverga uzatadi.
type Upstream interface {
	Exchange(ctx context.Context, q []byte) ([]byte, error)
}

type Provider struct {
	Name string
	URL  string
	Host string
	IPs  []string
}

// Providers — faqat oilaviy (kattalar kontenti va zararli saytlarni bloklaydigan) DoH serverlar.
// IP manzillar qat'iy belgilangan: bootstrapping uchun tizim DNS kerak emas.
var Providers = map[string]Provider{
	"cloudflare-family":    {Name: "Cloudflare Family", URL: "https://family.cloudflare-dns.com/dns-query", Host: "family.cloudflare-dns.com", IPs: []string{"1.1.1.3", "1.0.0.3"}},
	"adguard-family":       {Name: "AdGuard Family", URL: "https://family.adguard-dns.com/dns-query", Host: "family.adguard-dns.com", IPs: []string{"94.140.14.15", "94.140.15.16"}},
	"cleanbrowsing-family": {Name: "CleanBrowsing Family", URL: "https://doh.cleanbrowsing.org/doh/family-filter/", Host: "doh.cleanbrowsing.org", IPs: []string{"185.228.168.168", "185.228.169.168"}},
}

var providerOrder = []string{"cloudflare-family", "adguard-family", "cleanbrowsing-family"}

type dohEndpoint struct {
	p         Provider
	client    *http.Client
	failUntil atomic.Int64
	next      atomic.Uint32
}

// DoH — bir nechta oilaviy provayder bilan, avtomatik zaxiraga o'tish.
type DoH struct {
	mu  sync.RWMutex
	eps []*dohEndpoint
}

func newEndpoint(p Provider) *dohEndpoint {
	ep := &dohEndpoint{p: p}
	dialer := &net.Dialer{Timeout: 4 * time.Second, KeepAlive: 30 * time.Second}
	tr := &http.Transport{
		Proxy: nil, // proksi orqali o'tmaydi
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			// Har doim belgilangan IPga ulanamiz (tizim DNSiga bog'liq emas).
			i := int(ep.next.Add(1))
			var lastErr error
			for k := 0; k < len(p.IPs); k++ {
				ip := p.IPs[(i+k)%len(p.IPs)]
				c, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(ip, "443"))
				if err == nil {
					return c, nil
				}
				lastErr = err
			}
			return nil, lastErr
		},
		TLSClientConfig:     &tls.Config{ServerName: p.Host, MinVersion: tls.VersionTLS12},
		ForceAttemptHTTP2:   true,
		MaxIdleConns:        8,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 5 * time.Second,
	}
	ep.client = &http.Client{Transport: tr, Timeout: 5 * time.Second}
	return ep
}

// NewDoH — tanlangan provayder birinchi, qolganlari zaxira.
func NewDoH(primary string) *DoH {
	d := &DoH{}
	d.SetPrimary(primary)
	return d
}

func (d *DoH) SetPrimary(primary string) {
	if _, ok := Providers[primary]; !ok {
		primary = providerOrder[0]
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.eps) > 0 && d.eps[0].p.Name == Providers[primary].Name {
		return
	}
	eps := []*dohEndpoint{newEndpoint(Providers[primary])}
	for _, n := range providerOrder {
		if n != primary {
			eps = append(eps, newEndpoint(Providers[n]))
		}
	}
	d.eps = eps
}

func (d *DoH) Exchange(ctx context.Context, q []byte) ([]byte, error) {
	d.mu.RLock()
	eps := d.eps
	d.mu.RUnlock()
	now := time.Now().UnixNano()
	var errs []error
	for pass := 0; pass < 2; pass++ {
		for _, ep := range eps {
			if pass == 0 && ep.failUntil.Load() > now {
				continue // yaqinda ishlamagan — keyinroq
			}
			r, err := ep.exchange(ctx, q)
			if err == nil {
				ep.failUntil.Store(0)
				return r, nil
			}
			ep.failUntil.Store(time.Now().Add(30 * time.Second).UnixNano())
			errs = append(errs, fmt.Errorf("%s: %w", ep.p.Name, err))
			if ctx.Err() != nil {
				return nil, errors.Join(errs...)
			}
		}
		if len(errs) > 0 {
			break
		}
	}
	if len(errs) == 0 {
		errs = append(errs, errors.New("provayder yo'q"))
	}
	return nil, errors.Join(errs...)
}

func (ep *dohEndpoint) exchange(ctx context.Context, q []byte) ([]byte, error) {
	if len(q) < 12 {
		return nil, errors.New("qisqa so'rov")
	}
	body := append([]byte(nil), q...)
	id0, id1 := body[0], body[1]
	body[0], body[1] = 0, 0 // RFC 8484: ID=0
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep.p.URL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/dns-message")
	req.Header.Set("Accept", "application/dns-message")
	resp, err := ep.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	out, err := io.ReadAll(io.LimitReader(resp.Body, 65536))
	if err != nil {
		return nil, err
	}
	if len(out) < 12 {
		return nil, errors.New("qisqa javob")
	}
	out[0], out[1] = id0, id1
	return out, nil
}
