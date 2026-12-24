package matrix

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// ErrNotConsented is a run asked to start with no approval: nothing starts and
// nothing is written until the person has seen the plan and said yes to it
// (acceptance criterion 1).
var ErrNotConsented = errors.New("the run has no consent: show the person the plan, and start it only with the digest of the plan they said yes to")

// ErrWrittenInPart marks a failure raised after the verb had already written
// something (a run's record, a copy's trial), so a front door never reports
// that nothing was written. errors.Is finds it; the error's text is unchanged.
var ErrWrittenInPart = errors.New("written in part")

// writtenInPart is a failure raised after a write: its message is the wrapped
// error's own, and it matches ErrWrittenInPart.
type writtenInPart struct{ err error }

func (w writtenInPart) Error() string        { return w.err.Error() }
func (w writtenInPart) Unwrap() error        { return w.err }
func (w writtenInPart) Is(target error) bool { return target == ErrWrittenInPart }

// afterWrite marks err as raised once something was written.
func afterWrite(err error) error { return writtenInPart{err: err} }

// Starter starts a consented run. It is the seam the run's trial mode fills
// (spec step 3); consent calls it once, after the run's record is written.
type Starter interface {
	Start(Plan, RunRecord) error
}

// ConsentInputs is what a consented run's record is written from, beside the
// plan: the run's id, the repository's root commit, the work binary, the
// declaration's bytes and the hashes and machine the record names.
type ConsentInputs struct {
	RunID                 string
	RootSHA               string
	Binary                BinaryPin
	Declaration           []byte
	PromptSHA256          map[string]string
	ToolDefinitionsSHA256 map[string]string
	RenderTemplate        *ContentRef
	HiddenTests           []ContentRef
	SeededMaterial        []ContentRef
	Machine               Machine
}

// consent starts the run p describes, once the person has said yes to exactly
// that plan: approve must be its digest. An empty approval is ErrNotConsented;
// an approval naming another plan, a plan whose content no longer matches its
// own digest, and a declaration other than the one the plan was built from are
// refused. In every refusal nothing is written and nothing starts. On a match
// the run's record and declaration are written to the lab, then s starts the
// run, once.
func consent(repoRoot string, p Plan, approve string, in ConsentInputs, s Starter) (RunRecord, error) {
	if approve == "" {
		return RunRecord{}, ErrNotConsented
	}
	if approve != p.Digest {
		return RunRecord{}, fmt.Errorf("the approval %s is not the plan's digest %s: it names another plan; show the person this one and start it only with its own digest", clip(approve), p.Digest)
	}
	if got, err := p.digest(); err != nil || got != p.Digest {
		return RunRecord{}, fmt.Errorf("the plan no longer matches the digest it was shown with; build and show it again")
	}
	if contentOf("declaration.json", in.Declaration) != p.Declaration {
		return RunRecord{}, errors.New("the declaration is not the one the plan was built from; build and show the plan again")
	}
	if s == nil {
		return RunRecord{}, errors.New("no starter was given, so a consented run could not start; nothing was written")
	}
	pins := make([]CellPin, 0, len(p.Cells))
	for _, c := range p.Cells {
		cp := c.pin()
		if c.Source == SourceHost {
			// The host names its model only in its own receipt, after the call.
			cp.Model = ""
			if cp.Runner == "" {
				cp.Runner = "host"
			}
		}
		pins = append(pins, cp)
	}
	var machine *Money
	if p.SpendCapOrigin == CapFromMachine {
		machine = p.SpendCap
	}
	rec, err := newRunRecord(runInputs{
		RunID: in.RunID, Lab: p.Lab, RootSHA: in.RootSHA, FrozenCommit: p.FrozenCommit,
		Binary: in.Binary, Declaration: in.Declaration, MachineSpendCap: machine,
		PromptSHA256: in.PromptSHA256, ToolDefinitionsSHA256: in.ToolDefinitionsSHA256,
		RenderTemplate: in.RenderTemplate, HiddenTests: in.HiddenTests, SeededMaterial: in.SeededMaterial,
		Machine: in.Machine, Cells: pins,
	})
	if err != nil {
		return RunRecord{}, err
	}
	if !sameCap(rec.SpendCap, p.SpendCap) || rec.SpendCapOrigin != p.SpendCapOrigin {
		return RunRecord{}, errors.New("the run's record would spend under another cap than the plan shows; nothing was written")
	}
	if err := writeRun(repoRoot, rec, in.Declaration); err != nil {
		return RunRecord{}, err
	}
	if err := s.Start(p, rec); err != nil {
		// A starter that fails part-way leaves the copies it handed off before
		// the failure in place, each in its own clone.
		return rec, afterWrite(fmt.Errorf("the run's record is written, and not every copy is handed off: %w; a copy handed off before this keeps its clone", err))
	}
	return rec, nil
}

// sameCap reports whether two caps are the same figure, both absent included.
func sameCap(a, b *Money) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// loopRole is the build loop's role a matrix cell plays: the runner
// configuration knows the loop's roles, not the matrix's. A matcher and a
// proposer read and judge, as a reviewer does.
var loopRole = map[Role]string{RoleBuilder: "implementer", RoleReviewer: "ruthless-reviewer",
	RoleMatcher: "ruthless-reviewer", RoleProposer: "ruthless-reviewer"}

// PlanForLab builds the plan for a run of the declaration in the lab labID of
// the repository at repoRoot, on a machine of cores cores: the lab's pin is the
// frozen commit, the provider blocks and the spending cap are read from the
// layered configuration, and each cell's route is checked against a freshly
// loaded runner configuration, so building the plan changes none. The notes
// are the configuration reader's, for the front door to print. It is a
// person's plan, made by hand: an experiment's own lab is refused, and so is a
// declaration with an experiment block.
func PlanForLab(repoRoot, labID string, declaration []byte, cores int) (Plan, []string, error) {
	return planIn(repoRoot, labID, byHand, declaration, cores)
}

// byHand is the driver of a lab a person works in, as lab.OpenProcedureAs
// takes it.
const byHand = ""

// planIn is PlanForLab for driver, who must be the lab's own.
func planIn(repoRoot, labID, driver string, declaration []byte, cores int) (Plan, []string, error) {
	p, err := lab.OpenProcedureAs(repoRoot, labID, driver)
	if err != nil {
		return Plan{}, nil, err
	}
	entry := p.Entry()
	p.Close()
	return planAt(repoRoot, planLab{id: entry.ID, pin: entry.Pin, experiment: entry.Driver == lab.DriverExperiment}, declaration, cores)
}

// planLab is the lab a plan is built for: its id, "" where none is minted
// yet, the commit it is pinned at, and whether it is an experiment's own.
type planLab struct {
	id, pin    string
	experiment bool
}

// planAt is PlanForLab once its lab is known. An experiment's is refused in its
// own words (plainly), and where abcd could not hold a cell that spends to the cap.
func planAt(repoRoot string, at planLab, declaration []byte, cores int) (plan Plan, notes []string, err error) {
	if at.experiment {
		defer func() { err = plainly(err) }()
	}
	roots, notes := layered.RootsFor(repoRoot)
	d, err := parseDeclaration(declaration)
	if err != nil {
		return Plan{}, notes, err
	}
	if d.Experiment != nil {
		if !at.experiment {
			return Plan{}, notes, errExperimentBlock
		}
		if err := heldToCheck(repoRoot, at.pin, d.Experiment.Check); err != nil {
			return Plan{}, notes, err
		}
	}
	api, err := oracle.LoadAPI(roots)
	if err != nil {
		return Plan{}, notes, err
	}
	cap, err := resolveCap(roots, d.SpendCap)
	if err != nil {
		return Plan{}, notes, err
	}
	plan, err = buildPlan(PlanInputs{Lab: at.id, FrozenCommit: at.pin, Declaration: declaration,
		API: api, CheckRoute: routeCheck(roots), Cap: cap, Cores: cores})
	if err == nil {
		err = testCommandsStart(repoRoot, d)
	}
	if err == nil && at.experiment {
		err = experimentSpends(d, plan)
	}
	if err != nil {
		return Plan{}, notes, err
	}
	return plan, notes, nil
}

// routeCheck is the runner configuration's check of one cell's route, against
// a configuration loaded from roots for the one question. A matrix cell's role
// is checked as the loop role it plays: a builder is the implementer, a
// reviewer, a matcher and a proposer the ruthless reviewer.
func routeCheck(roots layered.Roots) func(oracle.FlagRoute) error {
	return func(fr oracle.FlagRoute) error {
		rc, err := runner.Load(roots)
		if err != nil {
			return err
		}
		fr.Agent = loopRole[Role(fr.Agent)]
		return rc.OverrideCell([]oracle.FlagRoute{fr})
	}
}

// StartRun builds the plan again and starts the run with approve as the
// person's consent: the digest of the plan they were shown. The record pins
// the binary at executable and this machine; prompt, tool-definition and
// material hashes not yet produced are listed as unpinned.
func StartRun(repoRoot, labID string, declaration []byte, approve string, cores int, executable, version string, s Starter) (RunRecord, Plan, error) {
	return startRun(repoRoot, labID, byHand, declaration, approve, cores, executable, version, s)
}

// startRun is StartRun for driver, who must be the lab's own.
func startRun(repoRoot, labID, driver string, declaration []byte, approve string, cores int, executable, version string, s Starter, holds ...func(Plan) error) (RunRecord, Plan, error) {
	plan, _, err := planIn(repoRoot, labID, driver, declaration, cores)
	if err != nil {
		return RunRecord{}, Plan{}, err
	}
	if approve == "" {
		return RunRecord{}, plan, ErrNotConsented
	}
	// What a driver holds a run to beyond the yes, before anything is recorded.
	for _, hold := range holds {
		if err := hold(plan); err != nil {
			return RunRecord{}, plan, err
		}
	}
	p, err := lab.OpenProcedureAs(repoRoot, labID, driver)
	if err != nil {
		return RunRecord{}, plan, err
	}
	entry := p.Entry()
	p.Close()
	f, err := os.Open(executable)
	if err != nil {
		return RunRecord{}, plan, fmt.Errorf("the binary that drives the run cannot be read: %w", err)
	}
	defer f.Close()
	bin, err := pinBinary(f, version)
	if err != nil {
		return RunRecord{}, plan, err
	}
	var suffix [2]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return RunRecord{}, plan, err
	}
	runID := "mx-" + time.Now().UTC().Format("060102150405") + "-" + hex.EncodeToString(suffix[:])
	if driver == lab.DriverExperiment {
		// An experiment's run can be resumed, so what the person said yes to is
		// kept with it.
		s = keepApproved{repoRoot: repoRoot, labID: labID, next: s}
	}
	rec, err := consent(repoRoot, plan, approve, ConsentInputs{RunID: runID, RootSHA: entry.RootSHA, Binary: bin,
		Declaration: declaration, Machine: Machine{OS: runtime.GOOS, Arch: runtime.GOARCH, Cores: cores}}, s)
	return rec, plan, err
}
