# plugin-process

The `process` check verb: whether a process with the given name runs where the check runs.

## What it provides

- `verb:process` — takes `name`, the name of the process, and `present`, which is `true` unless the check
  writes `false`. The check passes when a process with that name runs, or, with `present: false`, when none
  does. A process that has ended and only waits for its parent does not run.

The name is the one Linux shows in `ps -e` and `top`, compared as a whole: `nginx` does not match
`nginx-exporter`. Linux keeps only the first 15 bytes of a name, so two longer names that start alike
cannot be told apart.

The verb needs a shell and `cat` where the check runs, and no `ps` or `pgrep`. When it cannot read the
list of processes, the check ends with an error; it never counts as "does not run".

## Use it

The verb is built into charly, so a check in a candy or a deployment names only the process:

```yaml
- check: the web server runs
  process: {name: nginx}

- check: the installer has ended
  process: {name: setup, present: false}
  retry: {until: 60s}
```

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-process/plugin-process/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
