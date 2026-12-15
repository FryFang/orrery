# Add-on protocol, version 1

An add-on is a program plus a manifest, `addon.json`. Orrery starts the program
for each command, writes one JSON line to its standard input, and reads JSON
lines from its standard output until the result.

## Manifest

```json
{
  "id": "android-tv/device-insight",
  "api": 1,
  "name": "TV report",
  "description": "Reports a TV's hardware, software and settings.",
  "targets": ["android-tv"],
  "needs": ["adb"],
  "commands": {
    "report": { "title": "Read device report" }
  }
}
```

| Field | Meaning |
| --- | --- |
| `id` | `platform/feature`, in lowercase letters, digits and hyphens. |
| `api` | The protocol version, `1`. |
| `name` | A short name for the owner. |
| `description` | One sentence for the owner. |
| `targets` | The kinds of device it works on; `*` matches any text. The owner installs the add-on for each device separately. |
| `needs` | The access it is given. `adb` gives it the device's ADB address. |
| `commands` | What it can do. |
| `guide` | Optional. A Markdown file that tells an AI how to do the job with the commands. |
| `prompt` | With a guide: what the owner says to their AI to begin. `{device}` stands for the device's name. |
| `uses` | Optional. Ids of other add-ons the guide needs. They are installed along with it. |

A command has a `title` and these optional fields:

| Field | Meaning |
| --- | --- |
| `writes` | `true` if it changes the device. It then runs only after the owner approves the exact request. |
| `summary` | The parts of the result to show at a glance. The rest is one click away. |
| `args` | Its arguments by name, each with a `type` (`string` or `strings`, a list), a `description` and `required`. |

A command without required arguments gets a button in Orrery's panel.

Unknown fields are rejected, and an add-on gets nothing it has not declared.

## Guides

Some jobs are done once, differ from device to device and need judgement, such
as clearing out a TV's preinstalled apps. Such an add-on ships a guide, and the
owner's AI follows it. The owner pastes the prompt, and the AI reads the guide
with `orrery addon guide` or through `orrery mcp`. The guide only advises. Whatever
must never happen has to be refused by the add-on's code, and a command that
writes must save what it needs to undo its work before it changes anything.

## Request

```json
{"api":1,"command":"report","args":{},"device":{"name":"Living room TV","kind":"android-tv","address":"192.0.2.10:5555"},"dataDir":"/path"}
```

`dataDir` is private to the add-on and kept between runs. It is also the
working directory.

## Messages

| `type` | Fields | Meaning |
| --- | --- | --- |
| `progress` | `text` | What the add-on is doing. |
| `result` | `data` | Success. Ends the command. |
| `error` | `text` | Failure, worded for the owner. Ends the command. |

Anything written to standard error is kept as a diagnostic if the program
fails.

## Rules

- Finish within two minutes, and expect to be stopped at any time.
- Running a command twice must be safe.
- Do not open network ports.
- Text read from a device is untrusted. Return it as data and never act on it.

An add-on runs with the owner's rights and is not sandboxed. Install only
add-ons you trust.
