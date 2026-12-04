package config

import "testing"

func TestDefaultValid(t *testing.T) {
	c := Default()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestNormalizeDomain(t *testing.T) {
	good := map[string]string{
		"https://www.Example.com/path?x=1": "example.com",
		"*.tiktok.com":                     "tiktok.com",
		"kun.uz.":                          "kun.uz",
		"http://site.uz:8080/":             "site.uz",
	}
	for in, want := range good {
		got, err := NormalizeDomain(in)
		if err != nil || got != want {
			t.Errorf("%q => %q, %v (want %q)", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "localhost", "a..b", "-x.com", "exa mple.com", "<script>.com", "a.b\"c"} {
		if _, err := NormalizeDomain(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
}

func TestValidateRejects(t *testing.T) {
	mut := []func(*Config){
		func(c *Config) { c.Limits.Daily[2] = -1 },
		func(c *Config) { c.Limits.Daily[2] = 2000 },
		func(c *Config) { c.Limits.Bedtime.Start = "25:00" },
		func(c *Config) { c.Web.Categories["weird"] = true },
		func(c *Config) { c.Web.Upstream = "8.8.8.8" },
		func(c *Config) { c.Web.YouTube = "x" },
		func(c *Config) { c.Apps.Rules = []AppRule{{Match: "explorer.exe"}} },
		func(c *Config) { c.Apps.Rules = []AppRule{{Match: "svchost.exe"}} },
		func(c *Config) { c.Apps.Rules = []AppRule{{Match: "\\windows\\"}} },
		func(c *Config) { c.Apps.Rules = []AppRule{{Match: "a<b>.exe"}} },
		func(c *Config) { c.ChildName = "" },
	}
	for i, f := range mut {
		c := Default()
		f(&c)
		if err := c.Validate(); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}

func TestParseHHMM(t *testing.T) {
	if v, _ := ParseHHMM("21:30"); v != 1290 {
		t.Fatal(v)
	}
	if v, _ := ParseHHMM("00:00"); v != 0 {
		t.Fatal(v)
	}
}
