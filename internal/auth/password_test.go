package auth

import "testing"

func TestPasswordRoundTrip(t *testing.T) {
	hash, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(hash, "correct horse") {
		t.Error("correct password rejected")
	}
	if CheckPassword(hash, "wrong horse") {
		t.Error("wrong password accepted")
	}

	again, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if again == hash {
		t.Error("hashes of the same password should differ (salt)")
	}
	if SessionToken(again) == SessionToken(hash) {
		t.Error("setting a new password should invalidate existing sessions")
	}
}

func TestCheckPasswordMalformedHash(t *testing.T) {
	for _, hash := range []string{"", "hunter2", "pbkdf2-sha256$0$AAAA$AAAA", "bcrypt$1$AAAA$AAAA", "pbkdf2-sha256$1$!!$AAAA"} {
		if CheckPassword(hash, "hunter2") {
			t.Errorf("CheckPassword(%q) matched", hash)
		}
	}
}
