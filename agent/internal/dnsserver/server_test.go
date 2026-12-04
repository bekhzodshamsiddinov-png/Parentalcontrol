package dnsserver

import (
	"context"
	"errors"
	"net"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"qalqon/internal/config"
	"qalqon/internal/filter"
)

// fakeUp — har qanday A so'roviga 93.184.216.34 qaytaradi; "cdn-alias.test" uchun CNAME -> pornhub.com.
type fakeUp struct {
	calls atomic.Int32
	fail  bool
}

func (f *fakeUp) Exchange(_ context.Context, q []byte) ([]byte, error) {
	f.calls.Add(1)
	if f.fail {
		return nil, errors.New("down")
	}
	var p dnsmessage.Parser
	h, err := p.Start(q)
	if err != nil {
		return nil, err
	}
	qs, _ := p.AllQuestions()
	var ans []dnsmessage.Resource
	name := strings.TrimSuffix(qs[0].Name.String(), ".")
	if name == "cdn-alias.test.com" {
		tn := dnsmessage.MustNewName("www.pornhub.com.")
		ans = append(ans, dnsmessage.Resource{Header: dnsmessage.ResourceHeader{Name: qs[0].Name, Type: dnsmessage.TypeCNAME, Class: dnsmessage.ClassINET, TTL: 60}, Body: &dnsmessage.CNAMEResource{CNAME: tn}})
	}
	if name == "big.test.com" {
		for i := 0; i < 60; i++ {
			ans = append(ans, aRes(qs[0].Name, [4]byte{10, 0, 0, byte(i)}, 60))
		}
	}
	if qs[0].Type == dnsmessage.TypeA {
		ip := [4]byte{93, 184, 216, 34}
		if name == "forcesafesearch.google.com" {
			ip = [4]byte{216, 239, 38, 120}
		}
		ans = append(ans, aRes(qs[0].Name, ip, 120))
	}
	return reply(h, qs, dnsmessage.RCodeSuccess, ans), nil
}

func query(t *testing.T, s *Server, name string, typ dnsmessage.Type) (dnsmessage.Header, []dnsmessage.Resource) {
	t.Helper()
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{ID: 4242, RecursionDesired: true})
	_ = b.StartQuestions()
	_ = b.Question(dnsmessage.Question{Name: dnsmessage.MustNewName(name + "."), Type: typ, Class: dnsmessage.ClassINET})
	q, _ := b.Finish()
	r := s.Handle(q)
	if r == nil {
		t.Fatalf("%s: nil response", name)
	}
	var m dnsmessage.Message
	if err := m.Unpack(r); err != nil {
		t.Fatal(err)
	}
	if m.Header.ID != 4242 {
		t.Fatalf("id mismatch %d", m.Header.ID)
	}
	return m.Header, m.Answers
}

func newTestServer(up Upstream) (*Server, *[]string) {
	c := config.Default()
	c.Web.Block = []string{"tiktok.com"}
	_ = c.Validate()
	s := New(filter.New(c), up)
	var blocked []string
	s.OnBlock = func(d, _ string) { blocked = append(blocked, d) }
	s.Logf = func(string, ...any) {}
	return s, &blocked
}

func TestBlockAndAllow(t *testing.T) {
	up := &fakeUp{}
	s, blocked := newTestServer(up)
	h, a := query(t, s, "www.pornhub.com", dnsmessage.TypeA)
	if h.RCode != dnsmessage.RCodeSuccess || len(a) != 1 || a[0].Body.(*dnsmessage.AResource).A != [4]byte{} {
		t.Fatalf("block A: %v %v", h.RCode, a)
	}
	_, a = query(t, s, "m.tiktok.com", dnsmessage.TypeAAAA)
	if len(a) != 1 || a[0].Body.(*dnsmessage.AAAAResource).AAAA != [16]byte{} {
		t.Fatal("block AAAA")
	}
	_, a = query(t, s, "m.tiktok.com", dnsmessage.Type(65))
	if len(a) != 0 {
		t.Fatal("block HTTPS rr must be empty")
	}
	if up.calls.Load() != 0 {
		t.Fatal("blocked queries must not hit upstream")
	}
	if len(*blocked) != 3 {
		t.Fatalf("onBlock %v", *blocked)
	}
	_, a = query(t, s, "kun.uz", dnsmessage.TypeA)
	if len(a) != 1 || a[0].Body.(*dnsmessage.AResource).A != [4]byte{93, 184, 216, 34} {
		t.Fatalf("allow: %v", a)
	}
	query(t, s, "kun.uz", dnsmessage.TypeA)
	if up.calls.Load() != 1 {
		t.Fatalf("cache miss: %d", up.calls.Load())
	}
}

func TestCNAMEChainBlocked(t *testing.T) {
	s, _ := newTestServer(&fakeUp{})
	_, a := query(t, s, "cdn-alias.test.com", dnsmessage.TypeA)
	if len(a) != 1 || a[0].Body.(*dnsmessage.AResource).A != [4]byte{} {
		t.Fatalf("cname to blocked must block: %v", a)
	}
}

func TestSafeSearchRewrite(t *testing.T) {
	s, _ := newTestServer(&fakeUp{})
	_, a := query(t, s, "www.google.com", dnsmessage.TypeA)
	if len(a) != 2 {
		t.Fatalf("want CNAME+A, got %v", a)
	}
	if cn := a[0].Body.(*dnsmessage.CNAMEResource).CNAME.String(); cn != "forcesafesearch.google.com." {
		t.Fatal(cn)
	}
	if ip := a[1].Body.(*dnsmessage.AResource).A; ip != [4]byte{216, 239, 38, 120} {
		t.Fatal(ip)
	}
	_, a = query(t, s, "www.google.com", dnsmessage.TypeAAAA)
	if len(a) != 0 {
		t.Fatal("AAAA for safesearch must be empty")
	}
	_, a = query(t, s, "www.google.com", dnsmessage.Type(65))
	if len(a) != 0 {
		t.Fatal("HTTPS rr for safesearch must be empty")
	}
}

func TestLocalAndCanary(t *testing.T) {
	up := &fakeUp{}
	s, _ := newTestServer(up)
	h, _ := query(t, s, "use-application-dns.net", dnsmessage.TypeA)
	if h.RCode != dnsmessage.RCodeNameError {
		t.Fatal("canary")
	}
	h, _ = query(t, s, "router", dnsmessage.TypeA)
	if h.RCode != dnsmessage.RCodeNameError {
		t.Fatal("single label")
	}
	h, _ = query(t, s, "1.1.168.192.in-addr.arpa", dnsmessage.TypePTR)
	if h.RCode != dnsmessage.RCodeNameError {
		t.Fatal("private ptr")
	}
	_, a := query(t, s, "localhost", dnsmessage.TypeA)
	if len(a) != 1 || a[0].Body.(*dnsmessage.AResource).A != [4]byte{127, 0, 0, 1} {
		t.Fatal("localhost")
	}
	if up.calls.Load() != 0 {
		t.Fatal("local names must not leak upstream")
	}
}

func TestUpstreamFailure(t *testing.T) {
	s, _ := newTestServer(&fakeUp{fail: true})
	h, _ := query(t, s, "kun.uz", dnsmessage.TypeA)
	if h.RCode != dnsmessage.RCodeServerFailure {
		t.Fatal("want SERVFAIL (fail closed)")
	}
}

func TestMalformed(t *testing.T) {
	s, _ := newTestServer(&fakeUp{})
	for _, q := range [][]byte{nil, {1, 2, 3}, make([]byte, 12), {0, 1, 0x80, 0, 0, 1, 0, 0, 0, 0, 0, 0}} {
		_ = s.Handle(q) // panic bo'lmasligi kerak
	}
	// tasodifiy baytlar
	for i := 0; i < 2000; i++ {
		b := make([]byte, 12+i%300)
		for j := range b {
			b[j] = byte(i*31 + j*17)
		}
		_ = s.Handle(b)
	}
}

func TestSetMatcherClearsCache(t *testing.T) {
	up := &fakeUp{}
	s, _ := newTestServer(up)
	query(t, s, "kun.uz", dnsmessage.TypeA)
	c := config.Default()
	c.Web.Block = []string{"kun.uz"}
	_ = c.Validate()
	s.SetMatcher(filter.New(c))
	_, a := query(t, s, "kun.uz", dnsmessage.TypeA)
	if a[0].Body.(*dnsmessage.AResource).A != [4]byte{} {
		t.Fatal("new rule must apply immediately")
	}
}

func TestRealSocketsAndTruncation(t *testing.T) {
	s, _ := newTestServer(&fakeUp{})
	if err := s.Listen([]string{"127.0.0.1:0"}); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	addr := s.udp[0].LocalAddr().String()
	r := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, network, addr)
	}}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ips, err := r.LookupHost(ctx, "kun.uz")
	if err != nil || len(ips) == 0 || ips[0] != "93.184.216.34" {
		t.Fatalf("lookup: %v %v", ips, err)
	}
	bips, err := r.LookupIP(ctx, "ip4", "www.pornhub.com")
	if err != nil || len(bips) == 0 || !bips[0].Equal(net.IPv4zero) {
		t.Fatalf("blocked lookup: %v %v", bips, err)
	}
	// 60 ta A yozuv: UDP 512 baytdan oshadi -> TC -> Go resolver TCPga o'tadi
	bips, err = r.LookupIP(ctx, "ip4", "big.test.com")
	if err != nil || len(bips) < 60 {
		t.Fatalf("big via tcp fallback: %d %v", len(bips), err)
	}
}

func TestLiveDoH(t *testing.T) {
	if os.Getenv("QALQON_LIVE") == "" {
		t.Skip("QALQON_LIVE o'rnatilmagan")
	}
	for name := range Providers {
		d := NewDoH(name)
		d.eps = d.eps[:1]
		b := dnsmessage.NewBuilder(nil, dnsmessage.Header{ID: 7, RecursionDesired: true})
		_ = b.StartQuestions()
		_ = b.Question(dnsmessage.Question{Name: dnsmessage.MustNewName("example.com."), Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET})
		q, _ := b.Finish()
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		r, err := d.Exchange(ctx, q)
		cancel()
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		var m dnsmessage.Message
		if err := m.Unpack(r); err != nil || m.Header.ID != 7 || len(m.Answers) == 0 {
			t.Errorf("%s: bad answer %v", name, err)
		}
	}
}
