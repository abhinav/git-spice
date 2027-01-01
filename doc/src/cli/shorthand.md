---
icon: material/scissors-cutting
title: Shorthands
description: >-
  Most commands come with intuitive shorthand variants
  that are easy to remember and type.
---

# CLI shorthands

Most git-spice commands have a built-in shorthand.
For example, you can type `gs bc` for $$gs branch create$$
or `gs bco` for $$gs branch checkout$$.

Run a command with `--help` to see its aliases and shorthand
on separate usage lines (<!-- gs:version unreleased -->).

```freeze language="terminal"
{green}${reset} gs branch create --help
Usage: gs branch create [<name>] [flags]
       gs branch c [<name>] [flags]
       gs bc [<name>] [flags]

{gray}# ...{reset}
```

In the command list from `gs --help`, aliases appear in parentheses.
When every word of a multi-word command has an alias,
the first alias of each word forms the built-in shorthand.
For example, `branch (b) delete (d,rm)` gives you `gs bd`.
You can also use `rm` as a separate word in `gs branch rm` or `gs b rm`.

```freeze language="terminal"
{green}${reset} gs branch delete --help
Usage: gs branch delete [<branches> ...] [flags]
       gs branch d [<branches> ...] [flags]
       gs branch rm [<branches> ...] [flags]
       gs bd [<branches> ...] [flags]

{gray}# ...{reset}
```

!!! question "When to use built-in shorthands?"

    We encourage adopting the built-in shorthands
    after you are comfortable with the corresponding full command names.
    The shorthands are designed to be easy to remember and type,
    but they may not be obvious if you don't know the full command name.

    The shorthands act as a mnemonic aid:
    invoke the full command name in your head while typing the shorthand.

## Built-in shorthands

Below is a complete list of shorthands built into git-spice.

--8<-- "cli-shorthands.md"

## Custom shorthands

<!-- gs:version v0.4.0 -->

git-spice's [configuration system](config.md) supports defining
custom shorthands for git-spice commands
by setting configuration keys under the `spice.shorthand` namespace.

    spice.shorthand.<short> = <command> <arg> ...

Shorthands begin with the name of a git-spice command,
followed by zero or more arguments to the command.

For example:

```freeze language="terminal"
{gray}# Define a shorthand for the current user{reset}
{green}${reset} git config --global spice.shorthand.ch "branch checkout"

{gray}# Define a shorthand in just the current repository{reset}
{green}${reset} git config --local spice.shorthand.can "commit amend --no-edit"
```

### Overriding built-in shorthands

User-defined shorthands take precedence over built-in shorthands.
You may use this to override a built-in shorthand with a custom one.
For example:

```freeze language="terminal"
{gray}# Replace the "branch restack" shorthand{reset}
{green}${reset} git config --global spice.shorthand.br "branch rename"
```

If the result of a user-defined shorthand refers to a built-in shorthand,
both will be expanded.

```freeze language="terminal"
{green}${reset} git config --global spice.shorthand.bb bco
{gray}# bb will expand to bco, which will expand to "branch checkout"{reset}
```

### Shell command aliases

<!-- gs:version v0.16.0 -->

In addition to git-spice command shorthands,
you can define aliases that execute arbitrary shell commands
by prefixing the command with `!`.

    spice.shorthand.<short> = !<shell-command>

Shell command aliases run the specified command in a shell
and pass any additional arguments to the command as `$1`, `$2`, etc.
If you want to pass all arguments through to the command,
add `"$@"` to the end of the command alias.

You can use shell command aliases to create custom helpers
on top of git-spice commands, and invoke them through the `gs` alias.

For example:

```freeze language="terminal"
{gray}# Shell alias that accepts arguments.{reset}
{green}${reset} git config spice.shorthand.ls-commits \
    {mag}'!git log --oneline -n "${1:-1}"'{reset}
{green}${reset} gs ls-commits 3
abc1234 Latest commit
def5678 Second commit
ghi9012 First commit

{gray}# Shell alias that consumes all arguments.{reset}
{green}${reset} git config spice.shorthand.from-up \
    {mag}'!git checkout -p $(gs up -n) -- "$@"'{reset}
{green}${reset} gs from-up -- file1.txt path/to/file2.txt
```

!!! tip "Argument handling"

    Shell command aliases receive arguments as positional parameters (`$1`, `$2`, etc.).
    You can use shell parameter expansion like `"${1:-default}"`
    to provide default values when no arguments are given.
