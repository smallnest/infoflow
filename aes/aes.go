package aes

import (
	"bytes"
	"crypto/aes"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// 各类错误
var (
	ErrKeyLengthSixteen      = errors.New("a sixteen or twenty-four or thirty-two length secret key is required")
	ErrPaddingSize           = errors.New("padding size error please check the secret key or iv")
	ErrTextNotMultiBlockSize = errors.New("text size is not multi times of block size")
)

func Encrypt(keyStr string, text string) (string, error) {
	key, err := base64.RawStdEncoding.DecodeString(keyStr)
	if err != nil {
		return "", fmt.Errorf("base64 decode key: %w", err)
	}

	encrypted, err := EncryptECBMode(key, []byte(text))
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(encrypted), nil
}

func Decrypt(keyStr string, text string) (string, error) {
	key, err := base64.RawStdEncoding.DecodeString(keyStr)
	if err != nil {
		return "", err
	}

	text = Base64URLSafe(text)
	ciphertext, err := base64.RawStdEncoding.DecodeString(text)
	if err != nil {
		return "", err
	}

	decrypted, err := DecryptECBMode(key, ciphertext)
	if err != nil {
		return "", err
	}

	return string(decrypted), nil
}

func Base64URLSafe(text string) string {
	text = strings.ReplaceAll(text, "-", "+")
	text = strings.ReplaceAll(text, "_", "/")
	return text
}

// PKCS5Padding PKCS5填充
func PKCS5Padding(plainText []byte, blockSize int) []byte {
	padding := blockSize - (len(plainText) % blockSize)
	padText := bytes.Repeat([]byte{byte(padding)}, padding)
	newText := append(plainText, padText...)
	return newText
}

// PKCS5UnPadding PKCS5去填充
func PKCS5UnPadding(plainText []byte, blockSize int) ([]byte, error) {
	length := len(plainText)
	number := int(plainText[length-1])
	if number >= length || number > blockSize {
		return nil, ErrPaddingSize
	}
	return plainText[:length-number], nil
}

// EncryptECBMode AES128-ECB模式加密
func EncryptECBMode(key, plainText []byte) (encrypted []byte, err error) {
	if len(plainText) == 0 {
		return plainText, nil
	}
	if len(key) != 16 { // AES-128
		return nil, ErrKeyLengthSixteen
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	// 将原文填充至块size的整数倍
	bs := block.BlockSize()
	paddingText := PKCS5Padding(plainText, bs)

	// 分块加密 待加密内容长度须为块长度的整数倍
	if len(paddingText)%bs != 0 {
		return nil, ErrTextNotMultiBlockSize
	}
	encrypted = make([]byte, len(paddingText))
	for i := 0; i+bs <= len(paddingText); i += bs {
		block.Encrypt(encrypted[i:i+bs], paddingText[i:i+bs])
	}
	return
}

// DecryptECBMode AES128-ECB模式解密
func DecryptECBMode(key, encrypted []byte) (decrypted []byte, err error) {
	if len(encrypted) == 0 {
		return encrypted, nil
	}
	if len(key) != 16 {
		return nil, ErrKeyLengthSixteen
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	// 分块解密
	bs := block.BlockSize()
	if len(encrypted)%bs != 0 {
		return nil, ErrTextNotMultiBlockSize
	}
	decrypted = make([]byte, len(encrypted))
	for i := 0; i+bs <= len(encrypted); i += bs {
		block.Decrypt(decrypted[i:i+bs], encrypted[i:i+bs])
	}

	// 解填充
	return PKCS5UnPadding(decrypted, bs)
}

// HiEncrypt 如流消息加密
func HiEncrypt(base64Key string, plainText string) (base64Encrypted string, err error) {
	key, err := base64.RawStdEncoding.DecodeString(base64Key)
	if err != nil {
		return "", fmt.Errorf("base64 decode key: %w", err)
	}
	encrypted, err := EncryptECBMode(key, []byte(plainText))
	return base64.RawURLEncoding.EncodeToString(encrypted), err
}

// HiDecrypt 如流消息解密
func HiDecrypt(base64Key string, base64Encrypted string) (decrypted string, err error) {
	key, err := base64.RawStdEncoding.DecodeString(base64Key)
	if err != nil {
		return "", fmt.Errorf("base64 decode key: %w", err)
	}
	encrypted, err := base64.RawURLEncoding.DecodeString(base64Encrypted)
	if err != nil {
		return "", err
	}
	dec, err := DecryptECBMode(key, encrypted)
	return string(dec), err
}
