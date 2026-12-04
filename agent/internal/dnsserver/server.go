// Package dnsserver — mahalliy DNS filtr: 127.0.0.1:53 da tinglaydi, oilaviy DoH orqali uzatadi.
package dnsserver

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"qalqon/internal/netx"

	"qalqon/internal/filter"
)

type Server struct {
	matcher atomic.Pointer[filter.Matcher]
	up      Upstream
	cache   *cache
	// OnBlock — bloklangan domen haqida xabar (bloklamaydi, faqat jurnal).
	OnBlock func(domain, category string)
	Logf    func(format string, args ...any)

	mu         sync.Mutex
	udp        []net.PacketConn
	tcp        []net.Listener
	tcpSem     chan struct{}
	udpSem     chan struct{}
	closing    atomic.Bool
	served     atomic.Uint64
	lastErrLog atomic.Int64
}

func New(m *filter.Matcher, up Upstream) *Server {
	s := &Server{up: up, cache: newCache(10000), tcpSem: make(chan struct{}, 64), udpSem: make(chan struct{}, 512), Logf: log.Printf}
	s.matcher.Store(m)
	return s
}

// SetMatcher — qoidalar o'zgarganda (kesh tozalanadi).
func (s *Server) SetMatcher(m *filter.Matcher) {
	s.matcher.Store(m)
	s.cache.clear()
}

func (s *Server) Served() uint64 { return s.served.Load() }

// ListenAndServe — berilgan manzillarda UDP+TCP. Hech bo'lmasa bittasi ishlasa xato qaytarmaydi.
func (s *Server) Listen(addrs []string) error {
	var errs []error
	ok := 0
	for _, a := range addrs {
		pc, err := netx.ListenConfig.ListenPacket(context.Background(), "udp", a)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		ln, err := netx.ListenConfig.Listen(context.Background(), "tcp", a)
		if err != nil {
			pc.Close()
			errs = append(errs, err)
			continue
		}
		s.mu.Lock()
		s.udp = append(s.udp, pc)
		s.tcp = append(s.tcp, ln)
		s.mu.Unlock()
		go s.serveUDP(pc)
		go s.serveTCP(ln)
		ok++
	}
	if ok == 0 {
		return errors.Join(errs...)
	}
	for _, e := range errs {
		s.Logf("dns: %v", e)
	}
	return nil
}

func (s *Server) Close() {
	s.closing.Store(true)
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.udp {
		p.Close()
	}
	for _, l := range s.tcp {
		l.Close()
	}
	s.udp, s.tcp = nil, nil
}

func (s *Server) serveUDP(pc net.PacketConn) {
	buf := make([]byte, 4096)
	for {
		n, addr, err := pc.ReadFrom(buf)
		if err != nil {
			if s.closing.Load() {
				return
			}
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			// Windows: ICMP port unreachable natijasida WSAECONNRESET — e'tiborsiz
			if strings.Contains(err.Error(), "forcibly closed") || strings.Contains(err.Error(), "connection reset") {
				continue
			}
			s.Logf("dns udp: %v", err)
			time.Sleep(50 * time.Millisecond)
			continue
		}
		// Faqat lokal manzillardan (loopback) qabul qilamiz.
		if ua, ok := addr.(*net.UDPAddr); ok && !ua.IP.IsLoopback() {
			continue
		}
		q := append([]byte(nil), buf[:n]...)
		select {
		case s.udpSem <- struct{}{}:
		default:
			continue // juda ko'p parallel so'rov — tashlab yuboramiz (mijoz qayta so'raydi)
		}
		go func() {
			defer func() { <-s.udpSem }()
			resp := s.Handle(q)
			if resp == nil {
				return
			}
			resp = truncateUDP(q, resp)
			_, _ = pc.WriteTo(resp, addr)
		}()
	}
}

func (s *Server) serveTCP(ln net.Listener) {
	for {
		c, err := ln.Accept()
		if err != nil {
			if s.closing.Load() {
				return
			}
			time.Sleep(50 * time.Millisecond)
			continue
		}
		if ta, ok := c.RemoteAddr().(*net.TCPAddr); ok && !ta.IP.IsLoopback() {
			c.Close()
			continue
		}
		select {
		case s.tcpSem <- struct{}{}:
		default:
			c.Close()
			continue
		}
		go func() {
			defer func() { <-s.tcpSem; c.Close() }()
			for i := 0; i < 32; i++ {
				_ = c.SetDeadline(time.Now().Add(10 * time.Second))
				var l [2]byte
				if _, err := io.ReadFull(c, l[:]); err != nil {
					return
				}
				n := binary.BigEndian.Uint16(l[:])
				if n < 12 {
					return
				}
				q := make([]byte, n)
				if _, err := io.ReadFull(c, q); err != nil {
					return
				}
				resp := s.Handle(q)
				if resp == nil {
					return
				}
				out := make([]byte, 2+len(resp))
				binary.BigEndian.PutUint16(out, uint16(len(resp)))
				copy(out[2:], resp)
				if _, err := c.Write(out); err != nil {
					return
				}
			}
		}()
	}
}

const blockTTL = 10

// Handle — bitta DNS so'rovini qayta ishlaydi (wire format).
func (s *Server) Handle(q []byte) []byte {
	s.served.Add(1)
	var p dnsmessage.Parser
	h, err := p.Start(q)
	if err != nil || h.Response {
		return nil
	}
	qs, err := p.AllQuestions()
	if err != nil || len(qs) != 1 {
		return reply(h, qs, dnsmessage.RCodeFormatError, nil)
	}
	if h.OpCode != 0 {
		return reply(h, qs, dnsmessage.RCodeNotImplemented, nil)
	}
	question := qs[0]
	name := strings.ToLower(strings.TrimSuffix(question.Name.String(), "."))

	if r := s.local(h, question, name); r != nil {
		return r
	}
	m := s.matcher.Load()
	d := m.Decide(name)
	switch d.Action {
	case filter.NXDomain:
		return reply(h, qs, dnsmessage.RCodeNameError, nil)
	case filter.Block:
		s.notify(name, d.Category)
		return blockReply(h, question)
	case filter.Rewrite:
		return s.rewrite(h, question, d.Target)
	}

	key := cacheKey(question)
	if r := s.cache.get(key); r != nil {
		r[0], r[1] = q[0], q[1]
		return r
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	resp, err := s.up.Exchange(ctx, q)
	if err != nil {
		if t := s.lastErrLog.Load(); time.Now().Unix()-t >= 30 { // log to'lib ketmasligi uchun
			s.lastErrLog.Store(time.Now().Unix())
			s.Logf("dns upstream %s: %v", name, err)
		}
		return reply(h, qs, dnsmessage.RCodeServerFailure, nil)
	}
	// Javobdagi CNAME zanjiri bloklangan domenga olib borsa — bloklaymiz.
	ttl, cnames, ok := inspect(resp)
	if !ok {
		return reply(h, qs, dnsmessage.RCodeServerFailure, nil)
	}
	for _, cn := range cnames {
		if cd := m.Decide(cn); cd.Action == filter.Block {
			s.notify(name, cd.Category)
			return blockReply(h, question)
		}
	}
	s.cache.put(key, resp, ttl)
	return resp
}

func (s *Server) notify(name, cat string) {
	if s.OnBlock != nil {
		s.OnBlock(name, cat)
	}
}

// local — tashqariga chiqarilmaydigan so'rovlar.
func (s *Server) local(h dnsmessage.Header, q dnsmessage.Question, name string) []byte {
	qs := []dnsmessage.Question{q}
	if name == "localhost" || strings.HasSuffix(name, ".localhost") {
		switch q.Type {
		case dnsmessage.TypeA:
			return reply(h, qs, dnsmessage.RCodeSuccess, []dnsmessage.Resource{aRes(q.Name, [4]byte{127, 0, 0, 1}, 300)})
		case dnsmessage.TypeAAAA:
			return reply(h, qs, dnsmessage.RCodeSuccess, []dnsmessage.Resource{aaaaRes(q.Name, [16]byte{15: 1}, 300)})
		}
		return reply(h, qs, dnsmessage.RCodeSuccess, nil)
	}
	if !strings.Contains(name, ".") || strings.HasSuffix(name, ".local") || strings.HasSuffix(name, ".lan") ||
		strings.HasSuffix(name, ".home.arpa") || strings.HasSuffix(name, ".internal") || isPrivateReverse(name) {
		return reply(h, qs, dnsmessage.RCodeNameError, nil)
	}
	return nil
}

func isPrivateReverse(n string) bool {
	if !strings.HasSuffix(n, ".in-addr.arpa") {
		return strings.HasSuffix(n, ".ip6.arpa") && (strings.HasSuffix(n, ".d.f.ip6.arpa") || strings.HasSuffix(n, ".c.f.ip6.arpa") || strings.HasSuffix(n, "8.e.f.ip6.arpa") || strings.HasSuffix(n, "1.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.ip6.arpa"))
	}
	p := strings.Split(strings.TrimSuffix(n, ".in-addr.arpa"), ".")
	if len(p) == 0 {
		return true
	}
	first := p[len(p)-1]
	second := ""
	if len(p) >= 2 {
		second = p[len(p)-2]
	}
	switch first {
	case "10", "127", "0":
		return true
	case "192":
		return second == "168"
	case "169":
		return second == "254"
	case "172":
		switch second {
		case "16", "17", "18", "19", "20", "21", "22", "23", "24", "25", "26", "27", "28", "29", "30", "31":
			return true
		}
	}
	return false
}

func (s *Server) rewrite(h dnsmessage.Header, q dnsmessage.Question, target string) []byte {
	qs := []dnsmessage.Question{q}
	if q.Type != dnsmessage.TypeA {
		// AAAA, HTTPS va boshqalar — bo'sh javob (brauzer IPv4 SafeSearch manziliga boradi)
		return reply(h, qs, dnsmessage.RCodeSuccess, nil)
	}
	tn, err := dnsmessage.NewName(target + ".")
	if err != nil {
		return reply(h, qs, dnsmessage.RCodeServerFailure, nil)
	}
	tq := dnsmessage.Question{Name: tn, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET}
	key := cacheKey(tq)
	resp := s.cache.get(key)
	if resp == nil {
		b := dnsmessage.NewBuilder(nil, dnsmessage.Header{ID: 0, RecursionDesired: true})
		_ = b.StartQuestions()
		_ = b.Question(tq)
		raw, _ := b.Finish()
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		resp, err = s.up.Exchange(ctx, raw)
		if err != nil {
			return reply(h, qs, dnsmessage.RCodeServerFailure, nil)
		}
		ttl, _, ok := inspect(resp)
		if !ok {
			return reply(h, qs, dnsmessage.RCodeServerFailure, nil)
		}
		s.cache.put(key, resp, ttl)
	}
	var p dnsmessage.Parser
	if _, err := p.Start(resp); err != nil {
		return reply(h, qs, dnsmessage.RCodeServerFailure, nil)
	}
	_ = p.SkipAllQuestions()
	answers := []dnsmessage.Resource{{
		Header: dnsmessage.ResourceHeader{Name: q.Name, Type: dnsmessage.TypeCNAME, Class: dnsmessage.ClassINET, TTL: 300},
		Body:   &dnsmessage.CNAMEResource{CNAME: tn},
	}}
	for {
		rh, err := p.AnswerHeader()
		if err != nil {
			break
		}
		if rh.Type != dnsmessage.TypeA {
			_ = p.SkipAnswer()
			continue
		}
		a, err := p.AResource()
		if err != nil {
			break
		}
		answers = append(answers, aRes(tn, a.A, min(rh.TTL, 300)))
	}
	if len(answers) == 1 {
		return reply(h, qs, dnsmessage.RCodeServerFailure, nil)
	}
	return reply(h, qs, dnsmessage.RCodeSuccess, answers)
}

func blockReply(h dnsmessage.Header, q dnsmessage.Question) []byte {
	qs := []dnsmessage.Question{q}
	switch q.Type {
	case dnsmessage.TypeA:
		return reply(h, qs, dnsmessage.RCodeSuccess, []dnsmessage.Resource{aRes(q.Name, [4]byte{}, blockTTL)})
	case dnsmessage.TypeAAAA:
		return reply(h, qs, dnsmessage.RCodeSuccess, []dnsmessage.Resource{aaaaRes(q.Name, [16]byte{}, blockTTL)})
	}
	return reply(h, qs, dnsmessage.RCodeSuccess, nil)
}

func aRes(n dnsmessage.Name, ip [4]byte, ttl uint32) dnsmessage.Resource {
	return dnsmessage.Resource{Header: dnsmessage.ResourceHeader{Name: n, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET, TTL: ttl}, Body: &dnsmessage.AResource{A: ip}}
}

func aaaaRes(n dnsmessage.Name, ip [16]byte, ttl uint32) dnsmessage.Resource {
	return dnsmessage.Resource{Header: dnsmessage.ResourceHeader{Name: n, Type: dnsmessage.TypeAAAA, Class: dnsmessage.ClassINET, TTL: ttl}, Body: &dnsmessage.AAAAResource{AAAA: ip}}
}

func reply(h dnsmessage.Header, qs []dnsmessage.Question, rc dnsmessage.RCode, answers []dnsmessage.Resource) []byte {
	rh := dnsmessage.Header{ID: h.ID, Response: true, OpCode: h.OpCode, RecursionDesired: h.RecursionDesired, RecursionAvailable: true, RCode: rc}
	b := dnsmessage.NewBuilder(make([]byte, 0, 512), rh)
	b.EnableCompression()
	_ = b.StartQuestions()
	for _, q := range qs {
		_ = b.Question(q)
	}
	_ = b.StartAnswers()
	for _, a := range answers {
		switch body := a.Body.(type) {
		case *dnsmessage.AResource:
			_ = b.AResource(a.Header, *body)
		case *dnsmessage.AAAAResource:
			_ = b.AAAAResource(a.Header, *body)
		case *dnsmessage.CNAMEResource:
			_ = b.CNAMEResource(a.Header, *body)
		}
	}
	out, err := b.Finish()
	if err != nil {
		return nil
	}
	return out
}

// inspect — javobdan minimal TTL va CNAME nishonlarini oladi.
func inspect(resp []byte) (ttl uint32, cnames []string, ok bool) {
	var p dnsmessage.Parser
	h, err := p.Start(resp)
	if err != nil || !h.Response {
		return 0, nil, false
	}
	if err := p.SkipAllQuestions(); err != nil {
		return 0, nil, false
	}
	ttl = 300
	if h.RCode != dnsmessage.RCodeSuccess {
		ttl = 30
	}
	n := 0
	for {
		rh, err := p.AnswerHeader()
		if err != nil {
			break
		}
		n++
		if rh.TTL < ttl {
			ttl = rh.TTL
		}
		if rh.Type == dnsmessage.TypeCNAME {
			c, err := p.CNAMEResource()
			if err != nil {
				break
			}
			cnames = append(cnames, strings.ToLower(strings.TrimSuffix(c.CNAME.String(), ".")))
			continue
		}
		if err := p.SkipAnswer(); err != nil {
			break
		}
	}
	if n == 0 && h.RCode == dnsmessage.RCodeSuccess {
		ttl = 60
	}
	return max(ttl, 5), cnames, true
}

func cacheKey(q dnsmessage.Question) string {
	return strings.ToLower(q.Name.String()) + "|" + q.Type.String() + "|" + q.Class.String()
}

// truncateUDP — mijoz qabul qila oladigan hajmdan katta bo'lsa TC bayrog'i bilan qisqartiradi.
func truncateUDP(q, resp []byte) []byte {
	limit := 512
	var p dnsmessage.Parser
	if _, err := p.Start(q); err == nil {
		_ = p.SkipAllQuestions()
		_ = p.SkipAllAnswers()
		_ = p.SkipAllAuthorities()
		for {
			rh, err := p.AdditionalHeader()
			if err != nil {
				break
			}
			if rh.Type == dnsmessage.TypeOPT {
				limit = max(int(rh.Class), 512)
				break
			}
			_ = p.SkipAdditional()
		}
	}
	if limit > 4096 {
		limit = 4096
	}
	if len(resp) <= limit {
		return resp
	}
	var rp dnsmessage.Parser
	h, err := rp.Start(resp)
	if err != nil {
		return nil
	}
	qs, _ := rp.AllQuestions()
	h.Truncated = true
	b := dnsmessage.NewBuilder(nil, h)
	_ = b.StartQuestions()
	for _, x := range qs {
		_ = b.Question(x)
	}
	out, _ := b.Finish()
	return out
}

type cacheEntry struct {
	resp []byte
	exp  time.Time
}

type cache struct {
	mu  sync.Mutex
	max int
	m   map[string]cacheEntry
}

func newCache(n int) *cache { return &cache{max: n, m: map[string]cacheEntry{}} }

func (c *cache) get(k string) []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[k]
	if !ok {
		return nil
	}
	if time.Now().After(e.exp) {
		delete(c.m, k)
		return nil
	}
	return append([]byte(nil), e.resp...)
}

func (c *cache) put(k string, resp []byte, ttl uint32) {
	if ttl > 300 {
		ttl = 300
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.m) >= c.max {
		c.m = map[string]cacheEntry{}
	}
	c.m[k] = cacheEntry{resp: append([]byte(nil), resp...), exp: time.Now().Add(time.Duration(ttl) * time.Second)}
}

func (c *cache) clear() {
	c.mu.Lock()
	c.m = map[string]cacheEntry{}
	c.mu.Unlock()
}
