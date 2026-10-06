package vault

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	keyring "github.com/zalando/go-keyring"
)

// newFallbackStore returns a probed store latched onto the encrypted fallback under a fresh config directory.
func newFallbackStore(t *testing.T) *Store {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	keyring.MockInitWithError(errors.New("keyring down"))

	store := New()
	require.NoError(t, store.Probe(context.Background(), true))

	return store
}

// fallbackTestKey returns a fixed key for the pure tests.
func fallbackTestKey() []byte {
	key := make([]byte, fallbackKeyLength)
	for index := range key {
		key[index] = 0x42
	}

	return key
}

func TestFallbackRoundTrip(t *testing.T) {
	store := newFallbackStore(t)

	require.NoError(t, store.Set("service", "key", "value"))

	value, err := store.Get("service", "key")
	require.NoError(t, err)
	assert.Equal(t, "value", value)
}

func TestFallbackSetOverwritesPreviousValue(t *testing.T) {
	store := newFallbackStore(t)

	require.NoError(t, store.Set("service", "key", "first"))
	require.NoError(t, store.Set("service", "key", "second"))

	value, err := store.Get("service", "key")
	require.NoError(t, err)
	assert.Equal(t, "second", value)
}

func TestFallbackGetMissingIsErrNotFound(t *testing.T) {
	store := newFallbackStore(t)

	_, err := store.Get("service", "absent")
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestFallbackDeleteRoundTrip(t *testing.T) {
	store := newFallbackStore(t)

	require.NoError(t, store.Set("service", "key", "value"))
	require.NoError(t, store.Delete("service", "key"))

	_, err := store.Get("service", "key")
	assert.ErrorIs(t, err, ErrNotFound)

	assert.NoError(t, store.Delete("service", "absent"))
}

func TestFallbackMultipleSecretsCoexist(t *testing.T) {
	store := newFallbackStore(t)

	require.NoError(t, store.Set("service", "first-key", "first-value"))
	require.NoError(t, store.Set("service", "second-key", "second-value"))

	firstValue, err := store.Get("service", "first-key")
	require.NoError(t, err)
	assert.Equal(t, "first-value", firstValue)

	secondValue, err := store.Get("service", "second-key")
	require.NoError(t, err)
	assert.Equal(t, "second-value", secondValue)
}

func TestFallbackPersistsAcrossStoreInstances(t *testing.T) {
	configRoot := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configRoot)
	keyring.MockInitWithError(errors.New("keyring down"))

	writer := New()
	require.NoError(t, writer.Probe(context.Background(), true))
	require.NoError(t, writer.Set("service", "key", "value"))

	reader := New()
	require.NoError(t, reader.Probe(context.Background(), true))

	value, err := reader.Get("service", "key")
	require.NoError(t, err)
	assert.Equal(t, "value", value)
}

func TestFallbackUndecryptableFileIsDeleted(t *testing.T) {
	store := newFallbackStore(t)

	fallbackFilePath, err := getFallbackFilePath()
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Dir(fallbackFilePath), 0o755))
	require.NoError(t, os.WriteFile(fallbackFilePath, []byte("not a valid fallback file"), 0o600))

	_, err = store.Get("service", "key")
	assert.ErrorIs(t, err, ErrNotFound)

	_, statErr := os.Stat(fallbackFilePath)
	assert.True(t, os.IsNotExist(statErr), "undecryptable fallback file must be deleted")
}

func TestFallbackFileIsOwnerOnly(t *testing.T) {
	store := newFallbackStore(t)
	require.NoError(t, store.Set("service", "key", "value"))

	fallbackFilePath, err := getFallbackFilePath()
	require.NoError(t, err)

	fileInfo, err := os.Stat(fallbackFilePath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(fallbackFilePermission), fileInfo.Mode().Perm())
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	key := fallbackTestKey()
	plaintext := []byte("a secret payload")

	ciphertext, err := encryptFallback(key, plaintext)
	require.NoError(t, err)
	assert.NotEqual(t, plaintext, ciphertext)

	decryptedText, err := decryptFallback(key, ciphertext)
	require.NoError(t, err)
	assert.Equal(t, plaintext, decryptedText)
}

func TestEncryptUsesFreshNonce(t *testing.T) {
	key := fallbackTestKey()
	plaintext := []byte("a secret payload")

	firstCiphertext, err := encryptFallback(key, plaintext)
	require.NoError(t, err)

	secondCiphertext, err := encryptFallback(key, plaintext)
	require.NoError(t, err)

	assert.NotEqual(t, firstCiphertext, secondCiphertext, "each encryption must use a fresh nonce")
}

func TestDecryptRejectsShortCiphertext(t *testing.T) {
	_, err := decryptFallback(fallbackTestKey(), []byte("short"))

	assert.Error(t, err)
}

func TestDecryptRejectsTamperedCiphertext(t *testing.T) {
	key := fallbackTestKey()

	ciphertext, err := encryptFallback(key, []byte("a secret payload"))
	require.NoError(t, err)

	ciphertext[len(ciphertext)-1] ^= 0xff

	_, err = decryptFallback(key, ciphertext)
	assert.Error(t, err)
}

func TestDeriveFallbackKeyIsDeterministic(t *testing.T) {
	firstKey, err := deriveFallbackKey()
	require.NoError(t, err)
	assert.Len(t, firstKey, fallbackKeyLength)

	secondKey, err := deriveFallbackKey()
	require.NoError(t, err)

	assert.Equal(t, firstKey, secondKey)
}

func TestReadFallbackPayloadMissingFileReturnsEmpty(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	store := &Store{}

	payload, err := store.readFallbackPayload()
	require.NoError(t, err)
	assert.Empty(t, payload.Secrets)
}

func TestReadFallbackPayloadCorruptJSONIsDeleted(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	fallbackFilePath, err := getFallbackFilePath()
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Dir(fallbackFilePath), 0o755))

	aesKey, err := deriveFallbackKey()
	require.NoError(t, err)

	ciphertext, err := encryptFallback(aesKey, []byte("not json at all"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(fallbackFilePath, ciphertext, 0o600))

	store := &Store{}

	payload, err := store.readFallbackPayload()
	require.NoError(t, err)
	assert.Empty(t, payload.Secrets)

	_, statErr := os.Stat(fallbackFilePath)
	assert.True(t, os.IsNotExist(statErr), "corrupt fallback file must be deleted")
}

func TestWriteFallbackPayloadCreatesConfigDir(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	fallbackFilePath, err := getFallbackFilePath()
	require.NoError(t, err)

	store := &Store{}
	payload := &fallbackPayload{Secrets: map[string]string{"service\x00key": "value"}}
	require.NoError(t, store.writeFallbackPayload(payload))

	fileInfo, err := os.Stat(filepath.Dir(fallbackFilePath))
	require.NoError(t, err)
	assert.True(t, fileInfo.IsDir())

	fileInfo, err = os.Stat(fallbackFilePath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(fallbackFilePermission), fileInfo.Mode().Perm())
}
