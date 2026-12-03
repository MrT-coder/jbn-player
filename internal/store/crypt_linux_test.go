package store

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestMain keeps the tests away from the user's real key file.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "jbn-store-key-")
	if err != nil {
		panic(err)
	}
	os.Setenv("JBN_PLAYER_KEY", filepath.Join(dir, "secret.key"))
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func TestProtectCreatesPrivateKeyAndRoundTrips(t *testing.T) {
	t.Setenv("JBN_PLAYER_KEY", filepath.Join(t.TempDir(), "sub", "secret.key"))
	enc, err := protect([]byte("hunter2"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(enc, []byte("hunter2")) {
		t.Fatal("sealed value contains the plaintext")
	}
	st, err := os.Stat(os.Getenv("JBN_PLAYER_KEY"))
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 || st.Size() != keySize {
		t.Fatalf("key file mode %v size %d, want 0600 and %d bytes", st.Mode().Perm(), st.Size(), keySize)
	}
	plain, err := unprotect(enc)
	if err != nil || string(plain) != "hunter2" {
		t.Fatalf("unprotect = %q, %v", plain, err)
	}
}

func TestUnprotectFailsWithAnotherKey(t *testing.T) {
	t.Setenv("JBN_PLAYER_KEY", filepath.Join(t.TempDir(), "a.key"))
	enc, err := protect([]byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("JBN_PLAYER_KEY", filepath.Join(t.TempDir(), "b.key"))
	if _, err := unprotect(enc); err == nil {
		t.Fatal("unprotect without the key that sealed it succeeded")
	}
	if _, err := os.Stat(os.Getenv("JBN_PLAYER_KEY")); !os.IsNotExist(err) {
		t.Fatal("unprotect created a key file")
	}
}

func TestCorruptKeyIsAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret.key")
	t.Setenv("JBN_PLAYER_KEY", path)
	if err := os.WriteFile(path, []byte("short"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := protect([]byte("x")); err == nil {
		t.Fatal("protect with a corrupt key succeeded")
	}
}
