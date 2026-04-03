package modules

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"encoding/base64"
	"io"
)

const (
	aesBlockSize = 16
	aesKeyLen    = 32
	aesIvLen     = 16
)

// AES256加密解密结构体
type AES256 struct {
	key []byte
	iv  []byte
}

// 加密字符串
func (a *AES256) Encrypt(text, passphrase string) (string, error) {
	data := []byte(text)
	return a.EncryptBytes(data, passphrase)
}

// 加密字节数组
func (a *AES256) EncryptBytes(data []byte, passphrase string) (string, error) {
	// Generate salt
	salt := make([]byte, 8)
	_, err := io.ReadFull(rand.Reader, salt)
	if err != nil {
		return "", err
	}

	// Derive key and IV
	a.deriveKeyAndIv(passphrase, salt)

	// 创建AES密码器
	block, err := aes.NewCipher(a.key)
	if err != nil {
		return "", err
	}

	// Pad data
	paddedData := pkcs7Padding(data, aesBlockSize)

	// 加密数据
	encrypted := make([]byte, len(paddedData))
	mode := cipher.NewCBCEncrypter(block, a.iv)
	mode.CryptBlocks(encrypted, paddedData)

	// Create result: "Salted__" + salt + encrypted data
	result := make([]byte, 0, 8+8+len(encrypted))
	result = append(result, []byte("Salted__")...)
	result = append(result, salt...)
	result = append(result, encrypted...)

	// Encode to base64
	return base64.StdEncoding.EncodeToString(result), nil
}

// 解密字符串
func (a *AES256) Decrypt(encrypted, passphrase string) (string, error) {
	data, err := a.DecryptBytes(encrypted, passphrase)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// 解密字节数组
func (a *AES256) DecryptBytes(encrypted, passphrase string) ([]byte, error) {
	// Decode from base64
	ct, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return nil, err
	}

	// Check if it's "Salted__" format
	if len(ct) < 16 || string(ct[:8]) != "Salted__" {
		return nil, nil // Return empty slice if not valid format
	}

	// Extract salt
	salt := ct[8:16]

	// Extract cipher text
	cipherText := ct[16:]

	// Derive key and IV
	a.deriveKeyAndIv(passphrase, salt)

	// Create AES cipher
	block, err := aes.NewCipher(a.key)
	if err != nil {
		return nil, err
	}

	// 解密数据
	decrypted := make([]byte, len(cipherText))
	mode := cipher.NewCBCDecrypter(block, a.iv)
	mode.CryptBlocks(decrypted, cipherText)

	// Unpad data
	unpaddedData, err := pkcs7Unpadding(decrypted)
	if err != nil {
		return nil, err
	}

	return unpaddedData, nil
}

// 生成密钥和IV
func (a *AES256) deriveKeyAndIv(passphrase string, salt []byte) {
	md5 := md5.New()
	dx := make([]byte, 0)
	salted := make([]byte, 0)
	pass := []byte(passphrase)

	for i := 0; i < (aesKeyLen+aesIvLen)/16; i++ {
		dx = append(dx, pass...)
		dx = append(dx, salt...)
		md5.Reset()
		md5.Write(dx)
		dx = md5.Sum(nil)
		salted = append(salted, dx...)
	}

	a.key = make([]byte, aesKeyLen)
	a.iv = make([]byte, aesIvLen)
	copy(a.key, salted[:aesKeyLen])
	copy(a.iv, salted[aesKeyLen:aesKeyLen+aesIvLen])
}

// pkcs7Padding pads data using PKCS7
func pkcs7Padding(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	paddedData := make([]byte, len(data)+padding)
	copy(paddedData, data)
	for i := len(data); i < len(paddedData); i++ {
		paddedData[i] = byte(padding)
	}
	return paddedData
}

// pkcs7Unpadding unpads data using PKCS7
func pkcs7Unpadding(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, nil
	}

	padding := data[len(data)-1]
	if int(padding) > len(data) || int(padding) > aesBlockSize {
		return nil, nil
	}

	for i := len(data) - 1; i >= len(data)-int(padding); i-- {
		if data[i] != padding {
			return nil, nil
		}
	}

	return data[:len(data)-int(padding)], nil
}
