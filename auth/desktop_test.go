package auth

import (
	"net/url"
	"strings"
	"testing"
)

func TestBeginDeviceLoginUsesPKCEAndOfficialClient(t *testing.T) {
	for _, region := range []*RegionConfig{Global, CN} {
		start, err := BeginDeviceLogin(region, "test-machine")
		if err != nil {
			t.Fatal(err)
		}
		u, err := url.Parse(start.AuthURL)
		if err != nil {
			t.Fatal(err)
		}
		q := u.Query()
		if q.Get("challenge_method") != "S256" || q.Get("challenge") == "" || q.Get("nonce") == "" || q.Get("machine_id") != "test-machine" {
			t.Errorf("%s device URL is missing PKCE/nonce/machine fields: %s", region.Name, start.AuthURL)
		}
		if region == Global {
			if u.Host != "qoder.com" || q.Get("client_id") != desktopClientIDGlobal {
				t.Errorf("global device URL = %s", start.AuthURL)
			}
		} else if u.Host != "qoder.cn" || q.Get("client_id") != desktopClientIDCN {
			t.Errorf("cn device URL = %s", start.AuthURL)
		}
		if !strings.Contains(u.Path, "/device/selectAccounts") {
			t.Errorf("%s device URL path = %s", region.Name, u.Path)
		}
	}
}
