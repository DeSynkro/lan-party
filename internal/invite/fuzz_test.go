package invite

import (
	"testing"
	"time"
)

func FuzzDecode(f *testing.F) {
	now := time.Now().UTC()
	direct, err := Encode(testInvite(now))
	if err != nil {
		f.Fatal(err)
	}
	relayInvite, err := Encode(testRelayInvite(now))
	if err != nil {
		f.Fatal(err)
	}
	f.Add("")
	f.Add("lp1_")
	f.Add("lp1_not-base64!")
	f.Add(direct)
	f.Add(relayInvite)

	f.Fuzz(func(t *testing.T, code string) {
		inv, err := Decode(code)
		if err != nil {
			return
		}
		if inv.GroupID == "" || inv.GroupName == "" || inv.HostName == "" || inv.PeerName == "" {
			t.Fatalf("Decode accepted an invite with missing fields: %+v", inv)
		}
	})
}

func FuzzNormalize(f *testing.F) {
	f.Add("")
	f.Add("lp1_abc")
	f.Add(" LP1_abc ")
	f.Add("\tlp1_abc\ndef")

	f.Fuzz(func(t *testing.T, code string) {
		once := Normalize(code)
		if twice := Normalize(once); twice != once {
			t.Fatalf("Normalize is not idempotent: %q became %q then %q", code, once, twice)
		}
	})
}
