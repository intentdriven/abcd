// raise.mjs puts one fence up through the runtime's library and runs one command
// behind it. abcd writes it, with the two files it reads, into the launch's own
// folder, which the launch may not write, and runs it with the interpreter it
// admitted:
//
//   node raise.mjs <settings.json> <rules.json> <library> -- <command> <arg>...
//
// settings.json is the runtime's own. rules.json is what abcd adds after the
// runtime's rules. The environment of this process is abcd's own and fixed; the
// command's is in ABCD_FENCE_LAUNCH_ENV, is handed over a descriptor inside the
// fence, and is given to no program before it. Anything this script cannot do as
// it is written ends it before the command starts.

import { execFile, spawn } from 'node:child_process';
import { createSocket } from 'node:dgram';
import { readFileSync, writeFileSync } from 'node:fs';
import { createServer, Server } from 'node:net';
import { constants } from 'node:os';
import { pathToFileURL } from 'node:url';

// The shell the runtime starts inside the fence, by its full path.
const SHELL = '/bin/bash';
const WRAPPER = '/usr/bin/sandbox-exec';
// The first program inside the fence: it takes the command's environment from
// descriptor 3 and becomes the command. A name the fence set is left as it is.
const GIVE = [
  '/usr/bin/perl', '-e',
  `my %fence = %ENV;
open(my $in, q(<&=3)) or die qq(abcd fence: no environment came in: $!\n);
{
  local $/ = qq(\\0);
  while (defined(my $pair = <$in>)) {
    chomp $pair;
    my ($name, $value) = split(/=/, $pair, 2);
    $ENV{$name} = $value if defined $value && !exists $fence{$name};
  }
}
close $in;
# The word on descriptor 4 says the fence is up. The descriptor it is given on
# closes as this program becomes the command, so the command never holds it.
open(my $raw, q(>&=4)) or die qq(abcd fence: nothing to report on: $!\n);
open(my $up, q(>&), $raw) or die qq(abcd fence: nothing to report on: $!\n);
close $raw;
syswrite $up, qq(in\n);
exec { $ARGV[0] } @ARGV;
syswrite $up, qq(no\n);
print STDERR qq(abcd fence: the command could not be started: $!\n);
exit 127;`,
  '--',
];
// How long output is still read after the command ended, for what a process it
// left behind holds open.
const DRAIN_MS = 2000;

function fail(why) {
  process.stderr.write(`abcd fence: ${why}\n`, () => process.exit(1));
}

// quote is args as one line a POSIX shell reads back as exactly args.
function quote(args) {
  return args.map((a) => `'${a.replaceAll("'", `'"'"'`)}'`).join(' ');
}

// words reads back a line the runtime quoted: bare words, '...' and "'".
// Anything else is refused.
function words(line) {
  const out = [];
  let word = null;
  for (let i = 0; i < line.length; i++) {
    const c = line[i];
    if (c === ' ') {
      if (word !== null) out.push(word);
      word = null;
    } else if (c === "'") {
      const end = line.indexOf("'", i + 1);
      if (end < 0) throw new Error('an open quote');
      word = (word ?? '') + line.slice(i + 1, end);
      i = end;
    } else if (line.startsWith(`"'"`, i)) {
      word = (word ?? '') + "'";
      i += 2;
    } else if (/[A-Za-z0-9_./:=@+,-]/.test(c)) {
      word = (word ?? '') + c;
    } else {
      throw new Error('a character no quoted word holds');
    }
  }
  if (word !== null) out.push(word);
  return out;
}

function run(argv) {
  return new Promise((resolve, reject) => {
    execFile(argv[0], argv.slice(1), { encoding: 'utf8', maxBuffer: 32 << 20, timeout: 20000, env: {} },
      (err, stdout) => (err ? reject(err) : resolve(stdout)));
  });
}

// What every failed reading of the ports is told as. abcd's check knows it by
// these words.
const UNREAD = "this computer's ports could not be read";
const unread = (why) => new Error(`${UNREAD}: ${why}`);

// What a computer with no IPv6 loopback says of it.
const noIPv6 = (e) => e.code === 'EADDRNOTAVAIL' || e.code === 'EAFNOSUPPORT';

// marker opens a port of abcd's own on loopback and gives it with the row the
// listing has for it, or null where the computer has no IPv6 loopback.
function marker(protocol, family) {
  const address = family === 4 ? '127.0.0.1' : '::1';
  const socket = protocol === 'tcp' ? createServer() : createSocket(`udp${family}`);
  return new Promise((resolve, reject) => {
    socket.once('error', (e) => {
      if (family === 6 && noIPv6(e)) resolve(null);
      else reject(e);
    });
    const up = () => resolve({ socket, row: `${protocol}${family} ${address}${family === 4 ? ':' : '.'}${socket.address().port}` });
    if (protocol === 'tcp') socket.listen(0, address, up);
    else socket.bind(0, address, up);
  });
}

// held is every port of this computer that something listens on, or has bound,
// whatever account owns it, TCP and UDP apart. A TCP connection has a far end
// and nothing listens at its near end, so its port is left open: the system
// hands such ports to a server that asks for any. A UDP port is taken with a far
// end or without one, since a far end says less there. The reading counts only
// when it shows the listeners opened here for it, and no row of a form that is
// not known. The launch's own way out, on the port way, is not one of the held.
async function held(command, way, trial) {
  const opened = await Promise.all([['tcp', 4], ['udp', 4], ['tcp', 6], ['udp', 6]].map(([protocol, family]) => marker(protocol, family))).catch((e) => { throw unread(e.message); });
  const own = opened.filter(Boolean);
  let text;
  try {
    text = await run(command);
  } catch (e) {
    throw unread(e.killed ? 'the listing did not end in time' : e.message);
  } finally {
    for (const { socket } of own) socket.close();
  }
  const seen = new Set();
  for (const line of text.split('\n')) {
    const field = line.split(',')[1] ?? '';
    if (!/^(tcp|udp)/.test(field)) continue;
    // A program has a row of its own, its name and then its number, and the
    // name may begin tcp or udp. A socket's row shows two ends, or begins with
    // its protocol, its family's digits and a space: such a row is never passed
    // over, read or not.
    if (!/<->|^(tcp|udp)[0-9]+ /.test(field) && /\.[0-9]+$/.test(field)) continue;
    const flow = /^((tcp|udp)([46]) .+)<->(.+)$/.exec(field);
    if (!flow) throw unread('the listing has a row abcd does not know');
    const [, row, protocol, family, far] = flow;
    // The far end of what listens is *:* over IPv4 and *.* over IPv6.
    if (protocol === 'tcp' && far !== (family === '4' ? '*:*' : '*.*')) continue;
    seen.add(row);
  }
  // Only abcd's own listener is left out: the same number held at another
  // address stays.
  for (const { row } of own) {
    if (!seen.delete(row)) throw unread("the listing does not show abcd's own listener, so it is no reading");
  }
  // The way out is abcd's too, and the same holds for it.
  seen.delete(`tcp4 127.0.0.1:${way}`);
  // A listing that shows abcd's sockets and no other says nothing of anyone
  // else's, so it is no reading of this computer's ports.
  // The listener abcd's check holds is abcd's too: it stays shut with the rest,
  // and shows nothing of anyone else's.
  const others = seen.size - (seen.has(`tcp4 127.0.0.1:${trial}`) ? 1 : 0);
  if (others === 0) throw unread("the listing shows no listener but abcd's own, so it may show abcd's alone");
  const taken = { tcp: [], udp: [] };
  for (const row of seen) {
    const port = row.slice(row.lastIndexOf(row[3] === '4' ? ':' : '.') + 1);
    // A star is no port. Anything else that is no number is a service that
    // would not be refused.
    if (port === '*') continue;
    if (!/^[0-9]+$/.test(port)) throw unread('the listing has a port abcd does not know');
    taken[row.slice(0, 3)].push(Number(port));
  }
  return taken;
}

// listens reports whether a server can be opened on port at a loopback
// address, or the address is IPv6's and this computer has none.
function listens(port, address) {
  return new Promise((resolve) => {
    const probe = createServer();
    probe.once('error', (e) => resolve(address === '::1' && noIPv6(e)))
      .listen(port, address, () => probe.close(() => resolve(true)));
  });
}

// initialize starts the runtime with its proxy on a port of abcd's range, every
// port of which but its own proxy's a launch is refused. The runtime asks the
// system for any port, so that one request is answered here.
async function initialize(manager, config, [first, last]) {
  const count = last - first + 1;
  const from = Math.floor(Math.random() * count);
  let port;
  for (let i = 0; i < count && port === undefined; i++) {
    const p = first + ((from + i) % count);
    if (await listens(p, '127.0.0.1') && await listens(p, '::1')) port = p;
  }
  if (port === undefined) throw new Error("no port of the range for the launch's way out is free");
  const listen = Server.prototype.listen;
  Server.prototype.listen = function (...args) {
    if (args[0] === 0 && args[1] === '127.0.0.1') args[0] = port;
    return listen.apply(this, args);
  };
  try {
    await manager.initialize(config);
  } finally {
    Server.prototype.listen = listen;
  }
  if (manager.getProxyPort() !== port || manager.getSocksProxyPort() !== port) {
    throw new Error("the launch's way out is not on the port abcd gave it");
  }
}

// portRules let a launch that runs tests listen on this computer and connect
// to it, and then refuse, both ways, each port in taken, in the protocol it is
// held in, and each port of the range first to last but own, and to listening
// each port in closed and every port of the range. own is the launch's way out,
// which is TCP, so it is left out for TCP alone. A rule that comes later wins.
function portRules(taken, closed, [first, last], own) {
  const range = Array.from({ length: last - first + 1 }, (_, i) => first + i);
  const rule = (verb, operation, filters) => (filters.length ? [`(${verb} ${operation} ${filters.join(' ')})`] : []);
  const sorted = (ports) => [...new Set(ports)].sort((a, b) => a - b);
  // A filter of ip is one of both protocols.
  const local = (protocol, ports) => sorted(ports).map((p) => `(local ${protocol} "*:${p}")`);
  const remote = (protocol, ports) => sorted(ports).filter((p) => protocol === 'udp' || p !== own).map((p) => `(remote ${protocol} "localhost:${p}")`);
  const unheard = [...local('ip', [...closed, ...range]), ...local('tcp', taken.tcp), ...local('udp', taken.udp)];
  const shut = [...remote('ip', range), ...remote('tcp', taken.tcp), ...remote('udp', taken.udp)];
  return [
    '(allow network-bind (local ip "localhost:*"))',
    '(allow network-inbound (local ip "localhost:*"))',
    '(allow network-outbound (remote ip "localhost:*"))',
    ...rule('deny', 'network-bind', unheard),
    ...rule('deny', 'network-inbound', unheard),
    ...rule('deny', 'network-outbound', shut),
  ];
}

async function main() {
  const args = process.argv.slice(2);
  if (args.length < 5 || args[3] !== '--') return fail('it was not called as it is written');
  const [settingsPath, rulesPath, libraryPath] = args;
  const command = args.slice(4);
  const settings = JSON.parse(readFileSync(settingsPath, 'utf8'));
  const rules = JSON.parse(readFileSync(rulesPath, 'utf8'));
  const launch = {};
  for (const entry of JSON.parse(process.env.ABCD_FENCE_LAUNCH_ENV ?? '[]')) {
    const at = entry.indexOf('=');
    if (at > 0) launch[entry.slice(0, at)] = entry.slice(at + 1);
  }
  delete process.env.ABCD_FENCE_LAUNCH_ENV;
  for (const entry of rules.env) {
    const at = entry.indexOf('=');
    launch[entry.slice(0, at)] ??= entry.slice(at + 1);
  }

  const library = await import(pathToFileURL(libraryPath).href);
  const { SandboxManager, SandboxRuntimeConfigSchema, getDefaultWritePaths } = library;
  const parsed = SandboxRuntimeConfigSchema.safeParse(settings);
  if (!parsed.success) return fail('the runtime does not take the settings abcd wrote');
  await initialize(SandboxManager, parsed.data, rules.proxy_ports);
  if (rules.report) {
    const own = getDefaultWritePaths({ denyRead: parsed.data.filesystem.denyRead, allowRead: parsed.data.filesystem.allowRead });
    writeFileSync(rules.report, JSON.stringify({ own_writes: own }), { flag: 'wx', mode: 0o600 });
  }

  const line = words(await SandboxManager.wrapWithSandbox(quote([...GIVE, ...command]), SHELL));
  const at = line.indexOf(WRAPPER);
  // The assignments before the wrapper are the runtime's own, and are given to
  // the wrapper as its environment, so none of them is an argument of anything.
  const set = line.slice(1, at).map((entry) => /^([A-Za-z_][A-Za-z0-9_]*)=([\s\S]*)$/.exec(entry));
  if (!/(^|\/)env$/.test(line[0] ?? '') || at < 1 || line.lastIndexOf(WRAPPER) !== at || line.length !== at + 6 ||
    line[at + 1] !== '-p' || line[at + 3] !== SHELL || line[at + 4] !== '-c' || set.includes(null)) {
    return fail("the runtime's command is not of the shape abcd knows");
  }
  const profile = [line[at + 2]];
  if (rules.runs_tests) {
    // The last thing read before the fence goes up. The launch's own way out
    // is the one port left out.
    const way = SandboxManager.getProxyPort();
    const taken = await held(rules.listeners, way, rules.trial_port);
    // The way out's number is left open to the launch, so a server held on it
    // at another address, or at every address, would be within reach. Trying
    // to open the number does not find one held at every address.
    if (taken.tcp.includes(way)) return fail("another program listens on the number of the launch's way out");
    profile.push(...portRules(taken, rules.closed_ports, rules.proxy_ports, way));
  }
  profile.push(...rules.profile);
  line[at + 2] = profile.join('\n');

  // Pipes of the command's own: the runtime's proxy and the command would
  // otherwise share one, and output can be lost on it.
  const env = Object.fromEntries(set.map((m) => [m[1], m[2]]));
  const child = spawn(WRAPPER, line.slice(at + 1), { env, stdio: ['inherit', 'pipe', 'pipe', 'pipe', 'pipe'] });
  // Descriptor 4 ends once the command has been started behind the fence, or
  // could not be. abcd reads the mark made here and nothing the command says.
  let word = '';
  child.stdio[4].on('error', () => {});
  child.stdio[4].on('data', (d) => { if (word.length < 16) word += d; });
  child.stdio[4].on('end', () => {
    if (word !== 'in\n' || !rules.up) return;
    try {
      writeFileSync(rules.up, '', { flag: 'wx', mode: 0o600 });
    } catch (e) {
      // With no mark, nobody could tell a launch behind the fence from one
      // that never went behind it, so the command is not left to run.
      child.kill('SIGKILL');
      process.stderr.write(`abcd fence: the fence's mark could not be written, so the launch was ended: ${e.message}\n`);
    }
  });
  child.stdio[3].on('error', () => {});
  child.stdio[3].end(Object.entries(launch).map(([name, value]) => `${name}=${value}\0`).join(''));
  child.stdout.pipe(process.stdout, { end: false });
  child.stderr.pipe(process.stderr, { end: false });
  const signals = ['SIGINT', 'SIGTERM', 'SIGHUP'];
  const pass = (signal) => child.kill(signal);
  for (const s of signals) process.on(s, pass);
  child.once('error', (e) => fail(`the command could not be started: ${e.message}`));
  child.once('exit', (code, signal) => {
    let ended = false;
    const end = async () => {
      if (ended) return;
      ended = true;
      await SandboxManager.reset().catch(() => {});
      process.stdout.write('', () => process.stderr.write('', () => {
        if (!signal) process.exit(code ?? 1);
        // A command that a signal ended is never reported as one that exited.
        for (const s of signals) process.removeAllListeners(s);
        process.kill(process.pid, signal);
        setTimeout(() => process.exit(128 + (constants.signals[signal] ?? 0)), 500);
      }));
    };
    child.once('close', end);
    setTimeout(end, DRAIN_MS);
  });
}

main().catch((e) => fail(e.message));
