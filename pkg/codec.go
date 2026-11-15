package pkg

import (
	"github.com/PaperCodeDevs/Unpkg/pkg/lz4"
	"github.com/PaperCodeDevs/Unpkg/pkg/server"
	"github.com/PaperCodeDevs/Unpkg/pkg/xxh32"
	"github.com/PaperCodeDevs/Unpkg/pkg/xxtea"
	"github.com/PaperCodeDevs/Unpkg/pkg/zip"
)

const ZipLocalMagic = zip.ZipLocalMagic

const RainbowNameSeed = xxh32.RainbowNameSeed

type ZipEntry = zip.ZipEntry

type ZipKeys = zip.ZipKeys

var ErrServerListKey = server.ErrServerListKey

var (
	DecryptServerList = server.DecryptServerList
	EncryptServerList = server.EncryptServerList
)

func DecompressLZ4Block(src []byte, maxSize int) ([]byte, error) {
	return lz4.Decompress(src, maxSize)
}

func DecodeWrapped(b []byte) ([]byte, bool) {
	return lz4.DecodeWrapped(b)
}

func IsWrapped(b []byte) bool {
	return lz4.IsWrapped(b)
}

func XXH32(b []byte, seed uint32) uint32 {
	return xxh32.XXH32(b, seed)
}

func RainbowNameHash(s string) uint32 {
	return xxh32.RainbowNameHash(s)
}

func DecryptXXTEAUnzip(b64 []byte, key []byte) ([]byte, error) {
	return xxtea.DecryptXXTEAUnzip(b64, key)
}

func EncryptXXTEA(data []byte, key []byte, includeLength bool) []byte {
	return xxtea.EncryptXXTEA(data, key, includeLength)
}

func DecryptXXTEA(data []byte, key []byte, includeLength bool) []byte {
	return xxtea.DecryptXXTEA(data, key, includeLength)
}

func ScanZipEntries(data []byte) []ZipEntry {
	return zip.ScanZipEntries(data)
}

func DecryptZipCrypto(cipher []byte, k0, k1, k2 uint32) []byte {
	return zip.DecryptZipCrypto(cipher, k0, k1, k2)
}

func EncryptZipCrypto(plain []byte, k0, k1, k2 uint32) []byte {
	return zip.EncryptZipCrypto(plain, k0, k1, k2)
}

func RawDeflate(src []byte) ([]byte, error) {
	return zip.RawDeflate(src)
}

func RawInflate(src []byte) ([]byte, error) {
	return zip.RawInflate(src)
}

func ExtractZipEntry(data []byte, e ZipEntry, keys ZipKeys) ([]byte, error) {
	return zip.ExtractZipEntry(data, e, keys)
}

func VerifyZipEntry(body []byte, e ZipEntry) (lenOK, crcOK bool) {
	return zip.VerifyZipEntry(body, e)
}
