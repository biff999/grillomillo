package push

import "testing"

func TestAllowedEndpoint(t *testing.T) {
	cases := map[string]bool{
		"https://fcm.googleapis.com/fcm/send/abc":                true,
		"https://web.push.apple.com/QGx":                         true,
		"https://updates.push.services.mozilla.com/wpush/v2/abc": true,
		"https://wns2-par02p.notify.windows.com/w/?token=abc":    true,
		"http://fcm.googleapis.com/fcm/send/abc":                 false, // not https
		"https://fcm.googleapis.com:8443/fcm/send/abc":           false, // custom port
		"https://user@fcm.googleapis.com/fcm/send/abc":           false,
		"https://evilgoogleapis.com/x":                           false,
		"https://fcm.googleapis.com.evil.example/x":              false,
		"https://localhost/x":                                    false,
		"https://192.168.1.10/x":                                 false,
		"not a url":                                              false,
	}
	for endpoint, want := range cases {
		if got := AllowedEndpoint(endpoint); got != want {
			t.Errorf("AllowedEndpoint(%q) = %v, want %v", endpoint, got, want)
		}
	}
}

func TestDisabledWithoutKeys(t *testing.T) {
	s := NewSender(nil, "", "", "admin@example.com")
	if s.Enabled() {
		t.Fatal("sender without keys must be disabled")
	}
	n, err := s.SendToUser(t.Context(), 1, Notification{Title: "x"})
	if n != 0 || err != nil {
		t.Fatalf("disabled sender sent %d, err %v", n, err)
	}
	if NewSender(nil, "pub", "priv", "mailto:admin@example.com").subject != "admin@example.com" {
		t.Fatal("mailto: prefix should be stripped")
	}
}
