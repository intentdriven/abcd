package guard

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// wordReaders is every function in this package that reads a segment word's
// dash or a command's name, with how it goes through the unknown-word rule
// (unknown.go). TestEveryWordReaderGoesThroughUnknown finds the readers in the
// source and fails on one this table does not list, so a new reader is a
// decision someone writes down, never a bypass nobody saw (review3-guard). An
// entry that is not "exempt:" must also call something unknown.go defines.
var wordReaders = map[string]string{
	"deleteWord":            "exempt: reads every word of a trial line's text for a delete's name and refuses on one, whatever its place; a word the line does not fix names nothing here, and the sandbox the line runs under, not this reading, refuses what it would delete",
	"ancestor":              "exempt: the dashes are the options it passes to its own git question, never a word of the line",
	"born":                  "exempt: the dashes are the options it passes to its own git question, never a word of the line",
	"branch":                "exempt: the dashes are the options it passes to its own git question, never a word of the line",
	"files":                 "exempt: the dashes are the options it passes to its own git question, never a word of the line",
	"change":                "exempt: steps over a command whose name nothing fixes and finds git and gh by name, so a program the line does not spell is not refused here",
	"checkout":              "exempt: asks fixed, and refuses a checkout of a word nothing fixes as a switch or a restore, since it cannot tell which it is",
	"fastForwards":          "exempt: a word the line does not fix is one the guard cannot tell, and what it cannot tell this rule does not refuse (isUnknown, fixed)",
	"ghAct":                 "exempt: reads gh's help options, which only lift a refusal where the line spells them; a word nothing fixes is neither `pr` nor `checkout`, so it is not refused",
	"makes":                 "exempt: finds the folder a git init or clone names among its words; a folder the line does not fix is noted as none, so no command is let through for it",
	"fileWrite":             "exempt: asks only whether the segment names touch or mkdir, whose targets are not writes; a target the line does not fix is skipped",
	"flag":                  "exempt: matches the line's fixed option words; a word nothing fixes is no option that lifts a refusal",
	"gitAct":                "a git option or subcommand nothing fixes leaves the command unjudged (isUnknown)",
	"judge":                 "exempt: a word the line does not fix is one the guard cannot tell, and what it cannot tell this rule does not refuse (isUnknown, fixed)",
	"pulls":                 "exempt: a word the line does not fix is one the guard cannot tell, and what it cannot tell this rule does not refuse (isUnknown, fixed)",
	"reset":                 "exempt: asks fixed, since a revision nothing fixes is not told from a path to unstage, so the reset passes",
	"words":                 "exempt: sorts words into options and operands; its callers ask fixed where an unfixed operand matters",
	"changesBelow":          "exempt: reads find's action words (-exec, -delete) only to refuse a find that names the spend ledger's folder and runs or deletes below it, a program the walk places by sitesNamed; a word it cannot read leaves the line to the write model as before",
	"labMatrixStoreSignal":  "exempt: reads the last name of a directory the walk placed the shell in, to see the home folder named by a cd; a directory the line does not fix is never among them",
	"labMatrixStoreUse":     "exempt: reads the last name of a directory a tree is placed in, to see the home folder itself; that directory is one the line fixes, and a word it does not fix is judged on the branch before it",
	"metadataOnly":          "isUnknown on the program commandSites places: a name the line does not fix is never one that only reads or changes metadata, so the tree rule holds for it",
	"plainDelimiter":        "exempt: reads a here-document's delimiter as spelled only to let the placed values treat its body as input; a delimiter it cannot read as one plain word keeps the line unread by them, as before",
	"heredocData":           "exempt: reads the command word before a here-document only to blank a body a listed reader takes as data from the lab store rule's names; a word it cannot read (a quote, a value, a pattern) keeps the body read as before",
	"namesShellDir":         "exempt: reads the line's text for a name of the shell's own directory only to read more cd operands as leading anywhere; one it misses leaves the walk reading the line as before",
	"placeUse":              "exempt: reads the last name of a directory the walk placed a use in, to see abcd's home folder itself, and keeps the tree rule there unless metadataOnly read the program as one that places nothing",
	"placedLiteral":         "exempt: reads the command word of a line the placed-value reader takes only to drop the line's values where it is not a plain literal; a word it cannot read drops them",
	"placedSetAllowed":      "exempt: reads set's option words only to keep the line's values for -e, -u, -x and -o pipefail; any other word drops them",
	"placedOptionGiven":     "exempt: reads printf's, print's, wait's and stat's option words as the line spells them only to drop the line's values; a word opening with a value, a quote, an escape, a brace or a glob, or an option holding one, counts as giving the option",
	"linePlacedValues":      "exempt: steps time's options as the line spells them to reach the command it times, whose word placedLiteral reads; a word holding a value is no plain literal and drops the line's values",
	"placedExpansion":       "exempt: reads a `${…}` body's `--` decrement in the raw line, grammar that drops the line's values",
	"zshNumericRange":       "exempt: reads the dash of a numeric range glob after a <, only to keep a redirection from ending a glued group there; it reads no word's option or command name",
	"copySourceTops":        "exempt: reads the command name and option words of one copy, move or link only to name what lands in the directory it runs in, and a command, option or source it cannot read leaves any name landing there",
	"tildeUser":             "exempt: reads the text after a word's opening ~ as a user's name only to place the word, and a word with any other mark is read as placed nowhere fixed",
	"envChdir":              "exempt: reads env's own options at a word arrivalsOf marks as a wrapper, and a word no line fixes there is taken as a directory the line does not fix",
	"loopWord":              "exempt: skips the reserved words and the time flag before a loop's keyword, for walkLine to find a loop; finding one only widens the place a relative change of directory in its body leaves, so it approves no word",
	"emulateRunsText":       "isUnknown on each of emulate's words: a word the line does not fix may be -c, so the text it runs is read as an eval's",
	"lineShadowsFromStart":  "isUnknown on each command word of the line's own shell: on a line that defines a function, a word the line does not fix can define cd, so every cd on the line is read as one that may move nothing",
	"shadowsBuiltin":        "exempt: reads a fixed command name only to find disable or enable; a command word the line does not fix is read by effect's arrivals and lineShadowsFromStart, which take the place to anywhere",
	"bareNamesLiteral":      "exempt: rewrites a sourced file's raw text, each bare $NAME or ${NAME} as the literal `-` that no name holds, so a dash it writes can only make a word fail to be an assignment; it reads no word's option or command name",
	"lineDefinesAlias":      "exempt: reads a fixed command name only to find alias; a command word the line does not fix is read by effect's arrivals, which take the place to anywhere from it on",
	"oneWordParam":          "exempt: reads the raw text between a `${…}`'s braces, never a word, for the operator after the name and a default or pattern of plain bytes; any `$`, quote, glob or blank there keeps the expansion read as able to split",
	"lineSplitsNames":       "isUnknown on each word of setopt, unsetopt and set: an option word the line does not fix may be shwordsplit, so an unquoted name in a cd operand is read as splitting",
	"lineSetsCdableVars":    "isUnknown on each word of setopt, unsetopt and set: an option word the line does not fix may be cdablevars, so a relative cd is read as searched",
	"printfReadsNumbers":    "isUnknown on printf's words in a sourced file: a word the file does not fix may be a numeric format or an arithmetic operand, so it is read as assigning",
	"expansionShapeUnread":  "exempt: reads the `-` after `${name:` in a sourced file's raw text to tell a default from an offset; any other text after the colon is read as arithmetic",
	"sourcedSegmentCanCd":   "isUnknown on each command word of the sourced file: a word the file does not fix can be any command, so the file can cd; a fixed word passes only where the allow-list names it",
	"sourcedAssignOK":       "isUnknown on each word of an assignment builtin in a sourced file: a word the file does not fix, but for a value given to a fixed name, can name any variable, so the file can cd; option letters pass only where listed",
	"plainStringShell":      "isUnknown on each word of a shell that runs a string, but the string: a word the line does not fix may be an option that reads a startup file or an operand, so the shell is counted as one that can write the sourced file",
	"printfAssigns":         "isUnknown on printf's words: a word the file does not fix may be -v, so it is read as assigning",
	"afterValueOption":      "isUnknown on printf's or print's words: a word the line does not fix may be -v, so every word from it on is read as a name it may assign",
	"setsNamesBut":          "isUnknown and nameCouldBeAny on each program commandSites places: a name the line does not fix may be one that assigns, so its words are read as names it may set",
	"writesBefore":          "isUnknown on each program and word before a source: a program or word the line does not fix can write the sourced file; a fixed program passes only where readsOnly lists it",
	"sourcedRedirectOK":     "exempt: reads a redirection's operator for its `&` and a target the redirection reader fixed; a target it did not fix fails",
	"namesFile":             "exempt: reads a fixed word's option prefix only to try the value after it as a name too; every reading it adds can only make a word name the file, never clear it",
	"evalTextCanCd":         "isUnknown on each of eval's words: a word the line does not fix can be a cd; it reads the plain words' text against evalRunners only to lead anywhere, and any other byte leads anywhere too",
	"oneKnownOperand":       "isUnknown on the one operand, which a quoted expansion of one value alone passes; it steps cd's option words by their fixed letters only to count the operands, and a word that is no option of either shell counts as one",
	"arrayNamedOnce":        "isUnknown on every word: a word the line does not fix may be a command that makes an array, so a name after it is read as one",
	"functionsRunLater":     "exempt: reads the program arrivalsOf places by its literal name, cd, pushd, popd or chdir, to read a body's cd as leading anywhere; a name the line does not fix that can be one is read by effect, which leads anywhere too",
	"effect":                "isUnknown and nameCouldBeAny on the program arrivalsOf places: a name the line does not fix that can be cd, pushd, chdir, eval or source leaves the place unfixed; an operand goes through fixedToken in target, which refuses a word the line does not fix",
	"target":                "exempt: reads cd's literal `-` and `+N` operands and a stack tilde; its operand goes through fixedToken, which refuses a word the line does not fix, and a refused one is kept as its own text and leaves the place unfixed unless it spells the lab store's own suffix",
	"changesDirectory":      "exempt: reads the program arrivalsOf places by its literal name, to prefer a reading with the line's values in place; a name the line does not fix is left to the split reading, which effect reads as unfixed",
	"startsAnAgent":         "exempt: reads the word commandSites places as the program, after a word no line fixes is refused",
	"stageStartsHarness":    "exempt: reads the word commandSites places as the program, after a word no line fixes is refused",
	"stagePlacesProvedFile": "exempt: reads the word commandSites places as the program, and a word no line fixes names no file",
	"stageStartsAgent":      "exempt: reads the word commandSites places as the program, and a word no line fixes starts nothing it names",
	"withFindActions":       "exempt: reads the word commandSites places as the program, and findActions reads a word no line fixes as -exec",
	"isPathNameByte":        "exempt: reads a byte of a line's text, not a word",
	"stageRunsWhatItWrites": "exempt: reads the word commandSites places as the program through whereItRuns",
	"addsAWorktree":         "isUnknown on the words it decides by, after a program commandSites places",
	"FileAtCommit":          "exempt: reads git's listing of a commit, not a word of the line",
	"stopsListOnFailure":    "exempt: reads the program arrivalsOf places by its literal name, cd, pushd or chdir, and a `!` before it; a name the line does not fix is none of them, which keeps where the shell stayed in the && list, so a word it misreads makes the reading stricter, never laxer",
	"caseLead":              "exempt: steps the reserved words and time's options by their fixed text, which a word no line fixes never is, to find a case at a command's start; it only keeps a case arm's `)` from closing a group, so a cd before it still holds where the group does",
	"assignmentPositions":   "isUnknown and nameCouldBeAny on the words the walk arrives at: a word no line fixes is read as a command whose operands assign",
	"printsOnly":            "isUnknown and nameCouldBeAny on the words commandSites places as the program: a word no line fixes is no printer, so its operands stay assigned",
	"localeSignals":         "exempt: reads a glued -vNAME by its fixed text, and a word a substitution helps to write is never a locale name; the -v before a bare name is read by printerAssigns",
	"canPrint":              "nameCouldBe on the words commandSites places as the program: a word no line fixes can be print",
	"printerAssigns":        "flagCouldBe and clusterCouldCarry for -v: a word no line fixes that can carry v keeps the name after it assigned",
	"declaresOnly":          "isUnknown and nameCouldBeAny on the words commandSites places as the program: a word no line fixes is read as a command that assigns its operands",
	"assignmentStart":       "exempt: steps the opening keywords and time's -p and -- by their fixed text, which a word no line fixes never is, and repeat's count whatever it is; a step only adds the assignments read after it, so a word it misreads makes the reading stricter, never laxer",
	// codexprofile.go: a reach into a codex profile.
	"changesTo":           "commandNamed on the sites commandSites places, so a program name the line does not fix can be cd, pushd or chdir; vanishable on that name's basename, which sets a wholly unknown one apart for foldersAfter's narrower reading, and on each operand: one that may print nothing is read with the one after it",
	"openedWords":         "isUnknown on each word it would leave out as a search's pattern: one the line does not fix is judged with the rest",
	"patternWords":        "exempt: reads a search's option words as the line spells them, only to mark the patterns openedWords may leave out; an option whose name holds a substitution is on no list, so every word is judged",
	"programOf":           "exempt: a segment's first word past its assignments, which openedWords acts on only where it is a listed search's name or git's, and changesTo takes as certain only where it is cd, pushd or chdir as written, so a name the line does not fix narrows neither",
	"reachesCodexProfile": "knownText on each path it reads, the reading where a substitution prints nothing; namesCodexProfile says which components the line does not fix may stand for a folder of the path",
	// unknown.go: the rule and the walks that apply it.
	"unknownFlagCouldBe":   "the rule itself",
	"flagCouldBe":          "the rule itself",
	"clusterCouldCarry":    "the rule itself",
	"readWord":             "the rule itself",
	"readWrapperWord":      "the rule itself",
	"abbreviatesValueFlag": "the rule itself",
	"nameCouldBe":          "the rule itself",
	"nameCouldBeAny":       "the rule itself",
	"anyProgram":           "the rule itself",
	"walkToCommand":        "the rule itself",
	"arrivalsOf":           "the rule itself",
	"commandNamed":         "the rule itself",
	"sitesNamed":           "the rule itself",
	"operandAcceptance":    "the rule itself",
	"operandReadings":      "the rule itself",
	"firstOperands":        "the rule itself",
	"firstOperandLimit":    "the rule itself",

	// dashedgit.go: a `git-<sub>` program read as `git <sub>`.
	"expandDashedGit":      "commandSites: every place a command can sit",
	"dashedGitSubcommands": "isUnknown: only the text after the word's last substitution is fixed",
	"lookupOnly":           "isUnknown: a word nothing fixes stands no command down",
	// gitsettings.go: a setting on a git line read as the flag it stands for.
	"rewriteGitSettings": "firstOperands",
	"pushSettingWords":   "exempt: reads a configuration key, not a word of the line",
	"gcSettingWords":     "exempt: reads a configuration key, not a word of the line",
	// match.go: the words that stand an entry down.
	"standsDown":    "isUnknown and readWord: a word a substitution helps to write stands nothing down",
	"namesAnother":  "isUnknown ends the reading at a word the line does not fix, leaving the entry in force, and readWord reads every other",
	"notFlagUndone": "exempt: standsDown hands it only typed words",
	"writesAbsent":  "readWord: a word a substitution helps to write writes no flag, and one that can take a value takes the next word",
	"flagWritten":   "exempt: writesAbsent hands it only words the line fixes",

	// branchacts.go: the away mode's created-branch recorder, which records
	// and refuses nothing.
	"branchActsIn":     "isUnknown on every word: a command with a word nothing fixes is read as no branch act",
	"commandWordsRead": "exempt: steps reserved words, grammar no substitution prints, and words whose NAME= the line writes; its callers refuse an unknown word as the program",
	// match.go: the `function` keyword's NAMEs.
	"plainFunctionName": "isUnknown on the NAME: a NAME nothing fixes is no ordinary form, and the command is held",
	"argumentBody":      "exempt: reads the body of a `${…}` expansion the tokenizer hands it, never a command's word",
	"functionBody":      "exempt: reads only `{`, `}`, reserved words and `function` to bound a body; each command in it is read by its own walk",
	"redefiningWords":   "exempt: reads the walk's arrivals for `-` and `functions` and only adds a hold; an unknown program is read as any program by the walk itself (walkToCommand)",
	"plainCallName":     "exempt: a function's name the line writes, read against the reserved words and the walk itself (walkToCommand)",
	"simpleFunction":    "exempt: refuses any word nothing fixes, and reads the one program through arrivalsOf; a name or program it cannot place leaves the call held",
	"spliceCall":        "exempt: refuses any word nothing fixes, and steps only the reserved words before a call arrivalsOf placed",
	"functionQuoted":    "exempt: reads only the keyword, its NAME and the word after it, and the tokenizer's record of which the line left unquoted",
	// recordacts.go: the sub-agent hold's reading of the git commands that
	// record or send work.
	"recordActIn": "isUnknown on the program, every option word and the subcommand: a word nothing fixes there is read as no act",
	// deletes.go: the delete proof's reading. Each refuses the line on any
	// word isUnknown reports, so a word nothing fixes is never read as a
	// literal target, option or command name.
	"deleteTargets":     "reads only cd/pushd/popd and GIT_ words; a git site comes from sitesNamed",
	"deletesIn":         "isUnknown on the -C value and the subcommand, and mayDelete refuses an unknown word",
	"pushDeletes":       "isUnknown on every word before it is read",
	"pushRemovals":      "reads the subcommand at the places gitSubcommandAt finds through mayBePush; a git site comes from sitesNamed, and the push is read by pushDeletes",
	"gitSubcommandAt":   "isUnknown: from a word the line does not fix on, every word is a place",
	"mayRemove":         "knownText and flagCouldBe: a word the line does not fix is read as every option it may print",
	"pushRemovalOption": "exempt: reads a fixed word, or mayRemove's reading of one with its substitutions taken as empty; it approves no word",
	"branchDeletes":     "isUnknown on every word before it is read",
	"branchOperand":     "reads a word pushDeletes or branchDeletes has already found fixed",
	"worktreeRemoves":   "isUnknown on every word before it is read",
	// rmdeletes.go: the recursive delete's reading. A word nothing fixes is
	// an operand, never an option, and an operand a variable opens is not
	// read; one it ends is matched as anything.
	"treeTargets":            "isUnknown on the program word; an rm or find site comes from sitesNamed",
	"rmReading":              "isUnknown on every word before it is read as an option",
	"rmLongOption":           "exempt: reads a word rmReading has already found fixed",
	"commandBase":            "exempt: its callers (commandWord, rmWord) refuse a word no line fixes before its name is read",
	"findScan":               "exempt: matches whole primaries, which a word no line fixes never is; each clause's words are read by findClauseRemovesTrees",
	"readFindClause":         "isUnknown on each word before it is read as a clause's end",
	"findSites":              "exempt: names the find programs to sitesNamed, which reads each word through unknown.go",
	"readFind":               "isUnknown on each word before its dash is read",
	"findClauseRemovesTrees": "isUnknown on each word before it is read as rm; rm's words are read by rmReading",
	"movedBy":                "reads find's -execdir and -okdir as fixed words; a wrapper's words go through wrapperChdirs",
	"stringRemovesTrees":     "isUnknown on each word before it is read as a shell, env or its string",
	"branchCommandActs":      "exempt: reads only words branchActsIn found known",
	"createFlagActs":         "exempt: reads only words branchActsIn found known",
	"flagValue":              "exempt: reads only words branchActsIn found known",
	"plausibleBranch":        "exempt: reads only words branchActsIn found known",
	"worktreeAddActs":        "exempt: reads only words branchActsIn found known",

	// match.go
	"matchSegmentEnv":      "sitesNamed: every place the entry's command can sit; anyProgram marks a name nothing fixes",
	"exportStep":           "commandSites: a bare assignment is a command with no site",
	"envSetBefore":         "isUnknown and couldSetName: a word the line does not fix among env's or sudo's operands, or one that writes an `=`, can set any name its lead allows",
	"exportOperands":       "nameCouldBe, and clusterCouldCarry on every unknown option word",
	"optionAfter":          "commandSites and nameCouldBe: a name a substitution prints can be set, setopt, unsetopt, emulate or shopt",
	"setOption":            "isUnknown, knownLead and clusterCouldCarry: an option word the line does not fix can be any option of a set the line names, and the option's letter or -o otherwise",
	"setoptOption":         "isUnknown: a word the line does not fix can name an option that sets it",
	"emulateOption":        "isUnknown: a word the line does not fix is read as the mode, and set's reading takes the words after it",
	"shoptOption":          "isUnknown and clusterCouldCarry: an option word the line does not fix can be -s or -o",
	"shellStartsWith":      "isUnknown and clusterCouldCarry: a shell whose name the line does not fix is not read as one, and an option word or SHELLOPTS value it does not fix can set the option",
	"assignsOperand":       "nameCouldBeAny: a name a substitution prints can be a builtin that assigns its operands",
	"envOptionValueNext":   "exempt: reads one option word envSetBefore already found fixed; a word the line does not fix never reaches it",
	"sudoOptionValueNext":  "exempt: reads one option word envSetBefore already found fixed; a word the line does not fix never reaches it",
	"arithmeticTargets":    "exempt: reads the raw text of an arithmetic expression, not a word; an expansion in it reads as a variable target (anyNameAssigned)",
	"arithmeticAssignsAt":  "exempt: reads the raw operator text after a name in an arithmetic expression, not a word",
	"assignsAfterCommand":  "commandSites: every place a command can sit",
	"namerefsTo":           "commandSites, nameCouldBeAny, isUnknown and clusterCouldCarry: an option word the line does not fix can be -n",
	"tiedArraysTo":         "commandSites, nameCouldBeAny, isUnknown and clusterCouldCarry: an option word the line does not fix can be -T",
	"positionalsSet":       "commandSites, nameCouldBe and isUnknown: only a set the line names is read, and an operand it does not fix sets the parameters",
	"runnersAt":            "readWord on every word before the subcommand",
	"runnerStartsAt":       "exempt: looks up a word walkToCommand already stepped as a runner; runnersAt reads a subcommand the line does not fix as every runner",
	"newEntryMatcher":      "operandAcceptance over readWord",
	"precededByCD":         "commandSites and nameCouldBeAny",
	"steppedBeforeCommand": "vanishable (Tier 2's start filter)",
	"flagGroupHit":         "unknownFlagCouldBe and knownText on every argument",
	"flagValueHit":         "unknownFlagCouldBe and knownText on every argument",
	"flagMatches":          "exempt: compares one alternative with the known text flagGroupHit and flagValueHit hand it",
	"flagShaped":           "exempt: reads the known text flagMatches is handed",
	"isShortFlag":          "exempt: reads a registry alternative, never a command word",
	"isShortCluster":       "exempt: a known word's shape; clusterCouldCarry reads the unknown word",
	"isSignalWord":         "exempt: spares a word only when it spells a signal name whole; a word holding a substitution's output never does, so it stays every flag it can become",
	"pathOf":               "exempt: reads a URL scheme's characters in an operand pathArgMatches reads as the rule says",
	"xargsBefore":          "arrivalsOf and commandNamed: every place the walk arrives at that can be xargs",

	// payload.go
	"payloadsOf":             "arrivalsOf and nameCouldBe: every env on the walk",
	"splitStringValue":       "commandArrivals and nameCouldBe",
	"scanEnvSplits":          "readWord, flagCouldBe and clusterCouldCarry on every unknown word",
	"launcherPayloads":       "readWord on every word",
	"targetsAnExpansion":     "exempt: reads the raw text for an assignment target that holds an expansion (`--` a decrement or a flag), never a command word's flag",
	"operatorAt":             "exempt: reads an assignment or step operator (`--`, `-=`) in the raw text, never a command word or a flag",
	"namesIFS":               "exempt: reads a declaration's literal nameref flag (`-n`); a flag word holding an expansion is already read as a name the builtin assigns (nameMarked)",
	"assignsIFS":             "exempt: hands each IFS value to blankIFS, where one no line fixes splits anywhere unless a variable that only saves $IFS holds it, and a name an expansion spells handed to a builtin that names what it sets counts as IFS",
	"guessedEvalPayload":     "exempt: reads eval's literal `--`; vanishable drops a word that may print nothing",
	"evalPayload":            "exempt: reads eval's literal `--`, which no substitution spells (the rule's terminator clause)",
	"trapAction":             "exempt: reads trap's literal `-p`, `-l`, `--` and `-`; an unknown first word falls to the ACTION reading, which is judged, never skipped",
	"mapfileCallbacks":       "clusterCouldCarry on every unknown dash-word",
	"exportedFunctionBodies": "exempt: reads only known words (isWrapperAssignment refuses an unknown one, which ends the scan); the walk to command position (walkToCommand) reads the same operands through the rule",
	"shellCPayloads":         "clusterCouldCarry on every word",
	"cStringDialects":        "isUnknown: a shell name the line does not fix is read every way a shell may read its options",
	"shellOperands":          "readWord on every unknown word",
	"pipesIntoInterpreter":   "commandSites and nameCouldBeAny",
	"deletesFromVariables":   "commandSites and nameCouldBeAny",
	"readsScriptStream":      "commandSites and nameCouldBeAny",
	"shellReadsStreamAs":     "readWord and clusterCouldCarry on every unknown word",
	"sourceReadsStream":      "exempt: reads source's literal `--`; its operand goes through scriptIsStream, which reads wordCouldBe",
	"isPlainCommand":         "refuses unknownMark outright",
	"isSplitStringLong":      "exempt: reads the known option name scanEnvSplits hands it after reading the word by the rule",
	"longEnvTakesValue":      "exempt: reads the known option name scanEnvSplits hands it after reading the word by the rule",

	// execstring.go
	"execStringPayloads":  "commandArrivals and nameCouldBe",
	"scanExecString":      "readWord, flagCouldBe and clusterCouldCarry on every word",
	"clusteredPayload":    "exempt: reads the known word scanExecString hands it",
	"scanRunnerShell":     "readWord and unknownFlagCouldBe on every word",
	"runnerShellPayloads": "exempt: reads only the words walkToCommand stepped as a runner, by the arrival it records; scanRunnerShell reads the runner's options by the rule",

	// gitconfig.go, hookspath.go, stash.go, gitabbrev.go
	"expandGitAliasesAt":     "sitesNamed",
	"anyAliasRewrite":        "sitesNamed",
	"rewriteGitAliases":      "firstOperands",
	"readGitConfigIn":        "firstOperandLimit, and flagCouldBe on every unknown word",
	"hooksPathRewrite":       "sitesNamed and firstOperands",
	"stashChangesList":       "sitesNamed and operandReadings; a subcommand the line does not fix counts as one that changes the list",
	"forgePostsOf":           "sitesNamed and operandReadings",
	"forgeValues":            "exempt: reads only the words forgeWord says the line fixes; a flag word a substitution prints is not read as a text flag, and the text it sets goes unseen, as commands/guard.md names",
	"forgeFlag":              "exempt: reads the known word forgeValues hands it",
	"forgeFile":              "exempt: compares a body-file value the line fixes with `-`, standard input, which is never read",
	"abbreviatesAlternative": "exempt: reads the known text flagGroupHit hands it",
	"gitValueFlags":          "exempt: builds the value-flag table the git passes read words with, and reads no word",

	// merge.go: the merge rule (spc-2610161609350616 step 5).
	"mergeCommands": "sitesNamed and operandReadings; mergeFlagged walks the flags of a merge",
	"graphqlMerge":  "forgeWord and flagCouldBe on every word: a field or an --input the line does not fix is a query it cannot read, refused while the mode is human",
	"fieldValue":    "exempt: reads a flag word only where forgeWord says the line fixes it, against the names ghFieldFlags lists, and hands the value back with whether it is fixed",
	"restMerge":     "isUnknown on the endpoint words and every method word: a route or method word the line does not fix counts as the merge route or as PUT",
	"apiEndpoints":  "operandReadings, with gh api's value flags, so a method, header or field value is never read as the endpoint",
	"forgeApproval": "sitesNamed, operandReadings and forgeWord; the approve flag is approvalFlagged's, a word the line does not fix is never read as an APPROVE event, and an unfixed event field on the REST review route counts as one",

	// ghsettings.go: the GitHub settings rule.
	"approvalFlagged":       "exempt: the words are walked by walkGhFlags, and a flag is read by the start the line fixes",
	"mergeFlagged":          "exempt: the words are walked by walkGhFlags, and --disable-auto, which takes a call out of the rule, counts only where the word is wholly fixed",
	"walkGhFlags":           "exempt: reads each word by fixedLead, so a value the line does not fix hides no flag; a wholly unfixed word is no flag, and after a flag that takes a value is that value or none, both walked",
	"flagBeforeGhVerb":      "exempt: sitesNamed, anyProgram and fixedLead: a program the line does not fix is not read as gh, a flag is read by the start the line fixes, a wholly unfixed word is no flag, and one that can vanish is no operand",
	"unclusteredFlag":       "exempt: reads a flag cluster the line spells into the flag it ends in, and judges nothing; a word that starts with no such cluster is returned as it is",
	"githubSettingsChanges": "sitesNamed, operandReadings and forgeWord; a group or verb word the line does not fix is never read as api, repo or edit",
	"readGhCall":            "exempt: reads flags through wordText, which keeps an unfixed part marked: a method or a field's value the line does not fix stays so for may and loosensRepository to count, and what the line does not spell out is left, as the rule's limits say",
	"splitGhFlag":           "exempt: splits a word already read by wordText into a flag's name and joined value, and judges nothing",
	"ghRepoEdit":            "exempt: reads flag names through wordText against the five it names; a boolean's value the line does not fix counts as off, by unfixed",
	"confirmedRemoteApply":  "commandSites for the program; a verb the line does not fix is not read as ahoy, remote or apply, and boolFlagOn counts a --yes whose value is unfixed",

	// personacts.go: the person's own acts under any program name.
	"startsWith": "knownText for an option a substitution helps to write, vanishable and unknownCouldBe for the verb; a word the line does not fix before the sub-verb that stands the act down leaves the act in force",
	"actOf":      "commandSites and commandNamed for the program; a verb or boolean flag the line does not fix reads as empty, deliberately fail-open, so a flag a substitution prints is not taken as set, as commands/guard.md names; a value flag is read fail-closed through knownText and unknownFlagCouldBe",

	// releasetag.go: the release tag as an operand.
	"tagFrom":        "knownText and vanishable through actWordsOf, unknownCouldBe for the verb and releaseTagCouldBe for the operand: a word the line does not fix is read as each it can be",
	"entersAbcd":     "commandSites and nameCouldBeAny for the program; its words only widen what tagAct refuses",
	"unnamedPackage": "exempt: reads a package path only to widen what tagAct refuses",

	// fixedprogram.go: the program a variable the line sets names.
	"program":       "commandSites, isUnknown and unfixed: a word nothing on the line fixes is no fixed program",
	"segmentMaySet": "commandSites and unfixed: a word no line fixes may set the variable",
	"maySetBy":      "exempt: reads the words a builtin is handed, and a word no line fixes (unfixed) counts as naming the variable",
	"quietCommand":  "isUnknown and unfixed: a word no line fixes, other than a plain variable's value, makes the command one that may set a variable",

	// carried.go: the values a line assigns, in place.
	"programWords":    "commandSites: every word the walk may run as a program, but the name command -v looks up",
	"carriedSegments": "isUnknown: a value placed as a running program that the guard did not read holds the line (unreadProgram)",
	"looksUp":         "exempt: reads the literal command and its -v or -V option ahead of the first word commandSites places; any other word is read as running",
	"setsPositionals": "unfixed: a word no line fixes among set's words gives positional parameters no fixed value, read as unknown",
	"unreadProgram":   "isUnknown: a running program the guard did not read holds the line",
	"lookupShape":     "unfixed: a lookup of a name no line fixes prints no fixed program",
	"segmentDefines":  "unfixed: a function whose name no line fixes can be any name, so no lookup on the line is read as a path",
	"rebindsProgram":  "unfixed: a word no line fixes among hash's words may bind a name, so the line is held",
	"leadsDash":       "exempt: reads a value the line assigned, as fixed text, not a word of the line",

	// supplied.go: the words xargs and a find hand the command they run.
	"suppliedReadings": "commandSites, commandNamed and anyProgram for xargs and find: a name nothing fixes is read as neither, and a supplied word is unknownText",

	// speculate.go
	"eligibleStart": "steppedBeforeCommand and anyProgram: no start where no program name is fixed",
	"allNoglob":     "commandSites",

	// script.go, scriptwrites.go: the files a command points a shell at, and
	// the files it writes (adr-2610091150447054).
	"after":                "commandSites and nameCouldBeAny: a name a substitution prints that can be cd leaves the directory unknown",
	"targetsOf":            "commandSites and isUnknown: no file is read for a program name the line does not fix",
	"startOf":              "commandSites: every place the command that runs the file can sit is read for the assignments and options it hands the file",
	"settingsFileReadings": "sitesNamed and isUnknown: a settings value the line does not fix names no file to read",
	"actReadings":          "isUnknown, varMark and parseShellCall: a program the line does not fix is read as one, and a shell's call the line leaves open is read for the first word naming abcd",
	"adjacentFrom":         "isUnknown through actWordsOf and unknownCouldBe: a word the line does not fix is read as the flag or verb it can print",
	"parseShellCall":       "isUnknown on every word: an argument the line does not fix leaves the rest of the call unread",
	"optionName":           "exempt: folds the known long-option name parseShellCall hands it, after parseShellCall read the word by the rule",
	"bashLongOption":       "exempt: each caller (parseShellCall, shellReadsStreamAs, shellCPayloads) hands it only a word isUnknown cleared",
	"isEvalCarrier":        "commandSites and nameCouldBe",
	"segChangesDir":        "commandSites and nameCouldBeAny",
	"lastSite":             "commandSites",
	"carrierShell":         "isUnknown and nameCouldBe: a carrier whose name the line does not fix runs a shell the guard cannot place, so its string is read both ways",
	"needsShell":           "commandSites and isUnknown: a name the line does not fix is not read as a `source`, as targetsOf does not read one",
	"unset":                "isUnknown on every operand: a word the line does not fix may be `-f`, so it unsets nothing the reading follows",

	// carried.go: the values a text assigns before it uses them
	// (iss-2609281134544802).
	"packageName":           "unknownMark: an `@` before a substitution's output is no version the line fixes",
	"filtersProcessList":    "commandSites and nameCouldBeAny: a name a substitution prints can be grep or awk; a ps is read only by the name the line fixes",
	"psPinned":              "isUnknown on every word: a word the line does not fix can be any selection, so the listing is not pinned",
	"awkMatches":            "isUnknown on every word: an option or program the line does not fix is read as one that matches",
	"namesAssigned":         "commandSites, isUnknown and nameCouldBeAny: a command whose name the line does not fix, or one a substitution can print as an assigning builtin, assigns every name-shaped operand",
	"fetches":               "commandSites and nameCouldBeAny: a name a substitution prints can be curl or wget",
	"fetchArgs":             "isUnknown and knownLead: a word the line does not fix that can be a dash word is read as the output option with an unknown value",
	"urlBase":               "isUnknown: a URL holding a mark saves under a name the line does not fix",
	"runsFetchedFile":       "commandSites, nameCouldBeAny and isUnknown: a shell or source a substitution can print is read through shellReadsStream and sourceReadsStream, and no path is run for a name the line does not fix",
	"namesReader":           "commandSites, anyProgram and nameCouldBeAny: only a shell or source the script names is one, which only ever keeps a refusal",
	"standsAsProgram":       "commandSites and anyProgram: a word nothing fixes may be a wrapper, so the word after it can still be the program",
	"firstShellOperand":     "exempt: parseShellCall",
	"namesDownload":         "anyProgram and nameCouldBeAny: a fetch the script names, or a program nothing names handed a URL it spells",
	"holdsDownload":         "readings and commandSites, then namesDownload",
	"runsUnreadArgs":        "commandSites and unfixed: only a word nothing fixes is such a program",
	"onlyLookedUp":          "exempt: reads `command -v` and `-V` to leave out a fetch that is only looked up; a word nothing fixes is neither, so the fetch counts",
	"spelledWords":          "isUnknown and vanishable: a script's reading takes each later word as the text it spells, never as what it could become",
	"spellsConstraint":      "exempt: flagGroupHit on the words spelledWords returns, for long options alone; they are already the text the script spells",
	"heldByScript":          "commandSites, anyProgram and commandNamed for the program, then spelledWords and the entry's own matcher",
	"fileCarries":           "commandSites over a function's arguments and splitAssignment over a name's spellings: an unfixed word there is a name the line does not fix",
	"writesOfReading":       "commandSites, isUnknown and nameCouldBe: no write is read for a program name the line does not fix; a value or URL holding a mark is a name the line does not fix",
	"readKeys":              "commandSites, programs and unfixed: only a filter the script names, or an input redirection, prints the file",
	"behindUnnamed":         "commandSites and programs: a word with no name is any program",
	"handedText":            "commandSites and the printers named: text read only to add a refusal",
	"movedFetches":          "commandSites and unfixed",
	"lookupNames":           "exempt: reads the lookup commands of a substitution by their fixed names; a word nothing fixes there leaves the variable open",
	"fetchSpellings":        "commandSites, anyProgram and nameCouldBeAny",
	"startsFetched":         "programs, commandSites and isUnknown",
	"collect":               "commandSites by a fixed name: a `source`, `eval` or assigning builtin only adds what a variable can hold",
	"asReader":              "anyProgram, programs and nameCouldBeAny: only a word the table gives a shell's name is read as that shell",
	"namesOneOf":            "programs and nameCouldBeAny",
	"readings":              "commandSites, anyProgram and programs: adds readings of a command, and takes none away",
	"heldAt":                "commandNamed for the program, then spelledWords and the entry's own matcher",
	"readingPrintsFetch":    "commandSites, anyProgram and nameCouldBe: a download reaching a command is one the script spells",
	"spellsOutput":          "exempt: fixed option spellings",
	"writtenSpellsHazard":   "commandSites, anyProgram and spelledFile",
	"writesBesides":         "commandSites and the tools named: text read only to add a refusal",
	"unnamedBefore":         "commandSites and anyProgram",
	"wrapperStarts":         "programs and commandSites: a first word with no name is written as `sudo`",
	"segmentNamedHits":      "sitesNamed and anyProgram: a search is counted at a site where the script names it",
	"spellsListing":         "commandSites, programs, unfixed and nameCouldBe: the `ps` is one the script names",
	"cappedSpellsHazard":    "anyProgram and nameCouldBe at every word, on spelledWords: any word nothing fixes may be the program, and only what the script spells holds there",
	"readHereString":        "isUnknown on the here-string it reads; a word with a dash is stepped as a flag of read, a word that is not a fixed name ends the reading with nothing placed, and placing a value only adds readings the lab rule judges, so a misread word places nothing rather than approving one",
	"defaultsWritten":       "exempt: reads the `-`, `=` and `+` of a `${NAME:-word}` in a target's raw text to add the word as one more spelling the lab rule judges; a spelling only adds a reason to refuse, so a misread one approves no word",
	"redirectValues":        "isUnknown on the program commandSites places and on every value; a declarer or read is taken only at a site whose name the line fixes, and a value only adds readings of a redirect target the lab rule judges, so it approves no word",
	"recordAssignments":     "commandSites and isUnknown: a declarer, unset or read is taken only at a site whose name the line fixes; a name a substitution prints assigns nothing the reading follows",
	"writerTargets":         "commandSites and isUnknown: no writer is read for a program name the line does not fix",
	"curlTargets":           "isUnknown on every URL it names; an unknown one is a write the guard cannot place",
	"findMoves":             "commandSites and readFind: a find's name is read only at a site the reading fixed, and a clause's program by its literal name; an mv a word the line does not fix may name is the reading's unknown command, not a move this adds",
	"matches":               "exempt: reads the words actWordsOf returns, where a word the line does not fix arrives marked unfixed and never matches a verb, and only a fixed word is read for a leading dash",
	"fileNameByte":          "exempt: reads a byte of the line's own folded text after the lab store's name, to tell `lab/` from `lab2`; it reads no word",
	"cdTarget":              "exempt: tells pushd from cd at a site after reached by that literal name; a name the line does not fix never reaches it, since after leaves the directory unknown first",
	"cdEnters":              "exempt: reads cd's literal `-` and `+N` operands; its target goes through fixedToken, which refuses a word holding a substitution's output or a variable's value, and only then through resolveIn (by cdLands), or through cdpathLookup, which reads it the same way",
	"autoloadCall":          "isUnknown on every option word: one the line does not fix may be -m or -w, so the operands are read as unfixed",
	"cdOperand":             "exempt: reads cd's literal -L/-P/-e/-@/-q/-s and pushd's -n options as bash and zsh each take them; any other word starting with a dash, one holding a mark included, is taken only as zsh's first operand of its substitution form or, alone, as the directory zsh enters by that name, whose words cdSubstitutes and cdEnters read through fixedToken, or takes no reading, and a word holding a mark without one is taken as an operand, which goes through fixedToken",
	"cdpathLookup":          "exempt: reads the cd operand only through fixedToken, which refuses an unknown word, and leaves such a word to the unknown directory it already makes; a CDPATH entry holding a mark keeps the block",
	"sourceIndex":           "exempt: reads source's literal `--`; its operand goes through fixedToken, which refuses an unknown word",
	"applyRedirects":        "exempt: reads redirection operators and targets the tokenizer recorded, whose target is marked unfixed (pathWord.ok) where it holds an expansion",
	"redirectWrites":        "exempt: reads redirection operators and targets the tokenizer recorded, whose target is marked unfixed (pathWord.ok) where it holds an expansion",
	"isShellScript":         "exempt: reads a file's shebang line, never a command word",
	"operandIdx":            "exempt: steps a writer's literal options; each operand goes through resolveToken, which refuses an unknown word (the writer list is incomplete by design, adr-2610091150447054 decision 6)",
	"flagValues":            "exempt: reads a writer's literal options; each value goes through resolveToken or valueAt, which refuse an unknown word",
	"lnTarget":              "exempt: reads ln's literal options; a single operand that is unknown, globbed or a variable is an unplaced write, and the others go through resolveToken, which refuses an unknown word",
	"readOptsStop":          "isUnknown: an option word no line fixes may be -T, so the destination is also judged as a tree of any names (sourceLandings)",
	"readTar":               "isUnknown: a word no line fixes may be -P, so the archive is judged as able to land anywhere; an option's value, long or glued to a short one, is read as that value too",
	"unzipTargets":          "exempt: reads unzip's literal option letters; a word no line fixes is read as the archive, and -d's value goes through resolveToken or valueAt, which refuse an unknown word",
	"xargsReplacement":      "isUnknown: an option word no line fixes may name a replacement string, so every word of the command is read as unknown (xargsView)",
	"xargsRunsInput":        "isUnknown: a program word or a command string xargs fills from its input, or with an option no line fixes, holds the line",
	"plainFrom":             "isUnknown: a word the line does not fix voids the no-file exemption it guards",
	"gitOutputs":            "exempt: each --output value goes through at or valueAt, which refuse an unknown word",
	"moverReads":            "exempt: matches the command's name literally and hands its words to readOptsEach or gitRead, which read an unknown word as unsure or loose",
	"gitSub":                "isUnknown: an option word of git's own the line does not fix is read as moving the working tree where the line does not fix",
	"gitTrees":              "isUnknown: an option word, a subcommand or a path the line does not fix is read as a tree at the root or the whole working tree",
	"siteTargets":           "isUnknown: no writer is read for a program name the line does not fix",
	"treesAt":               "exempt: reads the word commandSites places as the program, and each source through fixedToken and globAt, a source either refuses read as a tree whose contents the line does not fix",
	"lineLinks":             "exempt: reads the word commandSites places as the program, and each operand through fixedToken, which refuses an unknown word",
	"linkPairs":             "exempt: reads ln's single operand through fixedToken, which refuses an unknown word, and the rest through planCopy and landingIn",
	"landingIn":             "isUnknown: a source no line fixes lands in the destination under any name",
	"inPlaceScriptTargets":  "isUnknown: an option the line does not fix is read as -i, so the operands after it are writes, each through resolveToken, which refuses an unknown word",
	"heredocToFile":         "exempt: reads raw shell text to keep a here-document's body as data in one plain form; any byte it does not model, a value among them, reads as false, which keeps the body as written",
	"gawkLibOption":         "exempt: reads a fixed long option's name awkInPlaceTargets already passed through isUnknown",
	"yqInPlaceTargets":      "isUnknown: a word the line does not fix is read as an operand, the expression a value most often holds, and each target goes through resolveToken, which refuses an unknown word",
	"awkInPlaceTargets":     "isUnknown: a library the line does not fix is read as inplace, so the operands are writes, each through resolveToken, which refuses an unknown word",
	"gitOutputOption":       "exempt: reads a fixed option word gitReadsOnlyElsewhere already passed through isUnknown; a word it does not match keeps the read-only reading only for a subcommand of gitReadOnly",
	"sedTargets":            "exempt: reads sed's literal options; each target goes through resolveToken, which refuses an unknown word",
	"cpioTargets":           "exempt: reads cpio's literal option letters; each target goes through at or valueOf, which place an unknown word as an unplaced write",
	"sevenZipTargets":       "exempt: reads 7z's command word and -o option; each target goes through at or valueOf, which place an unknown word as an unplaced write",
	"pipedNames":            "exempt: reads printf's and echo's words only to read names cpio -l links; a word the line does not fix leaves the names unread, and the directory cpio runs in is the source",
	"rsyncNames":            "exempt: reads rsync's literal options only to read its sources as any name",
	"memberFollows":         "exempt: reads tar's literal options after a -C for a member name; a word it does not read as an option counts as a member, which only adds a landing folder, and an unfixed word opening with a dash is readTar's to judge as a possible -P",
	"fileNames":             "exempt: reads ditto's option words for an x; a word the line does not fix (fixedToken) reads the sources as any name",
	"paxRead":               "exempt: reads pax's literal option letters; each operand goes through at, which places an unknown word as an unplaced write",
	"gitTargets":            "exempt: reads git's literal options; each target goes through resolveToken or fixedToken, which refuse an unknown word",
	"gitReadsOnlyElsewhere": "isUnknown: a git option, a subcommand or a later word the line does not fix reads as a write the guard does not place",
	"findActions":           "isUnknown: an unknown word may be -exec, so what follows it is read as the command find runs",
	"goBuildTarget":         "exempt: reads go build's literal -o spellings; an unknown word reads as no -o, a write the reading misses",
	"secondOf":              "exempt: compares a filter's output operand with `-`, standard output; an unknown operand goes through at, which reads it as not fixed",
	"splitTarget":           "exempt: steps split's literal value options; an unknown word is an operand, which at reads as not fixed",

	// Grammar and registry readers, not command words.
	"seqWidth":         "exempt: a brace sequence's number sign, before any word exists",
	"padInt":           "exempt: writes a brace sequence's number sign, before any word exists",
	"registryAt":       "exempt: hands git its own options to read the registry at a commit; reads no command word",
	"allReserved":      "exempt: reserved words are grammar, which no substitution prints",
	"keywordAt":        "exempt: reserved words are grammar, which no substitution prints",
	"bashParens":       "exempt: compares the words before a ( with for, case and in, keywords the tokenizer saw unquoted; a word holding an unknown mark never equals one",
	"emptyable":        "exempt: reads a parameter's name after its `$` (`-` is the option-letter parameter), never a command word",
	"readHeredocDelim": "exempt: the `<<-` operator is grammar",
	"simpleParamEnd":   "exempt: reads the `$-` special parameter's name, grammar that makes the word unknown",
	"spellParameterAt": "exempt: reads a `${…}` expansion's `-` operator (`${HOME:-x}`), grammar that spells the variable and the default's word for arg_values",
	"validatePattern":  "exempt: reads registry patterns, not command words",
	"validEntryID":     "exempt: reads a registry id, not a command word",
	"zshQualifierCode": "exempt: reads the raw text of a glob qualifier list the tokenizer stands at, before any word or substitution output exists",
	"testsWords":       "exempt: compares the words before a ( with [[, a keyword the tokenizer saw, which no substitution prints",

	// approve.go: the approver refuses a word holding an unknown mark at every
	// place it reads one, so an unknown word never reads as a clearance.
	"approveShellAt":  "commandSites: every place a command can sit; a name holding an unknown mark is refused",
	"criticalRemoval": "commandSites and precededByCD; an operand holding an unknown mark is refused as a critical target",
	"pwshCode":        "exempt: compares a known word with PowerShell's parameter names; inlineCode refuses a word holding an unknown mark before it",
	"inlineCode":      "isUnknown: a word holding an unknown mark may be any flag, so it is refused before any word is read as the script",
	"scriptAfter":     "exempt: reads the known word before an operand; inlineCode refuses a word holding an unknown mark before it reaches one",
	"clusterHas":      "isUnknown: a word the line does not fix may hold the flag",

	// approvegroup.go: the text an approval hands back.
	"wrapIntact":   "exempt: compares the words of the text runFrom wrote itself with the change of directory and the bash call it wrote, word for word; a word holding an unknown mark never equals one",
	"approvedCall": "exempt: spells the bash call runFrom writes, from the guard's own literals; reads no command word",

	// approvepaths.go: the approver's reading of what a line writes.
	"placedUses":              "commandSites and fixedToken; an operand holding an unknown mark is a target the line does not fix, which is refused",
	"writesIn":                "commandSites: it only hands each site to siteTargets, which reads no writer for a program name the line does not fix",
	"gitConfigRefusal":        "sitesNamed, readGitConfig and firstOperands; an unknown subcommand is read as config",
	"gitConfigWrite":          "isUnknown: an unknown word may be a scope, a mode or the key, and a write with one is refused",
	"gitFlagRefusal":          "isUnknown, flagCouldBe and clusterCouldCarry: an unknown dash-word that may be one of clone's -c, -u or --config is refused before any short cluster is read",
	"longFlagIs":              "isUnknown, knownLead and flagCouldBe: an unknown word is read by what its lead can still become",
	"shortValueLetter":        "exempt: gitFlagRefusal refuses every unknown short-option word before it reads one",
	"flagWhat":                "exempt: reads one of programFlags, not a word of the line",
	"execPathRefusal":         "firstOperandLimit, isUnknown, knownLead and flagCouldBe: an unknown word that may become --exec-path= is refused",
	"carryEnvironment":        "commandSites and sitesNamed place the declarer; isUnknown on an operand, whose name the line does not fix, carries a setting it cannot name",
	"carryAssigned":           "isUnknown and nameCouldBeAny: a command the line does not name, or one that can assign its operands, keeps its prefix assignments counted as assigned",
	"runsOutOfTextOrder":      "sitesNamed: an eval the line does not spell out plainly is still read as one; a loop or function keyword is a reserved word the line spells",
	"refusal":                 "isUnknown and clusterCouldCarry: an unknown dash-word that may carry one of the read short options is refused before any cluster is read",
	"longOption":              "isUnknown: an option name the line does not spell out is read as any long option it can become, with a value the line does not fix",
	"shortOption":             "exempt: refusal reads a word the line does not fix (clusterCouldCarry) before it calls this, so only a spelled word reaches it",
	"submoduleForeachRefusal": "isUnknown: a subcommand word the line does not spell out may be foreach, and is refused",
	"filterBranchRefusal":     "isUnknown: a word the line does not spell out where filter-branch reads its options may be a filter, and is refused",

	// approvegitdir.go: the approver's reading of which git directory a git
	// command reads.
	"gitDirRefusal":      "sitesNamed and readGitConfigIn place git and the environment it runs with",
	"gitDirOf":           "firstOperandLimit, fixedToken, isUnknown, knownLead, flagCouldBe and unknownFlagCouldBe: an unknown word that may become -C, --git-dir or --bare, or a directory the line does not fix, is refused",
	"separateGitDir":     "firstOperands, isUnknown, fixedToken and longFlagIs: an unknown subcommand is read as init, and an unknown word that may become --separate-git-dir, or its value the line does not fix, is refused",
	"readWrapperChain":   "isUnknown, isWrapperAssignment and envAssigns: a word the line does not fix, a wrapper wrapperDirFlags does not list or an option it does not classify stops the reading, and wrapperDir refuses",
	"longChdirFlag":      "exempt: a word the line does not fix that can be a folder option is read as one (longFlagIs), and its folder is then not fixed",
	"readFolderOptions":  "isUnknown and varMark: a word the line does not fix among env's options, and an option no table names, leave the folder unfixed",
	"readFolders":        "path.Base on a word the walk marks as a wrapper, which is never one the line does not fix",
	"gitBehindProgram":   "sitesNamed, arrivalsOf and fixedToken: a word naming git the walk did not reach is read whatever program stands before it, and a word after it the line does not fix counts as a subcommand",
	"gitRunsCommandFrom": "exempt: reads only words fixedToken fixes, a word the line does not spell out ending nothing, and submoduleForeachRefusal and bisectRunRefusal refuse a subcommand word the line does not fix",
	"gitRunRefusal":      "exempt: reads a subcommand's inner -- only when the line spells it out (isUnknown and varMark), a subcommand it does not being read as every subcommand of gitRunSubcommands",
	"gitLeavesTreeAlone": "sitesNamed, firstOperands, isUnknown and longFlagIs: a subcommand or an argument the line does not spell out counts as a write",
	"remoteRepoRefusal":  "firstOperands, isUnknown, knownLead, fixedToken and longFlagIs: an unknown subcommand is read as one that reaches a repository, and an operand the line does not spell out, or an unknown word that may be archive's --remote, is refused",
	"execPinKeys":        "exempt: reads gitutil's own -c pins, not a command word",

	// approvecode.go: code reaching an interpreter outside its inline flag.
	"otherCode":         "exempt: hands the site to the readers below, each listed",
	"codeOnStdin":       "isUnknown: an operand the line does not fix may name the standard input, and is refused",
	"awkCode":           "isUnknown: a program the line does not fix is refused",
	"sedScripts":        "isUnknown: a script the line does not fix is refused",
	"tarCode":           "exempt: reads tar's literal options; an unknown word reads as no such option, an approval the reading may miss",
	"vimCode":           "isUnknown: a command the line does not fix is refused",
	"factsFor":          "exempt: hands git its own options to read the repository's paths; reads no command word",
	"unfixedSubstrings": "exempt: reads the command text whole for a substring expansion's operator and only ever refuses; it approves no word",
	"commandNames":      "exempt: finds the name position to catch a builtin spelled with quotes, and only ever refuses; it approves no word",
	"carriesAbcd":       "exempt: reads a program's name only to widen what adjacentAct refuses",
	"shellProgram":      "exempt: reads a program's name only to widen what adjacentAct refuses",
	"isStopDirName":     "exempt: reads a file name in a directory, not a word of the line",
	"stopStoreUse":      "exempt: reads a path the line's reading already placed, not a word of the line",
	"unfixedNames":      "exempt: reads the names a builtin is handed and only ever refuses; it approves no word",
	// hostheld.go reads the host's own text for the shapes the host holds for
	// a person (iss-2612011407194598). Its reading only ever adds a block to
	// the verdict Check gave an unattended session; a word it cannot read
	// leaves that verdict, which the unknown-word rule already judged.
	"heldBodyFound":    "exempt: reads a command's name for a printer or interpreter only to refuse an expanding body unattended; a name it misses leaves Check's verdict",
	"heldCommandName":  "exempt: steps keywords, assignments, redirections and wrapper options as written only to find the name the held readers judge; it approves no word",
	"heldDeletes":      "exempt: reads a command's name and find's words for a delete only to refuse one of a built path unattended; a name it misses leaves Check's verdict",
	"heldDocDelimAt":   "exempt: reads the `-` of `<<-` in the raw text only to strip a here-document's tabs while passing over its body; it reads no word's option or command name",
	"heldInterpreter":  "exempt: reads a command's name and make's -f only to refuse an expanding body fed to an interpreter unattended; a name it misses leaves Check's verdict",
	"readSubst":        "exempt: reads the `-` of `${x:-…}` in the raw text only to tell a default word from an offset it refuses unattended; it reads no word's option or command name",
	"heldNumericRange": "exempt: reads the `-` of zsh's numeric range glob, `<0-2>`, in the raw text only to refuse it unattended; it reads no word's option or command name",
	"heldScan":         "exempt: steps a declarator's option words as written only to keep an array assignment's position; a word it misses reads `name=(` as a glob group, which is checked more strictly, and it approves no word",
	"heldShellName":    "exempt: reads a word's base name for a shell only to read its -c string for the unattended refusal; a name it misses leaves Check's verdict",
	"heldShellUnread":  "exempt: steps a shell's option words as written only to find a -c string to refuse unattended; it approves no word",
	"heldStringUnread": "exempt: reads find's -exec words and eval only to refuse a string the host cannot read unattended; it approves no word",
	"heldWritesFile":   "exempt: reads a redirection or a writer's name (tee, sponge, dd of=) only to refuse an expanding body unattended; a writer it misses leaves Check's verdict",

	// Readers of a line's raw text, for the case-pattern mark (casemark.go).
	"redirect":         "exempt: reads raw shell text for the dash of a `<<-` here-document, only to confirm a mark; at a form it does not accept it stops, and nothing from there on is confirmed",
	"setsOtherOptions": "exempt: reads raw shell text for the options `set` is written with, only to confirm no mark beside one it does not accept; a value among them counts as such an option",
	"command":          "exempt: reads the dash a raw first word opens with, only to read the word after it as a first word too, which stops the reading sooner",
	"argument":         "exempt: reads the dash or plus a raw option opens with, beside a builtin in setters, only to stop the reading at some forms of it",
	"plainlyWritten":   "exempt: reads a raw first word's bytes, only to confirm a mark beside plainly written ones; a value holds other bytes, so the reading stops at it",
}

// TestEveryWordReaderGoesThroughUnknown is the grep the rule promises, run as a
// test: every non-test function in this package that tests a word for a
// leading dash, reads a command's basename, looks a name up in the wrapper
// table or the interpreter set, or reads a value-flag table is listed in
// wordReaders, and each listed reader that is not exempt calls into unknown.go.
func TestEveryWordReaderGoesThroughUnknown(t *testing.T) {
	fset := token.NewFileSet()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	ruleNames := map[string]bool{}
	type fn struct {
		name, file string
		body       *ast.BlockStmt
	}
	var fns []fn
	var parsed []*ast.File
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fset, f, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		parsed = append(parsed, file)
		for _, d := range file.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if f == "unknown.go" {
					ruleNames[d.Name.Name] = true
				}
				if d.Body != nil {
					fns = append(fns, fn{d.Name.Name, f, d.Body})
				}
			case *ast.GenDecl:
				if f != "unknown.go" {
					continue
				}
				for _, spec := range d.Specs {
					if vs, ok := spec.(*ast.ValueSpec); ok {
						for _, n := range vs.Names {
							ruleNames[n.Name] = true
						}
					}
				}
			}
		}
	}

	dashes := dashNames(parsed)
	var unlisted []string
	listed := map[string]bool{}
	for _, f := range fns {
		if !readsWords(f.body, dashes) {
			continue
		}
		listed[f.name] = true
		how, ok := wordReaders[f.name]
		if !ok {
			unlisted = append(unlisted, f.file+": "+f.name)
			continue
		}
		if strings.HasPrefix(how, "exempt:") || how == "the rule itself" {
			continue
		}
		if !callsAny(f.body, ruleNames) {
			t.Errorf("%s (%s) reads words but calls nothing unknown.go defines; wordReaders says %q", f.name, f.file, how)
		}
	}
	sort.Strings(unlisted)
	if os.Getenv("LIST_READERS") != "" {
		for _, f := range fns {
			if readsWords(f.body, dashes) {
				t.Logf("READER %s %s", f.file, f.name)
			}
		}
	}
	for _, u := range unlisted {
		t.Errorf("%s reads a word's dash or a command's name and is not in wordReaders: route it through unknown.go, or list it with the reason it need not", u)
	}
	for name := range wordReaders {
		if !listed[name] {
			t.Errorf("wordReaders lists %s, which no longer reads words (or no longer exists); drop the row", name)
		}
	}
}

// TestReadsWordsSeesEveryDashSpelling — review4-guard finding 5. The reader
// detection must not depend on the one spelling the package happens to use:
// a switch on the first byte, strings.IndexByte or strings.Index, a bytes
// function, or a named dash constant reads a word's dash just as
// strings.HasPrefix does, and each must be found.
func TestReadsWordsSeesEveryDashSpelling(t *testing.T) {
	const src = `package p

const dash = '-'
const longPrefix = "--"

func viaSwitch(tok string) bool {
	switch tok[0] {
	case '-':
		return true
	}
	return false
}
func viaIndexByte(tok string) bool { return strings.IndexByte(tok, '-') == 0 }
func viaIndex(tok string) bool     { return strings.Index(tok, "--") == 0 }
func viaBytes(tok []byte) bool     { return bytes.HasPrefix(tok, []byte("-")) }
func viaConst(tok string) bool     { return tok[0] == dash }
func viaStringConst(tok string) bool { return strings.HasPrefix(tok, longPrefix) }
func viaCut(tok string) string     { s, _ := strings.CutPrefix(tok, "-"); return s }
func notAReader(a, b int) int      { return a - b }
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	dashes := dashNames([]*ast.File{file})
	for _, d := range file.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		want := fd.Name.Name != "notAReader"
		if got := readsWords(fd.Body, dashes); got != want {
			t.Errorf("readsWords(%s) = %v, want %v", fd.Name.Name, got, want)
		}
	}
}

// readsWords reports whether a function body reads a word as an option parser
// or a command lookup does: it mentions a dash at all — a '-' rune, a
// dash-led string, or a package-level name (dashes) that holds one, however
// the comparison around it is spelled (review4-guard finding 5) — reads a
// basename, tests a short-option shape, looks a name up in the wrapper, verb,
// launcher or interpreter tables, reads a value-flag table, or asks unknown.go
// itself. Detecting the dash by its mention rather than by the shape of the
// test around it is what keeps a switch on the first byte, strings.IndexByte,
// a bytes function or a named constant from reading a word unseen; a function
// that mentions a dash for any other reason is listed as exempt, with why.
func readsWords(body *ast.BlockStmt, dashes map[string]bool) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BasicLit:
			found = found || dashLiteral(n)
		case *ast.Ident:
			found = found || dashes[n.Name]
		case *ast.CallExpr:
			switch name := callName(n); name {
			case "path.Base", "isShellFamily", "shellFamilyGlob", "isShortCluster", "isShortFlag",
				"readWord", "flagCouldBe", "clusterCouldCarry", "unknownFlagCouldBe", "nameCouldBe",
				"nameCouldBeAny", "commandNamed", "commandArrivals", "commandSites", "sitesNamed",
				"operandReadings", "firstOperands", "firstOperandLimit", "operandAcceptance":
				found = true
			case "containsString":
				if len(n.Args) == 2 {
					if id, ok := n.Args[0].(*ast.Ident); ok && strings.HasSuffix(strings.ToLower(id.Name), "flags") {
						found = true
					}
				}
			}
		case *ast.IndexExpr:
			if id, ok := n.X.(*ast.Ident); ok {
				switch id.Name {
				case "wrappers", "wrapperValueFlags", "wrapperOperands", "execStringVerbs", "singleStringLaunchers", "reserved":
					found = true
				}
			}
		}
		return !found
	})
	return found
}

// dashLiteral reports whether a literal is a dash: the '-' rune, or a string
// that begins with one.
func dashLiteral(lit *ast.BasicLit) bool {
	switch lit.Kind {
	case token.CHAR:
		return lit.Value == "'-'"
	case token.STRING:
		v, err := strconv.Unquote(lit.Value)
		return err == nil && strings.HasPrefix(v, "-")
	}
	return false
}

// dashNames returns the package-level constants and variables whose value is
// a dash literal, so a reader that names one instead of spelling the dash is
// seen as readily as one that spells it.
func dashNames(files []*ast.File) map[string]bool {
	out := map[string]bool{}
	for _, f := range files {
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, v := range vs.Values {
					if lit, ok := v.(*ast.BasicLit); ok && dashLiteral(lit) && i < len(vs.Names) {
						out[vs.Names[i].Name] = true
					}
				}
			}
		}
	}
	return out
}

// callsAny reports whether a body calls a function or reads a name in names.
func callsAny(body *ast.BlockStmt, names map[string]bool) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && names[id.Name] {
			found = true
		}
		return !found
	})
	return found
}

// callName spells a call's function as `pkg.Name` or `Name`.
func callName(c *ast.CallExpr) string {
	switch f := c.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		if x, ok := f.X.(*ast.Ident); ok {
			return x.Name + "." + f.Sel.Name
		}
	}
	return ""
}
