# livellm

The command line for LiveLLM Cloud: your machines, browsers, apps and databases
from a terminal.

```sh
go install github.com/qalby-tech/livellm_cloud_cli/cmd/livellm@latest

livellm login          # prints a link; press Allow, then run login again if it returned
livellm ls             # what you have
livellm logs web       # why something isn't working
livellm connect shop   # how to reach it
livellm exec box "uname -a"   # run a command on a machine (PowerShell on Windows)
livellm share desk-1   # a link to watch a screen (--control to use it)
livellm stop web       # stop it, keep its disks; livellm start web runs it again
```

`create` takes the same settings as the API. An app with a raw TCP port, a UDP
port and two volumes:

```sh
cat > game.json <<'JSON'
{
  "id": "minecraft",
  "image": "itzg/minecraft-server",
  "env": [{ "name": "EULA", "value": "TRUE" }],
  "ports": [
    { "name": "game", "port": 25565, "tcp": true,
      "access": { "allowCIDRs": ["203.0.113.0/24"] } },
    { "name": "voice", "port": 9987, "udp": true }
  ],
  "volumes": [
    { "name": "world", "size": "20Gi", "mountPath": "/data" },
    { "name": "backups", "size": "10Gi", "mountPath": "/backups" }
  ]
}
JSON
livellm create pod -f game.json
livellm ls --type pod   # the raw ports show as "tcp host:port" and "udp host:port"
```

A `tcp` or `udp` port gets a public `host:port` instead of an HTTPS address;
`access.allowCIDRs` limits who can reach it (it takes no password, so set it
unless the port is meant for everyone). Volumes keep their data across
restarts and stops; a volume can grow but not shrink, and removing one deletes
its data.

Several browsers behind one address, a Browser API:

```sh
livellm browser-api create scrapers --browsers agent-1,agent-2
livellm browser-api add scrapers agent-3      # one more browser, same address
livellm connect scrapers                       # its address and a token
```

A browser running elsewhere joins with `--remote office=wss://…`. If it needs a
login header, put the header in an environment variable and name it:
`--remote-auth office=OFFICE_AUTH`. It is never on the command line and never
shown again.

A call that names no browser goes to the one with the fewest open tabs; a
session (`X-Session-Id`) stays on its browser; `/browsers/agent-2/…` or
`X-Browser-Id: agent-2` picks one. `set ID -f changes.json` changes only the
settings the file holds.

A browser's language, time zone and location (a change restarts it; its
profile stays):

```sh
livellm browser locales                                  # what it takes
livellm create browser --id shop-ru --locale ru-RU --timezone Europe/Moscow
livellm browser locale shop-ru --geolocation 55.75,37.62 # or off, or default
livellm browser locale shop-ru --locale ''               # back to the default
```

Proxies, with a login and a mobile proxy's change-IP link. Secrets come from
variables or stdin, never the command line; a login already stored is kept
when a later `set` sends none:

```sh
export RES_USER=… RES_PW=… MOBILE_ROTATE='https://provider.example/rotate?key=…'
livellm browser proxy set shop-ru \
  --upstream res=socks5://res.example:1080 --username-env res=RES_USER --password-env res=RES_PW \
  --upstream mob=http://mobile.example:8000 --change-ip-env mob=MOBILE_ROTATE \
  --rotation interval --every 30
livellm browser proxy show shop-ru          # the address sites see, and where it comes from
livellm browser proxy rotate shop-ru        # the next proxy now; open connections drop, pages reconnect
livellm browser proxy set shop-ru --rotation session   # proxies and logins stay as they are
livellm browser proxy clear shop-ru         # go out directly (no restart); its proxies and logins are dropped
```

In a file (`-f proxy.json`) a secret may read `"password": "env:RES_PW"`.
`--upstream` or a list in the file replaces the list; left out, the list
stays as it is.
`session` gives a Browser API session a new proxy when it starts on a browser
no other recent session uses. The proxy covers the browser as LiveLLM starts
it; a program connected to the browser (over CDP) can go around it, and an
extension allowed to manage proxy or privacy settings can change it.
Before you change a browser's proxies (set, clear or rotate), ask the user
and wait for their agreement: it changes where the browser's traffic goes and
the address sites see. `proxy remove`, and a `create` or `set -f FILE` that
carries proxy settings, count too.

A browser's profile (its sign-ins, cookies and history): snapshots to switch
back to, and a file to move it with. Taking a snapshot, or exporting the
profile as it is now, closes the browser's tabs for a few seconds (an export
of a snapshot doesn't).

```sh
livellm browser profile snapshot shop-ru --name signed-in
livellm browser profile list shop-ru
livellm browser profile restore shop-ru SNAPSHOT --keep-current
PW=… livellm browser profile export shop-ru -o shop.llcprofile.age --password-env PW
livellm create browser --id shop-2 --profile shop.llcprofile.age --profile-password-env PW
livellm browser profile copy shop-3 --from shop-ru      # browser to browser
livellm browser cookies import shop-ru cookies.json     # a list of cookies, or a Playwright storage state
```

An exported file holds sign-ins: keep it private (the command saves it
readable by you alone, and without `-o` never over a file already there), or
protect it with a password (`age -d` opens it too). Only profiles exported from LiveLLM browsers can be imported; from
another Chrome, import its cookies. A profile holds the user's sign-ins:
before you export, import or copy one (`create browser --profile` imports
one too), or add cookies, ask the user and wait for their agreement, and never
upload an exported file.

Two browser engines: Chrome (the default, driven over CDP) and Camoufox
(Firefox-based, driven with Playwright). The engine is chosen when a browser
is made and can't change later; `ls` and `status` show `"engine": "camoufox"`
for Camoufox ones.

```sh
livellm browser engines                                   # what this platform offers
livellm create browser --id fox --engine camoufox --locale ru-RU --timezone Europe/Moscow
livellm browser-api create mixed --browsers fox,shop      # both engines, one address
livellm connect fox                                       # playwright.url and playwright.headers
```

Drive it with the Playwright version the answer names (`playwright.version`,
1.62 today; other versions are refused):

```python
from playwright.sync_api import sync_playwright  # pip install "playwright==1.62.*"
with sync_playwright() as p:
    b = p.firefox.connect(url, headers=headers)   # from livellm connect fox
    page = b.contexts[0].new_page()               # contexts[0] holds its cookies and sign-ins
```

Work in `contexts[0]` and close your pages, never the context or the browser;
a `new_context()` needs `no_viewport=True`. A Camoufox browser takes no
extensions (uBlock Origin is built in).

A Browser API holds browsers of both engines (`--all` is every browser in the
workspace, either engine; remote browsers are Chrome). Its `POST /start_session`
takes an optional engine, `-d '{"engine":"camoufox"}'` or `chrome`: the session
starts on the browser of that engine with the fewest open tabs, or of any
engine without it. A Browser API holding no browser of that engine refuses it.
`/browsers/<name>/…` and `X-Browser-Id` pin one browser as before.

Profiles move only between browsers of one engine; cookies move across
(`cookies import` says how many it couldn't take as `dropped`); there is no
cookies export, so save them from the old browser with Playwright
(`contexts[0].storage_state(path="cookies.json")`) and `livellm browser
cookies import NEW cookies.json`. Scripts written for a CDP address can't
drive a Camoufox browser.

An app and its databases in one step, linked:

```sh
cat > shop.json <<'JSON'
{
  "apps": [{
    "id": "shop-web", "stack": "shop", "hostname": "web", "image": "ghcr.io/acme/shop:1.4",
    "ports": [{ "name": "http", "port": 3000 }],
    "secretEnv": [{ "name": "STRIPE_KEY", "value": "sk_live_…" }],
    "databases": [
      { "id": "shop-db",    "env": { "DATABASE_URL": "url" } },
      { "id": "shop-cache", "env": { "REDIS_HOST": "host", "REDIS_PASSWORD": "password" } }
    ]
  }],
  "databases": [
    { "id": "shop-db",    "engine": "postgres", "storageSize": "10Gi",
      "backup": { "enabled": true, "mode": "daily", "keepDays": 7 } },
    { "id": "shop-cache", "engine": "redis", "storageSize": "1Gi" }
  ]
}
JSON
livellm create apps -f shop.json                  # all of it or none; the passwords are made for you
livellm ls                                        # shop-web lists its databases, each database usedBy
livellm template save shop --from shop-web        # the whole app, its databases and links; no secrets
livellm create --template shop --id shop-2 --secret-env STRIPE_KEY=STRIPE_KEY
livellm rm shop-2-web --with-databases            # the app, and the databases made with it
```

Add a service to an app that is already there with `--join`: the new
services take its stack, and an app on its own gets a stack named after itself
(it keeps its name inside it, and restarts once as it joins):

```sh
echo '[{"id": "nextcloud-cache", "hostname": "cache", "image": "redis:7"}]' > cache.json
livellm create apps -f cache.json --join nextcloud  # nextcloud reaches it as cache, it reaches nextcloud as nextcloud
```

A link puts a database's connection details into the app's environment:
`host`, `port`, `database`, `username`, `password` or `url` (a Redis database
has no `database` or `username`). The password and the URL are read from the
database's own login, never written where anyone can read them, and the app
starts once its databases are up. A link may name no variables (`{"id":
"shop-db"}`): then it only lets the app reach the database, adds nothing to its
environment and doesn't restart it (start order without variables is
`dependsOn`). Links work on an existing app too: `set shop-web -f` with
`{"pod": {"databases": [...]}}` (the list you send is the whole list), or
`livellm link` for a reach-only one. A create from a template names the
secrets it still needs, and the `--secret` flags that give them.

Machines and Desktop Apps link databases too, reach only (nothing goes into
the machine, nothing restarts):

```sh
livellm link nextcloud nextcloud-db nextcloud-redis   # reach only; the whole Composable App reaches them
livellm link build-box shop-db                        # a machine
livellm link build-box shop-db --remove               # take the link out
livellm create vm-ubuntu -f box.json --database shop-db --database shop-cache
```

`link` reads the resource first and sends its whole list, keeping the links it
had (variables and all). Given a Composable App's name, it links from the app's
first service (the whole app reaches the database either way); `--remove` takes
the service's id. A database can't be deleted while an app, a machine or
a Desktop App links it (`rm --force` deletes it anyway).

Object storage is a database of its own engine, `s3`: an S3 server of the
workspace's own, on its own disk, that starts with one bucket, `app`. Its keys
are its login: `credentials.username` is the access key (made for you when
left out) and `credentials.password` the secret key, never shown again. They
are the server's root keys: whoever holds them can read and delete every
bucket and manage its users and policies. A new secret key restarts it, and
the apps linked with its keys need a restart too. Keep the secret key out of
files and your shell history: read it into a variable and hand the settings
over without writing them down.

```sh
read -rs S3_SECRET                              # the secret key, 8 to 128 characters; nothing is echoed
livellm create storage -f <(jq -n --arg pw "$S3_SECRET" '{
  id: "files", engine: "s3", storageSize: "20Gi",
  credentials: { password: $pw },
  adminConsole: true,
  network: { expose: true, allowlist: ["203.0.113.0/24"] } }')
unset S3_SECRET
livellm ls --type storage                       # each database with its engine: postgres, redis or s3
livellm connect files                           # endpoint, access key, region, bucket, console
livellm reach files                             # what links it; inside it is reached on port 9000
```

An app links it like any database, with its own variables: `endpoint`,
`host`, `port`, `region`, `bucket`, `accessKey` and `secretKey` (the secret key
comes from its login, never written where anyone can read it). Object storage
has no `database`, `username`, `password` or `url`:

```json
{ "id": "files", "env": { "AWS_ENDPOINT_URL_S3": "endpoint", "AWS_ACCESS_KEY_ID": "accessKey",
  "AWS_SECRET_ACCESS_KEY": "secretKey", "AWS_REGION": "region", "S3_BUCKET": "bucket" } }
```

A link with `accessKey` and `secretKey` gives the app the root keys. For an app
you trust less, make it a key of its own in the console (limited to one
bucket) and give it as a secret variable. A new secret key doesn't remove the
users or keys made in the console: check them there after changing it.

`livellm link` links it reach only, from an app, a machine or a Desktop App.
Use path-style addressing in your S3 client. Make more buckets with any S3
tool or in its console. With `network.expose` it answers S3 over HTTPS at
`https://<id>-<workspace>.<apps domain>`. With `adminConsole` its console is
at `https://<id>-admin-<workspace>.<apps domain>/rustfs/console/` and signs in
with the keys, and that address answers S3 requests signed with the keys too:
the console alone puts your buckets on the internet, even with `expose` off.
The allowlist covers both addresses; set one whenever either is on.
It keeps one copy of your files and has no backups: deleting a file, a bucket
or the object storage is final (`livellm backups files` says so).

It runs as 1 server (the default) or 3: `--servers 3` makes 3 servers, one on
each of 3 hosts, that keep reading and writing when one host is lost. It
needs 3 hosts the workspace can use (on fewer, the create is refused: make it
with 1 server), can't be pinned to one host, and counts 3 times its cpu and
memory and 1.5 times its storage toward the plan. Its servers are fixed when
it is made: to change them, make a new object storage and copy the files
over. `livellm ls` and `livellm status files` show how many of its servers are
ready (`servers: {desired, ready}`); it keeps serving with one down.

```sh
livellm create storage -f files.json --servers 3     # the same as "instances": 3 in the file
```

Backups work the same way for machines and databases:

```sh
livellm backups db                              # how it's backed up, and what's kept
livellm backup db                               # one now
livellm restore db BACKUP --as db-copy          # into a NEW database; db keeps running
livellm restore db BACKUP --as db-copy --at 2026-09-25T14:05:00Z   # continuous backups: to the minute
livellm restore box BACKUP                      # a machine goes back in place (stop it first)
```

The restored database keeps the original's login name and gets a new
password: from the variable named by `--password-env`, or made up and shown
once.

Where it runs: every resource is automatic unless you say otherwise, and
LiveLLM picks the host. `livellm hosts` lists the hosts, their regions and
their free room; a location is taken only on a host that is `ready` and
`schedulable` (it takes new resources). Settings may carry `"placement": {"strategy": "region",
"region": "<region>"}` for any host in a region, or `{"strategy": "host",
"host": "<id>"}` to pin one host; `restore … --as NEW`, `browser-api create`
and `create --template` take `--host H` or `--region R`. A template keeps where
its resources ran; `create --template … --automatic` (or `--host`/`--region`)
puts everything it makes somewhere else instead. Changing it restarts the
resource there, and `set ID -f` with `{"pod": {"placement": null}}` (the resource's own
block) makes it automatic again. A resource pinned to a host waits for that host while it
is down, and all copies of a database pinned to a host run on that host.

```sh
livellm hosts                                   # ids and regions to choose from
echo '{"id": "web", "image": "nginx", "placement": {"strategy": "region", "region": "REGION"}}' > web.json
livellm create pod -f web.json
livellm restore db BACKUP --as db-copy --host HOST
livellm create --template shop --id shop-2 --automatic   # automatic, whatever the template says
```

A machine's cores are shared unless you ask for dedicated ones: whole cores of
its server for it alone, nothing else runs on them. On servers whose cores
have 2 threads, dedicated cores come in pairs (2, 4, 6…): the API refuses
another count, and the error gives its words as they are (exit 1). A
dedicated core counts as 2 of the plan's cores, and as 2 on pay as you go.
Where the servers run their cores at different clock speeds, a machine's
dedicated cores are all of one speed: any one that has them free, or the one
`--core-speed` asks for (`5.7GHz`, or `5700` in MHz; `livellm cores` lists the
speeds there are, the CPU model of the servers with each and how many
dedicated cores of each fit on one server). Where every server runs at one
speed there is nothing to choose, and `livellm cores` says so. When too few cores of one
speed are free the API says so in its words, and the error says what to run
again: fewer cores (the cores that fit: `"cpus": N` in a create's file, or in
a set's file that says them; `--cores N` otherwise) or `--mixed-speeds`, which
keeps the count with cores that may run at different speeds. When too few
whole cores are free to dedicate at all, for a machine or any other kind
(`Only 4 dedicated cores are available.`, exit 4), the error offers that many
(a machine's `cpus`, any other kind's `cpu`) or shared cores
(`--dedicated-cores=false`). The flags go in
place of the file's values, but `--cores` must agree with the file's `cpus`
when it says them: `machine.json says 8 cores and --cores says 6: change one
of them`, and nothing is made. `set` takes the flags without a file too, and a
machine's cores (`--cores` alone too), dedicated cores and their speed take
effect at its next restart.
On `set`, a new `--core-speed` gives up the mixed speeds a machine kept
(`--mixed-speeds` with it keeps them). A yes-or-no flag takes its value after
`=`: `--dedicated-cores=false` makes a machine's cores shared again.
`livellm ls` and `livellm status` show a running resource's cores: the CPU
model of the server it runs on, shared or dedicated (`cores: {model: "Intel
Core i9-14900K"}`), and for dedicated cores only the clock they got
(`speedMHz`) or `mixed: true, message: "Mixed core speeds"`. Shared cores
aren't reserved and have no clock: a shared resource shows its model alone.

```sh
livellm cores                                              # the speeds, and what fits
livellm create vm-ubuntu -f box.json --dedicated-cores     # any one speed
livellm create vm-ubuntu -f box.json --dedicated-cores --core-speed 5.7GHz
livellm set box --dedicated-cores --cores 6                # then: livellm restart box
```

An app, a Desktop App, a database (Postgres or Redis), a browser and a Browser
API have shared cores too, unless `--dedicated-cores` asks for all of their
`cpu` as whole cores of the server for them alone (in pairs where its cores
have 2 threads, each counting as 2 of the plan's cores): shared reserves a
quarter of it and may still use all of it. Only `--dedicated-cores[=false]` goes with them (their `cpu`
is in the file), on `create` and `set`; it applies at once. An object storage
has none. For an app of several services, put `"dedicatedCores": true` on
each service in the file. Dedicated cores work with one copy for now: an app
of 2 or more `replicas`, or a database of 3 `instances`, that asks for them is
refused in the API's words (`Dedicated cores work with one copy for now: use 1
copy, or shared cores.`, exit 1).

```sh
livellm create pod -f web.json --dedicated-cores
livellm set db --dedicated-cores=false                     # shared again
livellm browser-api create pool --browsers b1,b2 --dedicated-cores
```

A machine can be given the cluster's own USB devices, a whole controller or
one device, by id: `livellm devices` lists the ones this workspace's machines may have,
how many the cluster has and how many are free, and which of your machines
have them. A device belongs to one machine at a time, and the machine runs on
the server that has it. `--devices a,b` on `create` and `set` names them (or
`"devices"` in the file; the two must agree); on `set`, `--devices ''` takes
them all off, and a set that leaves them out keeps them. They change at the
machine's next restart. A machine's GPU is never a device: it is one of the
workspace's GPUs, given with `--gpu` (below).

A machine's time zone is set when it is made: `create … --timezone
Europe/Moscow` (or `"timeZone"` in the file), else the cluster's. After that
it is the machine's own: change it on the machine itself (`set` refuses
`--timezone`, and a file's `"timeZone"`).

Where the platform offers a private network, every new machine (a Windows one
where the platform says so) gets a private address: a fixed address of its own on its second network card, in a network
only this workspace's machines share. Machines of the workspace reach each
other there on any port, as `reach` allows. `create … --private-address
172.16.0.12` (or `"privateAddress"` in the file) chooses it, else it is the
next free one; `--no-private-network` (or `"privateNetwork": false`) makes the
machine without one. The two don't go together, and each must agree with the
file. It is fixed for the machine's life and freed when the machine is
deleted: `set` refuses both flags, and a file that changes it is refused
(`private_address_fixed`). `ls` and `connect` print a machine's
`privateAddress` (`connect` its card's `privateMac` too), and `whoami` the
workspace's `privateNetwork`: its `range` and `gateway`. An address outside
the range, one of its first ten or its last, or one another machine has is
refused in the API's words.

A machine's public address: `create … --public=true|false` (or `"public"` in
the file; left out, the workspace's default) and `set ID --public=true|false`
(left out: kept). Each must agree with the file. Turning it on with an empty
`allowCIDRs` stores `0.0.0.0/0`; turning it off keeps the list. `ls`,
`connect` and `status ID` print a machine's `public` and, where the cluster
gives each machine its own, its `publicAddress`. Refusals come in the API's
words: `public_switch_off`, `public_address_none_left`, `public_address_cap`,
`public_ports_taken`. Needs LiveLLM API 0.97 or newer.

A machine made before LiveLLM API 0.97 has no stored `public` and reads
`public: true`. On it, `set ID --public=true` changes nothing (the API keeps
the value unset), so a desktop machine's Remote Desktop (3389) stays
unpublished. To publish it, turn it off, then on: `set ID --public=false`,
then `set ID --public=true`. The off needs the workspace's `publicSwitch`
(`whoami`), else `public_switch_off`; where the address is shared, the
machine's ports get new numbers.

Ports published together go in a machine's `"portGroups"`: each group keeps
its ports' numbers inside the machine and is published at those numbers plus
one offset LiveLLM picks, so the gaps between them stay. A mirrored group is
published at the same numbers inside and out (a passive FTP range, or a
game-streaming server such as Sunshine, which tells its client its own port
numbers). Its allocation is Dynamic (`count`, no `ports`: LiveLLM picks that
many free numbers in a row) or Static (`ports`, no `count`: the exact numbers,
each free and inside the range `livellm node-ports` prints, else
`group_ports_outside_range` or `group_ports_taken`); a mirrored group's
protocols are its own `tcp` and `udp`. Once saved it is read back with both
`count` and `ports` and keeps its numbers when sent back as read or with
`count` alone; `ports` with no `count` names new ones. A group is open to any
address unless its `allowCIDRs` names some. `livellm connect box` lists where
each port is published (`portGroups[].ports[].address`). A set that leaves
`portGroups` out keeps them; `[]` removes them all.

```sh
livellm devices                                            # what a machine can be given
livellm create vm-windows -f usb-box.json --devices station-usb --timezone Europe/Berlin
livellm create vm-ubuntu -f db-box.json --private-address 172.16.0.20   # its private address
livellm create vm-ubuntu -f solo.json --no-private-network                # none
livellm create vm-ubuntu -f lab.json --public=false     # no public address
livellm set lab --public=true                              # public again
livellm set desk --public=false && livellm set desk --public=true   # a desktop made before 0.97: its Remote Desktop too
livellm set usb-box --devices ''                           # then: livellm restart usb-box
echo '{"vm": {"portGroups": [{"name": "stream",
  "ports": [{"port": 47984}, {"port": 47989}, {"port": 48010},
            {"port": 47998, "udp": true}, {"port": 47999, "udp": true},
            {"port": 48000, "udp": true}, {"port": 48002, "udp": true}]}]}}' > groups.json
livellm set gpu-box -f groups.json
livellm node-ports                                         # the range, and the numbers in use
echo '{"vm": {"portGroups": [{"name": "sunshine", "mirrored": true, "tcp": true, "udp": true,
  "ports": [{"port": 31984}, {"port": 31985}, {"port": 31986}]}]}}' > static.json
livellm set gpu-box -f static.json                         # Static: these exact numbers
livellm connect gpu-box                                    # where each port is published
```

For scripts that run with nobody there, with `LIVELLM_API_KEY` set:

```sh
livellm build web --wait                        # exits 0 once the new build is live, non-zero if it failed
livellm template save small-box --from box      # a resource's settings, never its logins
livellm create --template small-box --id box2 --secret credentials.username=me --secret-env credentials.password=BOX_PASSWORD
livellm activity --object web --limit 20        # what happened to web, newest first
livellm monitoring                              # up or down, uptime, use, open alerts
livellm alerts web                              # which alerts web gets, and at what level
livellm alerts set web --memory 97 --down off   # its own memory level; no down alerts
livellm driver box                              # box's NVIDIA driver: working, installing, restart needed…
livellm driver install box                      # a machine made before the driver program gets it
livellm screen-server win-gpu                   # a Windows machine's screen server: working, installing…
livellm screen-server install win-gpu           # a machine made before it gets it
livellm rdp win-lab -o win-lab.rdp              # a Windows machine's Remote Desktop file
livellm screenshot win-lab -o now.jpg           # a picture of its screen
livellm keys set -f ~/.ssh/id_ed25519.pub       # the workspace's SSH keys, replaced
livellm api-keys create ci                      # a new key; its secret is shown once
livellm plan                                    # the plan and what the workspace uses of it
livellm plan payg on --limit 20                 # pay as you go on, its limit lowered to $20 a month
```

A personal workspace is on Free, Starter, Pro or Max; an organization's is on
Team, Startup or Business, which its owners choose in the console, or on
Enterprise, by agreement with LiveLLM. `livellm plan catalog` lists them with
what each includes.

Pay as you go lets the workspace go past its plan, and what is above the plan
is billed; with it off, whatever doesn't fit is refused. Free includes no
resources, so on Free everything is pay as you go. A dedicated core counts as
2 cores toward the plan and on pay as you go; a shared core as 1
(`livellm plan catalog` has the prices). `--limit DOLLARS`
lowers the most pay as you go may cost a month; it can't raise it (a LiveLLM
that takes no payments has no limit). `plan metered on|off` is the same
command under its old name.

Only an API key changes the plan from the command line (`plan set`, `plan
payg on|off`), and only when a person gave it the billing permission on the
console's Keys page: a sign-in (`livellm login`) is an agent, and agents never
change the plan or billing. A key may only lower the limit; a person raises
it on the console's Billing page. Adding a card and paying an invoice are a
person's there too; when a create is refused for one of them, or because pay
as you go is off, past its limit or not yet open to the account, the error
says what to do next (exit 2). On an organization's workspace its owners
manage the plan in the console: `plan set` and `plan payg` answer 409 there.

## GPUs by the hour

```sh
livellm gpu models                                   # what you can rent: price an hour, free now
livellm gpu models --use machine --from 2026-11-14T08:00:00Z --to 2026-11-14T20:00:00Z
                                                     # free cards in each hour
livellm gpu fit --model rtx5090 --use machine        # would it fit, and where (rents nothing)
livellm gpu rent --model rtx5090 --use machine --hours 4
livellm set box --gpu g-3f9a12bc                     # the machine takes it
livellm gpu book --model rtx5090 --use apps --starts-at 2026-11-14T10:00:00Z --hours 3 --target web,api
livellm gpu rent --hours 2 \
  --cluster 'use=machine,cards=rtx5090:2,location=region:eu' \
  --cluster 'use=apps,cards=l4:1+a100:1'             # several GPUs: one server per cluster
livellm gpu ls                                       # the workspace's rentals
livellm gpu extend g-3f9a12bc --ends-at 2026-11-14T18:00:00Z
livellm gpu use g-3f9a12bc apps                      # waits until the GPU is ready for apps
livellm set box --no-gpu && livellm gpu release g-3f9a12bc
```

A rental is for a machine (`--use machine`: one machine gets the whole card)
or for apps (`--use apps`: apps and Desktop Apps share it). A machine, an app
or a Desktop App takes a rental by its id: `create … --gpu ID` or `set ID
--gpu ID`; `set ID --no-gpu` takes it off, and a set that leaves both out
keeps it.

Times are whole UTC hours, written `2026-11-14T10:00:00Z` (`2026-11-14
10:00` is read as UTC too). `--hours N` ends on the first whole UTC hour at
least N hours away (from now for `rent`, from `--starts-at` for `book`), so a
rental now may run up to an hour longer than asked; the summary says when it
ends. A rental now with no end runs until you release it. `gpu rent` and `gpu
book` print the rental (`rental`, or `clusters`) and a `summary`.

Several GPUs at once are clusters, one `--cluster` each, as comma-separated
`key=value` pairs:

| key | value |
|---|---|
| `use` | `machine` or `apps` (required) |
| `cards` | `MODEL:N`, several joined by `+` (`rtx5090:2+a100:1`); `cards=` may repeat; `MODEL` alone is 1 |
| `location` | `auto` (the default), `region:NAME` or `host:NAME` (`livellm hosts`) |
| `target` | a booking's machine, or its apps joined by `+` |

With `--cluster`, `--model`, `--use`, `--location` and `--target` are refused:
they go into each cluster. A cluster's GPUs are all on one server, rented,
extended, released and changed in use together. Where clusters aren't offered
a cluster of more than one GPU is refused (422 `gpu_clusters_off`, in the
API's words).

Renting spends money. A rental now is charged by the minute until it ends; a
booking for every booked hour, used or not. GPUs are pay as you go. Releasing
a booking more than 24 hours before its start is free; later it is charged in
full, and `gpu release` (and `gpu remove-card` for a booked GPU of a cluster)
stops with the API's words and "add --confirm-charge to accept the charge"
(exit 1). With `--confirm-charge` it sends the request again naming the
rental (or the GPU) as the API asks; it never sends that by itself, and a
free release never carries it.

`gpu use ID machine|apps` changes a running rental's use (at most once an
hour, with nothing using it) and waits while the GPU gets ready
(`--timeout`, 15 minutes by default; `--no-wait` returns at once). `gpu
remove-card ID CARD` takes one GPU (`cards[].id` in `gpu ls`) off a cluster
while nothing runs on it.

Renting, extending, changing use and releasing need a person, or an API key a
person gave the billing permission; a sign-in with `livellm login` is an
agent, which reads (`models`, `ls`, `fit`) but is refused the rest in the
API's words (exit 2). Where renting is off, every `gpu` command says "GPU
renting isn't offered on this server" (exit 1).

## Inside the workspace

Resources in a workspace can't reach each other unless the user allows it. A
Composable App counts as one resource, and a database is reached only by what
links it. Every other resource says who may connect to it: nothing (where
every resource starts, those made before included), the resources it names, or
the whole workspace (`"*"`, also resources made later).

```sh
livellm reach scraper-browsers                  # its setting, what reaches it anyway, its inside addresses
livellm reach scraper-browsers --from scraper   # let scraper (its whole Composable App) reach it
livellm reach shared-api --from '*'             # the whole workspace
livellm reach scraper-browsers --none           # nothing else in the workspace
livellm reach nextcloud-db                      # a database: what links it, and its inside addresses
livellm link nextcloud nextcloud-db             # let nextcloud reach it (reach only)
livellm create pod -f api.json --reachable-from web,worker
livellm create apps -f shop.json --reachable-from edge   # one setting for the whole app
```

Whatever the setting, a resource is reached by its own parts, the other
services of its Composable App, the apps that wait for it (`dependsOn`, each
with its whole Composable App), and, a browser, the Browser API that drives it:
`reach X --none` doesn't stop an app that waits for X. A database has no setting (`--reachable-from` and `reach DB --from` are
refused): the apps that link it (`databases`) or wait for it (`dependsOn`),
and the machines and Desktop Apps that link it, reach it, and nothing else in
the workspace. `reach` lists them under `alsoFrom` (`same app`, `links it`,
`waits for it`, `drives it`, with `through`: what may reach the browser
through that Browser API, whose inside address takes no key). An app that
links it or waits for it brings its whole Composable App: the services that
don't link it themselves name the one that does in `via`. A machine answers
inside on `<res>` (SSH and its TCP and UDP ports), `<res>-http`,
`<res>-internal` and `<res>-rdp` by port, and on `<res>-host` (no port): the
machine itself on every port, TCP and UDP, for what may reach it, and, with
one, on its private address (`"private": true`), on every port too. Public addresses
keep their own settings. `livellm connect ID` prints the API's own `inside`
block. A resource whose setting the platform hasn't written yet shows
`reachableFrom: null` ("not set yet", and `through: null` on such a Browser
API): until the platform closes the workspace the whole workspace may still
reach it, but that is no setting that lets the whole workspace in. While any
resource has no setting, `reach` on a database says the whole workspace may
still reach it too. With `create apps --join APP` the new services take the app's setting;
`--reachable-from ''` means nothing.

Before you let a resource reach another (`--from`, `--reachable-from`, a
database link, `dependsOn`, a service added to a Composable App, or a browser
put in a Browser API), ask the user and wait for their agreement, unless you
created both or the one reached already lets the whole workspace in. Letting
the whole workspace in always needs their agreement. An API key or an agent also needs the Network
permission for this, which only a person turns on (on the console's Keys page
for a key, the Agents page for an agent); without it the answer is a 403 with
`code: network_permission`, and `livellm` says what to do next. Network isn't
needed for one resource the key or agent made to reach another it made, but
letting the whole workspace in always takes it. Narrowing or closing needs
nothing.

`monitoring` prints every resource (up or down, since when, uptime over 24
hours and 7 days, processor, memory and disk use) and the alerts: open ones
(no `resolvedAt`) first, then the last 7 days' resolved ones. `emailAlerts`
says whether the workspace's owners are emailed when an alert opens and when it
is over; switch it on the console's Monitoring page. The fields are described at
[docs.live-llm.com/docs/monitoring](https://docs.live-llm.com/docs/monitoring).

`alerts ID` prints which alerts a resource gets, as the API answers it plus a
`summary` line a kind (`"CPU: usual (90%)"`, `"Memory: at 97%"`, `"Down:
off"`). Every resource has `down`, `cpu` and `memory`; `disk` when it keeps
disks, `gpu` when it uses a GPU. Each is `usual` (the platform's level; on,
for down and gpu), a level of its own (cpu, memory and disk: a whole percent
from 50 to 99), or `off`. `alerts set ID` changes only the kinds you name:

```sh
livellm alerts set web --cpu 95 --memory usual   # CPU at 95%, memory back to the platform's
livellm alerts set db --disk off                 # no disk alerts for db
livellm alerts set box --down on --gpu off       # on is the same as usual
```

`driver ID` prints a machine's NVIDIA driver as the API answers it (`state`,
`detail`, the end of its `log`) plus a `summary` in words and, where
something is to be done, `next`. Every machine made on LiveLLM API 0.101.9 or
newer installs the driver by itself when it has an NVIDIA card (Ubuntu,
Debian, Fedora and Windows); `driver install ID` puts that program on a
machine made before it, or tries a failed install again. It answers at once
(`installing`) and the install runs in the machine (up to 20 minutes); an
Ubuntu machine may then ask for one restart (`restart-needed`). The platform
never restarts the machine for it. The machine must be running.

`screen-server ID` prints a Windows machine's screen server as the API
answers it (`state`: working, installing, failed, none or unsupported;
`detail`; the end of its `log`) plus a `summary` and, where something is to
be done, `next`. The console shows a GPU machine's desktop through it. Every
Windows machine made on LiveLLM API 0.103.7 or newer has it; `screen-server
install ID` puts it on a machine made before it, or tries a failed install
again (the API answers within about 45 s; the install then runs for a few
minutes). Nothing restarts. The machine must be running.

CPU and memory alerts open after 5 minutes at or over the level, a disk alert
at once; turning a kind off closes its open alert within a minute, with no
email. A value the API refuses names the part and its flag
(`settings.cpu.level (--cpu): …`, exit 1). The workspace's owners and their
keys change these; a sign-in with `livellm login` is an agent, which reads them
but is refused a change (exit 2, in the API's words), and so is a member's
key. A LiveLLM older than API 0.101.5 says "Alert settings aren't available on
this server."

`login` asks for full access by default: everything the person who presses
Allow may do in the workspace. `--access use` or `--access create` narrows it,
and the console shows what is being asked for before you press Allow.

Without `--wait`, `login` prints the link as JSON and returns at once, which
suits an agent that can't sit and wait: give the person the link, and once they
have pressed Allow, run `login` again to finish the same sign-in (it waits up to
a minute, then says it is still waiting). A link that ran out or was denied is
replaced by a new one. The started sign-in is kept next to the credentials, in
`credentials.pending.json`, until then.

`livellm` exits 0 when it worked; 2 when someone has to act first (a
sign-in, a permission, a payment); 4 when the request conflicts with what is
there (a name taken, a device another machine has, and every cores refusal
the API answers with 409: too few cores of one speed, `core_speed_short` and
`core_speeds_mixed`, or too few whole cores free to dedicate, `cores_short`;
a private address another machine has or one still being freed, and no
private address left, `private_address_taken`, `private_address_releasing`
and `private_range_full`);
and 1 for anything else, a value the API refuses (422) included. The error says what to do next when there is
something to do.

It is one binary with no dependencies beyond Go's standard library, and it
talks to the same public API as everything else. `LIVELLM_API_KEY` works
instead of signing in, for anything unattended; `LIVELLM_API_URL` points it at
a self-hosted LiveLLM.

Binaries for Linux, macOS and Windows are on the
[releases page](https://github.com/qalby-tech/livellm_cloud_cli/releases).

An AI assistant drives the same API through the
[LiveLLM skill](https://github.com/qalby-tech/livellm_cloud_skills) — this is
the same platform for a person at a keyboard.
