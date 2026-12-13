// Code generated from the shells measured in dcn-2612112208148018; DO NOT EDIT.

package guard

// dotenvForbidden is the names a sourced file of plain literal assignments
// may not set (sourcedTextCanCd): every parameter bash 3.2, bash 5 and
// zsh 5.9 report as their own, and the names a shell reads to move, to
// read a word or to run a command whether or not it reports them. Measured
// as dcn-2612112208148018 records, which a change to the list re-runs:
//   - bash 3.2.57: env -i /bin/bash --norc --noprofile -c 'compgen -v'
//   - bash 5.3.9: env -i /opt/homebrew/bin/bash --norc --noprofile -c 'compgen -v'
//   - zsh 5.9: env -i zsh -f, print -l ${(k)parameters[(R)*special*]}
//   - zsh 5.9 with zsh/parameter: the same after zmodload zsh/parameter
//   - and by hand: CDPATH, cdpath, HOME, PWD, OLDPWD, ENV, BASH_ENV, ZDOTDIR, NULLCMD, READNULLCMD, IFS, PS4, PROMPT_COMMAND, POSIXLY_CORRECT, GLOBIGNORE, EXECIGNORE, BASH_COMPAT, BASH_XTRACEFD.
var dotenvForbidden = map[string]bool{
	"ARGC": true, "BASH": true, "BASHOPTS": true, "BASHPID": true, "BASH_ALIASES": true,
	"BASH_ARGC": true, "BASH_ARGV": true, "BASH_ARGV0": true, "BASH_CMDS": true, "BASH_COMMAND": true,
	"BASH_COMPAT": true, "BASH_ENV": true, "BASH_EXECUTION_STRING": true, "BASH_LINENO": true,
	"BASH_LOADABLES_PATH": true, "BASH_MONOSECONDS": true, "BASH_SOURCE": true, "BASH_SUBSHELL": true,
	"BASH_VERSINFO": true, "BASH_VERSION": true, "BASH_XTRACEFD": true, "CDPATH": true,
	"COLUMNS": true, "COMP_WORDBREAKS": true, "DIRSTACK": true, "EGID": true, "ENV": true,
	"EPOCHREALTIME": true, "EPOCHSECONDS": true, "EUID": true, "EXECIGNORE": true, "FIGNORE": true,
	"FPATH": true, "FUNCNEST": true, "GID": true, "GLOBIGNORE": true, "GROUPS": true,
	"HISTCHARS": true, "HISTCMD": true, "HISTSIZE": true, "HOME": true, "HOSTNAME": true,
	"HOSTTYPE": true, "IFS": true, "KEYBOARD_HACK": true, "LINENO": true, "LINES": true,
	"MACHTYPE": true, "MAILPATH": true, "MANPATH": true, "MODULE_PATH": true, "NULLCMD": true,
	"OLDPWD": true, "OPTARG": true, "OPTERR": true, "OPTIND": true, "OSTYPE": true, "PATH": true,
	"POSIXLY_CORRECT": true, "PPID": true, "PROMPT": true, "PROMPT2": true, "PROMPT3": true,
	"PROMPT4": true, "PROMPT_COMMAND": true, "PS1": true, "PS2": true, "PS3": true, "PS4": true,
	"PSVAR": true, "PWD": true, "RANDOM": true, "READNULLCMD": true, "SAVEHIST": true,
	"SECONDS": true, "SHELL": true, "SHELLOPTS": true, "SHLVL": true, "SPROMPT": true,
	"SRANDOM": true, "TERM": true, "TRY_BLOCK_ERROR": true, "TRY_BLOCK_INTERRUPT": true,
	"TTYIDLE": true, "UID": true, "USERNAME": true, "WORDCHARS": true, "ZDOTDIR": true,
	"ZSH_EVAL_CONTEXT": true, "ZSH_SUBSHELL": true, "_": true, "aliases": true, "argv": true,
	"builtins": true, "cdpath": true, "commands": true, "dirstack": true, "dis_aliases": true,
	"dis_builtins": true, "dis_functions": true, "dis_functions_source": true, "dis_galiases": true,
	"dis_patchars": true, "dis_reswords": true, "dis_saliases": true, "fignore": true, "fpath": true,
	"funcfiletrace": true, "funcsourcetrace": true, "funcstack": true, "functions": true,
	"functions_source": true, "functrace": true, "galiases": true, "histchars": true, "history": true,
	"historywords": true, "jobdirs": true, "jobstates": true, "jobtexts": true, "mailpath": true,
	"manpath": true, "module_path": true, "modules": true, "nameddirs": true, "options": true,
	"parameters": true, "patchars": true, "path": true, "pipestatus": true, "prompt": true,
	"psvar": true, "reswords": true, "saliases": true, "status": true, "userdirs": true,
	"usergroups": true, "zsh_eval_context": true,
}
