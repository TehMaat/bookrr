package auth

import (
	"strings"
	"testing"
)

func TestHash(t *testing.T) {
	h, err := Hash("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "pbkdf2-sha256$600000$") || ValidHash(h) != nil {
		t.Fatalf("hash %q", h)
	}
	if !Verify("correct horse", h) || Verify("correct horsf", h) || Verify("", h) {
		t.Fatal("verify")
	}
	if h2, _ := Hash("correct horse"); h2 == h {
		t.Fatal("same salt twice")
	}
	// A count of its own (a cheaper one here) still verifies.
	cheap, _ := hash("pw", []byte("0123456789abcdef"), 1000)
	if !Verify("pw", cheap) {
		t.Fatal("other count")
	}
	for _, bad := range []string{"", "x", "pbkdf2-sha256$0$AAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAA", "bcrypt$1$a$b", "pbkdf2-sha256$1000$!!$AAAA"} {
		if ValidHash(bad) == nil || Verify("pw", bad) {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestChecks(t *testing.T) {
	for name, ok := range map[string]bool{"admin": true, "Demo User": true, "": false, " admin": false, "a:b": false} {
		if (CheckUsername(name) == nil) != ok {
			t.Errorf("username %q", name)
		}
	}
	if CheckPassword("1234567") == nil || CheckPassword("12345678") != nil || CheckPassword("àèìòùàèì") != nil {
		t.Error("password length")
	}
}
