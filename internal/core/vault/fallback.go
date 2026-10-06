package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
)

// fallbackPayload holds the fallback secrets, keyed by the composite of service and key.
type fallbackPayload struct {
	Secrets map[string]string `json:"secrets"`
}

// getFallback returns the secret stored under the service and key in the fallback file, or ErrNotFound when absent.
func (store *Store) getFallback(service string, key string) (string, error) {
	store.fileMutex.Lock()
	defer store.fileMutex.Unlock()

	payload, err := store.readFallbackPayload()
	if err != nil {
		return "", err
	}

	value, found := payload.Secrets[fallbackSecretEntryKeyName(service, key)]
	if !found {
		return "", ErrNotFound
	}

	return value, nil
}

// setFallback stores the secret under the service and key in the fallback file, overwriting any previous value.
func (store *Store) setFallback(service string, key string, value string) error {
	store.fileMutex.Lock()
	defer store.fileMutex.Unlock()

	payload, err := store.readFallbackPayload()
	if err != nil {
		return err
	}

	payload.Secrets[fallbackSecretEntryKeyName(service, key)] = value

	return store.writeFallbackPayload(payload)
}

// deleteFallback removes the secret stored under the service and key from the fallback file. A missing secret is not an error.
func (store *Store) deleteFallback(service string, key string) error {
	store.fileMutex.Lock()
	defer store.fileMutex.Unlock()

	payload, err := store.readFallbackPayload()
	if err != nil {
		return err
	}

	delete(payload.Secrets, fallbackSecretEntryKeyName(service, key))

	return store.writeFallbackPayload(payload)
}

// readFallbackPayload decrypts and decodes the fallback file. A missing file returns an empty payload and no error. Any
// other failure, including a decrypt failure, deletes the file and returns an empty payload so the store starts over.
func (store *Store) readFallbackPayload() (*fallbackPayload, error) {
	emptyPayload := &fallbackPayload{Secrets: map[string]string{}}

	fallbackFilePath, err := getFallbackFilePath()
	if err != nil {
		return nil, err
	}

	fileData, err := os.ReadFile(fallbackFilePath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return emptyPayload, nil
		}

		return nil, fmt.Errorf("[vault:readFallbackPayload] read fallback file: %w", err)
	}

	aesKey, err := deriveFallbackKey()
	if err != nil {
		return nil, err
	}

	plaintext, err := decryptFallback(aesKey, fileData)
	if err != nil {
		_ = os.Remove(fallbackFilePath)
		return emptyPayload, nil
	}

	var payload fallbackPayload
	if err = json.Unmarshal(plaintext, &payload); err != nil {
		_ = os.Remove(fallbackFilePath)
		return emptyPayload, nil
	}

	if payload.Secrets == nil {
		payload.Secrets = map[string]string{}
	}

	return &payload, nil
}

// writeFallbackPayload encrypts and writes the payload to the fallback file.
func (store *Store) writeFallbackPayload(payload *fallbackPayload) error {
	fallbackFilePath, err := getFallbackFilePath()
	if err != nil {
		return err
	}

	if err = os.MkdirAll(filepath.Dir(fallbackFilePath), fallbackDirPermission); err != nil {
		return fmt.Errorf("[vault:writeFallbackPayload] create config dir: %w", err)
	}

	plaintext, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("[vault:writeFallbackPayload] marshal fallback payload: %w", err)
	}

	aesKey, err := deriveFallbackKey()
	if err != nil {
		return err
	}

	ciphertext, err := encryptFallback(aesKey, plaintext)
	if err != nil {
		return err
	}

	temporaryFile, err := os.CreateTemp(filepath.Dir(fallbackFilePath), fallbackFileName+".tmp")
	if err != nil {
		return fmt.Errorf("[vault:writeFallbackPayload] create temporary file: %w", err)
	}
	temporaryPath := temporaryFile.Name()

	if _, err = temporaryFile.Write(ciphertext); err != nil {
		temporaryFile.Close()
		os.Remove(temporaryPath)
		return fmt.Errorf("[vault:writeFallbackPayload] write temporary file: %w", err)
	}

	if err = temporaryFile.Chmod(fallbackFilePermission); err != nil {
		temporaryFile.Close()
		os.Remove(temporaryPath)
		return fmt.Errorf("[vault:writeFallbackPayload] chmod temporary file: %w", err)
	}

	if err = temporaryFile.Close(); err != nil {
		os.Remove(temporaryPath)
		return fmt.Errorf("[vault:writeFallbackPayload] close temporary file: %w", err)
	}

	if err = os.Rename(temporaryPath, fallbackFilePath); err != nil {
		os.Remove(temporaryPath)
		return fmt.Errorf("[vault:writeFallbackPayload] rename temporary file: %w", err)
	}

	return nil
}

// encryptFallback seals the plaintext with AES-256-GCM, prefixing with the fresh random nonce.
func encryptFallback(key []byte, plaintext []byte) ([]byte, error) {
	cipherBlock, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("[vault:encryptFallback] new cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(cipherBlock)
	if err != nil {
		return nil, fmt.Errorf("[vault:encryptFallback] new gcm: %w", err)
	}

	nonce := make([]byte, fallbackNonceLength)
	if _, err = rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("[vault:encryptFallback] read nonce: %w", err)
	}

	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// decryptFallback opens the nonce-prefixed ciphertext with AES-256-GCM.
func decryptFallback(key []byte, ciphertext []byte) ([]byte, error) {
	cipherBlock, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("[vault:decryptFallback] new cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(cipherBlock)
	if err != nil {
		return nil, fmt.Errorf("[vault:decryptFallback] new gcm: %w", err)
	}

	if len(ciphertext) < fallbackNonceLength {
		return nil, fmt.Errorf("[vault:decryptFallback] ciphertext shorter than nonce")
	}

	nonce := ciphertext[:fallbackNonceLength]
	sealed := ciphertext[fallbackNonceLength:]

	decryptedText, err := gcm.Open(nil, nonce, sealed, nil)
	if err != nil {
		return nil, fmt.Errorf("[vault:decryptFallback] open ciphertext: %w", err)
	}

	return decryptedText, nil
}

// deriveFallbackKey derives the AES key from fixed system values.
func deriveFallbackKey() ([]byte, error) {
	var fixedSystemValues []string

	hostname, err := os.Hostname()
	if err != nil {
		return nil, fmt.Errorf("[vault:deriveFallbackKey] hostname: %w", err)
	}
	fixedSystemValues = append(fixedSystemValues, hostname)

	currentUser, err := user.Current()
	if err != nil {
		return nil, fmt.Errorf("[vault:deriveFallbackKey] current user: %w", err)
	}
	fixedSystemValues = append(fixedSystemValues, currentUser.Username, currentUser.Uid)

	fixedSystemValues = append(fixedSystemValues, strconv.Itoa(os.Getuid()))

	derivedSecret := []byte(strings.Join(fixedSystemValues, fallbackAESKeyValuesSeparator))
	aesKey, err := hkdf.Key(sha256.New, derivedSecret, []byte(fallbackKeySalt), fallbackKeyInfo, fallbackKeyLength)
	if err != nil {
		return nil, fmt.Errorf("[vault:deriveFallbackKey] derive key: %w", err)
	}

	return aesKey, nil
}

// getFallbackFilePath resolves the fallback file path inside the user's config directory.
func getFallbackFilePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("[vault:getFallbackFilePath] user config dir: %w", err)
	}

	return filepath.Join(dir, "wire_d", fallbackFileName), nil
}

// fallbackSecretEntryKeyName joins a secret's service and key into its fallbackPayload secret entry key name.
func fallbackSecretEntryKeyName(service string, key string) string {
	return service + fallbackServiceKeySeparator + key
}
