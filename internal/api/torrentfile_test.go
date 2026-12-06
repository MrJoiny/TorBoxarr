package api

import (
	"crypto/sha1"
	"encoding/hex"
	"testing"
)

func TestTorrentInfoHash(t *testing.T) {
	info := "d6:lengthi12345e4:name8:test.bin12:piece lengthi16384e6:pieces20:aaaaaaaaaaaaaaaaaaaae"
	sum := sha1.Sum([]byte(info))
	want := hex.EncodeToString(sum[:])

	cases := map[string]string{
		"info only":              "d4:info" + info + "e",
		"keys before and after":  "d8:announce20:http://tracker/a/b/c13:creation datei1700000000e4:info" + info + "7:comment3:abce",
		"nested lists and dicts": "d13:announce-listll3:abcel3:defee4:info" + info + "e",
	}
	for name, torrent := range cases {
		if got := torrentInfoHash([]byte(torrent)); got != want {
			t.Errorf("%s: torrentInfoHash = %q, want %q", name, got, want)
		}
	}
}

func TestTorrentInfoHash_Invalid(t *testing.T) {
	cases := map[string]string{
		"empty":                     "",
		"not a dict":                "l4:infoe",
		"no info key":               "d8:announce3:abce",
		"truncated":                 "d4:infod6:lengthi1e",
		"bad string length":         "d4:info99:abce",
		"info not a dict":           "d4:info3:abce",
		"v2 only (no pieces)":       "d4:infod12:meta versioni2e4:name1:xee",
		"html error page":           "<html>not found</html>",
		"v2 with file named pieces": "d4:infod9:file treed6:piecesd0:d6:lengthi1eeee12:meta versioni2e4:name1:xee",
	}
	for name, torrent := range cases {
		if got := torrentInfoHash([]byte(torrent)); got != "" {
			t.Errorf("%s: torrentInfoHash = %q, want empty", name, got)
		}
	}
}
