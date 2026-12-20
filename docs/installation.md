# Install t3pulse

Run t3pulse on the Mac or Linux host that runs T3 Code. Start T3 Code first. This version targets T3 Code 0.1.16 and its [MCP events](https://t3.codes/docs/outside-agents).

Check what the current account can run.

```sh
command -v t3
t3 --version
command -v t3pulse
```

If `t3` is missing, install the CLI from T3 Code or set `T3PULSE_T3_CLI` to its absolute path. For a custom T3 data directory, set `T3PULSE_T3_BASE_DIR` to the directory containing `userdata`. Setup otherwise uses `T3CODE_HOME` or `~/.t3`.

If t3pulse is already installed, inspect `t3pulse --help` and [check the upgrade steps](upgrade.md) before replacing it. A missing executable does not mean the old configuration is gone.

## Choose a build

The repository builds local snapshots. A public Homebrew tap and release downloads are planned. Until then, use a source checkout or a trusted snapshot. Run the following commands from the same shell.

### From source

From the checkout root with Go 1.25 or newer, build into a new directory. See [development checks](acceptance.md#development-checks) to test the source and build all four archives.

```sh
build=$(mktemp -d)
go build -trimpath -o "$build/t3pulse" ./cmd/t3pulse
```

### From a snapshot

Run `uname -sm`. Choose `darwin` for macOS or `linux` for Linux. Match `x86_64` to `amd64` and `arm64` or `aarch64` to `arm64`.

Put the archive and its trusted `checksums.txt` in one directory. From that directory, replace the example archive name with your own. On Linux you can use `sha256sum -c` in place of `shasum -a 256 -c`.

```sh
archive=t3pulse_darwin_arm64.tar.gz
awk -v file="$archive" '$2 == file' checksums.txt | shasum -a 256 -c
```

Continue only if your exact filename reports `OK`. Extract into an empty directory.

```sh
build=$(mktemp -d)
tar -xzf "$archive" -C "$build"
```

## Put the executable on PATH

Run `"$build/t3pulse" --help`. Expect `init`, `migrate` and `service`. For a new installation, use a stable path. The copy skips an existing file. If the destination already exists, stop and check its version before continuing.

```sh
mkdir -p "$HOME/.local/bin"
cp -n "$build/t3pulse" "$HOME/.local/bin/t3pulse"
export PATH="$HOME/.local/bin:$PATH"
t3pulse --help
```

Keep the PATH setting in your shell profile if needed. Follow [the first alert steps](../README.md#run-it-on-the-t3-host) or [pick another server](deployment.md). **Start with `t3pulse init`.** The example YAML is a reference for edits. Copying it and running `login` fails because the saved subscription state is missing.

## Unattended setup

Check the [effective paths](configuration.md#files-and-overrides) first. If any installation files exist, use [upgrade and recovery](upgrade.md). For a fresh install, the command below **grants read-only T3 access without another prompt**. It uses one public ntfy.sh topic with minimal alerts and leaves background operation off. Anyone who learns the topic can read or send alerts. Choose a [protected setup](deployment.md) if needed.

```sh
t3pulse init --ntfy-url https://ntfy.sh --non-interactive
```

After a successful setup, `t3pulse doctor --json` checks both servers without publishing. Run `t3pulse projects` in a private terminal to find your subscription. Keep topics and credentials out of chat and logs. [Check the locked phone](deployment.md#check-phone-delivery) before relying on alerts.
