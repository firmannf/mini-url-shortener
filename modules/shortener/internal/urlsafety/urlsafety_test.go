package urlsafety

import (
	"errors"
	"testing"
)

func TestCheckAcceptsPublicURLs(t *testing.T) {
	for _, raw := range []string{
		"http://example.com",
		"https://example.com/path?q=1#top",
		"HTTPS://Example.com:8443/",
		"https://sub.example.co.uk/a%20b",
		"https://8.8.8.8/",
		"https://[2606:4700:4700::1111]/",
		"https://xn--bcher-kva.example/",
	} {
		t.Run(raw, func(t *testing.T) {
			if _, err := Check(raw); err != nil {
				t.Fatalf("Check() = %v, want no error", err)
			}
		})
	}
}

func TestCheckRefusesUnsafeURLs(t *testing.T) {
	tests := []struct {
		raw  string
		want error
	}{
		{"", ErrScheme},
		{"example.com", ErrScheme},
		{"ftp://example.com", ErrScheme},
		{"javascript:alert(1)", ErrScheme},
		{"file:///etc/passwd", ErrScheme},
		{"https://", ErrInvalid},
		{"https://exa mple.com", ErrInvalid},
		{"https://１２７.0.0.1/", ErrInvalid},
		{"https://user:pass@example.com", ErrCredentials},
		{"http://localhost", ErrPrivateHost},
		{"http://LOCALHOST.:8080", ErrPrivateHost},
		{"http://app.localhost", ErrPrivateHost},
		{"http://printer.local", ErrPrivateHost},
		{"http://metadata.google.internal", ErrPrivateHost},
		{"http://intranet/", ErrPrivateHost},
		{"http://127.0.0.1", ErrPrivateHost},
		{"http://127.1", ErrPrivateHost},
		{"http://2130706433", ErrPrivateHost},
		{"http://0x7f.0.0.1", ErrPrivateHost},
		{"http://0.0.0.0", ErrPrivateHost},
		{"http://10.0.0.5", ErrPrivateHost},
		{"http://172.16.0.1", ErrPrivateHost},
		{"http://192.168.1.1", ErrPrivateHost},
		{"http://169.254.169.254/latest", ErrPrivateHost},
		{"http://100.64.0.1", ErrPrivateHost},
		{"http://[::1]/", ErrPrivateHost},
		{"http://[::ffff:127.0.0.1]/", ErrPrivateHost},
		{"http://[fd00::1]/", ErrPrivateHost},
		{"http://[fe80::1%25en0]/", ErrPrivateHost},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			if _, err := Check(tt.raw); !errors.Is(err, tt.want) {
				t.Fatalf("Check() = %v, want %v", err, tt.want)
			}
		})
	}
}
