// WA Classic by aronsz26, https://github.com/aronsz26/WAClassic. GPLv3 with attribution terms, see bridge/LICENSE and NOTICE.

package main

import "testing"

func TestPushMessageText(t *testing.T) {
	de := pushPrefs{Labels: map[string]string{"image": "Foto", "audio": "Sprachnachricht", "from": "Nachricht von %@"}}
	cases := []struct {
		m    Message
		want string
	}{
		{Message{Chat: "1@s.whatsapp.net", ChatName: "Anna", Kind: "text", Text: "Hallo"}, "Anna: Hallo"},
		{Message{Chat: "1@s.whatsapp.net", ChatName: "Anna", Kind: "image", Text: "Urlaub"}, "Anna: Foto: Urlaub"},
		{Message{Chat: "1@s.whatsapp.net", ChatName: "Anna", Kind: "image"}, "Anna: Foto"},
		{Message{Chat: "1@s.whatsapp.net", ChatName: "Anna", Kind: "audio", Text: "ignored"}, "Anna: Sprachnachricht"},
		{Message{Chat: "2@g.us", ChatName: "Klasse", Name: "Ben", Kind: "text", Text: "Hi"}, "Ben @ Klasse: Hi"},
		// a label the app didn't send falls back to english
		{Message{Chat: "1@s.whatsapp.net", ChatName: "Anna", Kind: "location"}, "Anna: Location"},
	}
	for _, c := range cases {
		if got := de.messageText(c.m); got != c.want {
			t.Errorf("%+v: got %q, want %q", c.m, got, c.want)
		}
	}
	if got := fill(de.label("from"), "Anna"); got != "Nachricht von Anna" {
		t.Errorf("private: %q", got)
	}
	if got := fill(defaultPushPrefs.label("call"), "Anna"); got != "Anna: Incoming voice call" {
		t.Errorf("call: %q", got)
	}
}
