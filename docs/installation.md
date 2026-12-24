# Install t3pulse

Install t3pulse on the Mac or Linux computer running [T3 Code](https://t3.codes/). Use the same account that runs T3 Code.

## Homebrew

```sh
brew install nouvenir/tap/t3pulse
t3pulse --help
```

Check that `init`, `serve` and `test` appear. Continue with [your first alert](quick-start.md#set-up-the-host) or [set up with an AI agent](agent-setup.md).

Without Homebrew, [download a release archive](#from-a-release-archive) or [build from source](#from-source).

## Check T3 Code

Start T3 Code and check the CLI from the same terminal.

```sh
t3 --version
```

If `t3` is missing, install the CLI from T3 Code or set `T3PULSE_T3_CLI` to its absolute path. For a custom T3 data directory, set `T3PULSE_T3_BASE_DIR` to the directory containing `userdata`. Setup otherwise uses `T3CODE_HOME` or `~/.t3`.

Continue to [your first alert](quick-start.md#set-up-the-host) for a public topic or [choose a server](deployment.md) for a protected setup.

## From a release archive

Download the archive for your computer and `checksums.txt` from the same [GitHub release](https://github.com/nouvenir/t3pulse/releases/latest).

Run `uname -sm`. Choose `darwin` for macOS or `linux` for Linux. Match `x86_64` to `amd64` and `arm64` or `aarch64` to `arm64`.

In the download directory, replace the example filename with the archive you downloaded. On Linux you can use `sha256sum -c` in place of `shasum -a 256 -c`.

```sh
archive=t3pulse_darwin_arm64.tar.gz
awk -v file="$archive" '$2 == file' checksums.txt | shasum -a 256 -c
```

Continue only if your exact filename reports `OK`. Extract into an empty directory.

```sh
build=$(mktemp -d)
tar -xzf "$archive" -C "$build"
```

[Put the executable on PATH](#put-the-executable-on-path) in the same shell.

## From source

You need Go 1.25 or newer. In an existing checkout, start at the repository root and skip the first two commands.

```sh
git clone https://github.com/nouvenir/t3pulse.git
cd t3pulse
build=$(mktemp -d)
go build -trimpath -o "$build/t3pulse" ./cmd/t3pulse
```

[Put the executable on PATH](#put-the-executable-on-path) in the same shell.

## Put the executable on PATH

Run `"$build/t3pulse" --help`. Check that `init`, `serve` and `test` appear. Use a stable path. The copy skips an existing file. If the destination already exists, stop and check its version before continuing.

```sh
mkdir -p "$HOME/.local/bin"
cp -n "$build/t3pulse" "$HOME/.local/bin/t3pulse"
export PATH="$HOME/.local/bin:$PATH"
t3pulse --help
```

Keep the PATH setting in your shell profile and [check T3 Code](#check-t3-code).

## Unattended setup

Check the [effective paths](configuration.md#files-and-overrides) first. If setup left partial files, follow [setup troubleshooting](diagnostics.md#troubleshooting). For a fresh install, the command below **grants read-only T3 access without another prompt**. It uses one public ntfy.sh topic with minimal alerts and leaves background operation off. Anyone who learns the topic can read or send alerts. Choose a [protected setup](deployment.md) if needed.

```sh
t3pulse init --ntfy-url https://ntfy.sh --non-interactive
```

After a successful setup, `t3pulse doctor --json` checks both servers without publishing. Run `t3pulse projects` in a private terminal to find your subscription. Keep topics and credentials out of chat and logs. [Check the locked phone](diagnostics.md#check-phone-delivery) before relying on alerts.
