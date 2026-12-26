package landreview

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/intentdriven/abcd/internal/core/capture"
)

// mask.go decides which lines of a text leave as a placeholder. Each string a
// scan reported, whichever text it read, is sought in every text the request is
// built from, and a line that holds one goes whole. The strings are sought all
// at once, in time that grows with the text and not with how many there are.

const (
	maskedSecret = "[redacted-secret]"
	// minSought is the fewest letters and digits a reported string holds to be
	// sought in other lines. A brace or a quote mark of a match over several
	// lines is blanked where it was found and nowhere else.
	minSought = 4
	// maxSoughtBytes bounds the strings sought, all together.
	maxSoughtBytes = 1 << 20
)

// secrets is the strings the scans reported, and the machine that seeks them
// (Aho-Corasick: a trie of the strings, each node knowing where to carry on
// when the next byte has no child).
type secrets struct {
	sought map[string]bool
	size   int
	// next is the trie's edges, keyed by node and byte; fail and hit are by
	// node. All three are made on the first search and dropped by note.
	next map[uint64]int32
	fail []int32
	hit  []bool
}

// note adds what one scan reported.
func (s *secrets) note(found capture.Secrets) error {
	if s.sought == nil {
		s.sought = map[string]bool{}
	}
	for _, v := range slices.Concat(found.Values, found.KeyLines) {
		v = strings.TrimSpace(v)
		weight := 0
		for _, r := range v {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				weight++
			}
		}
		if weight < minSought || s.sought[v] {
			continue
		}
		if s.size += len(v); s.size > maxSoughtBytes {
			return fmt.Errorf("the scanner reports over %d KB of secrets, too much to clear", maxSoughtBytes/1024)
		}
		s.sought[v], s.next = true, nil
	}
	return nil
}

func edge(node int32, b byte) uint64 { return uint64(node)<<8 | uint64(b) }

// build makes the trie and the fail links, breadth first.
func (s *secrets) build() {
	s.next, s.fail, s.hit = map[uint64]int32{}, []int32{0}, []bool{false}
	labels := [][]byte{nil}
	for v := range s.sought {
		node := int32(0)
		for i := range len(v) {
			child, ok := s.next[edge(node, v[i])]
			if !ok {
				child = int32(len(s.fail))
				s.next[edge(node, v[i])] = child
				labels[node] = append(labels[node], v[i])
				labels = append(labels, nil)
				s.fail, s.hit = append(s.fail, 0), append(s.hit, false)
			}
			node = child
		}
		s.hit[node] = true
	}
	queue := []int32{0}
	for at := 0; at < len(queue); at++ {
		node := queue[at]
		for _, b := range labels[node] {
			child := s.next[edge(node, b)]
			if node != 0 {
				s.fail[child] = s.step(s.fail[node], b)
				s.hit[child] = s.hit[child] || s.hit[s.fail[child]]
			}
			queue = append(queue, child)
		}
	}
}

// step is the node reached from node by b.
func (s *secrets) step(node int32, b byte) int32 {
	for {
		if child, ok := s.next[edge(node, b)]; ok {
			return child
		}
		if node == 0 {
			return 0
		}
		node = s.fail[node]
	}
}

// covered is the 1-based lines of text to blank: those numbered in own, which
// the scan of this text found, and each that holds a sought string.
func (s *secrets) covered(ctx context.Context, text string, own []int) (map[int]bool, error) {
	drop := map[int]bool{}
	for _, n := range own {
		drop[n] = true
	}
	if s.next == nil {
		s.build()
	}
	n := 0
	for line := range strings.SplitSeq(text, "\n") {
		if n%256 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		n++
		node := int32(0)
		for i := range len(line) {
			if node = s.step(node, line[i]); s.hit[node] {
				drop[n] = true
				break
			}
		}
	}
	return drop, nil
}
