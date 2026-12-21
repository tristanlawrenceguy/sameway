# Sameway for Android

An Android app that runs Sameway on the phone or tablet itself. Nothing of
Sameway is written again for Android: the app starts the same program every
other computer runs, answering at `127.0.0.1` only, and its window is a
browser on Sameway's own pages. The phone does no model work; with a key
from Anthropic or OpenRouter the assistant's thinking happens at the
service, and a mid-range phone is plenty.

## Install it

Each change to `main` builds the app in GitHub (the **android** workflow).
Open the newest run under **Actions**, download **sameway-android**, and
open `Sameway-Android.apk` on the phone. Android asks once to allow
installing from that source. This build is signed with a key made for
that run, so a later one installs beside it only after removing the
first; a release needs a key of its own (see below).

## Build it yourself

You need Go (the version in `go.mod`), a JDK 17 or newer, and the Android
SDK (Android Studio installs it; set `ANDROID_HOME`).

```bash
make android        # the same as: cd android && ./gradlew assembleDebug
```

The app is at `android/app/build/outputs/apk/debug/app-debug.apk`.
Gradle builds Sameway itself first, for phones and tablets (arm64), with
`CGO_ENABLED=0` and the `notailscale` tag, so no Android NDK is needed.
That covers every phone sold in years and the emulator on an Apple
silicon Mac; the emulator on a PC (x86_64) would need the NDK, and is
not built.

## How it works

| Part | What it does |
|---|---|
| `Engine.java` | Starts Sameway (`libsameway.so`, a program packed where Android lets an app run one), making the workspace the first time in the app's own files, and gives it what it reads from where it runs: its folders, the time zone, this network's DNS servers and the certificates Android trusts |
| `EngineService.java` | Keeps it running while the window is away, so reminders ring and email and calendars stay in step, with the notice Android requires: tap it to open Sameway, or press **Stop Sameway** |
| `MainActivity.java` | The window: says "Starting Sameway…" in words a screen reader says too, then shows the pages. Text follows the size chosen for the phone, light or dark follows the phone, a link elsewhere opens in the browser, and choosing a file opens the phone's own chooser |
| `cmd/sameway/android.go`, `internal/resolve` | Go does not find Android's DNS servers on its own; the app passes them in and names are looked up there |

## What is different on a phone

The program knows it was built for a phone (`app.Options.Phone`, set by
the command line from what it was built for), and says and offers what
is true there:

- **A model by key only.** The card that connects the assistant offers a
  key from Anthropic or OpenRouter, and says why a Claude or ChatGPT
  subscription is not one. Claude Code and Ollama are programs beside
  Sameway on a computer; a phone has neither. A new workspace starts
  with no model, not the starter's guess at Ollama.
- **Help says this phone**, and leaves out the bookmarks bar, the AI
  apps on a computer, fetching speech-to-text and installing Sameway as
  an app. Reminders show while Sameway is open, and can go through ntfy
  as notifications.
- **The assistant is told where it is.** Asked to put the workspace "on
  my phone", it says it is there already, and does not try Tailscale,
  which this build leaves out.
- **It does not look for a release of itself.** A new version is a new
  version of the app.

Only what the program itself says on Help and on the model card is
reworded. Other pages written for a computer (Workspaces, with its
folders and cloud folder; printers and devices at home) still say this
computer, and work as far as a phone lets them.

The workspace lives in the app's own storage, so removing the app removes
it. To keep a copy, use **Workspaces** in Sameway as on any computer.

## Not done yet

- **Not run on a phone or an emulator.** The app builds (a 16 MB
  download, 46 MB installed) and holds Sameway for arm64, but nobody
  has opened it on a device yet.
- **No release key.** A release for people needs one signing key kept as
  a repository secret, so each version installs over the last.
- **The microphone and camera are not passed to the pages**, so recording
  in the app waits; adding a recording as a file works.
- **Speech-to-text on the device and Ollama** are not offered: both are
  local compute, which this app leaves to a computer.
- **A file to download opens in the phone's browser**, which keeps it
  where the person keeps files.
