package guard

import (
	"path"
	"path/filepath"
	"strings"
)

// cpio, pax and 7z write trees the way tar and unzip do: a tree of names no
// line fixes in a directory, which tar's and unzip's readers place the same.

// pipedNames is the names a single printf or echo pipes into the command at s,
// where the line fixes them.
func pipedNames(s segment) []string {
	l := s.piped.list
	if l == nil || !stdinFed(s) || s.piped.hi-s.piped.lo != 1 || s.piped.hi > len(l.segs) {
		return nil
	}
	p := l.segs[s.piped.hi-1]
	if len(p.tokens) == 0 || len(p.redirects) > 0 {
		return nil
	}
	if from := path.Base(p.tokens[0]); from != "printf" && from != "echo" {
		return nil
	}
	ends := strings.NewReplacer(`\n`, " ", `\r`, " ", `\t`, " ")
	var names []string
	for _, t := range p.tokens[1:] {
		if isUnknown(t) || strings.ContainsRune(t, varMark) {
			return nil
		}
		if t != "-n" {
			names = append(names, strings.Fields(ends.Replace(t))...)
		}
	}
	return names
}

// cwdTree is a tree of names no line fixes landing in the directory the
// command runs in.
func (w writerArgs) cwdTree() writeTarget {
	return asTreeIn(w.dirTarget(nil))
}

// cpioTargets is what cpio writes: with -p (pass-through) each name read from
// standard input is copied into the last operand's directory; with -i
// (extract) a tree lands in the folder -D names or the one it runs in, and a
// listing or standard output takes none; with -o (create) the archive file -O
// or -F names.
func (w writerArgs) cpioTargets() []writeTarget {
	toks := w.s.tokens
	var pass, extract, create, list bool
	var into *optVal // -D or --directory
	var archives []optVal
	var operands []int
	for i := w.from; i < len(toks); i++ {
		t := toks[i]
		name, _, glued := strings.Cut(t, "=")
		// A long option is matched by the prefixes that name it, as tar's are.
		long := func(full string) bool { return len(name) >= len("--dir") && strings.HasPrefix(full, name) }
		switch {
		case long("--pass-through"):
			pass = true
		case long("--extract"):
			extract = true
		case long("--create"):
			create = true
		case t == "--list" || t == "--to-stdout":
			list = true
		case glued && long("--file"):
			archives = append(archives, optVal{idx: i, skip: len(name) + 1, ok: true})
		case long("--file") && i+1 < len(toks):
			i++
			archives = append(archives, optVal{idx: i, ok: true})
		case glued && long("--directory"):
			into = &optVal{idx: i, skip: len(name) + 1, ok: true}
		case long("--directory") && i+1 < len(toks):
			i++
			into = &optVal{idx: i, ok: true}
		case strings.HasPrefix(t, "--"):
		case strings.HasPrefix(t, "-") && len(t) > 1:
			for j := 1; j < len(t); j++ {
				switch c := t[j]; {
				case c == 'p':
					pass = true
				case c == 'i':
					extract = true
				case c == 'o':
					create = true
				case c == 't':
					list = true
				case strings.IndexByte("OFIRHCEMD", c) >= 0:
					v := optVal{}
					switch {
					case j+1 < len(t):
						v = optVal{idx: i, skip: j + 1, ok: true}
					case i+1 < len(toks):
						i++
						v = optVal{idx: i, ok: true}
					}
					switch c {
					case 'O', 'F':
						archives = append(archives, v)
					case 'D':
						into = &v
					}
					j = len(t)
				}
			}
		default:
			operands = append(operands, i)
		}
	}
	var out []writeTarget
	switch {
	case pass && len(operands) > 0:
		out = append(out, asTreeIn(w.at(operands[len(operands)-1])))
	case pass:
		out = append(out, unplacedWrite(""))
	case extract && list:
	case extract && into != nil:
		out = append(out, asTreeIn(w.valueOf(*into)))
	case extract:
		out = append(out, w.cwdTree())
	}
	if pass && into != nil && len(operands) > 0 {
		// A relative destination is also read under the folder -D names.
		dest := toks[operands[len(operands)-1]]
		if under := w.valueOf(*into); under.ok && !strings.HasPrefix(dest, "/") && !strings.HasPrefix(dest, "~") &&
			!isUnknown(dest) && !strings.ContainsRune(dest, varMark) {
			under.path = filepath.Join(under.path, dest)
			out = append(out, asTreeIn(under))
		}
	}
	if create || extract {
		for _, v := range archives {
			if create && v.ok {
				out = append(out, w.valueOf(v))
			}
		}
	}
	return out
}

// paxTargets is what pax writes: with -r and -w a copy of each operand into
// the last one's directory, with -r alone a tree in the directory it runs in,
// with -w alone the archive -f names.
func (w writerArgs) paxTargets() []writeTarget {
	p := paxRead(w.s.tokens, w.from)
	read, write, renamed, archive, operands := p.read, p.write, p.renamed, p.archive, p.operands
	return w.paxPlace(read, write, renamed, archive, operands)
}

// paxPlan is what a pax command line says.
type paxPlan struct {
	read, write, renamed, linked bool
	archive                      optVal
	operands                     []int
}

// paxRead reads the options of the pax command whose words begin at from.
func paxRead(toks []string, from int) paxPlan {
	var read, write, renamed, linked bool
	var archive optVal
	var operands []int
	for i := from; i < len(toks); i++ {
		t := toks[i]
		switch {
		case t == "--":
			for i++; i < len(toks); i++ {
				operands = append(operands, i)
			}
		case strings.HasPrefix(t, "-") && len(t) > 1:
			for j := 1; j < len(t); j++ {
				c := t[j]
				switch {
				case c == 'r':
					read = true
				case c == 'w':
					write = true
				case c == 'l':
					linked = true
				case strings.IndexByte("fspxbBTUGEoDWXV", c) >= 0:
					v := optVal{}
					switch {
					case j+1 < len(t):
						v = optVal{idx: i, skip: j + 1, ok: true}
					case i+1 < len(toks):
						i++
						v = optVal{idx: i, ok: true}
					}
					if c == 'f' {
						archive = v
					}
					if c == 's' {
						renamed = true // a substitution can name any path
					}
					j = len(t)
				}
			}
		default:
			operands = append(operands, i)
		}
	}
	return paxPlan{read: read, write: write, renamed: renamed, linked: linked, archive: archive, operands: operands}
}

// paxPlace is the targets of a pax plan.
func (w writerArgs) paxPlace(read, write, renamed bool, archive optVal, operands []int) []writeTarget {
	var out []writeTarget
	switch {
	case read && write && len(operands) > 0:
		out = append(out, asTreeIn(w.at(operands[len(operands)-1])))
	case read && write:
		out = append(out, unplacedWrite(""))
	case read:
		out = append(out, w.cwdTree())
	case write && archive.ok:
		out = append(out, w.valueOf(archive))
	}
	if renamed && read {
		out = append(out, anywhere())
	}
	return out
}

// sevenZipTargets is what 7z writes: x and e unpack a tree into the directory
// -o names (glued on) or the one it runs in, or with -so to standard output;
// a, u and d change the archive the first operand after the command names.
func (w writerArgs) sevenZipTargets() []writeTarget {
	toks := w.s.tokens
	command := ""
	var archive int = -1
	var dir *optVal
	spf, piped := false, false
	for i := w.from; i < len(toks); i++ {
		t := toks[i]
		switch {
		case strings.HasPrefix(t, "-spf"):
			spf = true // members keep their full paths: any landing place
		case t == "-so":
			piped = true // the members go to standard output
		case strings.HasPrefix(t, "-o") && len(t) > 2:
			dir = &optVal{idx: i, skip: 2, ok: true}
		case strings.HasPrefix(t, "-"):
		case command == "":
			command = t
		case archive < 0:
			archive = i
		}
	}
	switch command {
	case "x", "e":
		if piped {
			return nil
		}
		if spf {
			return []writeTarget{anywhere()}
		}
		if dir != nil {
			return []writeTarget{asTreeIn(w.valueOf(*dir))}
		}
		return []writeTarget{w.cwdTree()}
	case "a", "u", "d", "rn":
		if archive >= 0 {
			return []writeTarget{w.at(archive)}
		}
	}
	return nil
}
