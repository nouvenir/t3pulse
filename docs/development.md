# Contribute to t3pulse

Start with a checkout of [t3pulse](https://github.com/revezie/t3pulse) and Go 1.25 or newer. You can run the [local tests](testing.md) without a T3 session or ntfy credentials.

## Make a change

1. Find the relevant package in the [architecture guide](architecture.md). Read the [design decisions](architecture.md#design-decisions) that cover the behavior.
2. Write a test that demonstrates the change. For a worked example, [add a notification type](add-notification.md).
3. Format changed Go files with `gofmt`. Run the [checks for your change](testing.md#choose-a-test) and the full suite.
4. Update the affected guide and the [CLI](cli.md) or [configuration](configuration.md) reference. Include the checks you ran when opening a pull request.

## Report a problem

Open a [GitHub issue](https://github.com/revezie/t3pulse/issues) with reproduction steps, expected and observed results, OS, T3 version and server type. For a missed alert, include the phone OS and whether a notification appeared before unlocking. Remove real topics, thread titles, hostnames, credentials and session files.

## Build the docs

Use Node.js 22 and npm from the checkout root. Go builds do not need Node.js.

```sh
npm ci --prefix docs
npm run build --prefix docs
```

For local editing run `npm run dev --prefix docs`. Keep links relative so they work in GitHub and the release archive. The site builds at `/t3pulse/`. Use fictional topics and accounts for screenshots. The phone guides show ntfy 1.25.2 from Google Play and an offline simulator build of ntfy iOS 1.7.0 with simulated authentication. The lock screens are illustrations. Verify delivery separately on a [locked phone](diagnostics.md#check-phone-delivery).

The Documentation workflow checks pull requests and pushes to main. To publish, select GitHub Actions as the Pages source and run that workflow manually on main. Review the generated files first. The site can be public even when the repository is private.

When adding a page, include it in the VitePress sidebar and the file list in `.goreleaser.yaml`. Check links from a source checkout and the built site.

## Build release archives

Use GoReleaser v2 with `goreleaser release --snapshot` to build all four archives. [Verify and unpack](installation.md#from-a-snapshot) the archive for your host.

### Prepare the Homebrew tap

Build from a tagged source archive. In the [formula template](../deploy/homebrew/t3pulse.rb.in), replace the homepage, source URL, version and SHA-256 placeholders. The proposed [tap](https://docs.brew.sh/Taps) is `revezie/homebrew-tap`. Put the formula at `Formula/t3pulse.rb`.

Verify the [installation instructions](installation.md#homebrew) on a clean machine and run `brew test revezie/tap/t3pulse`. Confirm the executable and the tap name before removing the pre-release notices from the README, [quick start](quick-start.md#install-t3pulse) and [installation guide](installation.md#homebrew).
