package token

import "testing"

func TestIssueVerify(t *testing.T) {
	s := NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	tok, err := s.Issue("42", "devhash")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Verify(tok, "42", "devhash"); err != nil {
		t.Fatalf("valid token rejected: %v", err)
	}
	if s.Verify(tok, "43", "devhash") == nil {
		t.Error("token accepted for a different bike")
	}
	if s.Verify(tok, "42", "other") == nil {
		t.Error("token accepted for a different device")
	}
	for _, bad := range []string{"", "x", "a.b", tok + "x", "."} {
		if s.Verify(bad, "42", "devhash") == nil {
			t.Errorf("garbage token %q accepted", bad)
		}
	}
	other := NewSigner([]byte("ffffffffffffffffffffffffffffffff"))
	if other.Verify(tok, "42", "devhash") == nil {
		t.Error("token accepted under a different secret")
	}
}
