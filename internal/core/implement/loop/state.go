// Package loop is the implement loop's engine (itd-2609201916151817,
// spc-2609202134338445): the state file a run lives in, the checks that decide
// whether a run may start, and the step interface a driving host calls. `abcd
// build <itd-N>` starts a run; `abcd implement step` performs the next stage of
// the current lane and exits; `abcd implement receipt <path>` hands back what an
// agent stage waited on; `abcd implement status` renders the state. Nothing here holds a run in
// memory between invocations: every call reads the state file first, does at
// most one stage, writes the state file last and returns (decisions 1 and 2), so
// a killed process loses only the stage it was in, which the next call repeats.
//
// The state lives in the checkout's local tier:
//
//	.abcd/.work.local/run/<run-id>/state.json   the run: its key, lanes, clock and record
//	.abcd/.work.local/run/.lock                 the advisory lock every mutation takes
//
// The tier is never created here: only a repository abcd manages has it, which
// is what keeps a run managed-only without a check of its own to drift from
// (internal/core/mode draws the same line). The run directories beneath it are
// created one level at a time and proved real (fsutil.EnsureRealDirAll), and the
// state is written through the package's one atomic writer inside an os.Root, so
// a symlinked component is refused rather than followed.
//
// The lane's stages are a sequence (Sequence), and each stage's body is a
// Handler the piece of the spec that delivers it registers in DefaultStages: the
// worktree (piece 6, lane.go), the brief (piece 5, brief.go), the implement
// stage and its receipt's verifier (piece 7, receipt.go), the validators (piece
// 8) and the landing (piece 9). A stage whose body this build does not carry is
// refused by name, with the piece that delivers it, and the run is left
// unchanged. A lane's files live in its own directory of the run:
//
//	.abcd/.work.local/run/<run-id>/<lane-id>/brief.md      the brief the loop renders
//	.abcd/.work.local/run/<run-id>/<lane-id>/receipt.json  the implementer's receipt
//
// and its worktree in the machine-scoped store,
// ~/.abcd.noindex/worktrees/<root-sha>/<run-id>-<lane-id>. The
// process driver (piece 3, drive.go) is the same loop: Drive performs the next
// stage and, when it hands the lane to a role routed to a command-line runner
// (itd-2609201916056194), starts that agent through the runner and hands its
// receipt back through Receipt.
//
// Core never writes to stdout; the CLI front door formats what these functions
// return.
package loop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/landings"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// TierRelDir is the local-ephemeral tier the run state lives in, the tier the
// preflight's receipts live in too (landing.TierRelDir). It is never created
// here.
const TierRelDir = landing.TierRelDir

// Admitted is the rule a run's lanes were admitted under, in the grammar of the
// `Admitted-by:` trailer its records commits carry (landings.Admitted).
type Admitted = landings.Admitted

// RunRelDir is the directory every run of this checkout lives under.
const RunRelDir = TierRelDir + "/run"

// StateFileName is the name of a run's state file inside its directory.
const StateFileName = "state.json"

// lockFileName is the advisory lock every mutation of any run takes.
const lockFileName = ".lock"

// SchemaVersion is the state file's shape. A file carrying a version this
// build does not know is refused rather than read as this one: a field a later
// build added and this one would drop on its next write is a run silently
// losing state.
//
// Version 2 added the run's pace (itd-2609201925079472). Version 1 is its
// strict subset, so a version-1 file is read as a run started before the loop
// paced a run: it carries no pace, runs unpaced, and is written back at version
// 2 by its next mutation. A version-1 file carrying a pace is not one version 1
// wrote, and is refused.
//
// Version 3 added the pick `abcd build next` made (itd-2609211116005482): the
// run's `pick` and a lane's `pick_sha`. Versions 1 and 2 are its strict
// subsets, read as runs no pick started and written back at version 3; one of
// them carrying a pick is not one its version wrote, and is refused.
//
// Version 4 renamed the lane's stage (BU1, iss-2609291313276243): a lane's and
// a record line's `step` became `stage`, so the word "step" names only the
// spec's steps. Versions 1 to 3 wrote `step`, and are migrated on read: the
// read carries each `step` over to `stage` and writes nothing, and the run's
// next mutation writes the file back at version 4, as it does for the versions
// before. One of them that already says `stage` is not one its version wrote,
// and is refused.
//
// Version 5 added the validate stage's record (spc-2609202134338445 piece 8): a
// lane's `validation`, its rounds and the verdicts the loop recorded. Version 4
// is its strict subset, read as a run no validator has judged yet and written
// back at version 5; a version-4 file carrying a validation is not one version
// 4 wrote, and is refused.
//
// Version 6 added the fix-round cap (ruling DR1, 2026-09-29): the pace's
// `fix_rounds`, and a lane's `hand_back` when it takes its cap of fix rounds
// without passing. Version 5 is its strict subset, read as a run started before
// the pace carried the cap, which runs on the bundled one, and written back at
// version 6; a version-5 file carrying either is not one version 5 wrote, and
// is refused.
//
// Version 7 added the landing and the run record's transcripts
// (spc-2609202134338445 pieces 9 and 10): a lane's `landing`, the captures its
// receipts declared fixed (`resolves`) and the receipts it verified
// (`receipts`, each with the model its runner reported), and the run's
// `transcripts`. Version 6 is its strict subset, read as a run nothing has
// landed yet and written back at version 7; a version-6 file carrying any of
// them is not one version 6 wrote, and is refused.
//
// Version 8 added the runner's record (itd-2609201916056194, spc-2609202134338445
// piece 3): the run's `fallbacks`, one receipt per role a runner did not run,
// and the `route` a verified receipt or a validator's return names when a
// runner, not the host, ran its agent. Version 7 is its strict subset, read as
// a run the host ran every agent of and written back at the current version; a
// version-7 file carrying either is not one version 7 wrote, and is refused.
//
// Version 9 made a run work in parallel up to its ceiling (ruling DR6,
// spc-2609202134341288): a lane's `awaits`, a list replacing the one
// `awaiting`, the run's `waiting`, a lane's `syncs` and `hold`, a pending
// step's `needs`, and the lane stages `held` and `discarded`. A file of version
// 8 or lower reads as a run whose lanes each await zero or one agent (its
// `awaiting` becomes a one-entry `awaits`) and is written back at version 9;
// a landing's `check_wait_since` (ruling DR6d-2) is version 9's too, added
// before any release wrote the version;
// one of them carrying anything only version 9 writes is refused, and so is a
// file of version 9 or later carrying `awaiting`, which no version since 8
// writes.
//
// Version 10 added an await's `kept` (iss-2610100913086397): why a rate-limit
// checkpoint kept the await when it could not save the gone agent's return
// aside, which `--restart` re-tells. Version 9 is its strict subset, read as a
// run no rate limit kept an await of and written back at version 10; a file of
// version 9 or lower carrying `kept` is not one its version wrote, and is
// refused. Releases that write version 9 (up to v0.13.4) decode a newer file
// strictly before they check its version: a version-10 file carrying `kept`
// reaches them as a file that does not parse, with a remedy to restore it or
// remove the run directory, and one without `kept` as a version they do not
// know.
//
// Version 11 added the run's reservation on the shared remote
// (itd-2609091034175565, spc-2610031753359849 spec 2): the run's
// `reserved_at`, which `implement step` renews, fences and tombstones. Version
// 10 is its strict subset, read as a run that holds no reservation and written
// back at the current version; a file of version 10 or lower carrying
// `reserved_at` is not one its version wrote, and is refused.
//
// Version 12 added an await's `answered` (itd-6): the reviewer route and the
// SHA-256 of the answer its step placed at the await's return path, under the
// run's lock, so the receipt records the review as the route's when the
// return its verifier reads is that answer. Version 11 is its strict subset,
// read as a run no route placed an answer for, its `reserved_at` kept, and
// written back at version 12; a file of version 11 or lower carrying
// `answered` is not one its version wrote, and is refused. Releases that
// write version 10 (v0.14.0 and v0.14.1), and builds that write version 11,
// decode a newer file strictly before they check its version: a version-12
// file carrying `answered` or `reserved_at` reaches them as a file that does
// not parse (`unknown field`), with a remedy to restore it or remove the run
// directory, which would throw the run away; the run is intact, and the newer
// abcd that wrote it reads it. A version-12 file carrying neither reaches them
// as a version they do not know. From version 12 on, decodeState refuses a
// version above its own before any strict decode, so whatever a later version
// adds is read as a newer abcd's file, never as one that does not parse.
//
// Version 13 added a lane's `refused` (spc-2610161044461448 step 5): an issue
// run's lane logs its run of refused steps, which a drain reads to hand a
// stuck lane back. Version 12 is its strict subset, read as a run whose lanes
// have refused nothing and written back at the current version; a file of
// version 12 or lower carrying `refused` is not one its version wrote, and is
// refused. Releases that write version 12 refuse a version-13 file as a newer
// abcd's.
//
// Version 14 added both sides of a run (itd-166): a runner's route record on
// a verified receipt or a validator's return carries the model the runner
// asked for, the prompt's hash, the served models, provider, finish reason
// and harness version the harness reported, the token counts and cost, and
// the fields it could not pin (runner.Sides). Version 13 is its strict
// subset, read as a run whose routes recorded neither side, its lanes'
// `refused` kept, and written back at the current version; a file of version
// 13 or lower carrying either side is not one its version wrote, and is
// refused. Releases that write version 13 (v0.15.1) refuse a version-14 file
// as a newer abcd's before any strict decode.
//
// Version 15 added the run's review set (itd-2610240922461281,
// spc-2610240951109420 step 1): the run's `review`, each role's reviewers at
// their model classes, the judge and the ceiling, with the layer of each.
// Version 14 is its strict subset, read as a run started before review sets,
// which carries none, and written back at the current version; a file of
// version 14 or lower carrying `review` is not one its version wrote, and is
// refused. Releases that write version 14 refuse a version-15 file as a newer
// abcd's.
//
// Version 16 added a route's pins: a pinned opencode run's route carries its
// pin and the SHA-256 of the sealed configuration that held it
// (`provider_pin`, `pin_config_sha256`, iss-2610161734413178), and a route
// to a model on this machine its local pin, what its server reported and
// that it is local (`local_pin`, `local_served`, `local`,
// iss-2610161734428291). Version 15 is its strict subset, read as a run
// whose routes were pointed at no pin, its review set kept, and written back
// at version 16; a file of version 14 or 15 carrying any of them is not one
// its version wrote, and is refused naming the key, and one of version 13 or
// lower carrying any of them is refused with the sides it carries. Releases
// that write version 15 refuse a version-16 file as a newer abcd's before any
// strict decode. A route record's `override` (iss-2610161801358637), the
// `implement step --route` text verbatim on the verified receipt or the
// validator's return a runner ran under it, is version 16's too: it joined
// version 16 before any release wrote that version, so a file of version 15
// or lower carrying it is not one its version wrote, and is refused naming
// the key. So is a validation round's `routes` (spc-2609251028149555, AC 10):
// the tier each role of the round ran at, the tier a failed round moved it up
// from, and the failing gate output that caused the switch.
//
// Version 17 added a lane's `auto_plan` (spc-2609202134338445 step 11,
// adr-2610310235000654): the `abcd build --auto-plan` lane's draft and its
// digest, its two plan reviews with the verdicts the loop recorded, and the
// planned record and spec, beside the stages `plan-review` and `plan`.
// Version 16 is its strict subset, read as a run with no auto-plan lane and
// written back at version 17; a file of version 16 or lower carrying
// `auto_plan` is not one its version wrote, and is refused naming it.
// Releases that write version 16 refuse a version-17 file as a newer abcd's
// before any strict decode.
//
// Version 18 added an await's `paused` and `running` (iss-2611012047534449,
// dcn-2611012113432054): why a role waits for the runner that failed to
// start it, rather than being handed to the host, and the runner a step
// started for it, claimed so no second step starts another. Version 17 is its
// strict subset, read as a run no runner paused and none holds, and written
// back at version 18; a file of version 17 or lower carrying either is not
// one its version wrote, and is refused naming it. Releases that write
// version 17 refuse a version-18 file as a newer abcd's before any strict
// decode.
//
// Version 19 added a fallback receipt's `spent` (iss-2611021751406429): what
// a launch killed past its time or with its step spent, read from its
// transcript, or the agent run it is charged when that shows no cost.
// Version 18 is its strict subset, read as a run no killed launch fell back
// from, and written back at version 19; a file of version 18 or lower
// carrying it is not one its version wrote, and is refused naming it.
// Releases that write version 18 refuse a version-19 file as a newer abcd's
// before any strict decode.
//
// Version 20 keyed a round by reviewer (itd-2610240922461281,
// spc-2610240951109420 step 3): a validator's `reviewer` index among its
// role's reviewers, the `class` the run's review set asked it for, the
// `model` the class resolved to and its `model_status` (asked, reported by
// the runner that ran it, or unsent when the reviewer route answered); an
// await's `reviewer`, `class` and `model`; and a
// round's `comparisons`, how each role's reviewers compared once all of them
// returned. Version 19 is its strict subset, read as a run whose rounds each
// ran one reviewer per role: that reviewer is index 0, at the path index 0
// still takes, and asked for no class. It is written back at version 20; a
// file of version 19 or lower carrying any of them is not one its version
// wrote, and is refused naming it. Releases that write version 19 refuse a
// version-20 file as a newer abcd's before any strict decode.
//
// Version 21 kept what a round was shown and how long a gate went unread: a round's
// `resolves_shown` and a landing's `gate_unread_since`. Version 20 is its strict
// subset, read as a run whose rounds were shown nothing, so a records commit from one
// goes to a person; a file of version 20 or lower carrying either is not one its
// version wrote, and is refused naming it. Releases that write version 20 refuse a
// version-21 file as a newer abcd's before any strict decode.
//
// Version 22 kept the profile a drive runs the run on: the run's `profile`. Version 21
// is its strict subset, read as a run no drive named one for; a file of version 21 or
// lower carrying one is not one its version wrote, and is refused naming it. Releases
// that write version 21 refuse a version-22 file as a newer abcd's before any strict
// decode.
//
// Version 23 added a landing's `spec_settled`: the first step took an uncommitted
// change to the lane's own spec record, which its records commit carries. Version 22
// is its strict subset, read as a landing that took none; a file of version 22 or
// lower carrying it is not one its version wrote, and is refused naming it. Releases
// that write version 22 refuse a version-23 file as a newer abcd's before any strict
// decode.
//
// Version 24 kept each reviewer's located findings (itd-2610240922461281,
// spc-2610240951109420 step 4): a validator's `located` count and its
// `findings`, each a file and line with the fix report's `status` and the
// reviewers of the round citing it (`cited_by`). Version 23 is its strict
// subset, read as a run whose verdicts were recorded with no findings read; a
// file of version 23 or lower carrying them is not one its version wrote, and
// is refused naming them. Releases that write version 23 refuse a version-24
// file as a newer abcd's before any strict decode.
//
// Version 25 renamed the model classes for what each is for
// (itd-2611101419006280, spc-2611101423523725): a stored class label is one of
// research, top, default and small, where version 24 and earlier stored top,
// middle, below and smallest for the same classes; and a stored judge carries
// its `status`, waiting or active, fixed when the run started. A file of
// version 24 or lower is migrated on read: each label takes its new name
// (renamedClasses), each reviewer keeps the model it was resolved to, and a
// stored judge, which those versions kept only once its calibration had
// cleared, is active. Such a file carrying a label outside the four old names,
// or a judge's status, is not one its version wrote, and is refused. Releases
// that write version 24 refuse a version-25 file as a newer abcd's before any
// strict decode.
//
// Version 26 added the run's `admitted` (itd-2610301850454860): the rule its
// lanes were admitted under, which each records commit carries as its
// `Admitted-by:` trailer. Version 25 is its strict subset, read as a run that
// recorded no admission, whose records step is refused naming the field; a file
// of version 25 or lower carrying one is not one its version wrote, and is
// refused naming it. Releases that write version 25 refuse a version-26 file as
// a newer abcd's before any strict decode.
//
// Version 27 added the writers' and the reviewer's models
// (itd-2610301750162657, spc-2610301925429250 step 4): a reviewer's
// `writer_models`, every model that wrote into the lane up to the round, in the
// order they wrote; `reviewer_model`, the model it was asked for, or the one
// its runner reported once it returned; `reviewer_named`, the model its return
// named where that is not the same model; and `models_unrecorded`, set when a
// file of an earlier version is read on a reviewer it had already handed out.
// The review set gained `classes`, the whole class map the run started on,
// from which a reviewer whose class holds a writer's model takes another, and
// `unlaunchable`, the classes a drive's runners could not launch for each role
// when the run started. A receipt record gained `named`, the model its receipt
// named before the landing replaced it, and a lane `writers_launched`, each
// model a runner was started on for a role that writes into it. Version 26 is its strict subset, read
// as a run whose reviewers were dispatched before the comparison, and written
// back at version 27; a file of version 26 or lower carrying any of them is not
// one its version wrote, and is refused naming it. Releases that write version
// 26 refuse a version-27 file as a newer abcd's before any strict decode, and
// leave the run to the abcd that wrote it.
//
// Version 28 added the review set's judge (itd-2610240922461281,
// spc-2610240951109420 step 5): a round's `judge`, the roles whose reviewers
// disagreed, the class, model and effort the run's active judge resolved to,
// its brief and return, whether it `ruled` and how many locations it
// `struck`, or why it was `unlaunched`; and a finding's `struck` status with
// the judge's `reason`. Version 27 is its strict subset, read as a run no
// judge ruled in, and written back at version 28; a file of version 27 or
// lower carrying either is not one its version wrote, and is refused naming
// it. Releases that write version 27 refuse a version-28 file as a newer
// abcd's before any strict decode.
//
// Version 29 kept each location a round's judge struck, with its reason, on
// the judge (iss-2611182238519860): a round's judge's `strikes`, which outlive
// the round's findings once the next round opens. Version 28 is its strict
// subset, read as a run whose judges kept no strike, and written back at
// version 29: a ruled judge whose round still keeps its findings takes its
// strikes from them as the file is read, and one whose round's findings were
// dropped keeps its count alone. A file of version 28 or lower carrying a
// judge's strikes is not one its version wrote, and is refused naming them.
// Releases that write version 28 refuse a version-29 file as a newer abcd's
// before any strict decode.
//
// Version 30 let a run carry members (itd-2611201450052326,
// spc-2611201455051897 step 1): an issue run's `bundle`, each member issue
// beside the lead with its footprint, its `reserved_at`, its `hand_back` once
// it is handed back alone and `split` once the drain has split the run; the
// run's `lead_hand_back`, the lead's own hand-back while its members go on;
// and a record line's `issue`, the issue a reservation line is for, written
// only in a run with members. A run with no members writes none of them, so
// its file differs from version 29's only in its version. Version 29 is its
// strict subset, read as a run with no members and written back at version
// 30; a file of version 29 or lower carrying any of them is not one its
// version wrote, and is refused naming it. Releases that write version 29
// refuse a version-30 file as a newer abcd's before any strict decode.
//
// Version 31 kept the digest of each validator's return as the loop read it
// when it recorded the verdict: a validator's `return_sha256`, which the
// landing holds every later read of that return to (recordedReturn). Version
// 30 is its strict subset, read as a run whose verdicts were recorded with no
// digest, whose returns the landing reads as they stand, and written back at
// version 31; a file of version 30 or lower carrying a digest is not one its
// version wrote, and is refused naming it. Releases that write version 30
// refuse a version-31 file as a newer abcd's before any strict decode.
//
// Version 32 let the merge queue's watch arm again a pull request the queue
// removed (itd-2611141610201875, spc-2611251808377435 step 1): a landing's
// `rearms`, how many times it armed again at the pushed head; its
// `rearmed_removal`, the forge's time of the removal it last armed again for;
// and its `armed_at`, the run's time of the loop's own last arming of the
// pushed head. Version 31 is its strict subset, read as a run that re-armed
// nothing and whose landings keep no arming time, which arms nothing again
// until the loop arms the head itself, and written back at version 32; a file
// of version 31 or lower carrying any of them is not one its version wrote,
// and is refused naming it. Releases that write version 31 refuse a version-32
// file as a newer abcd's before any strict decode.
//
// Version 33 kept what an audit judged unmeetable as written (itd-50,
// criterion 2): an audit's `unmeetable` and a hand-back's `unmeetable`, each
// criterion with the auditor's reason. Version 32 is its strict subset, read
// as a run whose audits judged nothing unmeetable, and written back at version
// 33; a file of version 32 or lower carrying either is not one its version
// wrote, and is refused naming it. Releases that write version 32 refuse a
// version-33 file as a newer abcd's before any strict decode.
//
// Version 34 let a landing open a fix round over a preflight that failed at
// its head (iss-2612090850190295): a landing's `preflight_failed`, the head
// the failure was noted at, when, and where its output is kept; and a sync's
// `preflight_log`, the output a fix round's brief names, which marks the sync
// as that fix round. Version 33 is its strict subset, read as a run whose
// landings noted no preflight failure, and written back at version 34; a file
// of version 33 or lower carrying either is not one its version wrote, and is
// refused naming it. Releases that write version 33 refuse a version-34 file
// as a newer abcd's before any strict decode.
//
// Version 35 let a landing be a pull request opened outside the loop and
// adopted as the lane's (iss-2610261739363732, adopt.go): a landing's
// `adopted_from`. Version 34 is its strict subset, read as a run whose landings
// adopted nothing, and written back at version 35; a file of version 34 or
// lower carrying it is not one its version wrote, and is refused naming it.
// Releases that write version 34 refuse a version-35 file as a newer abcd's
// before any strict decode.
//
// Version 36 let a landing keep the merge-queue watch's mark of an UNMERGEABLE
// entry (iss-2612250957397912): a landing's `queue_stuck`, the pushed head it
// counts for, the entry, when it was first seen so, and how many times the
// watch tried to queue it again. Version 35 is its strict subset, read as a run
// whose landings marked nothing, and written back at version 36; a file of
// version 35 or lower carrying it is not one its version wrote, and is refused
// naming it. Releases that write version 35 refuse a version-36 file as a newer
// abcd's before any strict decode.
//
// Version 37 let a reviewer's place be the connected model's
// (itd-2612241131523235): a validator's `connected`, its provider, model,
// status, reason, the time its request was marked as out, the public key that
// request's reply is signed under, where its reply is kept with that file's
// digest, and where an answer that was no review is
// kept. Version 36 is its strict subset, read as a run
// that gave no place to a connected model, and written back at version 37; a
// file of version 36 or lower carrying it is not one its version wrote, and is
// refused naming it. Releases that write version 36 refuse a version-37 file as
// a newer abcd's before any strict decode.
//
// Version 38 let such a place be Codex's (itd-2612090324132384): the `codex`
// mark on a validator's `connected`, `not_before`, when codex is started on
// a waiting one again, the `profile` that wait is for and `waiting_since`, when
// it began; `stale_at`, when a sent one with no answer goes to the host; and a
// fallback receipt's `place`, the return path of the one review codex did not
// make. Version 37 is its strict subset, read as a
// run that gave no place to Codex, and written back at version 38; a file of
// version 37 or lower carrying it is not one its version wrote, and is refused
// naming it. Releases that write version 37 refuse a version-38 file as a newer
// abcd's before any strict decode.
//
// A version raises when the abcd driving the run writes it. A lane's own abcd
// may be a version ahead of its driver, and what it saves leaves the version
// where it was (mutateReservation, iss-2611020719494343).
const SchemaVersion = 38

// schemaVersionUncodexed is the last version before a reviewer's place could
// be Codex's: read, never written.
const schemaVersionUncodexed = 37

// schemaVersionUnconnected is the last version before a reviewer's place could
// be the connected model's: read, never written.
const schemaVersionUnconnected = 36

// schemaVersionUnstuck is the last version before a landing could mark a stuck
// merge-queue entry: read, never written.
const schemaVersionUnstuck = 35

// schemaVersionUnadopted is the last version before a landing could be a pull
// request adopted from outside the loop: read, never written.
const schemaVersionUnadopted = 34

// schemaVersionUnfixed is the last version before a landing noted a failed
// preflight and a sync kept the output of the fix round it opened: read,
// never written.
const schemaVersionUnfixed = 33

// schemaVersionUnmeetable is the last version before an audit and a hand-back
// kept the criteria judged unmeetable as written: read, never written.
const schemaVersionUnmeetable = 32

// schemaVersionUnrearmed is the last version before a landing kept its
// re-arms, the removal it last armed again for and the time of its own last
// arming: read, never written.
const schemaVersionUnrearmed = 31

// schemaVersionUndigested is the last version before a validator kept the
// digest of the return its verdict was recorded from: read, never written.
const schemaVersionUndigested = 30

// schemaVersionUnbundled is the last version before a run carried members:
// read, never written.
const schemaVersionUnbundled = 29

// schemaVersionUnreasoned is the last version before a round's judge kept
// each location it struck and its reason: read, never written.
const schemaVersionUnreasoned = 28

// schemaVersionUnjudged is the last version before a round kept its judge
// and a finding its strike: read, never written.
const schemaVersionUnjudged = 27

// schemaVersionUnmodelled is the last version before a reviewer kept the
// writer's model and its own: read, never written.
const schemaVersionUnmodelled = 26

// schemaVersionUnadmitted is the last version before a run kept the rule its lanes
// were admitted under: read, never written.
const schemaVersionUnadmitted = 25

// schemaVersionUnrenamed is the last version before the classes took their new
// names and a judge its status: read and migrated, never written.
const schemaVersionUnrenamed = 24

// schemaVersionUnlocated is the last version before a reviewer's located
// findings: read, never written.
const schemaVersionUnlocated = 23

// schemaVersionUnsettled is the last version before a landing kept that it took a
// change to the lane's spec: read, never written.
const schemaVersionUnsettled = 22

// schemaVersionUnprofiled is the last version before a run kept its profile: read,
// never written.
const schemaVersionUnprofiled = 21

// schemaVersionUnshown is the last version before a round kept what it was shown and a
// landing how long its gate went unread: read, never written.
const schemaVersionUnshown = 20

// schemaVersionUnkeyed is the last version before a round keyed by reviewer:
// read, never written.
const schemaVersionUnkeyed = 19

// schemaVersionUnspent is the last version before a fallback receipt's
// spend: read, never written.
const schemaVersionUnspent = 18

// schemaVersionUnpaused is the last version before an await's pause and
// claim on a runner: read, never written.
const schemaVersionUnpaused = 17

// schemaVersionUnplanned is the last version before a lane's auto-plan record.
const schemaVersionUnplanned = 16

// schemaVersionUnpinned is the version before a route's pins: read, never
// written.
const schemaVersionUnpinned = 15

// schemaVersionUnreviewed is the version before the run's review set: read,
// never written.
const schemaVersionUnreviewed = 14

// schemaVersionUnmetered is the version before a route's both sides: read,
// never written.
const schemaVersionUnmetered = 13

// schemaVersionUnrefused is the version before a lane's `refused`: read,
// never written.
const schemaVersionUnrefused = 12

// schemaVersionUnanswered is the version before an await's `answered`: read,
// never written.
const schemaVersionUnanswered = 11

// schemaVersionUnreserved is the version before the run's reservation: read,
// never written.
const schemaVersionUnreserved = 10

// schemaVersionUnkept is the version before an await's `kept`: read, never
// written.
const schemaVersionUnkept = 9

// schemaVersionSerial is the version before a run worked in parallel: read and
// migrated, never written.
const schemaVersionSerial = 8

// schemaVersionUnrouted is the version before the runner's record: read, never
// written.
const schemaVersionUnrouted = 7

// schemaVersionUnlanded is the version before the landing: read, never
// written.
const schemaVersionUnlanded = 6

// schemaVersionUncapped is the version before the fix-round cap: read, never
// written.
const schemaVersionUncapped = 5

// schemaVersionUnvalidated is the version before the validate stage's record:
// read, never written.
const schemaVersionUnvalidated = 4

// schemaVersionUnpaced is the version before the pace: read, never written.
const schemaVersionUnpaced = 1

// schemaVersionUnpicked is the version before the pick: read, never written.
const schemaVersionUnpicked = 2

// schemaVersionStepNamed is the last version that named the lane's stage
// `step`: read and migrated, never written.
const schemaVersionStepNamed = 3

// RunIDFamily is the run id's prefix; the id is minted through the record-id
// seam (adr-45), so two checkouts starting runs in one second draw distinct ids.
const RunIDFamily = "run"

// dirPerm and filePerm are the modes the run state is created with: the run is
// the caller's own business.
const (
	dirPerm  fs.FileMode = 0o700
	filePerm fs.FileMode = 0o600
)

// maxStateBytes caps a state file, read and written. A run's record grows by
// one entry per stage, and a reviewer's located findings, which grow with its
// return, are kept on each lane's latest round only and dropped from a state
// that would pass stateRoomBytes (stateData); storeState and a reservation
// save write no file past this, so a file past it is not one the loop wrote.
const maxStateBytes = 4 << 20

// stateRoomBytes is the size past which storeState drops located findings,
// below maxStateBytes by the room a reservation save, which grows the record
// without storeState, takes between two writes.
const stateRoomBytes = maxStateBytes - 256<<10

// lockTimeout bounds how long a mutation waits for another invocation's
// mutation to finish before it reports contention. It is a variable so a test
// that holds the lock to see a waiter back off can shorten the wait
// (shortLockTimeout); nothing else assigns it.
var lockTimeout = 3 * time.Second

// runIDRe is the shape of a run id, checked before any path is built from one.
var runIDRe = regexp.MustCompile(`^run-[0-9]{16}$`)

// ValidRunID reports whether id is a run id this package mints.
func ValidRunID(id string) bool { return runIDRe.MatchString(id) }

// Stage is one stage of a lane: the loop performs a lane's stages in order, and
// the lane as a whole lands one step of the spec (a spec's steps keep that
// word; BU1, iss-2609291313276243).
type Stage string

// The lane's stages, in the order Sequence performs them. StageDone is the state
// of a lane with nothing left to do, and StageHandedBack of a lane stopped and
// handed back to the person; neither is a stage with a body.
const (
	StageWorktree  Stage = "worktree"
	StageBrief     Stage = "brief"
	StageImplement Stage = "implement"
	StageValidate  Stage = "validate"
	StageLand      Stage = "land"
	StageDone      Stage = "done"
	// StageHandedBack is a lane that took its run's cap of fix rounds and still
	// did not pass (itd-50, criterion 2): the loop starts nothing further for
	// it, and its intent is the person's to replan.
	StageHandedBack Stage = "handed-back"
	// StageHeld is a lane whose round passed after a sibling was handed back
	// (ruling DR6c): it holds no slot, starts nothing and is never armed until
	// the person releases it (`implement step --release`) or discards it.
	StageHeld Stage = "held"
	// StageDiscarded is a held lane the person discarded: its pull request
	// closed, its worktree and branch removed, its step left unlanded.
	StageDiscarded Stage = "discarded"
)

// VerdictUnachievable is the verdict a lane is handed back with: the run's fix
// rounds could not bring it to a passing round (itd-50's UNACHIEVABLE).
const VerdictUnachievable = "unachievable"

// Driver names what drives the loop. The host session is decision 5's default;
// the process driver is piece 3's, opt-in by configuration.
type Driver string

// DriverHost is a host session calling `implement step` and `implement receipt` itself.
const DriverHost Driver = "host"

// State is one run: everything the loop needs between two invocations.
type State struct {
	SchemaVersion int `json:"schema_version"`
	// RunID names the run and its directory.
	RunID string `json:"run_id"`
	// Key is the record the run was started for: an intent id, or an issue id
	// (decision 10), for which Intent and Spec are empty.
	Key string `json:"key"`
	// Intent and Spec are the intent the run delivers and the open spec it
	// builds against, as the readiness gate judged them.
	Intent string `json:"intent"`
	Spec   string `json:"spec"`
	// Driver is what drives the loop (DriverHost unless configured).
	Driver Driver `json:"driver"`
	// Profile names the profile a drive runs this run on (drive_profile.go), "" for
	// a run no drive has driven.
	Profile   string    `json:"profile,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	// WindowStartedAt and NextEligibleAt are the window clock the pacing intent
	// (itd-2609201925079472) writes and reads. The loop honours NextEligibleAt:
	// before it, a stage is refused as a pause and nothing moves (decision 2).
	WindowStartedAt *time.Time `json:"window_started_at,omitempty"`
	NextEligibleAt  *time.Time `json:"next_eligible_at,omitempty"`
	// Pace is the pace the run started on, each number with the layer that
	// supplied it (itd-2609201925079472). Nil in a run a version-1 state file
	// holds: it started before the loop paced a run, and runs unpaced.
	Pace *Pace `json:"pace,omitempty"`
	// Review is the review set the run started on (reviewset.go), each value
	// with the layer that supplied it. Nil in a run a state file before
	// version 15 holds: it started before review sets.
	Review *ReviewSet `json:"review,omitempty"`
	// Pick is the pick `abcd build next` made to start the run: the
	// candidates, their scores and the grounds entry its first lane commits.
	// Nil for a run `abcd build <itd-N>` started.
	Pick *RunPick `json:"pick,omitempty"`
	// Admitted is the rule the run's lanes were admitted under
	// (itd-2610301850454860): the drain's rule record, with its path, for a lane
	// the drain opened, else the spec the run builds against or the issue it
	// fixes. Written at the start; every records commit carries it as its
	// `Admitted-by:` trailer, and a records step over a state without it is
	// refused. Nil in a run a state file before version 26 holds, and in the
	// two runs that land nothing: an auto-plan run, which plans a draft, and a
	// trial run.
	Admitted *Admitted `json:"admitted,omitempty"`
	// Lanes are the lanes opened so far, in the order they opened; several may
	// be open at once, up to the ceiling (ruling DR6). A lane lands one step of
	// the spec's `## Steps` (the whole spec when it lists none).
	Lanes []Lane `json:"lanes"`
	// Waiting is the work the ceiling holds back: each item's lane, role and
	// the time the ceiling first held it. An item leaves it when it takes a
	// slot, with a record entry naming the minutes it waited.
	Waiting []Waiting `json:"waiting,omitempty"`
	// Pending are the spec's unlanded steps no lane has been opened for yet.
	Pending []PendingStep `json:"pending"`
	// Record is the run record, accumulated as stages complete.
	Record []Entry `json:"record"`
	// Transcripts are the transcripts the run's record captured into the
	// history store once the run was complete, one capture per path (piece 10).
	Transcripts []Transcript `json:"transcripts,omitempty"`
	// Fallbacks are the run's fallback receipts, one per role a runner it was
	// routed to did not run (itd-2609201916056194 criterion 3): the role, the
	// runner asked for, the reason and the route that ran instead. The run's
	// summary counts them per runner and per role (runner.Tally).
	Fallbacks []runner.FallbackReceipt `json:"fallbacks,omitempty"`
	// ReservedAt is when the run reserved its key on the shared remote
	// (itd-2609091034175565): the reservation `implement step` renews, fences
	// and tombstones. Nil for a run that holds none.
	ReservedAt *time.Time `json:"reserved_at,omitempty"`
	// Bundle is the member issues an issue run carries beside its lead, the
	// run's Key (itd-2611201450052326): one lane, one branch and one pull
	// request for them all, each member keeping its own reservation. Empty for
	// a run with no members, which writes no `bundle` key.
	Bundle []Member `json:"bundle,omitempty"`
	// LeadHandBack is the lead's own hand-back in a run with members, set when
	// the lead alone is handed back while its members go on: the lead is then
	// no issue of the run's (Issues). Nil on every other run.
	LeadHandBack *HandBack `json:"lead_hand_back,omitempty"`
	// Trial is set on a run started in the loop's trial mode (trial.go): a
	// model-matrix copy, which holds no reservation and lands nothing.
	Trial bool `json:"trial,omitempty"`
	// Frozen is a trial's frozen commit (Options.Frozen), which its lanes are
	// cut from; "" on every other run.
	Frozen string `json:"frozen,omitempty"`
	// written is the step a save's callback registered (afterWritten) to run
	// once storeState has written this state; it is never stored.
	written func(st *State, rewrite func() error)
}

// Transcript is one transcript the run record captured into the history store.
type Transcript struct {
	At time.Time `json:"at"`
	// Path is the transcript as it was handed to the capture, home-redacted.
	Path string `json:"path"`
	// Session is the session the history store recorded it under, and Stored
	// where it lives there, home-redacted.
	Session string `json:"session"`
	Stored  string `json:"stored"`
	// Wrote is false when the store already held it (an idempotent capture).
	Wrote bool `json:"wrote"`
	// ScanGap is the capture's scan gap, home-redacted: the repository armed a
	// scanner augmenter (gitleaks) that did not run, so the transcript was
	// stored masked by the native scanner alone. Empty when there is none.
	ScanGap string `json:"scan_gap,omitempty"`
}

// PendingStep is a spec step the run will open a lane for.
type PendingStep struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	// Needs are the spec steps it waits for, as its `- needs:` line or the
	// default (every earlier step, ruling DR6b) resolved them; nil in a file
	// before version 9, which reads as the default.
	Needs []int `json:"needs"`
}

// Waiting is one piece of work the ceiling held back.
type Waiting struct {
	Lane  string    `json:"lane"`
	Role  string    `json:"role"`
	Since time.Time `json:"since"`
}

// Sync is one merge of the default branch into a lane after a sibling lane of
// the run landed (spc-2609202134341288, "Two lanes that touch the same
// files"): the siblings whose landing caused it, the default branch's sha
// merged in, whether it conflicted, and the head it produced. A conflicting
// sync goes to a fresh implementer with the brief and receipt named here.
type Sync struct {
	At         time.Time `json:"at"`
	Siblings   []string  `json:"siblings"`
	Merged     string    `json:"merged"`
	Conflicted bool      `json:"conflicted"`
	Paths      []string  `json:"paths,omitempty"`
	Brief      string    `json:"brief,omitempty"`
	Receipt    string    `json:"receipt,omitempty"`
	// Head is the head the sync produced: the merge commit, or the verified
	// head of the implementer who resolved the conflict; empty until then.
	Head string `json:"head,omitempty"`
	// Round is the fresh round that judges Head, once it has opened.
	Round int `json:"round,omitempty"`
	// PreflightLog is set on the fix round a landing opens when the preflight
	// failed at its landing head (preflightfix.go): the failed preflight's
	// output as kept, relative to the checkout root. Merged is then that
	// landing head, which the fix's head must carry, and nothing is merged.
	PreflightLog string `json:"preflight_log,omitempty"`
}

// Hold is a lane held after a sibling's hand-back (ruling DR6c): when, the
// handed-back lane that caused it, the head its passing round judged, and the
// landing step it stopped before (HoldBeforePush or HoldBeforeArm). Released is
// set once the person released it to land as it is.
type Hold struct {
	Since    time.Time `json:"since"`
	Cause    string    `json:"cause"`
	Head     string    `json:"head"`
	Before   string    `json:"before"`
	Released bool      `json:"released,omitempty"`
}

// The landing steps a hold stops before.
const (
	HoldBeforePush = "push"
	HoldBeforeArm  = "arm"
)

// Lane is one lane: one spec step, one branch, one pull request.
type Lane struct {
	// ID is the lane's name inside the run: lane-1, lane-2, ….
	ID string `json:"id"`
	// Key is the record the lane delivers: itd-N, or iss-N (decision 10).
	Key string `json:"key"`
	// SpecStep is the number of the spec step the lane lands, and StepTitle its
	// title. An unstepped spec is one implicit step, number 1.
	SpecStep  int    `json:"spec_step"`
	StepTitle string `json:"step_title"`
	// Stage is the next stage the loop performs for this lane; StageDone when the
	// lane has nothing left.
	Stage Stage `json:"stage"`
	// Awaits are the agents the lane waits on: one while its implementer
	// works, one per validator while its round is out. Each is a slot of the
	// run's ceiling until its receipt is verified (criterion 8, ruling DR6).
	Awaits []Await `json:"awaits,omitempty"`
	// Syncs are the merges of the default branch into the lane after a sibling
	// landed; Hold is set while the lane is held after a sibling's hand-back.
	Syncs []Sync `json:"syncs,omitempty"`
	Hold  *Hold  `json:"hold,omitempty"`
	// The lane's footprint, filled by the stages that make it.
	Branch   string `json:"branch,omitempty"`
	BaseSHA  string `json:"base_sha,omitempty"`
	HeadSHA  string `json:"head_sha,omitempty"`
	Worktree string `json:"worktree,omitempty"`
	Brief    string `json:"brief,omitempty"`
	Receipt  string `json:"receipt,omitempty"`
	PR       int    `json:"pr,omitempty"`
	// PickSHA is the record-only commit at the branch base carrying the run's
	// pick entry, on the lane a picked run commits it on; the receipt verifier
	// counts the implementer's commits from after it.
	PickSHA string `json:"pick_sha,omitempty"`
	// Validation is the validate stage's record (piece 8): one round per head
	// the validators judged, the last the current one. Only the loop writes a
	// verdict into it, parsed from the validator's own return (itd-58).
	Validation []ValidationRound `json:"validation,omitempty"`
	// HandBack is set when the lane was stopped and handed back to the person:
	// its Stage is then StageHandedBack.
	HandBack *HandBack `json:"hand_back,omitempty"`
	// Receipts are the implementers' receipts the loop verified for the lane,
	// the implement stage's and each fix round's, with the model each runner
	// reported (criterion 10).
	Receipts []ReceiptRecord `json:"receipts,omitempty"`
	// Launched are the models a runner was started on for the lane's
	// implementer, fix and conflict-resolution roles, each with how many of
	// the lane's receipts were verified before it was started (reviewers.go):
	// every one is a writer of the lane from its next receipt on, whether or
	// not a receipt came back from it.
	Launched []LaunchedWriter `json:"writers_launched,omitempty"`
	// Resolves are the captures the lane's receipts declared fixed, each with
	// the lane's commit that fixed it; the landing resolves each (piece 9).
	Resolves []Resolution `json:"resolves,omitempty"`
	// Landing is the landing stage's progress (piece 9): each of its steps is
	// recorded as it completes, so a killed landing resumes at the step that
	// did not.
	Landing *Landing `json:"landing,omitempty"`
	// Refused is the lane's run of refused steps in an issue run (stuck.go):
	// the stage, check and reason of the last, how many in a row were the
	// same, and since when the lane has refused at that stage. Nil while the
	// lane's steps succeed, and in an intent's run.
	Refused *LaneRefused `json:"refused,omitempty"`
	// AutoPlan is the `abcd build --auto-plan` lane's record (autoplan.go):
	// the draft as the start checked it, its two plan reviews and what the
	// plan made. Nil on every other lane.
	AutoPlan *AutoPlan `json:"auto_plan,omitempty"`
	// OutputHeld names the role whose launch left a process holding its output
	// open once the launch's process group was killed (runner.OnOutputHeld):
	// that process left the group and may still be running, so a drive runs no
	// preflight for the lane and hands it back. "" while no launch did.
	OutputHeld string `json:"output_held,omitempty"`
}

// ReceiptRecord is one implementer's receipt the loop verified.
type ReceiptRecord struct {
	Role    string `json:"role"`
	Receipt string `json:"receipt"`
	// Model is the model the runner reported, as reported; empty when it
	// reported none. The binary cannot verify it.
	Model string `json:"model,omitempty"`
	// Route is the route that ran the agent when a runner ran it: the runner
	// asked for, the one that ran and the model it reported. Absent when the
	// host ran it, so a host-run receipt reads as it always has.
	Route *runner.RouteRecord `json:"route,omitempty"`
	// Named is the model the receipt named when the landing replaced Model
	// with one its trailer can name (rereadModels), kept only where the
	// comparison can read it (keptName); empty while Model is the receipt's
	// own. The writers of the lane are read from it and from Model alike
	// (laneWriters).
	Named string `json:"named,omitempty"`
}

// LaunchedWriter is one model a runner was started on for a role that writes
// into the lane, and After how many of the lane's receipts were verified
// before it was started.
type LaunchedWriter struct {
	Model string `json:"model"`
	After int    `json:"after"`
}

// HandBack is a lane stopped and handed back to the person, with what the last
// round found (ruling DR1 on itd-50's criterion 2).
type HandBack struct {
	At time.Time `json:"at"`
	// Kind, Reason and Home are set when the lane's own receipt handed the work
	// back (itd-82 scope 5): the kind of decision it found, what it found, and
	// where the decision belongs. Discarded is the lane's head the loop
	// discarded with its worktree and branch. The fields below are then empty.
	Kind      string `json:"kind,omitempty"`
	Reason    string `json:"reason,omitempty"`
	Home      string `json:"home,omitempty"`
	Discarded string `json:"discarded,omitempty"`
	// Verdict is VerdictUnachievable.
	Verdict string `json:"verdict,omitempty"`
	// Round is the round that did not pass once the cap was reached, or
	// whose audit judged a criterion unmeetable as written, and FixRounds the
	// fix rounds the lane took: the cap the run held it to, or fewer when an
	// unmeetable criterion stopped it first.
	Round     int `json:"round,omitempty"`
	FixRounds int `json:"fix_rounds,omitempty"`
	// Verdicts is the last round's verdicts as the loop recorded them, and
	// Findings the returns of the validators that did not pass, relative to
	// the checkout root.
	Verdicts string   `json:"verdicts,omitempty"`
	Findings []string `json:"findings,omitempty"`
	// NotMet and Undecided name the criteria the last audit judged not met and
	// could not decide, when the lane took the audit.
	NotMet    []string `json:"not_met,omitempty"`
	Undecided []string `json:"undecided,omitempty"`
	// Unmeetable names each criterion the last audit judged unmeetable as
	// written, "ac-N: <the auditor's reason>", sanitised and bounded
	// (itd-50, criterion 2): such a round hands the lane back at once,
	// whatever fix rounds the cap leaves.
	Unmeetable []string `json:"unmeetable,omitempty"`
}

// ValidationRound is one round of the validate stage: the validators it hands
// the lane's head to, one at a time, and the fresh implementer it hands their
// findings to when one of them did not pass.
type ValidationRound struct {
	Round int `json:"round"`
	// ResolvesShown is each issue the round's brief named as declared fixed, as
	// the lane's receipts stood when it opened: what a records commit may move.
	ResolvesShown []string `json:"resolves_shown,omitempty"`
	// HeadSHA is the lane's head the round's validators judge.
	HeadSHA    string         `json:"head_sha"`
	Validators []ValidatorRun `json:"validators"`
	// Fix is the verified receipt of the fresh implementer the round's
	// findings were handed to; once set, the next step opens the next round.
	Fix string `json:"fix,omitempty"`
	// Routes is the tier each agent the round handed out ran at, one record
	// per role, in the order the round handed them out (spc-2609251028149555,
	// AC 10): the validators, and the fresh implementer the round's findings
	// went to. Empty for a round handed out with no routing read.
	Routes []Round `json:"routes,omitempty"`
	// Comparisons is how each reviewer role's reviewers compared, one per
	// role, written as the last of the role's returns is recorded; empty for
	// a round opened with no review set (reviewers.go).
	Comparisons []Comparison `json:"comparisons,omitempty"`
	// Judge is the round's judge (judge.go): set once the round, its every
	// validator returned, finds a reviewer role disagreeing on a run whose
	// judge is active; nil on every other round.
	Judge *RoundJudge `json:"judge,omitempty"`
}

// Round is the route one role of a lane's round ran at (spc-2609251028149555,
// AC 10; itd-2609170822093401's Decision 1, "a rule, not a router"). A round
// whose gates failed moves the next round's tier one step up the ladder local,
// economy, frontier (oracle.Escalate), and the switch is recorded here as a
// fact: the tier the role ran at, the tier it moved from, and the failing gate
// output that caused it. A route that names no tier (a runner and model, a
// role pointed at a provider, host-decides, or a role with no routing row)
// does not move, and says why in Note.
type Round struct {
	Role string `json:"role"`
	// Tier is the tier the role was asked to run at, the receipt's tier asked;
	// "" when its route names no tier.
	Tier oracle.Tier `json:"tier,omitempty"`
	// EscalatedFrom is the tier the role ran at in the round before, when the
	// failed round moved it up; "" when it did not move.
	EscalatedFrom oracle.Tier `json:"escalated_from,omitempty"`
	// GateOutput is the failing output of the round before this role ran, the
	// verdicts and findings that caused any switch, bounded; "" when the role
	// did not follow a failed round.
	GateOutput string `json:"gate_output,omitempty"`
	// Note says why the role did not move after a failed round: its route
	// names no tier, or it is at the top of the ladder.
	Note string `json:"note,omitempty"`
}

// ValidatorRun is one validator of a round: the fresh agent handed the lane,
// its brief, the return it writes, and the verdict the loop parsed from that
// return.
type ValidatorRun struct {
	Role   string `json:"role"`
	Brief  string `json:"brief"`
	Return string `json:"return"`
	// Verdict is the verdict the loop parsed from the return; empty until the
	// return is handed back. Pass is whether it lets the lane advance.
	Verdict string `json:"verdict,omitempty"`
	Pass    bool   `json:"pass"`
	// Audit is the fidelity audit's request and reading, on the
	// intent-auditor's run.
	Audit *AuditRun `json:"audit,omitempty"`
	// Route is the route that ran the validator when a runner ran it; absent
	// when the host ran it. It is the one field a runner-run review's record
	// differs in from a host-run one's (itd-2609201916056194 criterion 7).
	Route *runner.RouteRecord `json:"route,omitempty"`
	// Reviewer is the validator's index among its role's reviewers in the
	// round, from 0 (reviewers.go): absent reads as 0, the role's first or
	// only reviewer, which is how a round written before version 20 reads.
	Reviewer int `json:"reviewer,omitempty"`
	// Class is the model class the run's review set asked the reviewer for,
	// and Model the <provider>/<model> route the class map resolved it to;
	// both empty for a round opened with no review set and for the
	// intent-auditor, which keeps its single run.
	Class string `json:"class,omitempty"`
	Model string `json:"model,omitempty"`
	// Effort is the class's effort the reviewer was asked to run at
	// (itd-2611101419006280): handed to a runner that can pass it, asked of
	// the host, and never confirmed. Empty wherever Class is, and for a run
	// started before efforts.
	Effort string `json:"effort,omitempty"`
	// ModelStatus says how far Model is known to be the model that ran, once
	// the verdict is recorded: ModelReported when the runner that ran the
	// reviewer reported a model (Route.Model, beside it), ModelAsked when
	// only the asking is known, as for every host-run reviewer, whose model
	// is asked for and never confirmed, and ModelUnsent when the reviewer
	// route answered (Route.Ran is oracle.ReviewRP): that route is sent no
	// model, so Model was never asked of what ran. Empty while the reviewer
	// is out and wherever Model is.
	ModelStatus string `json:"model_status,omitempty"`
	// Located is how many located findings (findings.go) the loop read from a
	// reviewer's return when it recorded the verdict, 0 included, and
	// Findings the first maxLocatedFindings of them, kept on the lane's
	// latest round only and dropped from it too when the state would outgrow
	// its read (stateData); both absent on the intent-auditor, while the
	// reviewer is out, and on a verdict recorded before version 24.
	Located  *int      `json:"located,omitempty"`
	Findings []Finding `json:"findings,omitempty"`
	// WriterModels are every model that wrote into the lane up to the round
	// the reviewer judges, in the order they wrote (laneWriters): for each
	// implementer's receipt, the model its runner reported and the one the
	// receipt named, where each is known. ReviewerModel is the model the
	// reviewer was asked for, its class's or the class the loop took instead
	// when that class held a writer's model (reviewers.go), and once it
	// returned the model its runner reported, where one did; for a reviewer no
	// class was asked of, the model its runner reported, else the one its
	// return named. ReviewerNamed is the model its return named, kept only
	// where that is not the same model as ReviewerModel. All three are written
	// on the code-review roles alone. ModelsUnrecorded marks a reviewer an
	// earlier version had handed out before any of them were recorded: it is
	// set only as such a file is read, and keeps none of them.
	WriterModels     []string `json:"writer_models,omitempty"`
	ReviewerModel    string   `json:"reviewer_model,omitempty"`
	ReviewerNamed    string   `json:"reviewer_named,omitempty"`
	ModelsUnrecorded bool     `json:"models_unrecorded,omitempty"`
	// ReturnSHA256 is the SHA-256 of the return, in hex, as the loop read it
	// when it recorded the verdict: every later read of the return the
	// landing makes is held to it (recordedReturn). Absent while the
	// validator is out, and on a verdict recorded before version 31.
	ReturnSHA256 string `json:"return_sha256,omitempty"`
	// Connected marks the place as the connected model's (connected_review.go).
	Connected *ConnectedPlace `json:"connected,omitempty"`
}

// The statuses of a reviewer's model.
const (
	ModelAsked    = "asked"
	ModelReported = "reported"
	ModelUnsent   = "unsent"
)

// Comparison is how one role's reviewers in a round compared once every one
// of them had returned (reviewers.go): Outcome is ComparisonAgree,
// ComparisonDisagree (one verdict passes and another fails), or
// ComparisonNone when the role ran one reviewer, so no comparison was made.
// The round's verdict does not hang on it: any failing reviewer fails the
// round, which is the stricter verdict.
type Comparison struct {
	Role      string `json:"role"`
	Reviewers int    `json:"reviewers"`
	Outcome   string `json:"outcome"`
	// Verdicts are the role's verdicts, in reviewer order, as the loop
	// recorded them.
	Verdicts []string `json:"verdicts"`
}

// The outcomes of a comparison.
const (
	ComparisonAgree    = "agree"
	ComparisonDisagree = "disagree"
	ComparisonNone     = "none"
)

// AuditRun is the fidelity audit the lane that closes the spec takes, once, over
// the whole delivery (ruling AI): the receipt the close parks for the same
// record, the request, the range it reads, and what the loop read from the
// verdict. The verdict itself is the return the run names; the close consumes
// it (piece 9).
type AuditRun struct {
	ReceiptID string `json:"receipt_id"`
	Request   string `json:"request"`
	// BaseSHA..HeadSHA is the whole delivery: from the base of the run's first
	// lane to this lane's head.
	BaseSHA string `json:"base_sha"`
	HeadSHA string `json:"head_sha"`
	// Worst, NotMet and Inconclusive are read from the verdict.
	Worst        string   `json:"worst,omitempty"`
	NotMet       []string `json:"not_met,omitempty"`
	Inconclusive []string `json:"inconclusive,omitempty"`
	// Unmeetable names each criterion the verdict judged unmeetable as
	// written, "ac-N: <the auditor's reason>", redacted, made safe to show and
	// bounded (itd-50, criterion 2; unmeetableLines).
	Unmeetable []string `json:"unmeetable,omitempty"`
}

// Await is what a lane waits on: the agent a host must start, the brief it is
// handed and the receipt it writes.
type Await struct {
	// Role is the agent the host starts: an implementer, or a validator that
	// did not implement.
	Role string `json:"role"`
	// Brief is the file the agent is handed.
	Brief string `json:"brief"`
	// Receipt is where the agent writes its receipt; `implement receipt` is
	// called with this path.
	Receipt string    `json:"receipt"`
	Since   time.Time `json:"since"`
	// Kept is why a rate-limit checkpoint kept the await: its agent is gone,
	// but what it left could not be saved aside (ratelimit.go). A restart
	// re-tells an await so marked; "" for every other await.
	Kept string `json:"kept,omitempty"`
	// Answered is the reviewer route's answer its step placed at Receipt
	// (itd-6), recorded under the run's lock as it placed it; nil for every
	// other await, the host's included.
	Answered *RouteAnswer `json:"answered,omitempty"`
	// Paused is why the role waits for its runner, which failed to start it
	// (runner_pause.go): it is handed to no one, the host included, and a
	// later step retries it; nil for every other await.
	Paused *RunnerPause `json:"paused,omitempty"`
	// Running is the runner a step started for the role, claimed under the
	// lock so no other step starts a second one; nil when none is running.
	Running *RunnerClaim `json:"running,omitempty"`
	// Reviewer, Class and Model name a review set's reviewer (reviewers.go):
	// its index among its role's reviewers, the class it is asked for and the
	// <provider>/<model> route the class resolves to, which a runner is
	// handed as the request's model and a host is asked to start the agent
	// on. Nil and empty for every other await.
	Reviewer *int   `json:"reviewer,omitempty"`
	Class    string `json:"class,omitempty"`
	Model    string `json:"model,omitempty"`
	// Effort is the class's effort the reviewer is asked to run at, which a
	// runner that can pass it is handed and a host is asked for; empty for
	// every other await and for a run started before efforts.
	Effort string `json:"effort,omitempty"`
}

// RouteAnswer is the answer a reviewer route placed at an await's return path:
// the route, and the SHA-256 (hex) of the bytes it placed. The receipt records
// the review as the route's only when the return its verifier reads has that
// digest.
type RouteAnswer struct {
	Route  string `json:"route"`
	SHA256 string `json:"sha256"`
}

// Entry is one line of the run record.
type Entry struct {
	At   time.Time `json:"at"`
	Lane string    `json:"lane,omitempty"`
	// Stage is the stage the entry records: a lane stage, "start", "open" (a
	// later lane opened for its spec step) or "receipt".
	Stage string `json:"stage"`
	Note  string `json:"note,omitempty"`
	// Issue is the issue a reservation line is for, written only in a run with
	// members (itd-2611201450052326), so one issue's line is never read as
	// another's; a run with members reads a reservation line naming none as
	// the lead's (lineIssue).
	Issue string `json:"issue,omitempty"`
}

// Member is one issue a run carries beside its lead (itd-2611201450052326,
// spc-2611201455051897 step 1): its id, the footprint it is reserved with,
// when the run reserved it on the shared remote, its hand-back once it is
// handed back alone, and whether the drain has split the run.
type Member struct {
	Issue      string     `json:"issue"`
	Footprint  []string   `json:"footprint"`
	ReservedAt *time.Time `json:"reserved_at,omitempty"`
	HandBack   *HandBack  `json:"hand_back,omitempty"`
	Split      bool       `json:"split,omitempty"`
}

// hasMembers reports whether the run carries members.
func (s State) hasMembers() bool { return len(s.Bundle) > 0 }

// Issues is every issue of the run, in order: the lead, then each member,
// leaving out each handed back alone, the lead included. A run with no
// members is its key alone, which every reservation act iterates as it reads
// the one key today.
func (s State) Issues() []string {
	var out []string
	if s.LeadHandBack == nil {
		out = append(out, s.Key)
	}
	for _, m := range s.Bundle {
		if m.HandBack == nil {
			out = append(out, m.Issue)
		}
	}
	return out
}

// split reports whether the drain has split the run.
func (s State) split() bool {
	return slices.ContainsFunc(s.Bundle, func(m Member) bool { return m.Split })
}

// covers reports whether the run still carries id: an issue of Issues(), and
// no issue at all once the drain has split the run (spc-2611201455051897
// step 5). So a run no longer holding an issue is never found as its run.
func (s State) covers(id string) bool {
	if s.split() {
		return false
	}
	return slices.ContainsFunc(s.Issues(), func(i string) bool { return recordid.SameID(i, id) })
}

// member is the index of the member id names, -1 for the lead or an id the
// run does not carry.
func (s State) member(id string) int {
	return slices.IndexFunc(s.Bundle, func(m Member) bool { return recordid.SameID(m.Issue, id) })
}

// reservedAt is when the run reserved id: the run's own for the lead, a
// member's for a member; nil for one it holds no reservation on.
func (s State) reservedAt(id string) *time.Time {
	if i := s.member(id); i >= 0 {
		return s.Bundle[i].ReservedAt
	}
	if recordid.SameID(id, s.Key) {
		return s.ReservedAt
	}
	return nil
}

// reservedIssues is each issue of Issues() whose reservation the run
// records: what the renewal, the fences and the releases iterate. A run with
// no members is its key while it records a reservation, and nothing else.
func (s State) reservedIssues() []string {
	var out []string
	for _, id := range s.Issues() {
		if s.reservedAt(id) != nil {
			out = append(out, id)
		}
	}
	return out
}

// forIssue is s read as the run of id alone, for an act on one issue's
// reservation that reads the run's key (lapseTail, recordMovedOn).
func (s State) forIssue(id string) State {
	s.Key = id
	return s
}

// lineIssue is the issue a reservation line is for: its own, or the lead's
// for a line naming none.
func (s State) lineIssue(e Entry) string {
	if e.Issue != "" {
		return e.Issue
	}
	return s.Key
}

// issueOn is the `issue` a reservation line for id carries: id in a run with
// members, and none in a run without.
func (s State) issueOn(id string) string {
	if s.hasMembers() {
		return id
	}
	return ""
}

// digested reports the first validator, in a state, that carries the digest of
// its return, which only version 31 and later write; "" when there is none.
func (s State) digested() string {
	for _, l := range s.Lanes {
		for _, r := range l.Validation {
			for _, v := range r.Validators {
				if v.ReturnSHA256 != "" {
					return fmt.Sprintf("`return_sha256` on %s's round %d %s", l.ID, r.Round, v.Role)
				}
			}
		}
	}
	return ""
}

// rearmed reports the first landing, in a state, that carries a re-arm count,
// the removal it last armed again for or the time of its own last arming,
// which only version 32 and later write; "" when there is none.
func (s State) rearmed() string {
	for _, l := range s.Lanes {
		ld := l.Landing
		switch {
		case ld == nil:
		case ld.Rearms != 0:
			return "`rearms` on " + l.ID
		case ld.RearmedRemoval != nil:
			return "`rearmed_removal` on " + l.ID
		case ld.ArmedAt != nil:
			return "`armed_at` on " + l.ID
		}
	}
	return ""
}

// unmeetable reports the first audit or hand-back, in a state, that names a
// criterion judged unmeetable as written, which only version 33 and later
// write; "" when there is none.
func (s State) unmeetable() string {
	for _, l := range s.Lanes {
		if l.HandBack != nil && len(l.HandBack.Unmeetable) > 0 {
			return "`unmeetable` on " + l.ID + "'s hand-back"
		}
		for _, r := range l.Validation {
			for _, v := range r.Validators {
				if v.Audit != nil && len(v.Audit.Unmeetable) > 0 {
					return fmt.Sprintf("`unmeetable` on %s's round %d audit", l.ID, r.Round)
				}
			}
		}
	}
	return ""
}

// preflightFixed reports the first lane, in a state, whose landing noted a
// failed preflight or that keeps a fix round's preflight output on a sync,
// which only version 34 and later write, or "".
func (s State) preflightFixed() string {
	for _, l := range s.Lanes {
		if l.Landing != nil && l.Landing.PreflightFailed != nil {
			return "`preflight_failed` on " + l.ID + "'s landing"
		}
		for _, y := range l.Syncs {
			if y.PreflightLog != "" {
				return "`preflight_log` on " + l.ID + "'s sync"
			}
		}
	}
	return ""
}

// adoptedLanding names the first landing that adopted a pull request opened
// outside the loop (adopt.go), or "".
func (s State) adoptedLanding() string {
	for _, l := range s.Lanes {
		if l.Landing.adopted() {
			return "`adopted_from` on " + l.ID + "'s landing"
		}
	}
	return ""
}

// queueStuck names the first landing that carries a mark of a stuck
// merge-queue entry, which only version 36 and later write, or "".
func (s State) queueStuck() string {
	for _, l := range s.Lanes {
		if l.Landing != nil && l.Landing.QueueStuck != nil {
			return "`queue_stuck` on " + l.ID + "'s landing"
		}
	}
	return ""
}

// connectedPlaced names the first place a state gives a connected model, ""
// when there is none.
func (s State) connectedPlaced() string {
	for _, l := range s.Lanes {
		for _, r := range l.Validation {
			for i, v := range r.Validators {
				if v.Connected != nil {
					return fmt.Sprintf("`connected` on %s's round %d validator %d", l.ID, r.Round, i+1)
				}
			}
		}
	}
	return ""
}

// codexPlaced names the first place a state gives Codex, "" when there is none.
func (s State) codexPlaced() string {
	for _, l := range s.Lanes {
		for _, r := range l.Validation {
			for i, v := range r.Validators {
				if c := v.Connected; c != nil && (c.Codex || c.StaleAt != nil || c.NotBefore != nil || c.Profile != "" || c.WaitingSince != nil) {
					return fmt.Sprintf("`connected.codex` on %s's round %d validator %d", l.ID, r.Round, i+1)
				}
			}
		}
	}
	for i, f := range s.Fallbacks {
		if f.Place != "" {
			return fmt.Sprintf("`place` on fallback receipt %d", i+1)
		}
	}
	return ""
}

// connectedPlaceRefusal is the refusal of a return handed in for a place the
// connected model or Codex holds, in any state, or nil: only abcd's own call
// fills it.
func (s State) connectedPlaceRefusal(repoRoot, receipt string) *Refusal {
	for _, l := range s.Lanes {
		for _, r := range l.Validation {
			for _, v := range r.Validators {
				if v.connectedModels() && samePath(repoRoot, receipt, v.Return) {
					whose, call := "the connected model's", "abcd's connected call"
					if v.Connected.Codex {
						whose, call = "Codex's", "abcd's own launch of codex"
					}
					return refuse("receipt", "", l.ID, fmt.Sprintf("%s is %s place (round %d's %s, %s): only %s fills it, "+
						"so nothing was taken from the file", v.Return, whose, r.Round, v.Role, v.Connected.Status, call),
						"run `abcd implement step`, which sends it, or says why it waits or is held")
				}
			}
		}
	}
	return nil
}

// returnDigestsWritten reports whether every validator's digest of its return
// is one the loop writes: absent, or a SHA-256 in lower-case hex.
func (s State) returnDigestsWritten() bool {
	for _, l := range s.Lanes {
		for _, r := range l.Validation {
			for _, v := range r.Validators {
				if v.ReturnSHA256 != "" && !sha256Hex(v.ReturnSHA256) {
					return false
				}
			}
		}
	}
	return true
}

// bundled reports the first thing, in a state, that only version 30 and later
// write: a run's members, the lead's own hand-back or the issue a record line
// names; "" when there is none.
func (s State) bundled() string {
	switch {
	case len(s.Bundle) > 0:
		return "`bundle`"
	case s.LeadHandBack != nil:
		return "`lead_hand_back`"
	}
	for i, e := range s.Record {
		if e.Issue != "" {
			return fmt.Sprintf("`issue` on record line %d", i+1)
		}
	}
	return ""
}

// laneHandedBack reports whether l carries a hand-back at handed-back or at
// discarded, the stage a discard moves a handed-back lane on to: the lane test
// issueHandedBack reads.
func laneHandedBack(l Lane) bool {
	return l.HandBack != nil && (l.Stage == StageHandedBack || l.Stage == StageDiscarded)
}

// bundleWritten reports whether a run's members are ones the loop writes: an
// issue run's, each a plain issue id other than the lead's and the others',
// with a footprint of plain repository paths and a hand-back of plain text;
// a lead's own hand-back only beside members; every issue handed back alone
// only beside a lane carrying its hand-back at handed-back or discarded, as
// the loop hands the lane back with the last and a discard moves it on; and a record line's issue only in a run with members, naming the lead
// or a member.
func (s State) bundleWritten() bool {
	if s.LeadHandBack != nil && !s.hasMembers() {
		return false
	}
	if s.hasMembers() && s.Issue() == "" {
		return false
	}
	if s.hasMembers() && len(s.Issues()) == 0 && !slices.ContainsFunc(s.Lanes, laneHandedBack) {
		return false
	}
	seen := map[string]bool{s.Key: true}
	for _, m := range s.Bundle {
		if !validIssueKey(m.Issue) || seen[m.Issue] || len(m.Footprint) == 0 {
			return false
		}
		seen[m.Issue] = true
		for _, p := range m.Footprint {
			if !fsutil.ValidRelPath(p) || !plainStored(p) {
				return false
			}
		}
	}
	probe := s
	probe.Lanes = nil
	for _, hb := range s.bundleHandBacks() {
		probe.Lanes = append(probe.Lanes, Lane{HandBack: hb})
	}
	if !probe.handBacksWritten() {
		return false
	}
	for _, e := range s.Record {
		if e.Issue != "" && !seen[e.Issue] {
			return false
		}
	}
	return true
}

// bundleHandBacks is the lead's own hand-back and each member's, those set.
func (s State) bundleHandBacks() []*HandBack {
	var out []*HandBack
	if s.LeadHandBack != nil {
		out = append(out, s.LeadHandBack)
	}
	for _, m := range s.Bundle {
		if m.HandBack != nil {
			out = append(out, m.HandBack)
		}
	}
	return out
}

// maskedBundle is st with every string version 30 added masked as State.masked
// masks the rest: each member's issue, footprint and hand-back, the lead's own
// hand-back, and the issue a record line names, each copied, so st is never
// changed underneath its caller.
func (st State) maskedBundle() State {
	st.LeadHandBack = maskPtr(st.LeadHandBack, HandBack.masked)
	st.Bundle = maskEach(st.Bundle, func(m Member) Member {
		m.Issue = line(m.Issue)
		m.Footprint = maskEach(m.Footprint, line)
		m.HandBack = maskPtr(m.HandBack, HandBack.masked)
		return m
	})
	st.Record = maskEach(st.Record, func(e Entry) Entry {
		e.Issue = line(e.Issue)
		return e
	})
	return st
}

// Complete reports whether the run has nothing left: every lane is done (or,
// in an issue run, discarded) and no spec step is waiting for one.
func (s State) Complete() bool {
	if len(s.Pending) > 0 {
		return false
	}
	for _, l := range s.Lanes {
		// An issue run's lane discarded after it was handed back as stuck is
		// over (stuck.go): the issue is a person's, and the run holds nothing.
		if l.Stage != StageDone && (l.Stage != StageDiscarded || s.Issue() == "") {
			return false
		}
	}
	return true
}

// picked reports whether the state carries anything only a pick writes.
func (s State) picked() bool {
	if s.Pick != nil {
		return true
	}
	for _, l := range s.Lanes {
		if l.PickSHA != "" {
			return true
		}
	}
	return false
}

// capped reports whether the state carries anything only a version-6 run
// writes: the pace's fix-round cap, or a lane handed back.
func (s State) capped() bool {
	if s.Pace != nil && s.Pace.FixRounds.Layer != "" {
		return true
	}
	for _, l := range s.Lanes {
		if l.HandBack != nil || l.Stage == StageHandedBack {
			return true
		}
	}
	return false
}

// landed reports whether the state carries anything only a version-7 run
// writes: a landing, a lane's verified receipts or declared fixes, or a
// captured transcript.
func (s State) landed() bool {
	if len(s.Transcripts) > 0 {
		return true
	}
	for _, l := range s.Lanes {
		if l.Landing != nil || len(l.Receipts) > 0 || len(l.Resolves) > 0 {
			return true
		}
	}
	return false
}

// routed reports whether the state carries anything only a version-8 run
// writes: a fallback receipt, or a runner's route on a receipt or a return.
func (s State) routed() bool {
	return len(s.Fallbacks) > 0 || s.firstRoute(func(r storedRoute) string { return r.where() }) != ""
}

// storedRoute is one route record a state stores, and where it stores it: on
// an implementer's verified receipt (Receipt, counted from 1) or on a
// validator's return (Round, and Validator counted from 1). Route is never
// nil.
type storedRoute struct {
	Route *runner.RouteRecord
	// Lane is the lane's id, and Role the role the receipt or the return is
	// of.
	Lane, Role string
	// Receipt is the receipt's place among its lane's, from 1; 0 on a
	// validator's return.
	Receipt int
	// Round is the validation round's number and Validator the validator's
	// place in it, from 1; both 0 on a receipt.
	Round, Validator int
}

// where names the route by its place.
func (r storedRoute) where() string {
	if r.Receipt > 0 {
		return fmt.Sprintf("%s's receipt %d's route", r.Lane, r.Receipt)
	}
	return fmt.Sprintf("%s's round %d validator %d's route", r.Lane, r.Round, r.Validator)
}

// holder names what carries the route, by its role.
func (r storedRoute) holder() string {
	if r.Receipt > 0 {
		return r.Lane + "'s " + r.Role + " receipt"
	}
	return r.Lane + "'s " + r.Role + " return"
}

// eachRoute is the one walk over every route record a state stores, in the
// order the file lists them: it hands each to visit, and stops at the first
// visit that returns false. Every check of a route's fields goes through it
// (firstRoute), so a place that stores a route is added here and nowhere
// else, and no check can miss it (iss-2610230235262742).
func (s State) eachRoute(visit func(storedRoute) bool) {
	for _, l := range s.Lanes {
		for i, r := range l.Receipts {
			if r.Route != nil && !visit(storedRoute{Route: r.Route, Lane: l.ID, Role: r.Role, Receipt: i + 1}) {
				return
			}
		}
		for _, v := range l.Validation {
			for i, vr := range v.Validators {
				if vr.Route != nil && !visit(storedRoute{Route: vr.Route, Lane: l.ID, Role: vr.Role, Round: v.Round, Validator: i + 1}) {
					return
				}
			}
		}
	}
}

// firstRoute is what check says of the first stored route it says anything
// of, or "": a check is a function of one route, and names what the route
// carries.
func (s State) firstRoute(check func(storedRoute) string) string {
	var found string
	s.eachRoute(func(r storedRoute) bool {
		found = check(r)
		return found == ""
	})
	return found
}

// validated reports whether the state carries anything only the validate
// stage writes.
func (s State) validated() bool {
	for _, l := range s.Lanes {
		if len(l.Validation) > 0 {
			return true
		}
	}
	return false
}

// kept reports the first await, in a state, that carries `kept`, which only
// version 10 and later write, or "".
func (s State) kept() string {
	for _, l := range s.Lanes {
		for _, a := range l.Awaits {
			if a.Kept != "" {
				return "`kept` on " + l.ID + "'s " + a.Role
			}
		}
	}
	return ""
}

// answered reports the first await, in a state, that carries `answered`,
// which only version 12 and later write, or "".
func (s State) answered() string {
	for _, l := range s.Lanes {
		for _, a := range l.Awaits {
			if a.Answered != nil {
				return "`answered` on " + l.ID + "'s " + a.Role
			}
		}
	}
	return ""
}

// spent reports the first fallback receipt, in a state, that carries a killed
// launch's `spent`, which only version 19 and later write, or "".
func (s State) spent() string {
	for _, f := range s.Fallbacks {
		if f.Spent != nil {
			return "`spent` on a fallback receipt of the " + f.Role
		}
	}
	return ""
}

// pausedOnRunner reports the first await, in a state, that carries `paused`
// or `running`, which only version 18 and later write, or "".
func (s State) pausedOnRunner() string {
	for _, l := range s.Lanes {
		for _, a := range l.Awaits {
			switch {
			case a.Paused != nil:
				return "`paused` on " + l.ID + "'s " + a.Role
			case a.Running != nil:
				return "`running` on " + l.ID + "'s " + a.Role
			}
		}
	}
	return ""
}

// metered reports the first route, in a state, that carries either side of
// its run, which only version 14 and later write, or "".
func (s State) metered() string {
	return s.firstRoute(func(r storedRoute) string {
		if reflect.DeepEqual(r.Route.Sides, runner.Sides{}) {
			return ""
		}
		return r.where()
	})
}

// efforted reports the first route, in a state, that carries the effort its
// runner was asked for, which only version 25 and later write, or "". The
// efforts a state carries anywhere else are renamed's.
func (s State) efforted() string {
	return s.firstRoute(func(r storedRoute) string {
		switch {
		case r.Route.EffortAsked == "":
			return ""
		case r.Receipt > 0:
			return "an effort on " + r.where()
		}
		return fmt.Sprintf("an effort on %s's round %d validator %d", r.Lane, r.Round, r.Validator)
	})
}

// shown names the first field only version 21 and later write that the run carries, or
// "".
func (s State) shown() string {
	for _, l := range s.Lanes {
		if l.Landing != nil && l.Landing.GateUnreadSince != nil {
			return l.ID + "'s gate_unread_since"
		}
		for _, r := range l.Validation {
			if len(r.ResolvesShown) > 0 {
				return fmt.Sprintf("%s's round %d's resolves_shown", l.ID, r.Round)
			}
		}
	}
	return ""
}

// settledSpec names the first field only version 22 and later write that the run
// carries, or "".
func (s State) settledSpec() string {
	for _, l := range s.Lanes {
		if l.Landing != nil && l.Landing.SpecSettled {
			return l.ID + "'s spec_settled"
		}
	}
	return ""
}

// pinKey names the first of a route's pin fields, or its `local`, that the
// route carries, or "": the fields the run state's version 16 and the drain
// state's version 2 added.
func pinKey(r *runner.RouteRecord) string {
	switch {
	case r == nil:
		return ""
	case r.ProviderPin != nil:
		return "provider_pin"
	case r.PinConfigSHA256 != "":
		return "pin_config_sha256"
	case r.LocalPin != nil:
		return "local_pin"
	case r.LocalServed != nil:
		return "local_served"
	case r.Local:
		return "local"
	}
	return ""
}

// pinned reports the first route, in a state, that carries a pin or names
// its model as local, which only version 16 and later write, or "".
func (s State) pinned() string {
	return s.firstRoute(func(r storedRoute) string {
		if k := pinKey(r.Route); k != "" {
			return "`" + k + "` on " + r.where()
		}
		return ""
	})
}

// overridden reports the first route record, in a state, that carries
// `override`, which only version 16 and later write, or "".
func (s State) overridden() string {
	return s.firstRoute(func(r storedRoute) string {
		if r.Route.Override != "" {
			return "`override` on " + r.holder()
		}
		return ""
	})
}

// rounded reports the first validation round, in a state, that carries
// `routes`, which only version 16 and later write, or "".
func (s State) rounded() string {
	for _, l := range s.Lanes {
		for _, v := range l.Validation {
			if len(v.Routes) > 0 {
				return fmt.Sprintf("`routes` on %s's round %d", l.ID, v.Round)
			}
		}
	}
	return ""
}

// versionCheck is one row of the read's refusals: what a file of version
// highest or lower never wrote. carries names the first such thing a state
// carries, or "".
type versionCheck struct {
	// lowest bounds the row from below when it is not 0: the two oldest rows
	// hold only files of the versions the loop wrote, and a file stating a
	// version below them is refused as a version this abcd does not read.
	lowest int
	// highest is the last version that never wrote what carries names.
	highest int
	carries func(State) string
}

// carrying makes a check of a yes or no: what when the state has it.
func carrying(what string, has func(State) bool) func(State) string {
	return func(s State) string {
		if has(s) {
			return what
		}
		return ""
	}
}

// versionChecks is every refusal of an older file carrying a newer field, in
// the order the read tries them: oldest version first, so a file is refused
// for the oldest thing it could not have written. A version that adds a field
// adds its row here, and a field of a route its check through firstRoute
// (iss-2610230235262742).
var versionChecks = []versionCheck{
	{lowest: schemaVersionUnpaced, highest: schemaVersionUnpaced, carries: carrying("a pace", func(s State) bool { return s.Pace != nil })},
	{lowest: schemaVersionUnpaced, highest: schemaVersionUnpicked, carries: carrying("a pick", State.picked)},
	{highest: schemaVersionUnvalidated, carries: carrying("a validation", State.validated)},
	{highest: schemaVersionUncapped, carries: carrying("a fix-round cap or a hand-back", State.capped)},
	{highest: schemaVersionUnlanded, carries: carrying("a landing, a verified receipt or a captured transcript", State.landed)},
	{highest: schemaVersionUnrouted, carries: carrying("a fallback or a runner's route", State.routed)},
	{highest: schemaVersionUnkept, carries: State.kept},
	{highest: schemaVersionUnreserved, carries: carrying("a reservation", func(s State) bool { return s.ReservedAt != nil })},
	{highest: schemaVersionUnanswered, carries: State.answered},
	{highest: schemaVersionUnrefused, carries: State.refused},
	{highest: schemaVersionUnmetered, carries: func(s State) string {
		if r := s.metered(); r != "" {
			return "both sides of " + r
		}
		return ""
	}},
	{highest: schemaVersionUnreviewed, carries: carrying("a review set", func(s State) bool { return s.Review != nil })},
	{highest: schemaVersionUnpinned, carries: State.overridden},
	{highest: schemaVersionUnpinned, carries: State.rounded},
	{highest: schemaVersionUnpinned, carries: State.pinned},
	{highest: schemaVersionUnplanned, carries: State.autoPlanned},
	{highest: schemaVersionUnpaused, carries: State.pausedOnRunner},
	{highest: schemaVersionUnspent, carries: State.spent},
	{highest: schemaVersionUnkeyed, carries: State.keyed},
	{highest: schemaVersionUnshown, carries: State.shown},
	{highest: schemaVersionUnprofiled, carries: carrying("a profile", func(s State) bool { return s.Profile != "" })},
	{highest: schemaVersionUnsettled, carries: State.settledSpec},
	{highest: schemaVersionUnlocated, carries: State.located},
	{highest: schemaVersionUnrenamed, carries: State.renamed},
	{highest: schemaVersionUnrenamed, carries: State.efforted},
	{highest: schemaVersionUnadmitted, carries: carrying("an admission", func(s State) bool { return s.Admitted != nil })},
	{highest: schemaVersionUnmodelled, carries: State.modelled},
	{highest: schemaVersionUnjudged, carries: State.judged},
	{highest: schemaVersionUnreasoned, carries: State.strikesKept},
	{highest: schemaVersionUnbundled, carries: State.bundled},
	{highest: schemaVersionUndigested, carries: State.digested},
	{highest: schemaVersionUnrearmed, carries: State.rearmed},
	{highest: schemaVersionUnmeetable, carries: State.unmeetable},
	{highest: schemaVersionUnfixed, carries: State.preflightFixed},
	{highest: schemaVersionUnadopted, carries: State.adoptedLanding},
	{highest: schemaVersionUnstuck, carries: State.queueStuck},
	{highest: schemaVersionUnconnected, carries: State.connectedPlaced},
	{highest: schemaVersionUncodexed, carries: State.codexPlaced},
}

// unwritten names the first thing the state carries that a file stating
// version never wrote, by versionChecks, or "".
func (s State) unwritten(version int) string {
	for _, c := range versionChecks {
		if version > c.highest || (c.lowest != 0 && version < c.lowest) {
			continue
		}
		if what := c.carries(s); what != "" {
			return what
		}
	}
	return ""
}

// refused reports the first lane, in a state, that carries `refused`, which
// only version 13 and later write, or "".
func (s State) refused() string {
	for _, l := range s.Lanes {
		if l.Refused != nil {
			return "`refused` on " + l.ID
		}
	}
	return ""
}

// parallel reports what, in a state, only version 9 writes: the name of the
// first key or stage found, or "".
func (s State) parallel() string {
	if len(s.Waiting) > 0 {
		return "`waiting`"
	}
	for _, p := range s.Pending {
		if p.Needs != nil {
			return "`needs` on pending step " + fmt.Sprint(p.Number)
		}
	}
	for _, l := range s.Lanes {
		switch {
		case len(l.Awaits) > 0:
			return "`awaits` on " + l.ID
		case len(l.Syncs) > 0:
			return "`syncs` on " + l.ID
		case l.Hold != nil:
			return "`hold` on " + l.ID
		case l.Landing != nil && l.Landing.CheckWaitSince != nil:
			return "`check_wait_since` on " + l.ID
		case l.Stage == StageHeld || l.Stage == StageDiscarded:
			return "the stage `" + string(l.Stage) + "` on " + l.ID
		}
	}
	return ""
}

// current returns the index of the first lane with anything left — not done
// and not discarded — or -1 when there is none. It is the lane a result
// names when a call moved none in particular.
func (s State) current() int {
	for i, l := range s.Lanes {
		if l.Stage != StageDone && l.Stage != StageDiscarded {
			return i
		}
	}
	return -1
}

// awaiting is the lane's first await, or nil.
func (l Lane) awaiting() *Await {
	if len(l.Awaits) == 0 {
		return nil
	}
	a := l.Awaits[0]
	return &a
}

// runRel is a run's directory, relative to the checkout root.
func runRel(runID string) string { return RunRelDir + "/" + runID }

// Issue is the issue an issue-keyed run fixes (decision 10), or "" for a run
// that builds an intent.
func (s State) Issue() string {
	if validIssueKey(s.Key) {
		return s.Key
	}
	return ""
}

// StateRelPath is a run's state file, relative to the checkout root.
func StateRelPath(runID string) string { return runRel(runID) + "/" + StateFileName }

// ReadState is the state file's one reader. It refuses a run id of the wrong
// shape before building a path from it, reads through the checkout's os.Root
// (so a symlinked component cannot walk the read out of the checkout), decodes
// strictly — an unknown field is a file some other writer produced — and holds
// the file to the version and the id it is stored under.
func ReadState(repoRoot, runID string) (State, error) {
	if !ValidRunID(runID) {
		return State{}, refuse("state", "", "", fmt.Sprintf("the run given (%s) is not a run id (run-<16 digits>)", termsafe.DescribeRefused(runID)),
			"name a run `abcd implement status` lists")
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return State{}, fmt.Errorf("opening the checkout to read the run state: %w", err)
	}
	defer root.Close()
	return readStateIn(root, runID)
}

func readStateIn(root *os.Root, runID string) (State, error) {
	st, _, err := readStatedIn(root, runID)
	return st, err
}

// readStatedIn is readStateIn with the version the file states (readListedStated),
// which a save by a session that may not be the run's driver judges (mayWholeSave).
func readStatedIn(root *os.Root, runID string) (State, int, error) {
	if rf := tierRefusal("state", "", localtier.Untracked(root.Name(), StateRelPath(runID))); rf != nil {
		return State{}, 0, rf
	}
	return readListedStated(root, runID)
}

// statedOnDisk is the version the run's state file states, peeked as decodeState
// peeks it; present is false when there is no file.
func statedOnDisk(root *os.Root, runID string) (stated int, present bool, err error) {
	rel := StateRelPath(runID)
	data, err := fsutil.ReadGuardedInRoot(root, rel, maxStateBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, false, nil
	}
	if err != nil {
		return 0, true, fmt.Errorf("reading %s: %w", rel, err)
	}
	var peek struct {
		SchemaVersion int `json:"schema_version"`
	}
	if err := json.Unmarshal(data, &peek); err != nil {
		return 0, true, refuse("state", "", "", rel+" does not parse as a run state, so it is not replaced",
			"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
	}
	return peek.SchemaVersion, true, nil
}

// readListedState is readStateIn for a run runIDs listed: the listing asked
// git once for every run beneath it, so a loop over many runs asks no more.
func readListedState(root *os.Root, runID string) (State, error) {
	st, _, err := readListedStated(root, runID)
	return st, err
}

// readListedStated is readListedState with the version the file states, as
// decodeState returns it and before an older version is read as this abcd's:
// the returned State always says SchemaVersion, so a caller that must know
// whose file it holds (settlesHere) asks this.
func readListedStated(root *os.Root, runID string) (State, int, error) {
	rel := StateRelPath(runID)
	data, err := fsutil.ReadGuardedInRoot(root, rel, maxStateBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return State{}, 0, refuse("state", "", "", "no run "+runID+" in this checkout",
			"name a run `abcd implement status` lists, or start one with `abcd build <itd-N>`")
	}
	if err != nil {
		// A symlinked file or run directory, or one the filesystem will not
		// hand over, fails closed in the refusal shape: it is not a file the
		// loop wrote.
		return State{}, 0, refuse("state", "", "", fmt.Sprintf("%s cannot be read as the run's state: %v", rel, err),
			"the loop writes a regular file in a real directory; restore that, or remove the run directory "+runRel(runID))
	}
	// One strict decode, the lane receipt's: a repeated key, a field State
	// does not name and a second document are each refused (iss-2609281204381700).
	// A file of a version that named the lane's stage `step` is decoded as
	// strictly in its own shape and migrated; the version is peeked first, and
	// the peek decides only which shape the strict decode holds the file to.
	st, err := decodeState(data)
	if err != nil {
		var sr *Refusal
		if errors.As(err, &sr) {
			sr.Reason = rel + " " + sr.Reason
			if sr.Remedy == "" {
				sr.Remedy = "the loop is the file's only writer; restore it or remove the run directory " + runRel(runID)
			}
			return State{}, 0, sr
		}
		return State{}, 0, refuse("state", "", "", fmt.Sprintf("%s does not parse as a run state: %v", rel, err),
			"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
	}
	stated := st.SchemaVersion
	if what := st.unwritten(st.SchemaVersion); what != "" {
		return State{}, 0, refuse("state", "", "", fmt.Sprintf("%s is schema version %d but carries %s, which version %d never wrote", rel, st.SchemaVersion, what, st.SchemaVersion),
			"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
	}
	switch {
	case st.SchemaVersion >= schemaVersionUnpaced && st.SchemaVersion <= schemaVersionUnrenamed:
		// Read as the current version, its stages already carried over by
		// decodeState when it named them `step` and its class labels renamed
		// here; the next write carries it, and this read writes nothing.
		if !st.renameClasses() {
			return State{}, 0, refuse("state", "", "", fmt.Sprintf("%s is schema version %d but carries a class label other than top, middle, below and smallest, "+
				"the names version %d wrote (the value is not repeated here)", rel, st.SchemaVersion, st.SchemaVersion),
				"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
		}
		st.SchemaVersion = SchemaVersion
	case st.SchemaVersion >= schemaVersionUnadmitted && st.SchemaVersion <= schemaVersionUnreasoned:
		// Read as the current version, with no admission at version 25, no
		// reviewer's models or class map before version 27, no judge before
		// version 28 and no strike kept on a judge at any of them, its class
		// labels already the names it wrote; a version-28 judge takes the
		// strikes its round's findings still carry. The next write carries
		// it, and this read writes nothing.
		st.keepStrikes()
		st.SchemaVersion = SchemaVersion
	case st.SchemaVersion >= schemaVersionUnbundled && st.SchemaVersion <= schemaVersionUncodexed:
		// Read as the current version, a run with no members at version 29, no
		// digest of a validator's return before version 31, no re-arm or
		// arming time on a landing before version 32, nothing judged
		// unmeetable before version 33, no preflight failure noted or fixed
		// before version 34, no pull request adopted before version 35, no
		// stuck queue entry marked before version 36, no place a connected
		// model's before version 37, and no place Codex's at any of them. The
		// next write carries it, and this read writes nothing.
		st.SchemaVersion = SchemaVersion
	case st.SchemaVersion != SchemaVersion:
		return State{}, 0, refuse("state", "", "", fmt.Sprintf("%s is schema version %d; this abcd reads versions %d to %d", rel, st.SchemaVersion, schemaVersionUnpaced, SchemaVersion),
			"run the abcd that wrote it")
	}
	if st.Profile != "" && !runner.PlainProfileName(st.Profile) {
		return State{}, 0, refuse("state", "", "", fmt.Sprintf("%s carries a profile that is no plain name (the value is not repeated here)", rel),
			"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
	}
	// The admission reaches a commit message as its trailer, so a hand edit
	// carrying anything but what the start writes is refused, never copied; the
	// refusal does not echo it.
	if st.Admitted != nil {
		if why := st.Admitted.Check(); why != "" {
			return State{}, 0, refuse("state", "", "", rel+" carries an admission the loop never writes: "+why,
				"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
		}
	}
	if st.RunID != runID {
		return State{}, 0, refuse("state", "", "", fmt.Sprintf("%s names run %q, not the run it is stored under", rel, st.RunID),
			"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
	}
	// The stored pace names the layers and origins the resolver writes, so no
	// other text reaches `implement record --json`, a start's payload or a
	// resume's refusal; the refusal does not echo it (iss-2610121206163414).
	if st.Pace != nil && !st.Pace.written() {
		return State{}, 0, refuse("state", "", "", rel+" carries a pace the loop never writes: a setting whose layer is not "+
			strings.Join(paceLayers, ", ")+", or whose origin carries a control, bidi or zero-width rune",
			"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
	}
	// The stored review set is one the resolver writes, as the pace is: its
	// classes are ones the map carries and its layers the resolver's, so a
	// hand edit never reaches a reviewer's model or a --json stream.
	if st.Review != nil && !st.Review.written() {
		return State{}, 0, refuse("state", "", "", rel+" carries a review set the loop never writes: a role, class or layer it does not name, "+
			"a list past its ceiling, or a model or origin carrying a control, bidi or zero-width rune",
			"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
	}
	// A lane's stored hand-back carries only text the loop writes, so none
	// reaches a --json stream raw; the refusal does not echo it
	// (iss-2610121516559163).
	// A reviewer's class and model are the ones the run's stored review set
	// names for its role at its index, so a hand edit never reaches a
	// runner's request or an awaiting payload with a model the run did not
	// resolve for that class.
	// A reviewer an earlier version handed out records no models: it is
	// marked so as such a file is read, and only then (markUnrecorded).
	if stated <= schemaVersionUnmodelled {
		st.markUnrecorded()
	}
	if !st.reviewersWritten() {
		return State{}, 0, refuse("state", "", "", rel+" carries a reviewer the loop never writes: an index past its role's reviewers, "+
			"a class or model other than the one the run's review set names for that reviewer or the move from it takes, "+
			"writers other than the lane's receipts give, a reviewer's model that counts as a writer's or names no model where one is due, "+
			"or a model status other than asked, reported, or unsent on a review the reviewer route answered",
			"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
	}
	// A reviewer's located findings are the ones the loop reads from its
	// return: a plain repository path and a line each, so a hand edit never
	// reaches a --json stream with text the loop did not read as a location.
	if !st.findingsWritten() {
		return State{}, 0, refuse("state", "", "", rel+" carries located findings the loop never writes: on a validator with no recorded reviewer verdict, "+
			"more or fewer than its count, a file that is no plain repository path, a status where no fix report answered it, or reviewers citing it other than the round's",
			"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
	}
	// A round's judge and its strikes are the ones the loop records from the
	// run's active judge's return, so a hand edit never strikes a finding, nor
	// reaches a --json stream with a reason the loop did not read (judge.go).
	if !st.judgesWritten() {
		return State{}, 0, refuse("state", "", "", rel+" carries a judge or a strike the loop never writes: a judge on a run whose judge was not active, "+
			"at another class, over roles whose reviewers did not disagree, at another path or count, a strike on a finding no ruling judge was handed, or with no plain reason, "+
			"or a strike kept on a judge other than the ones it struck, as its round's findings carry them while it keeps them",
			"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
	}
	if !st.returnDigestsWritten() {
		return State{}, 0, refuse("state", "", "", rel+" carries a digest of a validator's return the loop never writes: one that is not a SHA-256 in lower-case hex",
			"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
	}
	if !st.handBacksWritten() {
		return State{}, 0, refuse("state", "", "", rel+" carries a hand-back the loop never writes: a control, bidi or zero-width character in its text",
			"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
	}
	if !st.autoPlansWritten() {
		return State{}, 0, refuse("state", "", "", rel+" carries an auto-plan record the loop never writes: a draft, digest, spec, lens, path or verdict outside what the loop stores",
			"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
	}
	if !st.bundleWritten() {
		return State{}, 0, refuse("state", "", "", rel+" carries members the loop never writes: a member on a run that is no issue's, an id that is no issue's or is the run's twice, "+
			"a footprint that is no plain repository path, a hand-back with a control, bidi or zero-width character in its text, a lead's own hand-back with no members, "+
			"every issue handed back with no lane handed back, or a record line naming an issue the run does not carry",
			"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
	}
	if !st.receiptsWritten() {
		return State{}, 0, refuse("state", "", "", rel+" carries a receipt's model or resolution the loop never writes: a control, bidi or zero-width character in its text",
			"the loop is the file's only writer; restore it or remove the run directory "+runRel(runID))
	}
	// The repository and tool text it stores is shown masked, never refused,
	// so a run abcd wrote stays readable (iss-2610121542240257).
	return st.masked(), stated, nil
}

// stateStepNamed is a state file of versions 1 to 3, which named the lane's
// stage `step`: State with its lanes and its record in that shape. The outer
// fields shadow the embedded ones of the same name, so a strict decode into it
// refuses a field none of those versions wrote, exactly as one into State does.
type stateStepNamed struct {
	State
	Lanes  []laneStepNamed  `json:"lanes"`
	Record []entryStepNamed `json:"record"`
}

// laneStepNamed is a lane in a file of versions 1 to 3.
type laneStepNamed struct {
	Lane
	Step     Stage  `json:"step"`
	Awaiting *Await `json:"awaiting,omitempty"`
}

// stateAwaitNamed is a state file of version 4 or later read in the shape that
// carries the lane's one `awaiting`: versions 4 to 8 wrote it, and a file of
// version 9 or later carrying it is refused by name rather than as an unknown
// field.
type stateAwaitNamed struct {
	State
	Lanes []laneAwaitNamed `json:"lanes"`
}

// laneAwaitNamed is a lane carrying the one `awaiting` of versions up to 8.
type laneAwaitNamed struct {
	Lane
	Awaiting *Await `json:"awaiting,omitempty"`
}

// entryStepNamed is a record line in a file of versions 1 to 3.
type entryStepNamed struct {
	Entry
	Step string `json:"step"`
}

// decodeState decodes a state file strictly in the shape its version wrote:
// the current shape, or, for versions 1 to 3, the shape that named the lane's
// stage `step`, carried over to `stage` here. A file of one of those versions
// that already says `stage` is not one its version wrote, and is refused. The
// version the file states is returned as it was; the caller holds it to what
// the version could have written.
func decodeState(data []byte) (State, error) {
	var peek struct {
		SchemaVersion int `json:"schema_version"`
	}
	err := json.Unmarshal(data, &peek)
	if err == nil && peek.SchemaVersion > SchemaVersion {
		// A newer abcd wrote it: refused as that before any strict decode, so
		// a field the newer version added is never read as a file that does
		// not parse, whose remedy would throw the run away.
		return State{}, refuse("state", "", "", fmt.Sprintf("is schema version %d, which a newer abcd wrote; this abcd reads versions %d to %d",
			peek.SchemaVersion, schemaVersionUnpaced, SchemaVersion),
			newerWriterRemedy("do not remove the run directory, which holds the run"))
	}
	if err != nil || peek.SchemaVersion < schemaVersionUnpaced {
		var st State
		err := jsonstrict.Decode(data, &st)
		return st, err
	}
	if peek.SchemaVersion > schemaVersionStepNamed {
		var old stateAwaitNamed
		if err := jsonstrict.Decode(data, &old); err != nil {
			return State{}, err
		}
		st := old.State
		st.Lanes = nil
		if old.Lanes != nil {
			st.Lanes = make([]Lane, 0, len(old.Lanes))
		}
		for _, l := range old.Lanes {
			if l.Awaiting != nil && old.SchemaVersion > schemaVersionSerial {
				return State{}, refuse("state", "", "", fmt.Sprintf("is schema version %d but lane %s carries `awaiting`, which version %d never wrote", old.SchemaVersion, l.ID, old.SchemaVersion), "")
			}
			st.Lanes = append(st.Lanes, l.Lane)
		}
		if err := serialCarries(st, old.SchemaVersion); err != nil {
			return State{}, err
		}
		for i, l := range old.Lanes {
			if l.Awaiting != nil {
				st.Lanes[i].Awaits = []Await{*l.Awaiting}
			}
		}
		return st, nil
	}
	var old stateStepNamed
	if err := jsonstrict.Decode(data, &old); err != nil {
		return State{}, err
	}
	st := old.State
	neverWrote := func(what string) error {
		return refuse("state", "", "", fmt.Sprintf("is schema version %d but %s says `stage`, which version %d never wrote", old.SchemaVersion, what, old.SchemaVersion), "")
	}
	st.Lanes = nil
	if old.Lanes != nil {
		st.Lanes = make([]Lane, 0, len(old.Lanes))
	}
	for _, l := range old.Lanes {
		if l.Lane.Stage != "" {
			return State{}, neverWrote("lane " + l.ID)
		}
		lane := l.Lane
		lane.Stage = l.Step
		st.Lanes = append(st.Lanes, lane)
	}
	if err := serialCarries(st, old.SchemaVersion); err != nil {
		return State{}, err
	}
	for i, l := range old.Lanes {
		if l.Awaiting != nil {
			st.Lanes[i].Awaits = []Await{*l.Awaiting}
		}
	}
	st.Record = nil
	if old.Record != nil {
		st.Record = make([]Entry, 0, len(old.Record))
	}
	for i, e := range old.Record {
		if e.Entry.Stage != "" {
			return State{}, neverWrote(fmt.Sprintf("record line %d", i+1))
		}
		entry := e.Entry
		entry.Stage = e.Step
		st.Record = append(st.Record, entry)
	}
	return st, nil
}

// serialCarries refuses a file of version 8 or lower that carries what only
// version 9 writes, in the shape of the earlier versions' refusals. It runs
// before the file's `awaiting` is carried over to `awaits`, so it sees only
// what the file itself carries.
func serialCarries(st State, version int) error {
	if version > schemaVersionSerial {
		return nil
	}
	if what := st.parallel(); what != "" {
		return refuse("state", "", "", fmt.Sprintf("is schema version %d but carries %s, which version %d never wrote", version, what, version), "")
	}
	return nil
}

// storeState is the state file's one whole writer: a whole-file atomic replacement
// inside the checkout's os.Root, so a reader sees the old state or the new one,
// never half of either. The caller holds the lock.
//
// The write takes the file to this abcd's version, so a file there that states
// another is replaced only under the right mayWholeSave mints for that run and that
// version (wholeSave.covers); without it the save is refused and nothing is written
// (iss-2611110933196955). A new run's file, and one at this abcd's version, need no
// right. The one other writer of the file, saveRecord, keeps the version it states.
//
// The repository and tool text the state carries is stored masked
// (State.masked, iss-2610121542240257), and no larger than its read accepts
// (stateData).
//
// Once the write has returned without error, the step the save's callback
// registered (afterWritten) runs, still under the caller's lock, and is handed
// the state as written and a rewrite that writes it again in the same way; what
// the step does after that write, and whether its rewrite is written, is the
// step's to report, so the save itself has succeeded.
func storeState(root *os.Root, st State, right wholeSave) error {
	if err := right.covers(root, st.RunID); err != nil {
		return err
	}
	write := func() error {
		data, err := stateData(st)
		if err != nil {
			return err
		}
		rel := StateRelPath(st.RunID)
		if err := fsutil.WriteFileAtomicInRoot(root, rel, data, filePerm); err != nil {
			return fmt.Errorf("writing %s: %w", rel, err)
		}
		return nil
	}
	if err := write(); err != nil {
		return err
	}
	if step := st.written; step != nil {
		st.written = nil
		step(&st, write)
	}
	return nil
}

// afterWritten registers step to run once, after storeState has written st
// without error and before the lock the save took is let go: a save whose
// callback refuses, writes nothing, or whose write fails, never runs it. The
// step is handed the state as written; a change it makes is written only by
// its own call of rewrite, a second write under the same hold, whose error the
// step keeps: storeState returns nil whatever the step's rewrite did, so a
// step that does not keep and report that error itself loses it
// (releaseAfterWrite keeps it as handBackRelease.unwritten). A second registration runs after the first. Only a whole save
// (saveRun, storeState) runs a step; a reservation save (saveRecord) does not.
func (st *State) afterWritten(step func(st *State, rewrite func() error)) {
	if prev := st.written; prev != nil {
		st.written = func(s *State, rewrite func() error) {
			prev(s, rewrite)
			step(s, rewrite)
		}
		return
	}
	st.written = step
}

// stateData is the file storeState stores for st: masked, with located
// findings kept on each lane's latest round only (keepLatestFindings) and
// dropped a round at a time, the oldest first, their counts kept, then the
// strikes each round's judge keeps, while the file would pass stateRoomBytes
// (trimOldestFindings). A state still past
// maxStateBytes is refused, so nothing is written and the file already there
// stands: the loop never writes a state its own read refuses.
func stateData(st State) ([]byte, error) {
	m := st.masked()
	m.keepLatestFindings()
	if err := modelsCheck(m); err != nil {
		return nil, err
	}
	for {
		data, err := json.MarshalIndent(m, "", "  ")
		if err != nil {
			return nil, err
		}
		data = append(data, '\n')
		if len(data) <= stateRoomBytes || !m.trimOldestFindings() {
			return data, stateFits(st.RunID, data)
		}
	}
}

// modelsCheck is the models check every save makes (modelsSavable); a test
// stands in for it to refuse a save the loop's own changes never leave
// unreadable. It is the package's, as its other seams are, so a test that swaps
// it must not run in parallel.
var modelsCheck = modelsSavable

// modelsSavable refuses a save of a state whose stored models its own read
// would refuse: the review set's checks (ReviewSet.written) and the
// reviewers' (reviewersUnwritten, with modelsWritten and writersAt), run on
// exactly what the save would write. The change that would leave such a file
// is refused as that change, naming where, and the file already there
// stands; it is never written to be refused later.
func modelsSavable(m State) error {
	what := ""
	switch {
	case m.Review != nil && !m.Review.written():
		what = "its review set is one the loop never writes"
	default:
		what = m.reviewersUnwritten()
	}
	if what == "" {
		return nil
	}
	return refuse("state", "", "", fmt.Sprintf("%s was not saved: the change would leave %s, which its own read refuses; nothing was written, and the file already there stands",
		StateRelPath(m.RunID), what), "this is a fault in abcd, so report it")
}

// stateFits refuses a state file past maxStateBytes, the most its read
// accepts.
func stateFits(runID string, data []byte) error {
	if len(data) <= maxStateBytes {
		return nil
	}
	return refuse("state", "", "", fmt.Sprintf("%s would be %d bytes with no located finding left to drop, past the %d its read accepts; nothing was written, and the file already there stands",
		StateRelPath(runID), len(data), maxStateBytes), "this is a fault in abcd, so report it")
}

// runIDs lists the run directories under the run tier, in name order: mint
// order to the second, but two runs minted in one second sort by their random
// digits, so readRuns orders by creation instead. An absent tier holds none.
func runIDs(root *os.Root) ([]string, error) {
	f, err := root.Open(RunRelDir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, refuse("state", "", "", fmt.Sprintf("%s cannot be listed: %v", RunRelDir, err),
			"the loop creates it as a real directory; restore that, or remove it")
	}
	defer f.Close()
	names, err := f.Readdirnames(-1)
	if err != nil {
		return nil, fmt.Errorf("listing %s: %w", RunRelDir, err)
	}
	var ids []string
	for _, n := range names {
		if ValidRunID(n) {
			ids = append(ids, n)
		}
	}
	// Asked once for every run listed, so each reads as readListedState reads
	// it, with no question a run; a file git tracks beside the runs refuses
	// none of them.
	if len(ids) > 0 {
		dirs := make([]string, len(ids))
		for i, id := range ids {
			dirs[i] = RunRelDir + "/" + id
		}
		if rf := tierRefusal("state", "", localtier.UntrackedEach(context.Background(), root.Name(), dirs...)); rf != nil {
			return nil, rf
		}
	}
	slices.Sort(ids)
	return ids, nil
}
