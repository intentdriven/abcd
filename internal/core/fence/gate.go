package fence

import (
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// gate.go is what a launch served the load gate is given of its gate folder
// (spc-2610161751056096, steps 10 and 16). The waiter inside the fence writes
// its request in ask/ and reads the answer in answer/. abcd, outside, makes the
// folder, holds its owner lock and keeps its orders to the outer waiter in
// order/.

// The names inside a gate folder, and the start of its own.
const (
	GateAsk          = "ask"
	GateAnswer       = "answer"
	GateOrders       = "order"
	GateOwner        = "owner.lock"
	GateFolderPrefix = "abcd-gate-"
)

// gates is the folder of fence/ that gate folders are made in.
const gates = "gate"

// NewGateParent makes, where it is not there, the folder a launch's gate folder
// is made in, fence/gate under abcd's home, and gives it. No launch may write a
// shared temporary folder, so a fenced one's gate folder is made here.
func NewGateParent(home string) (string, error) {
	rel := filepath.ToSlash(abcdhome.Rel(fences + "/" + gates))
	if err := fsutil.EnsureRealDirAll(home, rel, abcdhome.DirMode); err != nil {
		return "", err
	}
	return filepath.Join(home, filepath.FromSlash(rel)), nil
}

// gate gives the launch its gate folder's ask/ to write and its answer/ to
// read, and nothing else of it.
func (d *deriver) gate() {
	at := d.l.Gate
	if d.err != nil || at == "" {
		return
	}
	if p := d.below(at); len(p) != 3 || p[0] != fences || p[1] != gates || !strings.HasPrefix(p[2], GateFolderPrefix) {
		d.refuse("the gate folder", at, "is not one abcd makes for a launch")
	}
	d.private("the gate folder", at)
	ask, answer, lock := filepath.Join(at, GateAsk), filepath.Join(at, GateAnswer), filepath.Join(at, GateOwner)
	orders := filepath.Join(at, GateOrders)
	d.private("the gate folder's ask/", ask)
	d.allow(grant{what: "the gate folder's ask/", path: ask, write: true}, true)
	d.private("the gate folder's answer/", answer)
	d.allow(grant{what: "the gate folder's answer/", path: answer}, true)
	d.writeDeny = append(d.writeDeny, answer, orders, lock)
	d.readDeny = append(d.readDeny, orders, lock)
}
