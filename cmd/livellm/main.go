// livellm — the command line for LiveLLM Cloud.
//
// One binary, the standard library only, and the same public API the console
// and the agent skill use. Signing in is the device flow: `login` prints a link
// and returns, you press Allow in the console, and `login` again saves the
// sign-in for next time (`login --wait` does both in one call).
package main

import (
	"fmt"
	"os"
	"strings"
)

const usage = `livellm — your machines, browsers, apps and databases.

  livellm login [--access use|create|full]   sign in: prints a link to allow and returns;
          [--wait]                           run it again to finish (--wait: stay until allowed)
  livellm logout                             end this sign-in
  livellm whoami                             workspace, plan and usage (and the range and gateway of
                                             its machines' private network, where there is one;
                                             publicSwitch and publicDefault)

  livellm ls [--type TYPE]                   everything, with its state (a database: its engine;
                                             an object storage of 3 servers: how many are ready;
                                             a machine: its private address, public and
                                             its public address)
  livellm status [ID]                        how things are running right now (a machine: public
                                             and its public address too)
  livellm wait ID [--timeout 15m]            until it is ready (exits non-zero if it isn't)
  livellm install ID                         a new machine's way to its first boot
  livellm database ID                        a database's instances, live
  livellm logs ID [--lines N]                recent logs, and restarts
  livellm connect ID [--tool TOOL]           how to reach it (a Camoufox browser: its Playwright address;
                                             a machine: its SSH address, its private address, public and
                                             its public address, and where its port groups are)
          [--screen-width PX] [--format png|jpeg]
  livellm exec ID "COMMAND"                  run a command on a machine (PowerShell on Windows)
          [--session S] [--timeout N]   (waits until it ends, up to --timeout)
  livellm share ID [--control] [--for 1h|24h|7d]
                                             a link to watch or use a screen
  livellm shares ID                          a screen's open links
  livellm unshare ID LINK                    close a screen link now
  livellm release ID                         let go of a machine held for work on it
  livellm keys                               the workspace's SSH keys
  livellm keys set -f FILE                   replace them (with an API key; a sign-in can't)
  livellm rdp ID [--ttl 8h] [-o FILE]        a Windows or Ubuntu desktop machine's Remote Desktop file
  livellm screenshot ID [--width PX] [-o FILE]
                                             a picture of its screen (JPEG)
  livellm screen-server ID                   a Windows machine's screen server: working, installing, failed, none
  livellm screen-server install ID           install it on a machine made before it, or try a failed install again
  livellm reservations                       machines agents are holding
  livellm hosts                              where resources can run: hosts, regions, free room
                                             (a location takes a host that is ready and schedulable)
  livellm cores                              dedicated cores: the clock speeds a machine may ask for,
                                             their CPU model and how many of each fit on one server
                                             (servers of one speed: none to choose)
  livellm devices                            the USB devices a machine can be given (a controller, one device):
                                             how many are free, and this workspace's machines that have one
  livellm node-ports                         the port range for mirrored port groups, and this workspace's
                                             numbers in use (port, resource, group)

  livellm gpu models [--use machine|apps] [--from T --to T]
                                             the GPUs you can rent: price an hour, how many are free now
                                             (with --from/--to: free cards in each whole UTC hour)
  livellm gpu ls                             the workspace's GPU rentals (booked, running, ended in 30 days)
  livellm gpu fit [same flags as rent]       what would fit, and where, without renting anything
  livellm gpu rent --model M --use machine|apps [--hours N | --ends-at T] [--location L]
                                             rent one GPU now, charged by the minute until it ends
                                             (no end: until you release it); --hours N ends on the
                                             first whole UTC hour at least N hours away
  livellm gpu rent --cluster 'use=machine,cards=rtx5090:2+a100:1,location=region:eu' ...
                                             several GPUs on one server per --cluster (repeat it):
                                             use=machine|apps, cards=MODEL:N[+MODEL:N],
                                             location=auto|region:R|host:H, target=ID[+ID] (a booking's)
  livellm gpu book --model M --use U --starts-at T (--ends-at T | --hours N) [--target ID[,ID]]
                                             book for later (or --cluster …): every booked hour is charged,
                                             used or not; T is a whole UTC hour, 2026-11-14T10:00:00Z
  livellm gpu extend ID --ends-at T          a later end
  livellm gpu use ID machine|apps [--no-wait] change its use (at most once an hour); waits while the GPU
                                             gets ready for it
  livellm gpu release ID [--confirm-charge]  release it (charging stops), or cancel a booking; a booking
                                             within a day of its start is charged in full and needs
                                             --confirm-charge
  livellm gpu remove-card ID CARD [--confirm-charge]
                                             take one GPU off a cluster while nothing runs on it
                                             (Renting needs a person's key with the billing permission;
                                             agents only read. Where renting is off: "GPU renting isn't
                                             offered on this server".)

  livellm create TYPE -f FILE                create a resource from a JSON file
                                             a database (storage): "engine": "postgres", "redis" or
                                             "s3" (object storage: S3 buckets, no backups)
          [--servers 1|3]                    an object storage: 1 server (the default), or 3, one on
                                             each of 3 hosts, that keep working if one host is lost
                                             (needs 3 hosts; 3x the cpu and memory, 1.5x the disk;
                                             fixed once made: make a new one to change it)
                                             where it runs: "placement": {"strategy": "region", "region": "<r>"}
                                             or {"strategy": "host", "host": "<id>"} (ids from livellm hosts);
                                             set ID -f with {"<block>": {"placement": null}}: automatic again
          [--reachable-from a,b|'*'|'']      which other resources here may connect to it ('' or left out: nothing;
                                             not on a database: only what links it reaches it)
          [--database DB]...                 a machine or a Desktop App: let it reach this database
                                             (reach only: nothing goes into the machine)
          [--cores N] [--dedicated-cores]    a machine: how many cores ("cpus"); dedicated: whole cores
          [--core-speed 5.7GHz|5700|any]     of its server for it alone (left out: shared), in pairs on
          [--mixed-speeds]                   servers whose cores have 2 threads, each counting as 2 of
                                             the plan's cores, all of one clock speed (livellm cores
                                             lists them; --core-speed asks for one) unless --mixed-speeds
                                             keeps the count when no one speed has it free; each in place
                                             of the file's, but --cores must agree with its "cpus" (else
                                             nothing is made)
          [--dedicated-cores[=false]]        an app, a Desktop App, a database (not an object storage),
                                             a browser or a Browser API: all its cpu, as whole cores of
                                             its server for it alone (left out: shared, a quarter
                                             reserved)
          [--devices a,b]                    a machine: the cluster's devices it has (livellm devices lists
                                             them; it then runs where they are); must agree with the
                                             file's "devices"
          [--gpu RENTAL]                     a machine, an app (pod) or a Desktop App: the GPU rental it uses
                                             (livellm gpu ls; a machine: for machine use, an app: for apps)
          [--timezone Europe/Moscow]         a machine: its time zone, set when it is made (left out: the
                                             cluster's); change it on the machine itself afterwards
          [--private-address 172.16.0.12]    a machine: its private address, on its second network card,
          [--no-private-network]             in a network only this workspace's machines share (left out:
                                             the next free one, where there is a private network);
                                             --no-private-network: none; fixed once made
          [--public=true|false]              a machine: its public address (left out: the workspace's
                                             default); must agree with the file's "public"
                                             a machine's port groups go in the file: "portGroups"; a mirrored
                                             group is Dynamic ("count") or Static ("ports": livellm node-ports
                                             lists the range); livellm connect ID says where they are published
  livellm create apps -f FILE                an app of several services and its databases, at once:
                                             {"apps": [...], "databases": [...]} (links in each app's "databases")
          [--join APP]                       add them to an existing app: they take its stack (one on its own gets
                                             a stack named after itself and restarts once)
          [--reachable-from a,b|'*'|'']      who else here may connect to the app (its services always reach
                                             each other, and its databases are reached by the apps linking them);
                                             with --join they take the app's own (another value is refused;
                                             to change it for the whole app: livellm reach APP)
  livellm create --template T --id NEW       create from a saved template (a Composable App: --id is its name)
          [--secret PATH=VALUE] [--secret-env PATH=VAR] [-f FILE]
                                             the secrets it needs: API_KEY=…, credentials.password=…
          [--host H | --region R | --automatic]
                                             where everything it makes runs, in place of the template's
  livellm rm ID [--with-databases] [--force] delete one (asks first); an app: with the databases made with it
  livellm restart ID                         restart one
  livellm stop ID                            stop one; its disks are kept
  livellm start ID                           start a stopped one again
  livellm set ID -f FILE                     change some settings (only what the file holds)
          [--cores N] [--dedicated-cores[=false]] [--core-speed S] [--mixed-speeds[=false]]
                                             a machine's cores, as with create (-f optional; --cores
                                             must agree with the file's "vm" "cpus"); its cores (--cores
                                             alone too), dedicated cores and their speed take effect at
                                             its next restart; a new --core-speed gives up mixed speeds
                                             kept before
          [--dedicated-cores[=false]]        an app's, a Desktop App's, a database's, a browser's or a
                                             Browser API's cores: dedicated, or shared again
          [--devices a,b|'']                 a machine's devices ('' takes them all off; left out: kept),
                                             at its next restart; must agree with the file's "vm" "devices"
          [--gpu RENTAL | --no-gpu]          a machine's, an app's or a Desktop App's GPU rental, or none
                                             (left out: kept)
          [--public=true|false]              a machine's public address (left out: kept); must agree
                                             with the file's "vm" "public"; a machine made before API
                                             0.97 (a desktop's Remote Desktop): --public=false, then
                                             --public=true
  livellm build ID [--wait] [--timeout 30m]  build an app from its repository
  livellm builds ID                          an app's builds
  livellm deploy ID BUILD                    run an earlier build again

  livellm backups ID                         a machine's or a database's backups (object storage has none)
  livellm backup ID                          back up now
          [--clean] [--name N]               (a machine: stopped first; its name)
  livellm restore ID BACKUP                  a machine: put its disk back (stop it first)
  livellm restore ID BACKUP --as NEW [--at TIME] [--password-env VAR]
          [--host H | --region R]            a database: restore into a new database (where it runs)
  livellm backups describe ID BACKUP TEXT    a machine's backup: note what it is
  livellm backups rm ID BACKUP               a machine's backup: delete it (asks first)

  livellm templates                          saved templates
  livellm template save NAME --from ID       save a resource's settings (never its logins or secrets);
                                             an app of a Composable App: the whole app, with its databases
  livellm template save NAME --kind TYPE -f FILE
  livellm template show T | template rm T

  livellm activity [--actor you|platform] [--object ID] [--limit N] [--before EVENT]
                                             what happened, newest first
  livellm monitoring [ID] [--range 24h]      up or down, uptime, use and alerts
  livellm driver ID                          a machine's NVIDIA driver: working, installing, restart needed, failed…
  livellm driver install ID                  put the NVIDIA driver program on a machine made before it, or try a failed install again
  livellm alerts ID                          the alerts a resource gets: each kind usual, its own level, or off
  livellm alerts set ID [--cpu usual|off|50-99] [--memory …] [--disk …] [--down on|off] [--gpu on|off]
                                             change them; a kind left out keeps what it has (an owner
                                             or a key; an agent sign-in only reads them)
  livellm plan                               the plan, and what the workspace uses of it
  livellm plan catalog                       the plans there are
  livellm plan set PLAN                      change it: only a key with the billing permission (a
                                             sign-in is refused; a person changes it in the console)
  livellm plan payg on|off [--limit DOLLARS] pay as you go: go past the plan and pay for what is
                                             above it, up to DOLLARS a month; only a key with the
                                             billing permission changes it here, and --limit only
                                             lowers the limit (a person raises it on the console's
                                             Billing page; plan metered is the same); on an
                                             organization's workspace its owners change the plan
                                             in the console (plan set and plan payg answer 409)
  livellm invoices [ID]                      monthly invoices, or one
  livellm agents [ls] | agents rm ID         agents signed in; sign one out
  livellm api-keys [ls]                      the workspace's API keys
  livellm api-keys create NAME               a new key; its secret is shown once
  livellm api-keys set ID --permissions billing,network|none
  livellm api-keys rm ID                     revoke one
                                             (permissions are given by a person, in the console)

  livellm reach ID                           who may connect to it inside the workspace: its setting,
                                             what reaches it anyway (same app, links it, waits for it,
                                             drives it) and its inside addresses
  livellm reach ID --from a,b | --from '*' | --none
                                             let these (or the whole workspace, or nothing) reach it;
                                             a Composable App takes it on every service. Every resource
                                             starts with nothing; a database has no setting: only what
                                             links it reaches it
  livellm link ID DB... [--remove]           let an app (its whole Composable App), a machine or a
                                             Desktop App reach these databases: reach only, no variables,
                                             nothing restarts (--remove takes links out)
                                             Letting more in (--from, a link, dependsOn, a service added
                                             to a Composable App): ask the user first; a key or an agent
                                             also needs Network (a person turns it on), unless it made
                                             both resources; letting the whole workspace in always needs it

  Ask the user and wait for their agreement before you change a browser's proxies
  (set, clear, remove, rotate, or a create/set file carrying proxy settings), or
  export, import or copy its profile (create --profile too) or add cookies:
  a profile holds sign-ins.
  livellm create browser --id NAME [-f FILE] [--locale ru-RU] [--timezone Europe/Moscow]
          [--profile FILE [--profile-password-env VAR]] [--engine chrome|camoufox]
          [--reachable-from a,b|'*'|'']
                                             a browser; with --profile it starts with that exported profile;
                                             the engine is Chrome unless --engine camoufox, and can't change later
  livellm browser engines                    the browser engines this platform offers
                                             (Camoufox is Firefox-based and driven with Playwright, not CDP:
                                             CDP-only scripts can't drive it)
  livellm browser locales                    the languages and time zones a browser takes
  livellm browser locale ID                  its language, time zone and location ('' clears one;
          [--locale ru-RU] [--timezone Europe/Moscow] [--languages ru-RU,ru,en]
          [--geolocation off|default|LAT,LON]   a change restarts the browser, its profile stays)
  livellm browser proxy show ID              its proxies, and the address sites see now
  livellm browser proxy set ID [-f FILE]     the proxies it goes out through (no restart after the first)
          [--upstream NAME=socks5://host:port]...      given, these are the list; left out, the list stays
          [--username-env NAME=VAR --password-env [NAME=]VAR | --password-stdin]
          [--change-ip-env NAME=VAR] [--change-ip-method NAME=GET|POST] [--min-change-ip NAME=SECONDS]
          [--no-login NAME] [--no-change-ip NAME]
          [--rotation off|session|interval] [--every MINUTES] [--order sequential|random] [--check-url URL]
                                             logins and change-IP links come from variables or stdin
                                             (in -f: "env:VAR"); a stored login is kept unless you send one
  livellm browser proxy clear ID             go out directly: its proxies and their logins are dropped (no restart)
  livellm browser proxy remove ID            take proxies out (the browser restarts)
  livellm browser proxy rotate ID [--to NAME] the next proxy now; open connections drop, pages reconnect
  livellm browser profile list ID            its profile's size and snapshots
  livellm browser profile snapshot ID [--name N]
                                             keep the profile as it is now (its tabs close for a few seconds)
  livellm browser profile restore ID SNAPSHOT [--keep-current]
  livellm browser profile delete ID SNAPSHOT
  livellm browser profile export ID [-o FILE] [--snapshot S] [--password-env VAR | --password-stdin]
                                             a file of its sign-ins and cookies (keep it private)
  livellm browser profile import ID FILE [--force] [--password-env VAR | --password-stdin]
                                             replace its profile with an exported one
  livellm browser profile copy ID --from OTHER [--snapshot S]
                                             replace its profile with another browser's
  livellm browser cookies import ID FILE     add cookies now: a JSON list, or a Playwright storage state

  livellm browser-api create NAME --browsers a,b | --all [--remote id=wss://…]
                                             one address over several browsers
      [--remote-auth id=ENV_VAR]             a remote browser's login, from a variable
      [--host H | --region R]                where it runs (automatic when left out)
      [--reachable-from a,b|'*'|'']          which other resources here may use it (left out: nothing;
                                             its browsers are reached through it)
      [--dedicated-cores]                    all its cpu, whole cores of its server for it alone (left out: shared)
  livellm browser-api show NAME              the browsers it drives, and their tabs
  livellm browser-api add NAME BROWSER       have it drive one more browser
  livellm browser-api remove NAME BROWSER    take a browser out of it

Environment:
  LIVELLM_API_KEY    use a workspace key instead of signing in
  LIVELLM_API_URL    a self-hosted LiveLLM (default https://api.live-llm.com)

Every command prints JSON unless it says otherwise, so it pipes into jq.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	var err error
	switch cmd {
	case "login":
		err = cmdLogin(args)
	case "logout":
		err = cmdLogout(args)
	case "whoami":
		err = cmdWhoami(args)
	case "ls", "list":
		err = cmdList(args)
	case "status":
		err = cmdStatus(args)
	case "logs":
		err = cmdLogs(args)
	case "connect":
		err = cmdConnect(args)
	case "exec":
		err = cmdExec(args)
	case "share":
		err = cmdShare(args)
	case "shares":
		err = cmdShares(args)
	case "unshare":
		err = cmdUnshare(args)
	case "release":
		err = cmdRelease(args)
	case "keys", "ssh-keys":
		err = cmdKeys(args)
	case "rdp":
		err = cmdRDP(args)
	case "screenshot":
		err = cmdScreenshot(args)
	case "reservations":
		err = cmdReservations(args)
	case "hosts", "fleet":
		err = cmdHosts(args)
	case "cores", "machine-cores":
		err = cmdCores(args)
	case "devices", "machine-devices":
		err = cmdDevices(args)
	case "node-ports":
		err = cmdNodePorts(args)
	case "screen-server":
		err = cmdScreenServer(args)
	case "wait":
		err = cmdWait(args)
	case "database", "db":
		err = cmdDatabase(args)
	case "install":
		err = cmdInstall(args)
	case "agents":
		err = cmdAgents(args)
	case "invoices", "invoice":
		err = cmdInvoices(args)
	case "templates":
		err = cmdTemplates(args)
	case "template":
		err = cmdTemplate(args)
	case "activity":
		err = cmdActivity(args)
	case "monitoring", "monitor":
		err = cmdMonitoring(args)
	case "gpu", "gpus":
		err = cmdGPU(args)
	case "driver", "gpu-driver":
		err = cmdDriver(args)
	case "alerts", "alert-settings":
		err = cmdAlerts(args)
	case "plan", "billing":
		err = cmdPlan(args)
	case "api-keys", "api-key":
		err = cmdAPIKeys(args)
	case "create":
		err = cmdCreate(args)
	case "rm", "delete":
		err = cmdRemove(args)
	case "restart":
		err = cmdRestart(args)
	case "stop":
		err = cmdStop(args)
	case "start":
		err = cmdStart(args)
	case "set":
		err = cmdSet(args)
	case "browser", "browsers":
		err = cmdBrowser(args)
	case "reach":
		err = cmdReach(args)
	case "link":
		err = cmdLink(args)
	case "browser-api", "browser-apis":
		err = cmdBrowserAPI(args)
	case "build":
		err = cmdBuild(args)
	case "builds":
		err = cmdBuilds(args)
	case "deploy":
		err = cmdDeploy(args)
	case "backups":
		err = cmdBackups(args)
	case "backup":
		err = cmdBackup(args)
	case "restore":
		err = cmdRestore(args)
	case "help", "-h", "--help":
		fmt.Print(usage)
		return
	case "version", "--version":
		fmt.Println(version)
		return
	default:
		fmt.Fprintf(os.Stderr, "livellm: there is no %q command\n\n%s", cmd, usage)
		os.Exit(2)
	}
	if err != nil {
		err = privateNext(machineNext(billingNext(networkNext(engineNext(err)))))
		fmt.Fprintln(os.Stderr, "livellm: "+err.Error())
		os.Exit(exitCode(err))
	}
}

// version is stamped at build time; a plain build says so.
var version = "dev"

// exitCode separates "you have to do something" from "it went wrong", so a
// script can tell them apart.
func exitCode(err error) int {
	var p *problem
	if asProblem(err, &p) {
		switch {
		case p.Status == 401 || p.Status == 402 || p.Status == 403:
			return 2
		case p.Status == 409:
			return 4
		}
	}
	return 1
}

func needArg(args []string, what string) (string, []string, error) {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return "", args, fmt.Errorf("which %s? pass its id", what)
	}
	return args[0], args[1:], nil
}
