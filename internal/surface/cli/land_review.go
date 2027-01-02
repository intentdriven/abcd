package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/landreview"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/spendlimit"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/shellquote"
	"github.com/spf13/cobra"
)

// landReviewTimeout bounds one review call end to end; the provider's own
// first-byte and idle limits apply within it.
const landReviewTimeout = 45 * time.Minute

// codexReviewer makes the Codex reviewer `abcd land review codex` and a build's
// review ask; nil is the one on this computer, and a test stands another in.
var codexReviewer func(*runner.Config) *runner.CodexCLI

// landReviewPrice prices the model a role review by hand is asked of; nil is
// the shipped table under the person's settings, and a test stands another in.
var landReviewPrice func(string) (spendlimit.Rate, error)

// landReviewCodexHelp is what the help says of Codex in a provider's place.
var landReviewCodexHelp = "With codex in the provider's place (abcd land review codex [--role code|security] [--project]\n" +
	"[--effort <level>] [--model <model>]), the same material, gathered, screened and refused the\n" +
	"same way, goes to the Codex CLI you installed, on your own ChatGPT sign-in, in one launch.\n" +
	"Without --project, Codex is sent the change and is not given the\nrepository. --role picks the\n" +
	"code review (the default) or the security review. --model takes openai/<model> or the bare\n" +
	"name for this run, held to what runner.codex.model passes, oracle.denylist among it; without\n" +
	"it that key names the model. --effort asks for a reasoning effort, one of\n" +
	strings.Join(runner.CodexEfforts, ", ") + "; which of them a model takes is the\n" +
	"model's own, and without the flag abcd's config.toml sets it. --first-byte-wait is not taken,\n" +
	"since roles.<role>.timeout bounds the run. It runs on your own Mac only.\n" +
	"--project also lets Codex read the project with the change in it: it is given the folder\n" +
	"abcd land review folder writes, laid below the launch's working folder and gone with it,\n" +
	"under that folder's request for the role, so the instructions are the page the host's own\n" +
	"reviewer of the role runs on. The return says Folder read: with the folder's digest, and the\n" +
	"security review then ends on APPROVE, BLOCK or NEEDS-INPUT, as its page does. The folder's\n" +
	"untouched files are those of the merge base, given only where a branch of origin holds it,\n" +
	"and are not screened or masked: whatever Codex opens of them may reach OpenAI, and the\n" +
	"return and the launch record say so.\n" +
	"It refuses, sending nothing, until you have done your part: set runner.codex (profile, model,\n" +
	"repositories) in " + abcdhome.Display("config.json") + ", sign the profile in, and run the probe\n" +
	"(scripts/probe-codex.sh) so that a passing log for your installed version of codex is\n" +
	"reviewed, committed and built into abcd. The configuration chapter of the design record says\n" +
	"how, under the Codex reviewer's keys. Every address git would fetch from or push to must be\n" +
	"in runner.codex.repositories, so a repository with no remote cannot be reviewed yet. That\n" +
	"list alone holds this review, with --project or without: oracle.bundles and\n" +
	"oracle.bundled_context_providers are not read for it. The\n" +
	"request carries the section to fill in: the heading ### Files read and one line for each path\n" +
	"the change touches, a moved file under its new path and a deleted one saying so. A line\n" +
	"counts where it says at least three words of its own after its colon. Without one that counts a\n" +
	"SHIP makes no return and counts for nothing; a well-formed FIX FIRST is a return all the same.\n" +
	"The line DECLINED <head> makes the answer a declined review, which is no return and is not\n" +
	"asked again; so does an opening that refuses, where no line counts and no FIX FIRST stands.\n" +
	"The return says how many of the paths the section speaks of, and abcd land --record-review\n" +
	"refuses one that speaks of none.\n" +
	"An interrupt or a termination ends codex and keeps nothing of its answer.\n\n"

// landReviewFolderHelp is what the help says of the folder in a provider's
// place.
var landReviewFolderHelp = "With folder in the provider's place (abcd land review folder --out <dir>) nothing is sent:\n" +
	"the command writes what a reviewer that can open files reads, whichever model runs it, into a\n" +
	"folder it makes, which must not exist and must lie outside every checkout. In it, project/ holds\n" +
	"the project with the change in it. Its files are those of the merge base as git stores them, and over them\n" +
	"each file the change touches, whole, as the head holds it once screened and masked. A deleted\n" +
	"file is not there, a moved one is at its new path, a symbolic link is a plain file holding its\n" +
	"target, and there is no submodule. No byte of the head reaches the folder unscreened: a touched\n" +
	"file whose path masking would change is left out, and the request names it in a section headed\n" +
	"LEFT OUT OF THE PROJECT FOLDER. It is left out only where the diff shows lines of it as the head\n" +
	"has it, or it is empty there; where the diff shows none, as for a move or a mode change alone or a\n" +
	"file that was binary before, the command exits 1 with nothing sent or written. task-code.md and\n" +
	"task-security.md are the request of each role: a short task, the same for every model, then the\n" +
	"role's page as the host's own reviewer has it, then the commit messages, the diff and the section\n" +
	"to fill in. The digest printed names what project/ holds, and a return says which folder it read\n" +
	"in a line Folder read: <digest>. The checks and refusals of a review apply, and the base must be\n" +
	"one a branch of origin holds, as this checkout last fetched it. A tree of more than 50,000 files\n" +
	"or 512 MB is refused. A write that fails, an interrupt, a termination or a hangup leaves no\n" +
	"folder. --model, --role, --effort, --project and --first-byte-wait are refused, whatever their\n" +
	"value. Start a reviewer of the host on one of the task files; land review codex --project builds\n" +
	"the same folder for itself, and names each file left out in its summary and in the return, among\n" +
	"the files sent in part.\n\n"

// landReviewRoleHelp is what the help says of a role asked of a provider block.
var landReviewRoleHelp = "With --role code or --role security, a vertex block reviews as the host's own reviewer of that\n" +
	"role does, over as many requests as it takes: it is sent that role's request, word for word as\n" +
	"land review folder writes it, and may read the project folder through three tools abcd answers\n" +
	"itself: read a file or a range of its lines, list files, and search their text. It is offered no\n" +
	"other tool: nothing is written, run or fetched for it, and no name it gives leads outside the\n" +
	"folder. The folder's untouched files are those of the merge base, given only where a branch of\n" +
	"origin holds it, and are not screened or masked: whatever the model opens of them is sent to\n" +
	"the provider. The folder is removed when the review ends. The security review ends on APPROVE,\n" +
	"BLOCK or NEEDS-INPUT, the code review on SHIP or FIX FIRST, and the answer is held to the\n" +
	"### Files read section, the DECLINED line and the checks described below for Codex.\n" +
	"The conversation is bounded: 30 requests, 1 MiB of tool answers, 30 minutes, and a cost,\n" +
	"--max-cost <usd> (default " + spendlimit.USD(landreview.DefaultMostCost) + "), reckoned from abcd's stored price before each request,\n" +
	"so that none is sent that could pass it; a model abcd has no price for is refused. Each tool\n" +
	"answer is measured as the next request will carry it, and cut, or refused to the model, where\n" +
	"it would pass the cost or your size cap; the return counts those. A request that reports another\n" +
	"model, breaks, or is turned down with counts or with its refusal cut off is charged the most it\n" +
	"could cost, and a review that breaks after a charged request keeps its record and figure. When\n" +
	"a bound is near, its tools are turned off and it answers from what it holds by then, and the\n" +
	"return says Cut: with the bound that ended the reading. A turn of the model that leaves no room\n" +
	"even to refuse its calls, within the cost or your size cap, ends the run without a review.\n" +
	"A file opens under the name a listing shows, also where that name holds the connection's\n" +
	"project, which is taken out of what abcd records and shows, the stored answer included, once\n" +
	"the answer is judged; its verdict section stays as written. A listing sends the names of files,\n" +
	"and a search also sends the lines that match in files never read. The model is told how many files\n" +
	"of the folder the tools cannot open, and a folder they cannot list whole is refused. The folder\n" +
	"is made in your temporary folder, which must lie outside every checkout.\n" +
	"The return states the Folder read: digest, Rounds, Tool calls, Files read and Cost over all\n" +
	"rounds, abcd's own reckoning and not a bill; the record of a broken or stopped call under the\n" +
	"local tier keeps them too, with the tokens. The figures ahoy connect keeps for a provider do not\n" +
	"hold this call. --max-cost is refused, whatever its value, on a run it bounds nothing of. The\n" +
	"block must be one of \"api\": \"vertex\"; another is refused.\n" +
	"Your own oracle.bundles holds the review as it holds a build's connected review, and with none\n" +
	"set nothing is held back. Where it is set, it refuses with nothing sent: a setting that cannot be\n" +
	"read; a projects map that does not name this project; a list for the role without diff or\n" +
	"commit_messages, or not covering a file the change touches; under such a list, a file the change\n" +
	"leaves alone that no path: entry matches, since the reading tools could open it (path:** covers\n" +
	"all); and a request over cap_bytes. The cap holds later requests too.\n\n"

// newLandReviewCommand is `abcd land review <provider>` (iss-2612181439175637):
// the branch's change reviewed by a provider block, in one call or for a role
// over several, or by Codex in one launch (itd-2612090324132384), its answer written as a return
// `abcd land --record-review` reads.
func newLandReviewCommand(asJSON *bool) *cobra.Command {
	var model, out, role string
	var allow []string
	var wait time.Duration
	var project bool
	var effort string
	var maxCost string
	cmd := &cobra.Command{
		Use:   "review <provider>",
		Short: "have a configured provider review the branch and write a review return",
		// The argument and its keys are this name, so the published reference
		// has to carry it.
		Annotations: map[string]string{referenceNamesKey: "codex"},
		Long: "abcd land review <provider> [--model <model>] [--out <path>] [--allow <GHSA-id>] [--first-byte-wait <duration>] [--role code|security] [--max-cost <usd>] [--project] [--effort <level>]\n\n" +
			"Send the checkout's branch to a provider block declared in this machine's configuration\n" +
			"for review, in one call unless --role is given, and write its answer as a review return for\n" +
			"`abcd land --record-review`.\n\n" +
			landReviewRoleHelp +
			landReviewFolderHelp +
			landReviewCodexHelp +
			"The material is the commit messages since the merge base with origin's default branch,\n" +
			"the full diff (a text file is diffed as text whatever .gitattributes says of it), and the current text of every file the diff touches (of a deleted file only the diff\n" +
			"is sent; a binary file the change adds or keeps refuses the review), with a fixed instruction asking for\n" +
			"a demanding review that ends in a ### Verdict section naming the head.\n\n" +
			"A file larger than 200 KB, or marked linguist-generated in the base commit's .gitattributes, goes\n" +
			"as excerpts: its changed stretches and their neighbouring lines. A request stops at " + fmt.Sprint(landreview.MaxMaterialBytes) + " bytes:\n" +
			"to get under that, further files are excerpted from the biggest down, and where no excerpting is\n" +
			"enough the command exits 2 having sent nothing. A file that has to be cut, where the diff already\n" +
			"shows all of it, is only named, not printed again. Excerpted files are listed in the input and in\n" +
			"the return's header, a moved one only where it was excerpted itself.\n" +
			"The checks still read each from end to end, and a secret on a line left out ends the review, exit 1.\n" +
			"A file that changed while the diff shows none of its lines goes whole.\n" +
			"Before anything leaves the machine the secret scanner abcd capture uses reads each touched file as\n" +
			"it now stands, and as it stood before wherever the diff quotes any of it, with the commit messages,\n" +
			"the diff and the request. A private key is never masked and sent:\n" +
			"where any of those holds what looks like part of one, in the clear or encoded, the command exits 1\n" +
			"without calling the provider. The message gives the line and the text and quotes nothing found\n" +
			"there; such a branch needs a reviewer that runs locally. Text written with escapes or in base64\n" +
			"counts where what it decodes to holds a private key's opening marker. Base64 counts on a closing\n" +
			"marker too, and where it opens as a private key does; a marker cut into pieces over several lines\n" +
			"of it may count as well. The check errs on the side of refusing: an opening marker merely\n" +
			"mentioned, either marker mentioned in text written in base64, a change in or next to a\n" +
			"certificate block, or a file of encoded values one to a line, such as a signed attestation, can\n" +
			"each do it. With no such text found, what the scanner reports in the request is masked where it\n" +
			"stands.\n" +
			"Where the repository arms gitleaks, it honours no gitleaks:allow comment here, and one that cannot\n" +
			"run so ends the run. A reported value (8 characters or more) still standing after masking ends the\n" +
			"run, exit 1, as do a scan setting on disk (.abcd/config/pii.json or .abcd/config/gitleaks.json,\n" +
			"ignored copies included) that is not what the base commit holds, and a folder above one that is a\n" +
			"symbolic link, on disk or in that commit. The count of redacted spans is reported, and the model\n" +
			"and the return are told where the findings stand.\n\n" +
			"The call goes through the oracle seam: the key is resolved by name from your credential\n" +
			"store and sent only to the provider block's own address, and only a block declared in the\n" +
			"machine's configuration is used (a repository's is refused). The model is the block's\n" +
			"first listed one; --model names another the block lists.\n\n" +
			"The return's first line, Reviewed head: <full sha>, is written by abcd, not taken from the\n" +
			"model; a header names the provider, the model asked and reported, and tokens. The answer\n" +
			"must end under one ### Verdict heading with **SHIP** <full sha> or **FIX FIRST** <full\n" +
			"sha> naming the head, with nothing after that line, from a model the provider says finished\n" +
			"(not cut at a token limit or ended for another cause); otherwise exit 1, no return is written and the answer is kept\n" +
			"beside the target as <name>.unusable.md (then <name>-2.unusable.md), an answer over the\n" +
			"size a return may hold cut there and saying so at its top. Where the return would go is\n" +
			"proven writable before anything is sent; a write that fails after all keeps the answer\n" +
			"in the local tier and names the path. The default path is\n" +
			"<main checkout>/.abcd/.work.local/reviews/<branch>/return-<provider>-<sha12>.md.\n" +
			"A review return records no one's identity beyond its file name.\n\n" +
			"--first-byte-wait sets how long this one run gives the answer to start, never beyond " + landreview.MaxFirstByteWait.String() + ",\n" +
			"which is all any call gets. The first event of the answer's stream ends that wait, whatever it carries;\n" +
			"keep-alive comments do not. A request that went out and drew no answer is noted in a file under\n" +
			"<main checkout>/.abcd/.work.local/logs/land-review/ (provider, model, head, bytes, time held, kind of\n" +
			"failure; nothing the provider wrote), since it can be charged for all the same.\n\n" +
			"A return already there is never replaced: a second review of the head is written beside it.\n" +
			"A pair whose returns name the same model is refused by --record-review.\n\n" +
			"Refused, exit 2, before anything is sent: on the default branch, a detached HEAD, a tree\n" +
			"with uncommitted changes, a branch with no commits beyond the default, an unknown or\n" +
			"repository-declared provider, a model the block does not list, a key not stored, an --out\n" +
			"that exists or a return that cannot be written where it would go, a --first-byte-wait outside its bounds, and material over the cap. Exit 1: a touched file whose text cannot be sent\n" +
			"(binary, not UTF-8, over " + fmt.Sprint(landreview.MaxReadBytes>>20) + " MB), a touched path named like a secret (.env, .env.* but not .example, .sample, .template, .dist, .env-*, .env_*, *.env, .envrc, *.env.*, *.pem, *.key,\n" +
			"*.ppk, *.p8, id_rsa*, id_ed25519*, id_ecdsa*, id_dsa* (a *.pub is sent only as id_*, *.key.pub or *.pem.pub), ssh_host_*_key, *_key, *.p12, *.pfx, *.jks, *.keystore, .netrc, _netrc, .npmrc, .pgpass,\n" +
			".pypirc, .dockercfg, .htpasswd, .git-credentials, .vault-token, .yarnrc.yml, kubeconfig*, credentials, credentials.*, secrets.* and secret.* ending in .yml .yaml .json .toml .ini .env .txt .properties or .xml, accessKeys.csv, *.tfvars, *.tfvars.json, *.tfstate, *.tfstate.*,\n" +
			"credentials*.json, client_secret*.json, application_default_credentials.json, service-account*.json, service_account*.json, serviceaccount*.json\n" +
			"(any case; a name ending in .go .ts .tsx .js .jsx .mjs .cjs .py .rb .rs .java .kt .swift .c .h .cc .cpp .cs .php or .md is not\n" +
			"refused by id_*, *_key or kubeconfig*; only .go .ts .tsx .java .kt .swift .c .h .cc .cpp .cs .rs or .md clears *.env.* and credentials.*, so credentials.py and prod.env.sh are refused); deleted ones too; no folder\n" +
			"name clears one, only a path the base commit's\n" +
			".abcd/config.json lists under land_review.fixture_paths is sent), a name on this machine's private names\n" +
			"list or anything the embargo check refuses in the commit messages, diff or files (the place is\n" +
			"named, never the text; --allow <GHSA-id>, repeatable, lets an advisory id of another\n" +
			"project, already public, through, and the refusal carries the embargo check's note), a\n" +
			"provider failure after the send, an answer that is not\n" +
			"a usable return (kept beside the target as <name>.unusable.md), and a return that cannot be written.\n" +
			"A branch named review is the subcommand's name: check it out and run abcd land with no branch given.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			parent := cmd.Context()
			if parent == nil {
				parent = context.Background()
			}
			bound := landReviewTimeout
			if args[0] == landreview.FolderProvider {
				if cmd.Flags().Changed("first-byte-wait") {
					return exitWith(2, refusal.LandReviewRefused, "abcd land review: --first-byte-wait bounds a provider's answer, and the "+
						"folder asks none; nothing was written")
				}
				// Naming one of these is enough: an empty value and
				// --project=false are refused like any other.
				for _, name := range []string{"model", "role", "effort", "project"} {
					if cmd.Flags().Changed(name) {
						return exitWith(2, refusal.LandReviewRefused, "abcd land review: --"+name+" is not for the folder, which always "+
							"holds the project and both roles' requests, for whichever model reads them; nothing was written")
					}
				}
			}
			if args[0] == landreview.CodexProvider {
				if cmd.Flags().Changed("first-byte-wait") {
					return exitWith(2, refusal.LandReviewRefused, "abcd land review: --first-byte-wait bounds a provider's answer, and codex takes "+
						"roles.<role>.timeout instead; nothing was sent")
				}
				// The wait for the profile and the run each have their role's
				// own bound.
				bound = 0
			}
			// A name given with no value is not the same as a flag left out.
			if cmd.Flags().Changed("effort") && effort == "" {
				return exitWith(2, refusal.LandReviewRefused, "abcd land review: --effort is empty; name one of "+
					strings.Join(runner.CodexEfforts, ", ")+", or leave the flag out; nothing was sent")
			}
			if args[0] == landreview.CodexProvider && cmd.Flags().Changed("model") && model == "" {
				return exitWith(2, refusal.LandReviewRefused, "abcd land review: --model is empty; name openai/<model>, "+
					"or leave the flag out; nothing was sent")
			}
			provider := args[0] != landreview.CodexProvider && args[0] != landreview.FolderProvider
			if provider && cmd.Flags().Changed("role") && role == "" {
				return exitWith(2, refusal.LandReviewRefused, "abcd land review: --role is empty; name code or security, "+
					"or leave the flag out; nothing was sent")
			}
			var most int64
			if cmd.Flags().Changed("max-cost") {
				// Refused whatever its value where it would bound nothing.
				if !provider || role == "" {
					return exitWith(2, refusal.LandReviewRefused, "abcd land review: --max-cost bounds only a provider's review of "+
						"a role (--role code or security), and this run is none; leave it out; nothing was sent or written")
				}
				usd, err := parseLimit(maxCost)
				if err != nil {
					return exitWith(2, refusal.LandReviewRefused, "abcd land review: --max-cost: "+err.Error()+"; nothing was sent")
				}
				if usd != nil {
					most = int64(math.Round(*usd * 1e6))
					if most == 0 {
						return exitWith(2, refusal.LandReviewRefused, "abcd land review: --max-cost is at least a millionth of a "+
							"dollar; nothing was sent")
					}
				}
			}
			if provider && role != "" {
				// The review of a role bounds its own time.
				bound = 0
			}
			ctx := parent
			if !provider || role != "" {
				// An interrupt, a termination or a hangup ends the run before
				// abcd does: the group codex runs in, through the handle abcd
				// holds, with the launch's folder, a folder half written, and
				// the conversation a role's review holds, with the folder laid
				// for it.
				signalled, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
				defer stop()
				ctx = signalled
			}
			if args[0] == landreview.CodexProvider {
				fenceNotice(cmd, "abcd land review", cwd, false)
			}
			if bound > 0 {
				bounded, cancel := context.WithTimeout(ctx, bound)
				defer cancel()
				ctx = bounded
			}
			res, err := landreview.Run(ctx, landreview.Options{Cwd: cwd, Provider: args[0], Model: model, Out: out, Allow: allow,
				Creds: dispatchCredentials(), FirstByteWait: wait, Role: role, MostCost: most, Project: project, Effort: effort,
				Codex: codexReviewer, Price: landReviewPrice})
			if err != nil {
				code, msg := 2, err.Error()
				var r *landreview.Refusal
				if errors.As(err, &r) {
					code, msg = r.Code, r.Msg
				}
				ref := refusal.None
				if code == 2 {
					ref = refusal.LandReviewRefused
				}
				e := exitWith(code, ref, "abcd land review: "+msg)
				if r != nil {
					e.own = r.Own
				}
				return e
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) { renderLandReview(w, res) })
		},
	}
	cmd.Flags().StringVar(&model, "model", "", "the model to ask: one the provider block lists (default: its first), or for codex openai/<model> (default: runner.codex.model)")
	cmd.Flags().StringVar(&role, "role", "", "which review is asked for, code or security: codex's default is code; a vertex block given one reads the project folder with tools")
	cmd.Flags().StringVar(&out, "out", "", "write the return here instead of under the main checkout's .abcd/.work.local/reviews/; for folder, the folder to make")
	cmd.Flags().DurationVar(&wait, "first-byte-wait", landreview.DefaultFirstByteWait, "how long to wait for the answer's first byte, at most 30m")
	cmd.Flags().StringArrayVar(&allow, "allow", nil, "an advisory id of another project, already public, that may appear (repeatable)")
	cmd.Flags().BoolVar(&project, "project", false, "for codex: also let it read the project with the change in it, over a base a branch of origin holds")
	cmd.Flags().StringVar(&maxCost, "max-cost", "", "the most a vertex block's review of a role may cost, in US dollars (default "+
		spendlimit.USD(landreview.DefaultMostCost)+")")
	cmd.Flags().StringVar(&effort, "effort", "", "for codex: the reasoning effort asked for, "+strings.Join(runner.CodexEfforts, ", "))
	return cmd
}

func renderLandReview(w io.Writer, res landreview.Result) {
	wf := summaryFrame(w, false)
	path := wholeField(wf, fsutil.RedactHome(res.Path))
	if res.Provider == landreview.FolderProvider {
		renderLandReviewFolder(w, res, path)
		return
	}
	fmt.Fprintf(w, "abcd land review: %s/%s reviewed %s: %s\n", wholeField(wf, res.Provider), wholeField(wf, res.Model), res.Head, res.Verdict)
	if res.Role != "" && res.Provider == landreview.CodexProvider {
		given := "sent the change and not the repository"
		if res.Project != "" {
			given = "sent the change and able to read the project with the change in it, over base " + res.Project
		}
		fmt.Fprintf(w, "  review:   the %s review, by codex, %s\n", wholeField(wf, res.Role), given)
	}
	uncounted := ""
	if c := res.Conversation; c != nil {
		read := "able to read the project folder with three tools"
		if !c.ToolsOffered {
			read = "offered no reading tool, so it judged from the request alone"
		}
		fmt.Fprintf(w, "  review:   the %s review, %s\n", wholeField(wf, res.Role), read)
		fmt.Fprintf(w, "  rounds:   %d, with %d tool call(s); %d file(s) read, named in the return's header\n",
			c.Rounds, c.ToolCalls, len(c.FilesRead))
		atMost := ""
		if c.CountedAtMost > 0 {
			atMost = fmt.Sprintf("; %d request(s) counted at the most they could cost", c.CountedAtMost)
		}
		fmt.Fprintf(w, "  cost:     %s over all rounds, abcd's reckoning%s\n", spendlimit.USD(c.CostMicroUSD), atMost)
		if c.CutAnswers > 0 {
			fmt.Fprintf(w, "  answers:  %d tool answer(s) cut at a bound\n", c.CutAnswers)
		}
		if c.NotOpenable > 0 {
			fmt.Fprintf(w, "  unread:   %d file(s) of the folder the tools cannot open\n", c.NotOpenable)
		}
		if c.NotCounted > 0 {
			uncounted = " (not complete)"
		}
		if c.Cut != "" {
			fmt.Fprintf(w, "  cut:      %s\n", wholeField(wf, c.Cut))
		}
	}
	if res.Effort != "" {
		fmt.Fprintf(w, "  effort:   %s\n", wholeField(wf, res.Effort))
	}
	if res.Folder != "" {
		fmt.Fprintf(w, "  folder:   %s\n", wholeField(wf, res.Folder))
	}
	fmt.Fprintf(w, "  redacted: %d span(s) before sending\n", res.Redacted)
	for _, left := range res.LeftOut {
		fmt.Fprintf(w, "  left out: %s\n", wholeField(wf, left))
	}
	if n := len(res.InPart); n > 0 {
		fmt.Fprintf(w, "  in part:  %d file(s), named in the return's header\n", n)
	}
	if t := res.Tokens; t != nil {
		fmt.Fprintf(w, "  tokens:   %d prompt, %d completion, %d reasoning%s\n", t.PromptTokens, t.CompletionTokens, t.ReasoningTokens, uncounted)
	}
	fmt.Fprintf(w, "  return:   %s\n", path)
	for _, dir := range res.NotRemoved {
		fmt.Fprintf(w, "  left:     %s could not be removed, and is yours to remove\n", wholeField(wf, dir))
	}
	fmt.Fprintf(w, "  next:     abcd land --record-review %s --record-review <the other reviewer's return>\n", pasteablePath(wholeField(wf, res.Path)))
}

// renderLandReviewFolder says what `abcd land review folder` wrote at path.
func renderLandReviewFolder(w io.Writer, res landreview.Result, path string) {
	wf := summaryFrame(w, false)
	fmt.Fprintf(w, "abcd land review folder: written for %s: %s\n", res.Head, path)
	fmt.Fprintf(w, "  base:     %s\n", res.Base)
	fmt.Fprintf(w, "  folder:   %s\n", wholeField(wf, res.Folder))
	fmt.Fprintf(w, "  redacted: %d span(s)\n", res.Redacted)
	for _, left := range res.LeftOut {
		fmt.Fprintf(w, "  left out: %s\n", wholeField(wf, left))
	}
	for _, task := range res.Tasks {
		fmt.Fprintf(w, "  request:  %s\n", wholeField(wf, fsutil.RedactHome(task)))
	}
}

// pasteablePath is path as a printed command names it. Under HOME the ~/ stands
// bare, since a shell does not expand a quoted one, and the rest is
// single-quoted; any other path is quoted whole.
func pasteablePath(path string) string {
	home, _ := os.UserHomeDir()
	for _, h := range fsutil.HomeSpellings(home) {
		if rest, ok := strings.CutPrefix(path, h+"/"); ok {
			return "~/" + shellquote.Single(rest)
		}
	}
	return shellquote.Single(path)
}
