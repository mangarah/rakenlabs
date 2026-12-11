package config

import "testing"

func TestValidateDomains(t *testing.T) {
	cases := []struct {
		name      string
		appURL    string
		container string
		wantErr   bool
	}{
		{"separate registrable domains", "https://rakenlabas.com", "rakenlabas.app", false},
		{"same domain", "https://rakenlabas.com", "rakenlabas.com", true},
		{"container subdomain of dashboard", "https://rakenlabas.com", "containers.rakenlabas.com", true},
		{"dashboard subdomain of container", "https://app.rakenlabas.app", "rakenlabas.app", true},
		{"loopback dev", "http://localhost:3000", "containers.localhost", false},
		{"loopback same host", "http://localhost:3000", "localhost", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := Config{AppURL: tc.appURL, ContainerDomain: tc.container}
			err := c.ValidateDomains()
			if (err != nil) != tc.wantErr {
				t.Fatalf("err=%v, wantErr=%v", err, tc.wantErr)
			}
		})
	}
}
