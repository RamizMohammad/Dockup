// Package backup reads and writes Dockup backup files: a gzipped tar,
// encrypted as a whole with a passphrase, holding the hub's state, its
// instance key, project logos and optionally history, logs and server files.
package backup

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// The encrypted stream: a plain header, then chunks of AES-256-GCM. Each
// chunk's nonce is its number plus a flag on the last one, and the header is
// authenticated with every chunk, so chunks cannot be reordered, dropped or
// cut off at the end without the reader noticing.
const (
	magic      = "DOCKUPB1"
	chunkSize  = 1 << 20
	iterations = 600_000
	headerLen  = len(magic) + 1 + 4 + 16 + 4
	keyKind    = 1 // header byte: 0 = passphrase, 1 = raw key (files kept on the hub)
)

var (
	// ErrPassphrase means the passphrase does not open the file.
	ErrPassphrase = errors.New("the passphrase does not open this backup")
	// ErrNotBackup means the file is not a Dockup backup.
	ErrNotBackup = errors.New("this is not a Dockup backup file")
	// ErrDamaged means the file was cut short or changed.
	ErrDamaged = errors.New("the backup file is damaged or incomplete")
)

// MinPassphrase is the shortest passphrase a backup accepts.
const MinPassphrase = 12

func deriveKey(pass string, salt []byte, iter int) ([]byte, error) {
	return pbkdf2.Key(sha256.New, pass, salt, iter, 32)
}

type sealer struct {
	w     io.Writer
	gcm   cipher.AEAD
	hdr   []byte
	buf   []byte
	n     uint64
	done  bool
	errat error
}

func nonce(n uint64, last bool) []byte {
	b := make([]byte, 12)
	binary.BigEndian.PutUint64(b, n)
	if last {
		b[8] = 1
	}
	return b
}

// NewWriter encrypts what is written to it with a key made from pass.
func NewWriter(w io.Writer, pass string) (io.WriteCloser, error) {
	if len(pass) < MinPassphrase {
		return nil, fmt.Errorf("use a passphrase of at least %d characters", MinPassphrase)
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	key, err := deriveKey(pass, salt, iterations)
	if err != nil {
		return nil, err
	}
	return newSealer(w, key, 0, iterations, salt)
}

// NewKeyWriter encrypts with a 32-byte key, for server files the hub keeps.
func NewKeyWriter(w io.Writer, key []byte) (io.WriteCloser, error) {
	return newSealer(w, key, keyKind, 0, make([]byte, 16))
}

func newSealer(w io.Writer, key []byte, kind byte, iter int, salt []byte) (*sealer, error) {
	blk, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	g, err := cipher.NewGCM(blk)
	if err != nil {
		return nil, err
	}
	hdr := make([]byte, 0, headerLen)
	hdr = append(hdr, magic...)
	hdr = append(hdr, kind)
	hdr = binary.BigEndian.AppendUint32(hdr, uint32(iter))
	hdr = append(hdr, salt...)
	hdr = binary.BigEndian.AppendUint32(hdr, chunkSize)
	if _, err := w.Write(hdr); err != nil {
		return nil, err
	}
	return &sealer{w: w, gcm: g, hdr: hdr, buf: make([]byte, 0, chunkSize)}, nil
}

func (s *sealer) Write(p []byte) (int, error) {
	if s.errat != nil {
		return 0, s.errat
	}
	n := 0
	for len(p) > 0 {
		k := copy(s.buf[len(s.buf):cap(s.buf)], p)
		s.buf = s.buf[:len(s.buf)+k]
		p, n = p[k:], n+k
		if len(s.buf) == cap(s.buf) && len(p) > 0 {
			if err := s.flush(false); err != nil {
				return n, err
			}
		}
	}
	return n, nil
}

func (s *sealer) flush(last bool) error {
	ct := s.gcm.Seal(nil, nonce(s.n, last), s.buf, s.hdr)
	var l [4]byte
	binary.BigEndian.PutUint32(l[:], uint32(len(ct)))
	if _, err := s.w.Write(l[:]); err != nil {
		s.errat = err
		return err
	}
	if _, err := s.w.Write(ct); err != nil {
		s.errat = err
		return err
	}
	s.n++
	s.buf = s.buf[:0]
	return nil
}

func (s *sealer) Close() error {
	if s.done {
		return nil
	}
	s.done = true
	if s.errat != nil {
		return s.errat
	}
	return s.flush(true)
}

type opener struct {
	r    *bufio.Reader
	gcm  cipher.AEAD
	hdr  []byte
	n    uint64
	buf  []byte
	last bool
	err  error
}

// NewReader decrypts a stream written by NewWriter.
func NewReader(r io.Reader, pass string) (io.Reader, error) {
	return newOpener(r, func(kind byte, iter int, salt []byte) ([]byte, error) {
		if kind != 0 {
			return nil, ErrNotBackup
		}
		if iter < 1 || iter > 10_000_000 {
			return nil, ErrDamaged
		}
		return deriveKey(pass, salt, iter)
	})
}

// NewKeyReader decrypts a stream written by NewKeyWriter.
func NewKeyReader(r io.Reader, key []byte) (io.Reader, error) {
	return newOpener(r, func(kind byte, _ int, _ []byte) ([]byte, error) {
		if kind != keyKind {
			return nil, ErrNotBackup
		}
		return key, nil
	})
}

func newOpener(r io.Reader, keyFor func(kind byte, iter int, salt []byte) ([]byte, error)) (*opener, error) {
	br := bufio.NewReaderSize(r, 64<<10)
	hdr := make([]byte, headerLen)
	if _, err := io.ReadFull(br, hdr); err != nil || string(hdr[:len(magic)]) != magic {
		return nil, ErrNotBackup
	}
	i := len(magic)
	kind := hdr[i]
	iter := int(binary.BigEndian.Uint32(hdr[i+1:]))
	salt := hdr[i+5 : i+21]
	if binary.BigEndian.Uint32(hdr[i+21:]) != chunkSize {
		return nil, ErrDamaged
	}
	key, err := keyFor(kind, iter, salt)
	if err != nil {
		return nil, err
	}
	blk, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	g, err := cipher.NewGCM(blk)
	if err != nil {
		return nil, err
	}
	o := &opener{r: br, gcm: g, hdr: hdr}
	// open the first chunk now, so a wrong passphrase shows at once
	if err := o.next(); err != nil {
		return nil, err
	}
	return o, nil
}

func (o *opener) next() error {
	var l [4]byte
	if _, err := io.ReadFull(o.r, l[:]); err != nil {
		return ErrDamaged
	}
	n := binary.BigEndian.Uint32(l[:])
	if n > chunkSize+uint32(o.gcm.Overhead()) {
		return ErrDamaged
	}
	ct := make([]byte, n)
	if _, err := io.ReadFull(o.r, ct); err != nil {
		return ErrDamaged
	}
	for _, last := range []bool{false, true} {
		if pt, err := o.gcm.Open(nil, nonce(o.n, last), ct, o.hdr); err == nil {
			o.buf, o.last = pt, last
			o.n++
			if last {
				if _, err := o.r.ReadByte(); err != io.EOF {
					return ErrDamaged // data after the last chunk
				}
			}
			return nil
		}
	}
	if o.n == 0 {
		return ErrPassphrase
	}
	return ErrDamaged
}

func (o *opener) Read(p []byte) (int, error) {
	for len(o.buf) == 0 {
		if o.err != nil {
			return 0, o.err
		}
		if o.last {
			return 0, io.EOF
		}
		if err := o.next(); err != nil {
			o.err = err
			return 0, err
		}
	}
	n := copy(p, o.buf)
	o.buf = o.buf[n:]
	return n, nil
}
