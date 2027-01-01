package runner

// gateorders_test.go holds what a launch served the load gate may read of it
// (spc-2610161751056096, steps 10 and 16).

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// Nothing in the gate directory that a served launch may read names the
// checkout abcd runs in: the order to the waiter abcd starts for it lies in a
// folder no launch is given.
func TestNothingInTheGateFolderALaunchReadsNamesAbcdsCheckout(t *testing.T) {
	inOwnRepository(t)
	bin, _ := standInGate(t)
	args := map[int][]string{7001: {"implement", "load", "--asking=wait"}}
	gateTable(t, func() []machineload.Proc {
		return []machineload.Proc{gateProc(gateRoot, 1, time.Hour), gateProc(7001, gateRoot, time.Minute)}
	}, args)
	s := served(t, bin)
	if s.own == "" {
		t.Fatalf("the server found no checkout: %s", s.unheld)
	}
	id := askAs(t, s, args, 7001, waitRequest)
	openAt(t, s, id)
	read := 0
	err := filepath.WalkDir(filepath.Join(s.Dir(), "answer"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		read++
		raw, err := os.ReadFile(p)
		if strings.Contains(string(raw), s.own) {
			t.Errorf("%s names the checkout: %s", p, raw)
		}
		return err
	})
	if err != nil || read == 0 {
		t.Fatalf("%d files read: %v", read, err)
	}
	if _, err := os.Lstat(filepath.Join(s.Dir(), "order", id, "order.json")); errors.Is(err, fs.ErrNotExist) {
		t.Errorf("no order lies in the orders' folder: %v", err)
	}
}
