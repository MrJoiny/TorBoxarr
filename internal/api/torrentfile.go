package api

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"strconv"
)

var errInvalidBencode = errors.New("invalid bencode")

// torrentInfoHash returns the BitTorrent v1 info-hash (lowercase hex SHA-1 of
// the bencoded info dictionary) of a .torrent file. Arr apps compute the same
// hash when they hand a torrent file to qBittorrent and later look the
// download up by it. Pure v2 torrents have no v1 hash; for them, and for
// anything that does not parse, it returns "".
func torrentInfoHash(data []byte) string {
	info, ok := bencodeDictValue(data, "info")
	if !ok || len(info) == 0 || info[0] != 'd' {
		return ""
	}
	if _, ok := bencodeDictValue(info, "pieces"); !ok {
		return "" // pure v2 torrent: no v1 piece hashes, no v1 info-hash
	}
	sum := sha1.Sum(info)
	return hex.EncodeToString(sum[:])
}

// bencodeDictValue returns the raw bencoded value stored under key in the
// dictionary that data consists of.
func bencodeDictValue(data []byte, key string) ([]byte, bool) {
	if len(data) == 0 || data[0] != 'd' {
		return nil, false
	}
	pos := 1
	for pos < len(data) && data[pos] != 'e' {
		k, next, err := bencodeString(data, pos)
		if err != nil {
			return nil, false
		}
		end, err := bencodeSkip(data, next, 0)
		if err != nil {
			return nil, false
		}
		if string(k) == key {
			return data[next:end], true
		}
		pos = end
	}
	return nil, false
}

// bencodeString parses a byte string ("<len>:<data>") starting at pos and
// returns its content and the position after it.
func bencodeString(data []byte, pos int) ([]byte, int, error) {
	colon := bytes.IndexByte(data[pos:], ':')
	if colon <= 0 {
		return nil, 0, errInvalidBencode
	}
	n, err := strconv.Atoi(string(data[pos : pos+colon]))
	if err != nil || n < 0 {
		return nil, 0, errInvalidBencode
	}
	start := pos + colon + 1
	if n > len(data)-start {
		return nil, 0, errInvalidBencode
	}
	return data[start : start+n], start + n, nil
}

// bencodeSkip returns the position directly after the value starting at pos.
func bencodeSkip(data []byte, pos, depth int) (int, error) {
	if pos >= len(data) || depth > 64 {
		return 0, errInvalidBencode
	}
	switch c := data[pos]; {
	case c == 'i':
		end := bytes.IndexByte(data[pos:], 'e')
		if end < 2 {
			return 0, errInvalidBencode
		}
		return pos + end + 1, nil
	case c == 'l' || c == 'd':
		pos++
		for pos < len(data) && data[pos] != 'e' {
			if c == 'd' {
				_, next, err := bencodeString(data, pos)
				if err != nil {
					return 0, err
				}
				pos = next
			}
			next, err := bencodeSkip(data, pos, depth+1)
			if err != nil {
				return 0, err
			}
			pos = next
		}
		if pos >= len(data) {
			return 0, errInvalidBencode
		}
		return pos + 1, nil
	case c >= '0' && c <= '9':
		_, next, err := bencodeString(data, pos)
		return next, err
	default:
		return 0, errInvalidBencode
	}
}
