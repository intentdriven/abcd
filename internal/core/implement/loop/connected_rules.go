package loop

import (
	"cmp"
	"fmt"

	"github.com/intentdriven/abcd/internal/core/landreview"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
)

// connected_rules.go holds what becomes of a connected review that is not sent
// (spc-2612281014127771 step 2): the limit its files are fitted to, and the
// repository's own setting that keeps its reviews with the host.

// connectedMaterialLimit is the most bytes one connected request holds, its
// instructions included. A test sets it low.
var connectedMaterialLimit = landreview.MaxMaterialBytes

// reviewsKeptHome says which setting of the repository's own file keeps role's
// review with the host, or "": the reviewer route set to host there, or the
// role's own route. Only the repository's layer is read, since the person's own
// settings say where a connected review goes. The file is read in the running
// checkout and at trusted, the default branch's commit, and either one keeps
// the review at home: an edit in the checkout cannot send what the default
// branch keeps.
func reviewsKeptHome(r layered.Roots, role, trusted string) (string, error) {
	atTrusted := layered.Roots{Repo: r.Repo, HomeRefused: true,
		RepoAt: trusted, RepoAtName: "the default branch's commit", RepoAtAsStored: true}
	var unread error
	for _, roots := range []layered.Roots{r, atTrusted} {
		home, err := hostSetting(roots, role)
		if home != "" {
			return home, nil
		}
		unread = cmp.Or(unread, err)
	}
	return "", unread
}

// hostSetting is reviewsKeptHome's answer from one reading of the repository's
// file.
func hostSetting(r layered.Roots, role string) (string, error) {
	s, err := layered.Load(layered.Config, r)
	if err != nil {
		return "", fmt.Errorf("whether the repository keeps its reviews with the host cannot be read: %w", err)
	}
	for _, key := range []string{oracle.ReviewKey, "roles." + role + ".runner"} {
		found, err := s.Lookup(key)
		if err != nil {
			return "", fmt.Errorf("whether the repository keeps its reviews with the host cannot be read: %w", err)
		}
		for _, f := range found {
			if f.Layer != layered.Repo {
				continue
			}
			v, err := layered.Decode[string](f.Raw)
			if err != nil {
				return "", fmt.Errorf("%s: %s: %w", f.Origin, key, err)
			}
			if v == oracle.ReviewHost {
				return fmt.Sprintf("the repository's own %s keeps this review with the host (%s is %s)", f.Origin, key, v), nil
			}
		}
	}
	return "", nil
}
