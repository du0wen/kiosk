package storage

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
)

type SealedCredentials struct {
	Ciphertext string
	IV         string
	Tag        string
	KeyVersion int32
}

func deriveAESKey(secret string) []byte {
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}

func SealCredentials(secret string, plain map[string]any) (SealedCredentials, error) {
	if secret == "" {
		return SealedCredentials{}, errors.New("empty storage credential secret")
	}
	if plain == nil {
		plain = map[string]any{}
	}
	raw, err := json.Marshal(plain)
	if err != nil {
		return SealedCredentials{}, err
	}
	block, err := aes.NewCipher(deriveAESKey(secret))
	if err != nil {
		return SealedCredentials{}, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return SealedCredentials{}, err
	}
	iv := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(iv); err != nil {
		return SealedCredentials{}, err
	}
	sealed := gcm.Seal(nil, iv, raw, nil)
	tagSize := gcm.Overhead()
	ct := sealed[:len(sealed)-tagSize]
	tag := sealed[len(sealed)-tagSize:]

	return SealedCredentials{
		Ciphertext: base64.StdEncoding.EncodeToString(ct),
		IV:         base64.StdEncoding.EncodeToString(iv),
		Tag:        base64.StdEncoding.EncodeToString(tag),
		KeyVersion: 1,
	}, nil
}

func OpenCredentials(secret string, sealed SealedCredentials) (map[string]any, error) {
	if secret == "" {
		return nil, errors.New("empty storage credential secret")
	}
	ct, err := base64.StdEncoding.DecodeString(sealed.Ciphertext)
	if err != nil {
		return nil, err
	}
	iv, err := base64.StdEncoding.DecodeString(sealed.IV)
	if err != nil {
		return nil, err
	}
	tag, err := base64.StdEncoding.DecodeString(sealed.Tag)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(deriveAESKey(secret))
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(iv) != gcm.NonceSize() {
		return nil, errors.New("invalid iv length")
	}
	combined := append(append([]byte{}, ct...), tag...)
	raw, err := gcm.Open(nil, iv, combined, nil)
	if err != nil {
		return nil, err
	}
	out := make(map[string]any)
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &out); err != nil {
			return nil, err
		}
	}
	return out, nil
}
