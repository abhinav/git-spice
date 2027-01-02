```
git-spice <command> [flags]
```

git-spice is a command line tool for stacking Git branches.

**Global flags**

* `-h`, `--help`: Show help for the command
* `--version`: Print version information and quit
* `-v`, `--verbose`, `$GIT_SPICE_VERBOSE`: Enable verbose output
* `-C`, `--dir=DIR`: Change to DIR before doing anything
* `--[no-]prompt`: Whether to prompt for missing information

**Configuration**: [spice.forge.azuredevops.url](/cli/config.md#spiceforgeazuredevopsurl), [spice.forge.bitbucket.apiURL](/cli/config.md#spiceforgebitbucketapiurl), [spice.forge.bitbucket.kind](/cli/config.md#spiceforgebitbucketkind), [spice.forge.bitbucket.url](/cli/config.md#spiceforgebitbucketurl), [spice.forge.forgejo.apiURL](/cli/config.md#spiceforgeforgejoapiurl), [spice.forge.forgejo.url](/cli/config.md#spiceforgeforgejourl), [spice.forge.gitea.apiURL](/cli/config.md#spiceforgegiteaapiurl), [spice.forge.gitea.url](/cli/config.md#spiceforgegiteaurl), [spice.forge.github.apiUrl](/cli/config.md#spiceforgegithubapiurl), [spice.forge.github.stacks](/cli/config.md#spiceforgegithubstacks), [spice.forge.github.url](/cli/config.md#spiceforgegithuburl), [spice.forge.gitlab.apiURL](/cli/config.md#spiceforgegitlabapiurl), [spice.forge.gitlab.oauth.clientID](/cli/config.md#spiceforgegitlaboauthclientid), [spice.forge.gitlab.removeSourceBranch](/cli/config.md#spiceforgegitlabremovesourcebranch), [spice.forge.gitlab.url](/cli/config.md#spiceforgegitlaburl), [spice.forge.kind](/cli/config.md#spiceforgekind), [spice.git.indexLockTimeout](/cli/config.md#spicegitindexlocktimeout), [spice.secret.backend](/cli/config.md#spicesecretbackend)

## Shell

### git-spice shell completion {#gs-shell-completion}

```
gs shell completion [<shell>]
```

Generate shell completion script

To set up shell completion, eval the output of this command
from your shell's rc file.
For example:

	# bash
	eval "$(gs shell completion bash)"

	# zsh
	eval "$(gs shell completion zsh)"

	# fish
	eval "$(gs shell completion fish)"

If shell name is not provided, the current shell is guessed
using a heuristic.

**Arguments**

* `shell`: Shell to generate completions for.

## Authentication

### git-spice auth login {#gs-auth-login}

```
gs auth login [flags]
```

Log in to a service

A prompt will allow selecting between available authentication methods.
Available methods include:

 - OAuth: Web-based authentication flow
 - GitHub App (GitHub only): Authenticate using a GitHub App installation
 - Git Credential Manager: Reuse credentials already stored for Git
 - Personal Access Token: Directly provide a personal access token
 - CLI: Use the GitHub, GitLab, or Azure CLI tool for authentication (if installed)

The differences between them are explained in the prompt.

The authentication token is stored in a system-provided
secure storage if available.
Use 'gs auth logout' to log out and delete the token from storage.

Fails if already logged in.
Use --refresh to force a refresh of the authentication token
or change the authentication method.

**Flags**

* `--refresh`: Force a refresh of the authentication token

### git-spice auth status {#gs-auth-status}

```
gs auth status [flags]
```

Show current login status

Exits with a non-zero code if not logged in.

### git-spice auth logout {#gs-auth-logout}

```
gs auth logout [flags]
```

Log out of a service

The stored authentication information is deleted.
Use 'gs auth login' to log in again.

Does not do anything if not logged in.

## Repository

### git-spice repo init {#gs-repo-init}

```
gs repo init [flags]
gs repo i [flags]
gs ri [flags]
```

Initialize a repository

A trunk branch is required.
This is the branch that changes will be merged into.
A prompt will ask for one if not provided with --trunk.

Most branch stacking operations are local
and do not require a network connection.
For operations that push or pull commits, remotes are required.
A prompt will ask for them during initialization
if not provided with --remote.

The upstream remote hosts trunk and receives change requests.
The push remote receives submitted branch pushes.
If only --remote is provided,
it is used as both the upstream and push remote.

Re-run the command on an already initialized repository
to change the trunk or remotes.
If the trunk branch is changed on re-initialization,
existing branches stacked on the old trunk
will be updated to point to the new trunk.

Re-run with --reset to discard all stored information
and untrack all branches.

**Flags**

* `--trunk=BRANCH`: Name of the trunk branch
* `--remote=NAME`: Name of the remote to push submitted branches to
* `--upstream=NAME`: Name of the remote to open change requests against
* `--reset`: Forget all information about the repository

### git-spice repo sync {#gs-repo-sync}

```
gs repo sync [flags]
gs repo s [flags]
gs rs [flags]
```

Pull latest changes from the remote

Branches with merged Change Requests
will be deleted after syncing.

The repository must have a remote associated for syncing.
A prompt will ask for one if the repository
was not initialized with a remote.

Branches above merged and deleted branches
are retargeted to the trunk branch.
Run with --restack to also restack them and their upstacks.
Run with --restack=aboves to only restack direct upstacks
of deleted branches, leaving higher branches in place.

**Flags**

* `--restack` ([:material-wrench:{ .middle title="spice.repoSync.restack" }](/cli/config.md#spicereposyncrestack)): How to restack branches above deleted branches. One of 'none', 'aboves', and 'upstack'.

**Configuration**: [spice.repoSync.closedChanges](/cli/config.md#spicereposyncclosedchanges), [spice.repoSync.detachWorktrees](/cli/config.md#spicereposyncdetachworktrees), [spice.repoSync.restack](/cli/config.md#spicereposyncrestack)

### git-spice repo restack {#gs-repo-restack}

```
gs repo restack [flags]
gs repo r [flags]
gs rr [flags]
```

<span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.16.0](/changelog.md#v0.16.0)</span></span>

Restack all tracked branches

All tracked branches in the repository are rebased on top of their
respective bases in dependency order, ensuring a linear history.

Use --skip-conflicts to skip branches that cannot be rebased cleanly.

**Flags**

* `--skip-conflicts`: Skip branches that cannot be rebased due to conflicts

## Log

### git-spice log short {#gs-log-short}

```
gs log short [flags]
gs log s [flags]
gs ls [flags]
```

List branches

Only branches that are upstack and downstack from the current
branch are shown.
Use with the -a/--all flag to show all tracked branches.

With --json, prints output to stdout as a stream of JSON objects.
See https://abhinav.github.io/git-spice/cli/json/ for details.

**Flags**

* `-a`, `--all` ([:material-wrench:{ .middle title="spice.log.all" }](/cli/config.md#spicelogall)): Show all tracked branches, not just the current stack.
* `-S`, `--[no-]cr-status` ([:material-wrench:{ .middle title="spice.log.crStatus" }](/cli/config.md#spicelogcrstatus)): Request and include information about the Change Request
* `-c`, `--[no-]cr-comments` ([:material-wrench:{ .middle title="spice.log.crComments" }](/cli/config.md#spicelogcrcomments)): Include comment resolution counts for changes
* `--json`: Write to stdout as a stream of JSON objects in an unspecified order <span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.18.0](/changelog.md#v0.18.0)</span>

**Configuration**: [spice.log.all](/cli/config.md#spicelogall), [spice.log.crComments](/cli/config.md#spicelogcrcomments), [spice.log.crFormat](/cli/config.md#spicelogcrformat), [spice.log.crStatus](/cli/config.md#spicelogcrstatus), [spice.log.pushStatusFormat](/cli/config.md#spicelogpushstatusformat), [spice.logLong.crFormat](/cli/config.md#spiceloglongcrformat), [spice.logShort.crFormat](/cli/config.md#spicelogshortcrformat)

### git-spice log long {#gs-log-long}

```
gs log long [flags]
gs log l [flags]
gs ll [flags]
```

List branches and commits

Only branches that are upstack and downstack from the current
branch are shown.
Use with the -a/--all flag to show all tracked branches.

With --json, prints output to stdout as a stream of JSON objects.
See https://abhinav.github.io/git-spice/cli/json/ for details.

**Flags**

* `-a`, `--all` ([:material-wrench:{ .middle title="spice.log.all" }](/cli/config.md#spicelogall)): Show all tracked branches, not just the current stack.
* `-S`, `--[no-]cr-status` ([:material-wrench:{ .middle title="spice.log.crStatus" }](/cli/config.md#spicelogcrstatus)): Request and include information about the Change Request
* `-c`, `--[no-]cr-comments` ([:material-wrench:{ .middle title="spice.log.crComments" }](/cli/config.md#spicelogcrcomments)): Include comment resolution counts for changes
* `--json`: Write to stdout as a stream of JSON objects in an unspecified order <span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.18.0](/changelog.md#v0.18.0)</span>

**Configuration**: [spice.log.all](/cli/config.md#spicelogall), [spice.log.crComments](/cli/config.md#spicelogcrcomments), [spice.log.crFormat](/cli/config.md#spicelogcrformat), [spice.log.crStatus](/cli/config.md#spicelogcrstatus), [spice.log.pushStatusFormat](/cli/config.md#spicelogpushstatusformat), [spice.logLong.crFormat](/cli/config.md#spiceloglongcrformat), [spice.logShort.crFormat](/cli/config.md#spicelogshortcrformat)

## Stack

### git-spice stack submit {#gs-stack-submit}

```
gs stack submit [flags]
gs stack s [flags]
gs ss [flags]
```

Submit a stack

Change Requests are created or updated
for all branches in the current stack.

Use --dry-run to print what would be submitted without submitting it.

For new Change Requests, a prompt will allow filling metadata.
Use --fill to populate title and body with the configured message command,
or from commit messages when no command is configured.
The --[no-]draft flag marks the CR as draft or not.
Use the 'spice.submit.draft' configuration option
to mark new CRs as drafts (or not) by default,
skipping the prompt.

For updating Change Requests,
use --[no-]draft to change its draft status.
Without the flag, the draft status is not changed.

Use --no-publish to push branches without creating CRs.
This has no effect if a branch already has an open CR.

Use --update-only to only update branches with existing CRs,
and skip those that would create new CRs.

Use --nav-comment=false to disable navigation comments in CRs,
or --nav-comment=multiple to post those comments
only if there are multiple CRs in the stack.


**Flags**

* `--[no-]fill` ([:material-wrench:{ .middle title="spice.message.fill" }](/cli/config.md#spicemessagefill)): Fill the message automatically.
* `-n`, `--dry-run`: Don't actually submit the stack
* `--[no-]draft`: Whether to mark change requests as drafts
* `--[no-]publish` ([:material-wrench:{ .middle title="spice.submit.publish" }](/cli/config.md#spicesubmitpublish)): Whether to create CRs for pushed branches. Defaults to true.
* `-w`, `--web` ([:material-wrench:{ .middle title="spice.submit.web" }](/cli/config.md#spicesubmitweb)): Open submitted changes in a web browser. Accepts an optional argument: 'true', 'false', 'created'.
* `--nav-comment=true` ([:material-wrench:{ .middle title="spice.submit.navigationComment" }](/cli/config.md#spicesubmitnavigationcomment)): Whether to add a navigation comment to the change request. Must be one of: true, false, multiple.
* `--force`: Force push, bypassing safety checks
* `--no-verify`: Bypass pre-push hooks when pushing to the remote. <span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.15.0](/changelog.md#v0.15.0)</span>
* `-u`, `--[no-]update-only`: Only update existing change requests, do not create new ones
* `-l`, `--label=LABEL,...`: Add labels to the change request. Pass multiple times or separate with commas.
* `-r`, `--reviewer=REVIEWER,...`: Add reviewers to the change request. Pass multiple times or separate with commas. <span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.21.0](/changelog.md#v0.21.0)</span>
* `-a`, `--assign=ASSIGNEE,...`: Assign the change request to these users. Pass multiple times or separate with commas. <span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.21.0](/changelog.md#v0.21.0)</span>
* `--no-web`: Alias for --web=false.
* `--message-file=BRANCH:PATH`: Read a new CR's message from PATH for BRANCH. First line is the title; remaining text is the body. Repeat for each branch.

**Configuration**: [spice.message.fill](/cli/config.md#spicemessagefill), [spice.message.fill.command](/cli/config.md#spicemessagefillcommand), [spice.submit.assignees](/cli/config.md#spicesubmitassignees), [spice.submit.draft](/cli/config.md#spicesubmitdraft), [spice.submit.labels](/cli/config.md#spicesubmitlabels), [spice.submit.labels.addWhen](/cli/config.md#spicesubmitlabelsaddwhen), [spice.submit.listTemplatesTimeout](/cli/config.md#spicesubmitlisttemplatestimeout), [spice.submit.navigationComment](/cli/config.md#spicesubmitnavigationcomment), [spice.submit.navigationComment.downstack](/cli/config.md#spicesubmitnavigationcommentdownstack), [spice.submit.navigationComment.trunkComparison](/cli/config.md#spicesubmitnavigationcommenttrunkcomparison), [spice.submit.navigationCommentStyle.layout](/cli/config.md#spicesubmitnavigationcommentstylelayout), [spice.submit.navigationCommentStyle.marker](/cli/config.md#spicesubmitnavigationcommentstylemarker), [spice.submit.navigationCommentStyle.trunkComparisonText](/cli/config.md#spicesubmitnavigationcommentstyletrunkcomparisontext), [spice.submit.navigationCommentSync](/cli/config.md#spicesubmitnavigationcommentsync), [spice.submit.publish](/cli/config.md#spicesubmitpublish), [spice.submit.reviewers](/cli/config.md#spicesubmitreviewers), [spice.submit.reviewers.addWhen](/cli/config.md#spicesubmitreviewersaddwhen), [spice.submit.skipRestackCheck](/cli/config.md#spicesubmitskiprestackcheck), [spice.submit.template](/cli/config.md#spicesubmittemplate), [spice.submit.updateOnly](/cli/config.md#spicesubmitupdateonly), [spice.submit.web](/cli/config.md#spicesubmitweb)

### git-spice stack merge {#gs-stack-merge}

```
gs stack merge [flags]
gs stack m [flags]
gs sm [flags]
```

<span class="mdx-badge mdx-badge--experiment"><span class="mdx-badge__icon">:material-test-tube:{ title="Experimental" }</span><span class="mdx-badge__text">[merge](/cli/experiments.md#merge)</span></span>

Merge a stack

Merges CRs for the current branch's full stack into trunk.
Use --branch to merge a different branch's stack.
Use --branch multiple times to merge independent stacks.
A stack includes the selected branch,
its downstack branches down to trunk,
and every upstack branch.

For example, for the following stack:

                         ┌── E
                       ┌─┴ D
                       │ ┌── C
                       ├─┴ B
                     ┌─┴ A
                    trunk

The following commands have the following effects:

    gs stack merge --branch A # merge A, B, C, D, E
    gs stack merge --branch B # merge A, B, C
    gs stack merge --branch D # merge A, D, E

Branches merge bottom-up starting with those stacked on trunk.
After a branch merges, its upstack branches are restacked and resubmitted.
When those are ready to merge, they are merged in turn, and the process repeats.

A branch is considered ready to merge when the forge reports it as mergeable,
based on the forge and the repository configuration.
Override this with the 'spice.merge.ready.command' configuration option.

Branches are merged using the forge's merge API.
Override this with the 'spice.merge.command' configuration option.

If a branch becomes blocked and will not become ready without intervention,
or it takes too long to become ready, or otherwise fails to merge,
it is skipped and any branches stacked on it are also skipped.
Use --fail-fast to stop scheduling remaining merge queue work
after the first branch failure.


**Flags**

* `--method=METHOD` ([:material-wrench:{ .middle title="spice.merge.method" }](/cli/config.md#spicemergemethod)): Preferred merge method. One of 'merge', 'squash', and 'rebase'.
* `--ready-timeout=30m` ([:material-wrench:{ .middle title="spice.merge.ready.timeout" }](/cli/config.md#spicemergereadytimeout)): Max time to wait for merge readiness before each merge. 0 means check once.
* `--merge-timeout=2m` ([:material-wrench:{ .middle title="spice.merge.timeout" }](/cli/config.md#spicemergetimeout)): Max time to wait for merge completion after requesting merge.
* `--fail-fast`: Stop scheduling remaining merge queue work after the first branch failure.
* `--branch=NAME,...`: Branches whose stacks to merge. May be repeated.

**Configuration**: [spice.merge.command](/cli/config.md#spicemergecommand), [spice.merge.method](/cli/config.md#spicemergemethod), [spice.merge.ready.command](/cli/config.md#spicemergereadycommand), [spice.merge.ready.timeout](/cli/config.md#spicemergereadytimeout), [spice.merge.timeout](/cli/config.md#spicemergetimeout)

### git-spice stack restack {#gs-stack-restack}

```
gs stack restack [flags]
gs stack r [flags]
gs sr [flags]
```

Restack a stack

All branches in the current stack are rebased on top of their
respective bases, ensuring a linear history.

Use --branch to rebase the stack of a different branch.

Use --skip-conflicts to skip branches that cannot be rebased cleanly.

**Flags**

* `--branch=NAME`: Branch to restack the stack of
* `--skip-conflicts`: Skip branches that cannot be rebased due to conflicts

### git-spice stack edit {#gs-stack-edit}

```
gs stack edit [flags]
gs stack e [flags]
gs se [flags]
```

Edit the order of branches in a stack

This operation requires a linear stack:
no branch can have multiple branches above it.

An editor opens with a list of branches in the current stack in-order,
with the topmost branch at the top of the file,
and the branch closest to the trunk at the bottom.

Modifications to the list will be reflected in the stack
when the editor is closed.
If the file is cleared, no changes will be made.
Branches that are deleted from the list will be ignored.

**Flags**

* `--editor=STRING`: Editor to use for editing the downstack. Defaults to Git's default editor.
* `--branch=NAME`: Branch whose stack we're editing. Defaults to current branch.

### git-spice stack delete {#gs-stack-delete}

```
gs stack delete [flags]
gs stack d [flags]
gs sd [flags]
```

<span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.16.0](/changelog.md#v0.16.0)</span></span>

Delete all branches in a stack

Deletes all branches in the current branch's stack.
This includes both upstack and downstack branches.

The deleted branches and their commits are removed from the stack.
This is a convenient way to clean up completed or abandoned
feature stacks.

As this is a destructive operation,
you must use the --force flag to confirm deletion.

**Flags**

* `--force`: Force deletion of the branches

### git-spice upstack submit {#gs-upstack-submit}

```
gs upstack submit [flags]
gs upstack s [flags]
gs uss [flags]
```

Submit a branch and those above it

Change Requests are created or updated
for the current branch and all branches upstack from it.
If the base of the current branch is not trunk,
it must have already been submitted by a prior command.
Use --branch to start at a different branch.

Use --dry-run to print what would be submitted without submitting it.

For new Change Requests, a prompt will allow filling metadata.
Use --fill to populate title and body with the configured message command,
or from commit messages when no command is configured.
The --[no-]draft flag marks the CR as draft or not.
Use the 'spice.submit.draft' configuration option
to mark new CRs as drafts (or not) by default,
skipping the prompt.

For updating Change Requests,
use --[no-]draft to change its draft status.
Without the flag, the draft status is not changed.

Use --no-publish to push branches without creating CRs.
This has no effect if a branch already has an open CR.

Use --update-only to only update branches with existing CRs,
and skip those that would create new CRs.

Use --nav-comment=false to disable navigation comments in CRs,
or --nav-comment=multiple to post those comments
only if there are multiple CRs in the stack.


**Flags**

* `--[no-]fill` ([:material-wrench:{ .middle title="spice.message.fill" }](/cli/config.md#spicemessagefill)): Fill the message automatically.
* `-n`, `--dry-run`: Don't actually submit the stack
* `--[no-]draft`: Whether to mark change requests as drafts
* `--[no-]publish` ([:material-wrench:{ .middle title="spice.submit.publish" }](/cli/config.md#spicesubmitpublish)): Whether to create CRs for pushed branches. Defaults to true.
* `-w`, `--web` ([:material-wrench:{ .middle title="spice.submit.web" }](/cli/config.md#spicesubmitweb)): Open submitted changes in a web browser. Accepts an optional argument: 'true', 'false', 'created'.
* `--nav-comment=true` ([:material-wrench:{ .middle title="spice.submit.navigationComment" }](/cli/config.md#spicesubmitnavigationcomment)): Whether to add a navigation comment to the change request. Must be one of: true, false, multiple.
* `--force`: Force push, bypassing safety checks
* `--no-verify`: Bypass pre-push hooks when pushing to the remote. <span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.15.0](/changelog.md#v0.15.0)</span>
* `-u`, `--[no-]update-only`: Only update existing change requests, do not create new ones
* `-l`, `--label=LABEL,...`: Add labels to the change request. Pass multiple times or separate with commas.
* `-r`, `--reviewer=REVIEWER,...`: Add reviewers to the change request. Pass multiple times or separate with commas. <span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.21.0](/changelog.md#v0.21.0)</span>
* `-a`, `--assign=ASSIGNEE,...`: Assign the change request to these users. Pass multiple times or separate with commas. <span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.21.0](/changelog.md#v0.21.0)</span>
* `--no-web`: Alias for --web=false.
* `--message-file=BRANCH:PATH`: Read a new CR's message from PATH for BRANCH. First line is the title; remaining text is the body. Repeat for each branch.
* `--branch=NAME`: Branch to start at

**Configuration**: [spice.message.fill](/cli/config.md#spicemessagefill), [spice.message.fill.command](/cli/config.md#spicemessagefillcommand), [spice.submit.assignees](/cli/config.md#spicesubmitassignees), [spice.submit.draft](/cli/config.md#spicesubmitdraft), [spice.submit.labels](/cli/config.md#spicesubmitlabels), [spice.submit.labels.addWhen](/cli/config.md#spicesubmitlabelsaddwhen), [spice.submit.listTemplatesTimeout](/cli/config.md#spicesubmitlisttemplatestimeout), [spice.submit.navigationComment](/cli/config.md#spicesubmitnavigationcomment), [spice.submit.navigationComment.downstack](/cli/config.md#spicesubmitnavigationcommentdownstack), [spice.submit.navigationComment.trunkComparison](/cli/config.md#spicesubmitnavigationcommenttrunkcomparison), [spice.submit.navigationCommentStyle.layout](/cli/config.md#spicesubmitnavigationcommentstylelayout), [spice.submit.navigationCommentStyle.marker](/cli/config.md#spicesubmitnavigationcommentstylemarker), [spice.submit.navigationCommentStyle.trunkComparisonText](/cli/config.md#spicesubmitnavigationcommentstyletrunkcomparisontext), [spice.submit.navigationCommentSync](/cli/config.md#spicesubmitnavigationcommentsync), [spice.submit.publish](/cli/config.md#spicesubmitpublish), [spice.submit.reviewers](/cli/config.md#spicesubmitreviewers), [spice.submit.reviewers.addWhen](/cli/config.md#spicesubmitreviewersaddwhen), [spice.submit.skipRestackCheck](/cli/config.md#spicesubmitskiprestackcheck), [spice.submit.template](/cli/config.md#spicesubmittemplate), [spice.submit.updateOnly](/cli/config.md#spicesubmitupdateonly), [spice.submit.web](/cli/config.md#spicesubmitweb)

### git-spice upstack restack {#gs-upstack-restack}

```
gs upstack restack [flags]
gs upstack r [flags]
gs usr [flags]
```

Restack a branch and its upstack

The current branch and all branches above it
are rebased on top of their respective bases,
ensuring a linear history.

Use --branch to start at a different branch.

Use --skip-start to skip the starting branch,
but still rebase all branches above it.

**Flags**

* `--skip-conflicts`: Skip branches that cannot be rebased due to conflicts
* `--skip-start`: Do not restack the starting branch
* `--branch=NAME`: Branch to restack the upstack of

### git-spice upstack onto {#gs-upstack-onto}

```
gs upstack onto [<onto>] [flags]
gs upstack o [<onto>] [flags]
gs uso [<onto>] [flags]
```

Move a branch onto another branch

The current branch and its upstack will move onto the new base.

A prompt will allow selecting the new base for the branch.
Provide an argument to skip the prompt.
Use the --branch flag to target a different branch for the move.

For example, given the following stack with B checked out,
'gs upstack onto main' will have the following effect:

	       gs upstack onto main

	    ┌── C                 ┌── C
	  ┌─┴ B ◀               ┌─┴ B ◀
	┌─┴ A                   ├── A
	trunk                   trunk

Use 'gs branch onto' to leave the branch's upstack alone.

**Arguments**

* `onto`: Destination branch

**Flags**

* `--branch=NAME`: Branch to start at

**Configuration**: [spice.branchPrompt.sort](/cli/config.md#spicebranchpromptsort)

### git-spice upstack delete {#gs-upstack-delete}

```
gs upstack delete [flags]
gs upstack d [flags]
gs usd [flags]
```

<span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.16.0](/changelog.md#v0.16.0)</span></span>

Delete all branches above the current branch

Deletes all branches above the current branch in the stack,
not including the current branch.
The current branch remains unchanged.

This is a convenient way to clean up abandoned or completed
parts of a feature stack.

As this is a destructive operation,
you must use the --force flag to confirm deletion.

**Flags**

* `--force`: Force deletion of the branches

### git-spice downstack track {#gs-downstack-track}

```
gs downstack track [<branch>]
gs downstack tr [<branch>]
gs dstr [<branch>]
```

Track all untracked branches below a branch

Track all untracked branches in the downstack of a branch.

Starting from the specified branch (or current branch),
identify and track any untracked branches downstack from it,
until reaching trunk or an already-tracked branch.

**Arguments**

* `branch`: Name of the branch to start tracking from

### git-spice downstack submit {#gs-downstack-submit}

```
gs downstack submit [flags]
gs downstack s [flags]
gs dss [flags]
```

Submit a branch and those below it

Change Requests are created or updated
for the current branch and all branches below it until trunk.
Use --branch to start at a different branch.

Use --dry-run to print what would be submitted without submitting it.

For new Change Requests, a prompt will allow filling metadata.
Use --fill to populate title and body with the configured message command,
or from commit messages when no command is configured.
The --[no-]draft flag marks the CR as draft or not.
Use the 'spice.submit.draft' configuration option
to mark new CRs as drafts (or not) by default,
skipping the prompt.

For updating Change Requests,
use --[no-]draft to change its draft status.
Without the flag, the draft status is not changed.

Use --no-publish to push branches without creating CRs.
This has no effect if a branch already has an open CR.

Use --update-only to only update branches with existing CRs,
and skip those that would create new CRs.

Use --nav-comment=false to disable navigation comments in CRs,
or --nav-comment=multiple to post those comments
only if there are multiple CRs in the stack.


**Flags**

* `--[no-]fill` ([:material-wrench:{ .middle title="spice.message.fill" }](/cli/config.md#spicemessagefill)): Fill the message automatically.
* `-n`, `--dry-run`: Don't actually submit the stack
* `--[no-]draft`: Whether to mark change requests as drafts
* `--[no-]publish` ([:material-wrench:{ .middle title="spice.submit.publish" }](/cli/config.md#spicesubmitpublish)): Whether to create CRs for pushed branches. Defaults to true.
* `-w`, `--web` ([:material-wrench:{ .middle title="spice.submit.web" }](/cli/config.md#spicesubmitweb)): Open submitted changes in a web browser. Accepts an optional argument: 'true', 'false', 'created'.
* `--nav-comment=true` ([:material-wrench:{ .middle title="spice.submit.navigationComment" }](/cli/config.md#spicesubmitnavigationcomment)): Whether to add a navigation comment to the change request. Must be one of: true, false, multiple.
* `--force`: Force push, bypassing safety checks
* `--no-verify`: Bypass pre-push hooks when pushing to the remote. <span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.15.0](/changelog.md#v0.15.0)</span>
* `-u`, `--[no-]update-only`: Only update existing change requests, do not create new ones
* `-l`, `--label=LABEL,...`: Add labels to the change request. Pass multiple times or separate with commas.
* `-r`, `--reviewer=REVIEWER,...`: Add reviewers to the change request. Pass multiple times or separate with commas. <span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.21.0](/changelog.md#v0.21.0)</span>
* `-a`, `--assign=ASSIGNEE,...`: Assign the change request to these users. Pass multiple times or separate with commas. <span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.21.0](/changelog.md#v0.21.0)</span>
* `--no-web`: Alias for --web=false.
* `--message-file=BRANCH:PATH`: Read a new CR's message from PATH for BRANCH. First line is the title; remaining text is the body. Repeat for each branch.
* `--branch=NAME`: Branch to start at

**Configuration**: [spice.message.fill](/cli/config.md#spicemessagefill), [spice.message.fill.command](/cli/config.md#spicemessagefillcommand), [spice.submit.assignees](/cli/config.md#spicesubmitassignees), [spice.submit.draft](/cli/config.md#spicesubmitdraft), [spice.submit.labels](/cli/config.md#spicesubmitlabels), [spice.submit.labels.addWhen](/cli/config.md#spicesubmitlabelsaddwhen), [spice.submit.listTemplatesTimeout](/cli/config.md#spicesubmitlisttemplatestimeout), [spice.submit.navigationComment](/cli/config.md#spicesubmitnavigationcomment), [spice.submit.navigationComment.downstack](/cli/config.md#spicesubmitnavigationcommentdownstack), [spice.submit.navigationComment.trunkComparison](/cli/config.md#spicesubmitnavigationcommenttrunkcomparison), [spice.submit.navigationCommentStyle.layout](/cli/config.md#spicesubmitnavigationcommentstylelayout), [spice.submit.navigationCommentStyle.marker](/cli/config.md#spicesubmitnavigationcommentstylemarker), [spice.submit.navigationCommentStyle.trunkComparisonText](/cli/config.md#spicesubmitnavigationcommentstyletrunkcomparisontext), [spice.submit.navigationCommentSync](/cli/config.md#spicesubmitnavigationcommentsync), [spice.submit.publish](/cli/config.md#spicesubmitpublish), [spice.submit.reviewers](/cli/config.md#spicesubmitreviewers), [spice.submit.reviewers.addWhen](/cli/config.md#spicesubmitreviewersaddwhen), [spice.submit.skipRestackCheck](/cli/config.md#spicesubmitskiprestackcheck), [spice.submit.template](/cli/config.md#spicesubmittemplate), [spice.submit.updateOnly](/cli/config.md#spicesubmitupdateonly), [spice.submit.web](/cli/config.md#spicesubmitweb)

### git-spice downstack merge {#gs-downstack-merge}

```
gs downstack merge [flags]
gs downstack m [flags]
gs dsm [flags]
```

<span class="mdx-badge mdx-badge--experiment"><span class="mdx-badge__icon">:material-test-tube:{ title="Experimental" }</span><span class="mdx-badge__text">[merge](/cli/experiments.md#merge)</span></span>

Merge a branch and those below it

Merges CRs for the current branch and all branches below it into trunk.
Use --branch to merge the downstack of a different branch.
Use --branch multiple times to merge downstacks of multiple branches.
Selected branches and their downstack branches down to trunk are merged.

For example, for the following stack:

                       ┌── D
                       │ ┌── C
                       ├─┴ B
                     ┌─┴ A
                    trunk

The following commands have the following effects:

    gs downstack merge --branch D # merge A, D
    gs downstack merge --branch B # merge A, B
    gs downstack merge --branch C # merge A, B, C
    gs downstack merge \          # merge A, B, C, D
                          --branch C --branch D

Use 'gs stack merge' to merge a branch
and its upstack branches in one operation.

Branches merge bottom-up starting with those stacked on trunk.
After a branch merges, its upstack branches are restacked and resubmitted.
When those are ready to merge, they are merged in turn, and the process repeats.

A branch is considered ready to merge when the forge reports it as mergeable,
based on the forge and the repository configuration.
Override this with the 'spice.merge.ready.command' configuration option.

Branches are merged using the forge's merge API.
Override this with the 'spice.merge.command' configuration option.

If a branch becomes blocked and will not become ready without intervention,
or it takes too long to become ready, or otherwise fails to merge,
it is skipped and any branches stacked on it are also skipped.
Use --fail-fast to stop scheduling remaining merge queue work
after the first branch failure.


**Flags**

* `--method=METHOD` ([:material-wrench:{ .middle title="spice.merge.method" }](/cli/config.md#spicemergemethod)): Preferred merge method. One of 'merge', 'squash', and 'rebase'.
* `--ready-timeout=30m` ([:material-wrench:{ .middle title="spice.merge.ready.timeout" }](/cli/config.md#spicemergereadytimeout)): Max time to wait for merge readiness before each merge. 0 means check once.
* `--merge-timeout=2m` ([:material-wrench:{ .middle title="spice.merge.timeout" }](/cli/config.md#spicemergetimeout)): Max time to wait for merge completion after requesting merge.
* `--fail-fast`: Stop scheduling remaining merge queue work after the first branch failure.
* `--branch=NAME,...`: Branches to start merging from. May be repeated.

**Configuration**: [spice.merge.command](/cli/config.md#spicemergecommand), [spice.merge.method](/cli/config.md#spicemergemethod), [spice.merge.ready.command](/cli/config.md#spicemergereadycommand), [spice.merge.ready.timeout](/cli/config.md#spicemergereadytimeout), [spice.merge.timeout](/cli/config.md#spicemergetimeout)

### git-spice downstack edit {#gs-downstack-edit}

```
gs downstack edit [flags]
gs downstack e [flags]
gs dse [flags]
```

Edit the order of branches below a branch

An editor opens with a list of branches in-order,
starting from the current branch until trunk.
The current branch is at the top of the list.
Use --branch to start at a different branch.

Modifications to the list will be reflected in the stack
when the editor is closed, and the topmost branch will be checked out.
If the file is cleared, no changes will be made.
Branches that are deleted from the list will be ignored.
Branches that are upstack of the current branch will not be modified.

**Flags**

* `--editor=STRING`: Editor to use for editing the downstack. Defaults to Git's default editor.
* `--branch=NAME`: Branch to edit from. Defaults to current branch.

### git-spice downstack restack {#gs-downstack-restack}

```
gs downstack restack [flags]
gs downstack r [flags]
gs dsr [flags]
```

Restack a branch and its downstack

The current branch and all branches below it until trunk
are rebased on top of their respective bases,
ensuring a linear history.

Use --branch to start at a different branch.

**Flags**

* `--branch=NAME`: Branch to restack the downstack of
* `--skip-conflicts`: Skip branches that cannot be rebased due to conflicts

## Branch

### git-spice branch track {#gs-branch-track}

```
gs branch track [<branch>] [flags]
gs branch tr [<branch>] [flags]
gs btr [<branch>] [flags]
```

Track a branch

A branch must be tracked to be able to run gs operations on it.
Use 'gs branch create' to automatically track new branches.

The base is guessed by comparing against other tracked branches.
Use --base to specify a base explicitly.

Use 'gs downstack track' from the topmost branch
to track a manully created stack of branches at once.

**Arguments**

* `branch`: Name of the branch to track

**Flags**

* `-b`, `--base=BRANCH`: Base branch this merges into

### git-spice branch untrack {#gs-branch-untrack}

```
gs branch untrack [<branch>]
gs branch untr [<branch>]
gs buntr [<branch>]
```

Forget a tracked branch

The current branch is deleted from git-spice's data store
but not deleted from the repository.
Branches upstack from it are not affected,
and will use the next branch downstack as their new base.

Provide a branch name as an argument to target
a different branch.

**Arguments**

* `branch`: Name of the branch to untrack. Defaults to current.

### git-spice branch checkout {#gs-branch-checkout}

```
gs branch checkout [<branch>] [flags]
gs branch co [<branch>] [flags]
gs bco [<branch>] [flags]
```

Switch to a branch

A prompt will allow selecting between tracked branches.
Provide a branch name as an argument to skip the prompt.

Use -u/--untracked to show untracked branches in the prompt.
Use --detach to detach HEAD to the commit of the selected branch.
Use -n to print the selected branch name to stdout
without checking it out.

**Arguments**

* `branch`: Name of the branch to checkout

**Flags**

* `-n`, `--dry-run`: Print the target branch without checking it out
* `--detach`: Detach HEAD after checking out
* `-u`, `--untracked` ([:material-wrench:{ .middle title="spice.branchCheckout.showUntracked" }](/cli/config.md#spicebranchcheckoutshowuntracked)): Show untracked branches if one isn't supplied

**Configuration**: [spice.branchCheckout.showUntracked](/cli/config.md#spicebranchcheckoutshowuntracked), [spice.branchCheckout.trackUntracked](/cli/config.md#spicebranchcheckouttrackuntracked), [spice.branchPrompt.sort](/cli/config.md#spicebranchpromptsort), [spice.checkout.verbose](/cli/config.md#spicecheckoutverbose)

### git-spice branch create {#gs-branch-create}

```
gs branch create [<name>] [flags]
gs branch c [<name>] [flags]
gs bc [<name>] [flags]
```

Create a new branch

Staged changes will be committed to the new branch.
If there are no staged changes, an empty commit will be created.
Use -a/--all to automatically stage modified and deleted files,
just like 'git commit -a'.
Use --no-commit to create the branch without committing.
-m/--message and -F/--file always imply --commit.

If a branch name is not provided,
it will be generated from the commit message.
If the 'spice.branchCreate.prefix' configuration option is set,
branch names will be prefixed with its value.
If the 'spice.branchCreate.generatedBranchNameLimit' configuration option is set,
auto-generated branch names will be truncated to that length at word boundaries (defaults to 32).

The new branch will use the current branch as its base.
Use --target to specify a different base branch.

--insert will move the branches upstack from the target branch
on top of the new branch.
--below will create the new branch below the target branch.
The upstack branches will be restacked automatically.
Use --no-restack to disable that,
or the 'spice.branchCreate.restack' configuration option
to change the default.

For example, given the following stack, with A checked out:

	    ┌── C
	  ┌─┴ B
	┌─┴ A ◀
	trunk

'gs branch create X' will have the following effects
with different flags:

	         gs branch create X

	 default  │   --insert   │  --below
	──────────┼──────────────┼──────────
	  ┌── X   │        ┌── C │       ┌── C
	  │ ┌── C │      ┌─┴ B   │     ┌─┴ B
	  ├─┴ B   │    ┌─┴ X     │   ┌─┴ A
	┌─┴ A     │  ┌─┴ A       │ ┌─┴ X
	trunk     │  trunk       │ trunk

In all cases above, use of -t/--target flag will change the
target (A) to the specified branch:

	     gs branch create X --target B

	 default  │   --insert   │  --below
	──────────┼──────────────┼────────────
	    ┌── X │        ┌── C │       ┌── C
	    ├── C │      ┌─┴ X   │     ┌─┴ B
	  ┌─┴ B   │    ┌─┴ B     │   ┌─┴ X
	┌─┴ A     │  ┌─┴ A       │ ┌─┴ A
	trunk     │  trunk       │ trunk

**Arguments**

* `name`: Name of the new branch

**Flags**

* `--[no-]fill` ([:material-wrench:{ .middle title="spice.message.fill" }](/cli/config.md#spicemessagefill)): Fill the message automatically.
* `--insert`: Restack the upstack of the target branch onto the new branch
* `--below`: Place the branch below the target branch and restack its upstack
* `-t`, `--target=BRANCH`: Branch to create the new branch above/below
* `--[no-]restack` ([:material-wrench:{ .middle title="spice.branchCreate.restack" }](/cli/config.md#spicebranchcreaterestack)): Whether to restack upstack branches for --insert or --below.
* `-a`, `--all`: Automatically stage modified and deleted files
* `-m`, `--message=MSG`: Use the given message as the commit message. May be repeated to add multiple paragraphs.
* `-F`, `--message-file=FILE`: Read the commit message from the given file.
* `--no-verify`: Bypass pre-commit and commit-msg hooks.
* `--signoff` ([:material-wrench:{ .middle title="spice.commit.signoff" }](/cli/config.md#spicecommitsignoff)): Add Signed-off-by trailer to the commit message
* `--[no-]commit` ([:material-wrench:{ .middle title="spice.branchCreate.commit" }](/cli/config.md#spicebranchcreatecommit)): Commit staged changes to the new branch, or create an empty commit

**Configuration**: [spice.branchCreate.commit](/cli/config.md#spicebranchcreatecommit), [spice.branchCreate.generatedBranchNameLimit](/cli/config.md#spicebranchcreategeneratedbranchnamelimit), [spice.branchCreate.prefix](/cli/config.md#spicebranchcreateprefix), [spice.branchCreate.restack](/cli/config.md#spicebranchcreaterestack), [spice.commit.signoff](/cli/config.md#spicecommitsignoff), [spice.message.fill](/cli/config.md#spicemessagefill), [spice.message.fill.command](/cli/config.md#spicemessagefillcommand)

### git-spice branch delete {#gs-branch-delete}

```
gs branch delete [<branches> ...] [flags]
gs branch d [<branches> ...] [flags]
gs branch rm [<branches> ...] [flags]
gs bd [<branches> ...] [flags]
```

Delete branches

The deleted branches and their commits are removed from the stack.
Branches above the deleted branches are retargeted onto
the next branches available downstack,
or onto trunk if there are no branches available below.

Use --restack to rebase those branches and their upstacks
immediately after retargeting.

Without any arguments,
a prompt will allow selecting the branch to delete.

By default, if the branch to be deleted has unmerged changes,
the deletion will be aborted.
Use --force to delete the branch regardless of unmerged changes.

**Arguments**

* `branches`: Names of the branches to delete

**Flags**

* `--force`: Force deletion of the branch
* `--restack` ([:material-wrench:{ .middle title="spice.branchDelete.restack" }](/cli/config.md#spicebranchdeleterestack)): How to restack branches above deleted branches. One of 'none', 'aboves', and 'upstack'.

**Configuration**: [spice.branchDelete.restack](/cli/config.md#spicebranchdeleterestack), [spice.branchPrompt.sort](/cli/config.md#spicebranchpromptsort)

### git-spice branch fold {#gs-branch-fold}

```
gs branch fold [flags]
gs branch fo [flags]
gs bfo [flags]
```

Merge a branch into its base

Commits from the current branch will be merged into its base
and the current branch will be deleted.
Branches above the folded branch will point
to the next branch downstack.

Use the --branch flag to target a different branch.

**Flags**

* `--branch=NAME`: Name of the branch

### git-spice branch split {#gs-branch-split}

```
gs branch split [flags]
gs branch sp [flags]
gs bsp [flags]
```

Split a branch on commits

Splits the current branch into two or more branches
at specific commits,
inserting the new branches into the stack
at the positions of the commits.
Use the --branch flag to specify a different branch to split.

The command will prompt for commits to introduce splits at.
Supply the --at flag one or more times to split a branch
without a prompt.

	--at COMMIT:NAME

Where COMMIT resolves to a commit per gitrevisions(7),
and NAME is the name of the new branch.
For example:

	# split at a specific commit
	gs branch split --at 1234567:newbranch

	# split at the previous commit
	gs branch split --at HEAD^:newbranch

If the original branch is assigned to one of the splits,
it is required to provide a new name for the commit at HEAD.
Fo example, if we have branch A with three commits:

	┌─ A
	│  abcdef1 Commit 3 (HEAD)
	│  bcdef12 Commit 2
	│  cdef123 Commit 1
	trunk

A split at commit 2 using the branch name "A"
would require a new name to be provided for commit 3.

**Flags**

* `--at=COMMIT:NAME,...`: Commits to split the branch at.
* `--branch=NAME`: Branch to split commits of.

**Configuration**: [spice.branchCreate.prefix](/cli/config.md#spicebranchcreateprefix)

### git-spice branch squash {#gs-branch-squash}

```
gs branch squash [flags]
gs branch sq [flags]
gs bsq [flags]
```

<span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.11.0](/changelog.md#v0.11.0)</span></span>

Squash a branch into one commit

Squash all commits in the current branch into a single commit
and restack upstack branches automatically.
Use --no-restack to disable that,
or the 'spice.branchSquash.restack' configuration option
to change the default.

An editor will open to edit the commit message of the squashed commit.
Use the -m/--message or -F/--file flag
to specify a commit message without editing.

**Flags**

* `--[no-]fill` ([:material-wrench:{ .middle title="spice.message.fill" }](/cli/config.md#spicemessagefill)): Fill the message automatically.
* `--no-verify`: Bypass pre-commit and commit-msg hooks.
* `--[no-]restack` ([:material-wrench:{ .middle title="spice.branchSquash.restack" }](/cli/config.md#spicebranchsquashrestack)): Whether to restack upstack branches.
* `--no-edit`: Do not open an editor to edit the squashed commit message. Only applicable if --message is not used. <span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.16.0](/changelog.md#v0.16.0)</span>
* `-m`, `--message=MSG`: Use the given message as the commit message.
* `-F`, `--message-file=FILE`: Read the commit message from the given file.
* `--branch=NAME`: Branch to squash. Defaults to current branch. <span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.16.0](/changelog.md#v0.16.0)</span>

**Configuration**: [spice.branchSquash.restack](/cli/config.md#spicebranchsquashrestack), [spice.message.fill](/cli/config.md#spicemessagefill), [spice.message.fill.command](/cli/config.md#spicemessagefillcommand)

### git-spice branch edit {#gs-branch-edit}

```
gs branch edit [flags]
gs branch e [flags]
gs be [flags]
```

Edit the commits in a branch

Starts an interactive rebase
with only the commits
from this branch.

After the rebase,
branches upstack from this branch will be restacked.
Use --no-restack to disable that,
or the 'spice.branchEdit.restack' configuration option
to change the default.

**Flags**

* `--[no-]restack` ([:material-wrench:{ .middle title="spice.branchEdit.restack" }](/cli/config.md#spicebrancheditrestack)): Whether to restack upstack branches.

**Configuration**: [spice.branchEdit.restack](/cli/config.md#spicebrancheditrestack)

### git-spice branch rename {#gs-branch-rename}

```
gs branch rename [<old-name> [<new-name>]]
gs branch rn [<old-name> [<new-name>]]
gs branch mv [<old-name> [<new-name>]]
gs brn [<old-name> [<new-name>]]
```

Rename a branch

The following usage modes are supported:

	# Rename <old> to <new>
	gs branch rename <old> <new>

	# Rename current branch to <new>
	gs branch rename <new>

	# Rename current branch interactively
	gs branch rename

If a branch was renamed outside of 'gs',
for example with 'git branch -m',
the branch tracking information will be out of date.
To fix this,
untrack the old branch name with 'gs branch untrack <old>',
and track the new branch name with 'gs branch track <new>'.

**Arguments**

* `old-name`: Old name of the branch
* `new-name`: New name of the branch

### git-spice branch restack {#gs-branch-restack}

```
gs branch restack [flags]
gs branch r [flags]
gs br [flags]
```

Restack a branch

The current branch will be rebased onto its base,
ensuring a linear history.
Use --branch to target a different branch.

**Flags**

* `--branch=NAME`: Branch to restack
* `--skip-conflicts`: Skip branches that cannot be rebased due to conflicts

### git-spice branch onto {#gs-branch-onto}

```
gs branch onto [<onto>] [flags]
gs branch on [<onto>] [flags]
gs bon [<onto>] [flags]
```

Move a branch onto another branch

Commits of the current branch
are transplanted onto another branch
while leaving the rest of the stack intact.
That is, branches above the current branch
are retargeted onto its original base,
and then the current branch is moved onto the new base.

Use --restack to rebase those branches and their upstacks
immediately after retargeting.

A prompt will allow selecting the new base for the branch.
Provide an argument to skip the prompt.
Use the --branch flag to target a different branch for the move.

For example, given the following stack with B checked out,
running 'gs branch onto main' will move B onto main
and leave C on top of A.

	       gs branch onto main

	    ┌── C               ┌── B ◀
	  ┌─┴ B ◀               │ ┌── C
	┌─┴ A                   ├─┴ A
	trunk                   trunk

Use 'gs upstack onto' to also move the upstack branches.

**Arguments**

* `onto`: Destination branch

**Flags**

* `--branch=NAME`: Branch to move
* `--restack` ([:material-wrench:{ .middle title="spice.branchOnto.restack" }](/cli/config.md#spicebranchontorestack)): How to restack branches above the moved branch. One of 'none', 'aboves', and 'upstack'.

**Configuration**: [spice.branchOnto.restack](/cli/config.md#spicebranchontorestack), [spice.branchPrompt.sort](/cli/config.md#spicebranchpromptsort)

### git-spice branch diff {#gs-branch-diff}

```
gs branch diff [flags]
gs branch di [flags]
gs bdi [flags]
```

Show diff between a branch and its base

Shows the diff between a branch
and its base branch in the stack.
This is equivalent to running
'git diff base...branch'
where base is the branch below this one.
Use --branch to target a different branch.

**Flags**

* `--branch=NAME`: Branch to diff

### git-spice branch merge {#gs-branch-merge}

```
gs branch merge [flags]
gs branch m [flags]
gs bm [flags]
```

<span class="mdx-badge mdx-badge--experiment"><span class="mdx-badge__icon">:material-test-tube:{ title="Experimental" }</span><span class="mdx-badge__text">[merge](/cli/experiments.md#merge)</span></span>

Merge a branch into trunk

Merges the CR for the current branch into trunk.
Use --branch to merge a different branch.
Use --branch multiple times to merge multiple branches.
Only the selected branches are merged.
All selected branches must be stacked on trunk
or on a branch that is also selected.

For example, for the following stack:

       ┌── B
     ┌─┴ A
    trunk

This command can merge A alone,
or A and B together.

    gs branch merge --branch A
    gs branch merge --branch A --branch B

It cannot merge B alone, because A is not selected:

    gs branch merge --branch B // error

To merge multiple branches in a stack
prefer 'gs downstack merge' or 'gs stack merge'.

Branches merge bottom-up starting with those stacked on trunk.
After a branch merges, its upstack branches are restacked and resubmitted.
When those are ready to merge, they are merged in turn, and the process repeats.

A branch is considered ready to merge when the forge reports it as mergeable,
based on the forge and the repository configuration.
Override this with the 'spice.merge.ready.command' configuration option.

Branches are merged using the forge's merge API.
Override this with the 'spice.merge.command' configuration option.

If a branch becomes blocked and will not become ready without intervention,
or it takes too long to become ready, or otherwise fails to merge,
it is skipped and any branches stacked on it are also skipped.
Use --fail-fast to stop scheduling remaining merge queue work
after the first branch failure.


**Flags**

* `--method=METHOD` ([:material-wrench:{ .middle title="spice.merge.method" }](/cli/config.md#spicemergemethod)): Preferred merge method. One of 'merge', 'squash', and 'rebase'.
* `--ready-timeout=30m` ([:material-wrench:{ .middle title="spice.merge.ready.timeout" }](/cli/config.md#spicemergereadytimeout)): Max time to wait for merge readiness before each merge. 0 means check once.
* `--merge-timeout=2m` ([:material-wrench:{ .middle title="spice.merge.timeout" }](/cli/config.md#spicemergetimeout)): Max time to wait for merge completion after requesting merge.
* `--fail-fast`: Stop scheduling remaining merge queue work after the first branch failure.
* `--branch=NAME,...`: Branches to merge. May be repeated.

**Configuration**: [spice.merge.command](/cli/config.md#spicemergecommand), [spice.merge.method](/cli/config.md#spicemergemethod), [spice.merge.ready.command](/cli/config.md#spicemergereadycommand), [spice.merge.ready.timeout](/cli/config.md#spicemergereadytimeout), [spice.merge.timeout](/cli/config.md#spicemergetimeout)

### git-spice branch submit {#gs-branch-submit}

```
gs branch submit [flags]
gs branch s [flags]
gs bs [flags]
```

Submit a branch

A Change Request is created for the current branch,
or updated if it already exists.
Use the --branch flag to target a different branch.

For new Change Requests, a prompt will allow filling metadata.
Use the --title and --body flags to skip the prompt,
or --message-file PATH to read both from a text file.
Use --fill to populate them with the configured message command,
or from commit messages when no command is configured.
The --[no-]draft flag marks the CR as draft or not.
Use the 'spice.submit.draft' configuration option
to mark new CRs as drafts (or not) by default,
skipping the prompt.

For updating Change Requests,
use --[no-]draft to change its draft status.
Without the flag, the draft status is not changed.

Use --no-publish to push branches without creating CRs.
This has no effect if a branch already has an open CR.

Use --update-only to only update branches with existing CRs,
and skip those that would create new CRs.

Use --nav-comment=false to disable navigation comments in CRs,
or --nav-comment=multiple to post those comments
only if there are multiple CRs in the stack.

**Flags**

* `--[no-]fill` ([:material-wrench:{ .middle title="spice.message.fill" }](/cli/config.md#spicemessagefill)): Fill the message automatically.
* `-n`, `--dry-run`: Don't actually submit the stack
* `--[no-]draft`: Whether to mark change requests as drafts
* `--[no-]publish` ([:material-wrench:{ .middle title="spice.submit.publish" }](/cli/config.md#spicesubmitpublish)): Whether to create CRs for pushed branches. Defaults to true.
* `-w`, `--web` ([:material-wrench:{ .middle title="spice.submit.web" }](/cli/config.md#spicesubmitweb)): Open submitted changes in a web browser. Accepts an optional argument: 'true', 'false', 'created'.
* `--nav-comment=true` ([:material-wrench:{ .middle title="spice.submit.navigationComment" }](/cli/config.md#spicesubmitnavigationcomment)): Whether to add a navigation comment to the change request. Must be one of: true, false, multiple.
* `--force`: Force push, bypassing safety checks
* `--no-verify`: Bypass pre-push hooks when pushing to the remote. <span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.15.0](/changelog.md#v0.15.0)</span>
* `-u`, `--[no-]update-only`: Only update existing change requests, do not create new ones
* `-l`, `--label=LABEL,...`: Add labels to the change request. Pass multiple times or separate with commas.
* `-r`, `--reviewer=REVIEWER,...`: Add reviewers to the change request. Pass multiple times or separate with commas. <span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.21.0](/changelog.md#v0.21.0)</span>
* `-a`, `--assign=ASSIGNEE,...`: Assign the change request to these users. Pass multiple times or separate with commas. <span class="mdx-badge"><span class="mdx-badge__icon">:material-tag:{ title="Released in version" }</span><span class="mdx-badge__text">[v0.21.0](/changelog.md#v0.21.0)</span>
* `--no-web`: Alias for --web=false.
* `--title=TITLE`: Title of the change request
* `--body=BODY`: Body of the change request
* `--message-file=PATH`: Read a new CR's message from PATH. First line is the title; remaining text is the body.
* `--branch=NAME`: Branch to submit

**Configuration**: [spice.message.fill](/cli/config.md#spicemessagefill), [spice.message.fill.command](/cli/config.md#spicemessagefillcommand), [spice.submit.assignees](/cli/config.md#spicesubmitassignees), [spice.submit.draft](/cli/config.md#spicesubmitdraft), [spice.submit.labels](/cli/config.md#spicesubmitlabels), [spice.submit.labels.addWhen](/cli/config.md#spicesubmitlabelsaddwhen), [spice.submit.listTemplatesTimeout](/cli/config.md#spicesubmitlisttemplatestimeout), [spice.submit.navigationComment](/cli/config.md#spicesubmitnavigationcomment), [spice.submit.navigationComment.downstack](/cli/config.md#spicesubmitnavigationcommentdownstack), [spice.submit.navigationComment.trunkComparison](/cli/config.md#spicesubmitnavigationcommenttrunkcomparison), [spice.submit.navigationCommentStyle.layout](/cli/config.md#spicesubmitnavigationcommentstylelayout), [spice.submit.navigationCommentStyle.marker](/cli/config.md#spicesubmitnavigationcommentstylemarker), [spice.submit.navigationCommentStyle.trunkComparisonText](/cli/config.md#spicesubmitnavigationcommentstyletrunkcomparisontext), [spice.submit.navigationCommentSync](/cli/config.md#spicesubmitnavigationcommentsync), [spice.submit.publish](/cli/config.md#spicesubmitpublish), [spice.submit.reviewers](/cli/config.md#spicesubmitreviewers), [spice.submit.reviewers.addWhen](/cli/config.md#spicesubmitreviewersaddwhen), [spice.submit.skipRestackCheck](/cli/config.md#spicesubmitskiprestackcheck), [spice.submit.template](/cli/config.md#spicesubmittemplate), [spice.submit.web](/cli/config.md#spicesubmitweb)

## Commit

### git-spice commit create {#gs-commit-create}

```
gs commit create [flags]
gs commit c [flags]
gs cc [flags]
```

Create a new commit

Staged changes are committed to the current branch.
Branches upstack are restacked if necessary.
Use --no-restack to disable automatic restacking,
or the 'spice.commitCreate.restack' configuration option
to change the default.
Use this as a shortcut for 'git commit'
followed by 'gs upstack restack'.

An editor is opened to edit the commit message.
Use the -m/--message or -F/--file option to specify the message
without opening an editor.
Git hooks are run unless the --no-verify flag is given.

Use the -a/--all flag to stage all changes before committing.

Use the --fixup flag to create a new commit that will be merged
into another commit when run with 'git rebase --autosquash'.
See also, the 'gs commit fixup' command, which is preferable
when you want to apply changes to an older commit.

**Flags**

* `--[no-]fill` ([:material-wrench:{ .middle title="spice.message.fill" }](/cli/config.md#spicemessagefill)): Fill the message automatically.
* `-a`, `--all`: Stage all changes before committing.
* `--allow-empty`: Create a new commit even if it contains no changes.
* `--fixup=COMMIT`: Create a fixup commit. See also 'git-spice commit fixup'.
* `-m`, `--message=MSG`: Use the given message as the commit message. May be repeated to add multiple paragraphs.
* `-F`, `--message-file=FILE`: Read the commit message from the given file.
* `--no-verify`: Bypass pre-commit and commit-msg hooks.
* `--signoff` ([:material-wrench:{ .middle title="spice.commit.signoff" }](/cli/config.md#spicecommitsignoff)): Add Signed-off-by trailer to the commit message
* `--[no-]restack` ([:material-wrench:{ .middle title="spice.commitCreate.restack" }](/cli/config.md#spicecommitcreaterestack)): Whether to restack upstack branches.

**Configuration**: [spice.commit.signoff](/cli/config.md#spicecommitsignoff), [spice.commitCreate.restack](/cli/config.md#spicecommitcreaterestack), [spice.message.fill](/cli/config.md#spicemessagefill), [spice.message.fill.command](/cli/config.md#spicemessagefillcommand)

### git-spice commit amend {#gs-commit-amend}

```
gs commit amend [flags]
gs commit a [flags]
gs ca [flags]
```

Amend the current commit

Staged changes are amended into the topmost commit.
Branches upstack are restacked if necessary.
Use --no-restack to disable automatic restacking,
or the 'spice.commitAmend.restack' configuration option
to change the default.
This is a shortcut for 'git commit --amend'
followed by 'gs upstack restack'.

Use 'gs commit fixup' to amend commits
that are further downstack.

An editor is opened to edit the commit message
unless the --no-edit flag is given.
Use the -m/--message or -F/--file option
to specify the message without opening an editor.
Git hooks are run unless the --no-verify flag is given.

Use the -a/--all flag to stage all changes before committing.

To prevent accidental amends on the trunk branch,
a prompt will require confirmation when amending on trunk.
The --no-prompt flag can be used to skip this prompt in scripts.

**Flags**

* `--[no-]fill` ([:material-wrench:{ .middle title="spice.message.fill" }](/cli/config.md#spicemessagefill)): Fill the message automatically.
* `-a`, `--all`: Stage all changes before committing.
* `--allow-empty`: Create a commit even if it contains no changes.
* `-m`, `--message=MSG`: Use the given message as the commit message. May be repeated to add multiple paragraphs.
* `-F`, `--message-file=FILE`: Read the commit message from the given file.
* `--no-edit`: Don't edit the commit message
* `--no-verify`: Bypass pre-commit and commit-msg hooks.
* `--signoff` ([:material-wrench:{ .middle title="spice.commit.signoff" }](/cli/config.md#spicecommitsignoff)): Add Signed-off-by trailer to the commit message
* `--[no-]restack` ([:material-wrench:{ .middle title="spice.commitAmend.restack" }](/cli/config.md#spicecommitamendrestack)): Whether to restack upstack branches.

**Configuration**: [spice.branchCreate.generatedBranchNameLimit](/cli/config.md#spicebranchcreategeneratedbranchnamelimit), [spice.branchCreate.prefix](/cli/config.md#spicebranchcreateprefix), [spice.commit.signoff](/cli/config.md#spicecommitsignoff), [spice.commitAmend.restack](/cli/config.md#spicecommitamendrestack), [spice.message.fill](/cli/config.md#spicemessagefill), [spice.message.fill.command](/cli/config.md#spicemessagefillcommand)

### git-spice commit split {#gs-commit-split}

```
gs commit split [flags]
gs commit sp [flags]
gs csp [flags]
```

Split the current commit

Interactively select hunks from the current commit
to split into new commits below it.
Branches upstack are restacked as needed.
Use --no-restack to disable automatic restacking,
or the 'spice.commitSplit.restack' configuration option
to change the default.

**Flags**

* `-m`, `--message=MSG`: Use the given message as the commit message.
* `-F`, `--message-file=FILE`: Read the commit message from the given file.
* `--no-verify`: Bypass pre-commit and commit-msg hooks.
* `--[no-]restack` ([:material-wrench:{ .middle title="spice.commitSplit.restack" }](/cli/config.md#spicecommitsplitrestack)): Whether to restack upstack branches.

**Configuration**: [spice.commitSplit.restack](/cli/config.md#spicecommitsplitrestack)

### git-spice commit fixup {#gs-commit-fixup}

```
gs commit fixup [<commit>] [flags]
gs commit f [<commit>] [flags]
gs cf [<commit>] [flags]
```

<span class="mdx-badge mdx-badge--experiment"><span class="mdx-badge__icon">:material-test-tube:{ title="Experimental" }</span><span class="mdx-badge__text">[commitFixup](/cli/experiments.md#commitfixup)</span></span>

Fixup a commit below the current commit

Apply staged uncommited changes to another commit
down the stack, and restack the rest of the stack on top of it.
Use --no-restack to disable automatic restacking,
or the 'spice.commitFixup.restack' configuration option
to change the default.

If a commit is not specified, a prompt is shown to select one.
If the commit is specified,
it must be reachable from the current commit,
(i.e. it must be down the stack).

If it's not possible to apply the staged changes to the commit
without causing a conflict, the command will fail.

This command requires at least Git 2.45.

**Arguments**

* `commit`: The commit to fixup. Must be reachable from the HEAD commit.

**Flags**

* `-e`, `--edit`: Open an editor to modify the commit message.
* `--no-verify`: Bypass commit-msg hooks.
* `--[no-]restack` ([:material-wrench:{ .middle title="spice.commitFixup.restack" }](/cli/config.md#spicecommitfixuprestack)): Whether to restack upstack branches.

**Configuration**: [spice.commitFixup.restack](/cli/config.md#spicecommitfixuprestack)

### git-spice commit pick {#gs-commit-pick}

```
gs commit pick [<commit>] [flags]
gs commit p [<commit>] [flags]
gs cp [<commit>] [flags]
```

<span class="mdx-badge mdx-badge--experiment"><span class="mdx-badge__icon">:material-test-tube:{ title="Experimental" }</span><span class="mdx-badge__text">[commitPick](/cli/experiments.md#commitpick)</span></span>

Cherry-pick a commit

Apply the changes introduced by a commit to the current branch
and restack the upstack branches.
Use --no-restack to disable automatic restacking,
or the 'spice.commitPick.restack' configuration option
to change the default.

If a commit is not specified, a prompt will allow picking
from commits of upstack branches of the current branch.
Use the --from option to pick a commit from a different branch
or its upstack.

If it's not possible to cherry-pick the requested commit
without causing a conflict, the command will fail.
If the requested commit is a merge commit,
the command will fail.

This command requires at least Git 2.45.

**Arguments**

* `commit`: Commit to cherry-pick

**Flags**

* `--[no-]restack` ([:material-wrench:{ .middle title="spice.commitPick.restack" }](/cli/config.md#spicecommitpickrestack)): Whether to restack upstack branches.
* `--from=NAME`: Branch whose upstack commits will be considered.

**Configuration**: [spice.commitPick.restack](/cli/config.md#spicecommitpickrestack)

## Review

### git-spice review comment {#gs-review-comment}

```
gs review comment <file[:line[-end]]> [flags]
```

Draft or post a review comment

Adds a review comment to the change request
for the current branch.
The anchor controls the comment scope:

  file.go:42       anchored to that line
  file.go:42-50    anchored to that line range
  file.go          anchored to the file

Comments are saved as local drafts by default.
Use --no-draft to post immediately.

If no message is given with -m, an editor is opened.

**Arguments**

* `file[:line[-end]]`: Comment anchor: file.go, file.go:42, or file.go:42-50.

**Flags**

* `-m`, `--message=MSG`: Comment body. Opens editor if not provided.
* `--[no-]draft` ([:material-wrench:{ .middle title="spice.reviewComment.draft" }](/cli/config.md#spicereviewcommentdraft)): Whether to save the comment as a local draft or post it.
* `-b`, `--branch=BRANCH`: Branch to comment on. Defaults to the current branch.

**Configuration**: [spice.reviewComment.draft](/cli/config.md#spicereviewcommentdraft)

### git-spice review reply {#gs-review-reply}

```
gs review reply <thread-id> [flags]
```

Draft or post a reply to a review thread

Replies to a review thread on the change request
for the current branch.

Replies are saved as local drafts by default.
Use --no-draft to post immediately.

If no message is given with -m, an editor is opened.

**Arguments**

* `thread-id`: Thread ID to reply to.

**Flags**

* `-m`, `--message=MSG`: Reply body. Opens editor if not provided.
* `--[no-]draft` ([:material-wrench:{ .middle title="spice.reviewComment.draft" }](/cli/config.md#spicereviewcommentdraft)): Whether to save the reply as a local draft or post it.
* `-b`, `--branch=BRANCH`: Branch containing the thread. Defaults to the current branch.

**Configuration**: [spice.reviewComment.draft](/cli/config.md#spicereviewcommentdraft)

### git-spice review publish {#gs-review-publish}

```
gs review publish [flags]
```

Publish draft comments as a review

Publishes all draft comments for the current branch
as a single review on the change request.

Use --approve or --request-changes
to set the review event type.
Defaults to a comment-only review.

Use --body to add an overall review body.

**Flags**

* `--body=BODY`: Overall review body.
* `--approve`: Mark the review as approved.
* `--request-changes`: Mark the review as requesting changes.
* `-b`, `--branch=BRANCH`: Branch whose draft comments to publish. Defaults to the current branch.

### git-spice review list {#gs-review-list}

```
gs review list [flags]
gs review ls [flags]
```

List review comments

Lists comments on the change request
associated with the current branch.
Use --branch to target a different branch.

Draft comments are identified by a branch-local integer.

Use --draft-only to show only draft comments.
Use --unresolved to show only unresolved comments.

With --json, prints output to stdout
as a stream of JSON objects.

**Flags**

* `-b`, `--branch=BRANCH`: Branch to list comments for. Defaults to the current branch.
* `--draft-only`: Show only draft comments.
* `--unresolved`: Show only unresolved comments.
* `--json`: Write to stdout as a stream of JSON objects.

### git-spice review edit {#gs-review-edit}

```
gs review edit <id> [flags]
```

Edit a draft comment

Edits a local draft comment.

Use 'gs review list --draft-only'
to find the branch-local draft ID.

If no message is given with -m, an editor is opened
with the current comment body pre-filled.

**Arguments**

* `id`: Draft comment ID to edit.

**Flags**

* `-m`, `--message=MSG`: New comment body. Opens editor if not provided.
* `-b`, `--branch=BRANCH`: Branch containing the draft. Defaults to the current branch.

### git-spice review delete {#gs-review-delete}

```
gs review delete <draft> ... [flags]
gs review rm <draft> ... [flags]
```

Delete draft comments

Deletes one or more local draft comments.

Use 'gs review list --draft-only'
to find the branch-local draft IDs.

**Arguments**

* `draft`: Draft comment IDs to delete.

**Flags**

* `-b`, `--branch=BRANCH`: Branch containing the drafts. Defaults to the current branch.

### git-spice review resolve {#gs-review-resolve}

```
gs review resolve <thread-id> [flags]
```

Resolve a review thread

Resolves a review thread on the change request
for the current branch.

The thread ID is shown in 'gs review list'.

**Arguments**

* `thread-id`: Thread ID to resolve.

**Flags**

* `-b`, `--branch=BRANCH`: Branch containing the thread. Defaults to the current branch.

### git-spice review reopen {#gs-review-reopen}

```
gs review reopen <thread-id> [flags]
```

Reopen a resolved review thread

Reopens a resolved review thread on the change request
for the current branch.

The thread ID is shown in 'gs review list'.

**Arguments**

* `thread-id`: Thread ID to reopen.

**Flags**

* `-b`, `--branch=BRANCH`: Branch containing the thread. Defaults to the current branch.

## Rebase

### git-spice rebase continue {#gs-rebase-continue}

```
gs rebase continue [flags]
gs rebase c [flags]
gs rbc [flags]
```

Continue an interrupted operation

Continues an ongoing git-spice operation interrupted by
a git rebase after all conflicts have been resolved.
For example, if 'gs upstack restack' gets interrupted
because a conflict arises during the rebase,
you can resolve the conflict and run 'gs rebase continue'
(or its shorthand 'gs rbc') to continue the operation.

The command can be used in place of 'git rebase --continue'
even if a git-spice operation is not currently in progress.

Use the --no-edit flag to continue without opening an editor.
Make --no-edit the default by setting 'spice.rebaseContinue.edit' to false
and use --edit to override it.

**Flags**

* `--[no-]edit` ([:material-wrench:{ .middle title="spice.rebaseContinue.edit" }](/cli/config.md#spicerebasecontinueedit)): Whether to open an editor to edit the commit message.

**Configuration**: [spice.rebaseContinue.edit](/cli/config.md#spicerebasecontinueedit)

### git-spice rebase abort {#gs-rebase-abort}

```
gs rebase abort
gs rebase a
gs rba
```

Abort an operation

Cancels an ongoing git-spice operation that was interrupted by
a git rebase.
For example, if 'gs upstack restack' encounters a conflict,
cancel the operation with 'gs rebase abort'
(or its shorthand 'gs rba'),
going back to the state before the rebase.

The command can be used in place of 'git rebase --abort'
even if a git-spice operation is not currently in progress.

## Navigation

### git-spice up {#gs-up}

```
gs up [<n>] [flags]
gs u [<n>] [flags]
```

Move up one branch

Checks out the branch above the current one.
If there are multiple branches with the current branch as base,
a prompt will allow picking between them.
Use the -n flag to print the branch without checking it out.

**Arguments**

* `n`: Number of branches to move up.

**Flags**

* `-n`, `--dry-run`: Print the target branch without checking it out
* `--detach`: Detach HEAD after checking out

**Configuration**: [spice.checkout.verbose](/cli/config.md#spicecheckoutverbose)

### git-spice down {#gs-down}

```
gs down [<n>] [flags]
gs d [<n>] [flags]
```

Move down one branch

Checks out the branch below the current branch.
If the current branch is at the bottom of the stack,
checks out the trunk branch.
Use the -n flag to print the branch without checking it out.

**Arguments**

* `n`: Number of branches to move up.

**Flags**

* `-n`, `--dry-run`: Print the target branch without checking it out
* `--detach`: Detach HEAD after checking out

**Configuration**: [spice.checkout.verbose](/cli/config.md#spicecheckoutverbose)

### git-spice top {#gs-top}

```
gs top [flags]
gs U [flags]
```

Move to the top of the stack

Checks out the top-most branch in the current branch's stack.
If there are multiple possible top-most branches,
a prompt will ask you to pick one.
Use the -n flag to print the branch without checking it out.

**Flags**

* `-n`, `--dry-run`: Print the target branch without checking it out
* `--detach`: Detach HEAD after checking out

**Configuration**: [spice.checkout.verbose](/cli/config.md#spicecheckoutverbose)

### git-spice bottom {#gs-bottom}

```
gs bottom [flags]
gs D [flags]
```

Move to the bottom of the stack

Checks out the bottom-most branch in the current branch's stack.
Does nothing if already on the bottom-most branch,
and returns an error if on trunk.

Use -n to print the branch name to stdout
without checking it out.

**Flags**

* `-n`, `--dry-run`: Print the target branch without checking it out
* `--detach`: Detach HEAD after checking out

**Configuration**: [spice.checkout.verbose](/cli/config.md#spicecheckoutverbose)

### git-spice trunk {#gs-trunk}

```
gs trunk [flags]
```

Move to the trunk branch

**Flags**

* `-n`, `--dry-run`: Print the target branch without checking it out
* `--detach`: Detach HEAD after checking out

**Configuration**: [spice.checkout.verbose](/cli/config.md#spicecheckoutverbose)

## git-spice version {#gs-version}

```
gs version [flags]
```

Print version information and quit

**Flags**

* `--short`: Print only the version number.

