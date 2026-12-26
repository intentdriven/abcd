package landreview

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/capture"
)

// mask.go is the last look over a request. The scanner masks what it finds in
// it, span by span, and cannot mask what it does not recognise where it stands;
// so a string that any scan of the material reported, and that is still
// readable afterwards, ends the review. The strings are sought all at once, in
// time that grows with the text and not with how many there are.

const (
	// minValue and minKeyLine are the shortest reported value and line of a
	// private key's body that are sought, so that no short word refuses a
	// review.
	minValue   = 8
	minKeyLine = 16
	// maxSoughtBytes bounds the strings sought, all together.
	maxSoughtBytes = 1 << 20
)

// scannerPlaceholder is what the scanner writes where it masked by name. No
// reported string is sought inside one.
var scannerPlaceholder = regexp.MustCompile(`\[redacted-[^\]\n]*\]|<RP-SESSION-UUID-REDACTED>|<github-userid>@users\.noreply\.github\.com`)

// secrets is the strings the scans reported, each with the name of the text the
// first scan to report it read, and the machine that seeks them (Aho-Corasick:
// a trie of the strings, each node knowing where to carry on when the next byte
// has no child).
type secrets struct {
	sought map[string]int // to its place in names
	names  []func() string
	size   int
	// next is the trie's edges, keyed by node and byte; fail and hit are by
	// node, hit being 1 more than the place in names, or 0.
	next      map[uint64]int32
	fail, hit []int32
}

// note adds what one scan of the text named by name reported.
func (s *secrets) note(found capture.Secrets, name func() string) error {
	if s.sought == nil {
		s.sought = map[string]int{}
	}
	s.names = append(s.names, name)
	add := func(all []string, shortest int) error {
		for _, v := range all {
			v = strings.TrimSpace(v)
			if _, ok := s.sought[v]; ok || utf8.RuneCountInString(v) < shortest {
				continue
			}
			if s.size += len(v); s.size > maxSoughtBytes {
				return fmt.Errorf("the scanner reports over %d KB of secrets, too much to check", maxSoughtBytes/1024)
			}
			s.sought[v], s.next = len(s.names)-1, nil
		}
		return nil
	}
	if err := add(found.Values, minValue); err != nil {
		return err
	}
	return add(found.KeyLines, minKeyLine)
}

func edge(node int32, b byte) uint64 { return uint64(node)<<8 | uint64(b) }

// build makes the trie and the fail links, breadth first.
func (s *secrets) build() {
	s.next, s.fail, s.hit = map[uint64]int32{}, []int32{0}, []int32{0}
	labels := [][]byte{nil}
	for v, at := range s.sought {
		node := int32(0)
		for i := range len(v) {
			child, ok := s.next[edge(node, v[i])]
			if !ok {
				child = int32(len(s.fail))
				s.next[edge(node, v[i])] = child
				labels[node] = append(labels[node], v[i])
				labels = append(labels, nil)
				s.fail, s.hit = append(s.fail, 0), append(s.hit, 0)
			}
			node = child
		}
		s.hit[node] = int32(at) + 1
	}
	queue := []int32{0}
	for q := 0; q < len(queue); q++ {
		node := queue[q]
		for _, b := range labels[node] {
			child := s.next[edge(node, b)]
			if node != 0 {
				s.fail[child] = s.step(s.fail[node], b)
				if s.hit[child] == 0 {
					s.hit[child] = s.hit[s.fail[child]]
				}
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

// standing is the name of the text whose scan reported a string that still
// stands in masked, or nil.
func (s *secrets) standing(ctx context.Context, masked string) (func() string, error) {
	if s.next == nil {
		s.build()
	}
	// The mark left in a placeholder's place joins nothing to its neighbours.
	masked = scannerPlaceholder.ReplaceAllString(masked, "\x00")
	node := int32(0)
	for i := range len(masked) {
		if i%(64<<10) == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if node = s.step(node, masked[i]); s.hit[node] > 0 {
			return s.names[s.hit[node]-1], nil
		}
	}
	return nil, nil
}
