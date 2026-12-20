package unit3d

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"strconv"
)

var errBadTorrent = errors.New("invalid .torrent file")

// InfoHash returns the v1 info hash (SHA-1 of the bencoded "info"
// dictionary) of a .torrent file.
func InfoHash(data []byte) (string, error) {
	info, err := infoDict(data)
	if err != nil {
		return "", err
	}
	sum := sha1.Sum(info)
	return hex.EncodeToString(sum[:]), nil
}

// infoDict returns the bencoded "info" dictionary of a .torrent file.
func infoDict(data []byte) ([]byte, error) {
	if len(data) == 0 || data[0] != 'd' {
		return nil, errBadTorrent
	}
	i := 1
	for i < len(data) && data[i] != 'e' {
		key, next, err := bstring(data, i)
		if err != nil {
			return nil, err
		}
		end, err := skip(data, next, 0)
		if err != nil {
			return nil, err
		}
		if key == "info" {
			if data[next] != 'd' {
				return nil, errBadTorrent
			}
			return data[next:end], nil
		}
		i = end
	}
	return nil, errors.New("the .torrent file has no info dictionary")
}

// bstring reads the byte string starting at i and returns it with the
// index right after it.
func bstring(b []byte, i int) (string, int, error) {
	colon := i
	for colon < len(b) && b[colon] >= '0' && b[colon] <= '9' {
		colon++
	}
	if colon == i || colon >= len(b) || b[colon] != ':' {
		return "", 0, errBadTorrent
	}
	n, err := strconv.Atoi(string(b[i:colon]))
	if err != nil || n > len(b)-colon-1 {
		return "", 0, errBadTorrent
	}
	start := colon + 1
	return string(b[start : start+n]), start + n, nil
}

// skip returns the index right after the bencoded value starting at i.
func skip(b []byte, i, depth int) (int, error) {
	if i >= len(b) || depth > 64 {
		return 0, errBadTorrent
	}
	switch c := b[i]; {
	case c == 'i':
		for j := i + 1; j < len(b); j++ {
			if b[j] == 'e' {
				return j + 1, nil
			}
		}
		return 0, errBadTorrent
	case c == 'l' || c == 'd':
		j := i + 1
		for j < len(b) && b[j] != 'e' {
			next, err := skip(b, j, depth+1)
			if err != nil {
				return 0, err
			}
			j = next
		}
		if j >= len(b) {
			return 0, errBadTorrent
		}
		return j + 1, nil
	case c >= '0' && c <= '9':
		_, next, err := bstring(b, i)
		return next, err
	default:
		return 0, errBadTorrent
	}
}

// TorrentContent returns what a .torrent file holds: the name of its
// content (the folder, or the file of a torrent of one file, as a client
// saves it) and the sizes of its files.
func TorrentContent(data []byte) (string, []int64, error) {
	info, err := infoDict(data)
	if err != nil {
		return "", nil, err
	}
	var name string
	var files []int64
	i := 1
	for i < len(info) && info[i] != 'e' {
		key, next, err := bstring(info, i)
		if err != nil {
			return "", nil, err
		}
		end, err := skip(info, next, 0)
		if err != nil {
			return "", nil, err
		}
		switch key {
		case "name":
			if name, _, err = bstring(info, next); err != nil {
				return "", nil, err
			}
		case "length":
			n, err := bint(info, next)
			if err != nil {
				return "", nil, err
			}
			files = append(files, n)
		case "files":
			if info[next] != 'l' {
				return "", nil, errBadTorrent
			}
			for j := next + 1; j < end-1; {
				n, after, err := fileLength(info, j)
				if err != nil {
					return "", nil, err
				}
				files = append(files, n)
				j = after
			}
		}
		i = end
	}
	if name == "" {
		return "", nil, errBadTorrent
	}
	return name, files, nil
}

// fileLength reads the dictionary of a file of a torrent starting at i:
// its "length", and the index right after it.
func fileLength(b []byte, i int) (int64, int, error) {
	if b[i] != 'd' {
		return 0, 0, errBadTorrent
	}
	var n int64 = -1
	j := i + 1
	for j < len(b) && b[j] != 'e' {
		key, next, err := bstring(b, j)
		if err != nil {
			return 0, 0, err
		}
		if key == "length" {
			if n, err = bint(b, next); err != nil {
				return 0, 0, err
			}
		}
		if j, err = skip(b, next, 0); err != nil {
			return 0, 0, err
		}
	}
	if j >= len(b) || n < 0 {
		return 0, 0, errBadTorrent
	}
	return n, j + 1, nil
}

// bint reads the bencoded integer starting at i.
func bint(b []byte, i int) (int64, error) {
	if i >= len(b) || b[i] != 'i' {
		return 0, errBadTorrent
	}
	for j := i + 1; j < len(b); j++ {
		if b[j] == 'e' {
			n, err := strconv.ParseInt(string(b[i+1:j]), 10, 64)
			if err != nil {
				return 0, errBadTorrent
			}
			return n, nil
		}
	}
	return 0, errBadTorrent
}
