package cli

import (
	"context"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// launchMacOSBudget bounds the local reading: git and the kept answer alone, so
// it is spent only on a machine too loaded to answer, and then the row warns.
const launchMacOSBudget = 30 * time.Second

// launchMacOSSuite is the macOS suite's latest verdict for the checkout at root
// (iss-2612021227080192), read from what `abcd status` kept of the forge's
// answer and handed to launch's macos-suite row. The reader is the reservation
// package's, which reaches launch through the changelog, so the measurement is
// taken here, as the citation baseline and the documentation audit are. It asks
// the forge nothing (adr-38); `abcd status` does. A test replaces it.
var launchMacOSSuite = func(root string) *launch.MacOSSuitePreflight {
	ctx, cancel := context.WithTimeout(context.Background(), launchMacOSBudget)
	defer cancel()
	if top, err := gitutil.CheckoutRootContext(ctx, root, statusStore); err == nil {
		root = top
	}
	m := claim.ReadMacOSSuite(ctx, root, time.Now(), claim.Options{})
	return &launch.MacOSSuitePreflight{Kind: m.Kind, Text: m.Text}
}
