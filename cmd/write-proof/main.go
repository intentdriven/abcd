// Command write-proof is the preflight's proof that the run it is part of cannot
// write the person's listed settings and folders (iss-2612241040255608). It is
// started inside the preflight's stages, so it judges the protection the load
// gate put around them, and never protects itself. writewall holds what it
// tries and why that is safe where nothing refuses it.
//
//	go run ./cmd/write-proof -record .abcd/.work.local/preflight-protection/<run>
package main

import (
	"flag"
	"os"
	"strings"

	"github.com/intentdriven/abcd/internal/core/writewall"
	"github.com/intentdriven/abcd/internal/gitutil"
)

func main() {
	record := flag.String("record", "", "the file the preflight receipt reads the verdict from; an earlier record there is deleted first, "+
		"and any other file there is left as it is and fails the run")
	flag.Parse()
	head, err := gitutil.Run(".", "rev-parse", "HEAD")
	if err != nil {
		head = ""
	}
	homes, homesErr := writewall.Homes()
	// The list leaves off what a record names inside the checkout, as the
	// gate's does.
	checkout, err := gitutil.CheckoutRoot(".", "the write proof")
	if err != nil {
		checkout = ""
	}
	os.Exit(writewall.ProofRun{
		Request: writewall.Request{Homes: homes, HomesErr: homesErr, Checkout: checkout, Getenv: os.Getenv},
		Wall:    writewall.Here(),
		Skipped: os.Getenv(writewall.SkippedEnv) != "",
		Off:     writewall.Off,
		Record:  strings.TrimSpace(*record),
		Head:    head,
		Out:     os.Stdout,
	}.Run())
}
