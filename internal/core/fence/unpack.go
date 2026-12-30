package fence

// The bound on a bundle's size is on its packed bytes, which may unpack to a
// thousand times as much. So its pack is read before git is given it: each
// object says how large it is, and a delta how large an object it makes.

import (
	"bufio"
	"compress/zlib"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

// The kinds of object a pack holds.
const (
	packCommit, packTree, packBlob, packTag = 1, 2, 3, 4
	packOfsDelta, packRefDelta              = 6, 7
)

// boundUnpacked refuses the bundle at path where what its pack holds comes to
// more than bound bytes. It resolves no delta.
func boundUnpacked(ctx context.Context, path, format string, bound int64) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	over, err := packOver(ctx, bufio.NewReaderSize(f, 1<<16), format, bound)
	switch {
	case ctx.Err() != nil:
		return fmt.Errorf("the bundle's pack was not read in time: %w", ctx.Err())
	case err != nil:
		return fmt.Errorf("the bundle's pack does not read: %w", err)
	case over:
		return fmt.Errorf("the bundle unpacks to more than %d bytes", bound)
	}
	return nil
}

func packOver(ctx context.Context, r *bufio.Reader, format string, bound int64) (bool, error) {
	// The bundle's own lines end at the first empty one.
	for whole := true; ; {
		line, err := r.ReadSlice('\n')
		if whole && string(line) == "\n" {
			break
		}
		whole = !errors.Is(err, bufio.ErrBufferFull)
		if err != nil && whole {
			return false, err
		}
	}
	var head [12]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return false, err
	}
	if string(head[:4]) != "PACK" {
		return false, errors.New("no pack follows the bundle's lines")
	}
	base := int64(20)
	if format == "sha256" {
		base = 32
	}
	var z io.ReadCloser
	left := bound
	for range binary.BigEndian.Uint32(head[8:]) {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		first, err := r.ReadByte()
		if err != nil {
			return false, err
		}
		kind, size := first>>4&7, int64(first&0x0f)
		for shift, c := 4, first; c&0x80 != 0; shift += 7 {
			if c, err = r.ReadByte(); err != nil {
				return false, err
			}
			if shift > 53 {
				return true, nil
			}
			size |= int64(c&0x7f) << shift
		}
		switch kind {
		case packCommit, packTree, packBlob, packTag:
		case packOfsDelta:
			for c := byte(0x80); c&0x80 != 0; {
				if c, err = r.ReadByte(); err != nil {
					return false, err
				}
			}
		case packRefDelta:
			if _, err := io.CopyN(io.Discard, r, base); err != nil {
				return false, err
			}
		default:
			return false, fmt.Errorf("an object of unknown kind %d", kind)
		}
		if size > left {
			return true, nil
		}
		left -= size
		if z == nil {
			z, err = zlib.NewReader(r)
		} else {
			err = z.(zlib.Resetter).Reset(r, nil)
		}
		if err != nil {
			return false, err
		}
		body := bufio.NewReader(io.LimitReader(z, size+1))
		read := int64(0)
		if kind == packOfsDelta || kind == packRefDelta {
			// A delta begins with the size of its base and of what it makes.
			counted := &countingByteReader{r: body}
			if _, err := binary.ReadUvarint(counted); err != nil {
				return false, err
			}
			made, err := binary.ReadUvarint(counted)
			if err != nil {
				return false, err
			}
			if made > uint64(left) {
				return true, nil
			}
			left -= int64(made)
			read = counted.n
		}
		n, err := io.Copy(io.Discard, body)
		if err != nil {
			return false, err
		}
		if read+n != size {
			return false, errors.New("an object is not the size it says")
		}
	}
	return false, nil
}

// countingByteReader counts the bytes read through it.
type countingByteReader struct {
	r io.ByteReader
	n int64
}

func (c *countingByteReader) ReadByte() (byte, error) {
	b, err := c.r.ReadByte()
	if err == nil {
		c.n++
	}
	return b, err
}
