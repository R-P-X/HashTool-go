package main

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"hash"
	"hash/crc32"
	"hash/crc64"

	"golang.org/x/crypto/blake2b"
	"golang.org/x/crypto/sha3"
	"lukechampine.com/blake3"
	"github.com/cespare/xxhash/v2"
	"github.com/jzelinskie/whirlpool"
	"github.com/spaolacci/murmur3"
	"github.com/zeebo/xxh3"
)

type algoDef struct {
	Name    string
	Factory func() hash.Hash
}

var algorithms = []algoDef{
	{Name: "SHA-256", Factory: func() hash.Hash { return sha256.New() }},
	{Name: "SHA-512", Factory: func() hash.Hash { return sha512.New() }},
	{Name: "MD5", Factory: func() hash.Hash { return md5.New() }},
	{Name: "SHA-1", Factory: func() hash.Hash { return sha1.New() }},
	{Name: "SHA3-256", Factory: func() hash.Hash { return sha3.New256() }},
	{Name: "SHA3-512", Factory: func() hash.Hash { return sha3.New512() }},
	{Name: "BLAKE2b-512", Factory: func() hash.Hash {
		h, _ := blake2b.New512(nil)
		return h
	}},
	{Name: "BLAKE3-256", Factory: func() hash.Hash {
		return blake3.New(32, nil)
	}},
	{Name: "CRC32 (IEEE)", Factory: func() hash.Hash {
		return crc32.New(crc32Table)
	}},
	{Name: "CRC64 (ECMA-182)", Factory: func() hash.Hash {
		return crc64.New(crc64Table)
	}},
	{Name: "xxHash64", Factory: func() hash.Hash {
		return &xxHashWrapper{xxhash.New()}
	}},
	{Name: "xxH3-64", Factory: func() hash.Hash {
		return xxh3.New()
	}},
	{Name: "MurmurHash3-128", Factory: func() hash.Hash {
		return &murmurWrapper{murmur3.New128()}
	}},
	{Name: "Keccak-256", Factory: func() hash.Hash {
		return sha3.NewLegacyKeccak256()
	}},
	{Name: "Whirlpool", Factory: func() hash.Hash { return whirlpool.New() }},
}

var (
	crc32Table = crc32.MakeTable(crc32.IEEE)
	crc64Table = crc64.MakeTable(crc64.ECMA)
)

type xxHashWrapper struct{ h *xxhash.Digest }
func (x *xxHashWrapper) Write(p []byte) (int, error) { return x.h.Write(p) }
func (x *xxHashWrapper) Sum(b []byte) []byte          { return x.h.Sum(b) }
func (x *xxHashWrapper) Reset()                       { x.h.Reset() }
func (x *xxHashWrapper) Size() int                    { return x.h.Size() }
func (x *xxHashWrapper) BlockSize() int               { return x.h.BlockSize() }

type murmurWrapper struct{ h hash.Hash }
func (m *murmurWrapper) Write(p []byte) (int, error) { return m.h.Write(p) }
func (m *murmurWrapper) Sum(b []byte) []byte          { return m.h.Sum(b) }
func (m *murmurWrapper) Reset()                       { m.h.Reset() }
func (m *murmurWrapper) Size() int                    { return m.h.Size() }
func (m *murmurWrapper) BlockSize() int               { return m.h.BlockSize() }

type fileResult struct {
	path string
	hash string
	err  error
}