package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Linux has no DPAPI. Passwords are sealed with AES-256-GCM under a random
// key that lives in its own file, readable only by this user (0600). As with
// DPAPI, servers.json alone (a backup, a copy pasted into an issue) does not
// reveal them; anyone who can read this user's files can, which is also true
// of DPAPI for code running as the same user.

const keySize = 32

// keyPath is where the key lives: JBN_PLAYER_KEY if set (tests), otherwise
// ~/.config/jbn-player/secret.key.
func keyPath() (string, error) {
	if p := os.Getenv("JBN_PLAYER_KEY"); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "jbn-player", "secret.key"), nil
}

// loadKey reads the key, creating it on first use when create is true.
func loadKey(create bool) ([]byte, error) {
	path, err := keyPath()
	if err != nil {
		return nil, err
	}
	key, err := os.ReadFile(path)
	switch {
	case err == nil && len(key) == keySize:
		return key, nil
	case err == nil && len(key) == 0 && create:
		// Left by a crash in an older version: nothing was sealed with it.
		if err := os.Remove(path); err != nil {
			return nil, err
		}
	case err == nil:
		return nil, fmt.Errorf("%s: corrupt key (%d bytes)", path, len(key))
	case !errors.Is(err, os.ErrNotExist) || !create:
		return nil, err
	}
	return createKey(path)
}

// createKey writes a new random key to a temporary file and links it into
// place: the key file appears complete or not at all, and if two processes
// race the loser reads the winner's key.
func createKey(path string) ([]byte, error) {
	key := make([]byte, keySize)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.CreateTemp(dir, ".secret-*.tmp") // 0600
	if err != nil {
		return nil, err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	_, err = f.Write(key)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return nil, err
	}
	if err := os.Link(tmp, path); err != nil {
		if errors.Is(err, os.ErrExist) {
			return loadKey(false)
		}
		return nil, err
	}
	return key, nil
}

func aead(create bool) (cipher.AEAD, error) {
	key, err := loadKey(create)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// protect returns nonce || ciphertext.
func protect(plain []byte) ([]byte, error) {
	g, err := aead(true)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return g.Seal(nonce, nonce, plain, nil), nil
}

func unprotect(enc []byte) ([]byte, error) {
	g, err := aead(false)
	if err != nil {
		return nil, err
	}
	if len(enc) < g.NonceSize() {
		return nil, errors.New("sealed value too short")
	}
	return g.Open(nil, enc[:g.NonceSize()], enc[g.NonceSize():], nil)
}
