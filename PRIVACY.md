# Privacy Policy

lazyp4 is a local terminal UI for Perforce. It has no telemetry, analytics, crash reporting, or servers of its own, and its author receives no data from it.

## What it accesses

- Your Perforce identity, client workspace, and depot data, through the `p4` CLI.
- Credentials you enter, which are passed to the Perforce server you configured.

## Where data goes

Commands and credentials are sent only to the Perforce server configured in your `p4` environment. That server is operated by you or your organization, and its own policies apply.

## What it stores

- Settings in your user config directory.
- If you choose to save it, your Perforce password in the operating system keyring (Windows Credential Manager, macOS Keychain, or Secret Service on Linux).

Delete the config directory and the keyring entry to remove everything lazyp4 stored. Uninstalling the program does not remove them.

## Contact

Open an issue at https://github.com/Solessfir/lazyp4/issues.
