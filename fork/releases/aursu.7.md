The version flags take no command; mc -vv, -vvv and --copyright work with a read-only home

### Fixes

- **A version flag with a command or argument is refused** (#31, #32). In aursu.6:
  - `mc -vv alias list` (also with `-vvv` or `--copyright`) ran the command and ignored the flag;
  - `mc -v alias list` printed the version and exited 0 without running the command.

  Now each of `-v`, `--version`, `-vv`, `-vvv` and `--copyright` with a command or argument exits 1 with "`alias`: -v, -vv, -vvv and --copyright take no command or argument". Without a command the output is unchanged.
- **`mc -vv`, `mc -vvv` and `mc --copyright` no longer set up mc's configuration** (#32). In aursu.6 they created `~/.mc`. When the home directory was read-only they failed with "Unable to save new mc config … permission denied"; `mc -v` was not affected. Now no version flag reads or writes the configuration.

### Build

- The release workflows also require the version output to be a single line.
