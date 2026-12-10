# TUI : `heimdall` or `tui`

Running `heimdall` without any command (or `heimdall tui`, `heimdall ui`) opens a full screen interface to navigate through your git repositories, see their state and run actions on one or several of them.

```bash
heimdall -w ~/work
```

![TUI demo](./assets/heimdall-tui-demo.gif)

The list shows the repositories found in the [work directory](flags.md#work-directory----work-dir-or--w) as the tree of the folders they are in, like a file navigator : each folder lists its folders, then its repositories, the ones needing attention first. A folder holding nothing but another folder shares its line with it. Next to it are the details of the current repository : what state it is in and what you can do about it, the output of the last commands run on it, its changed files, its incoming and not pushed commits, its branches and its last commits.

On a terminal less than 80 columns wide, the list and the details are displayed one at a time : ++tab++ goes from one to the other.

## Reading the list

Above the list, the header tells how many repositories are in each state, and the colored band below it shows the share of each of them, the most urgent on the left. On the right is the directory Heimdall is looking in or, while actions are running, how many of them are done. On a terminal showing no colors, the name of Heimdall, that count and the notices at the bottom of the screen are written between brackets.

Each repository is listed with the branch it is on, when there is room for it, and its state. A `WT` column counts the [worktrees](#worktrees) it has besides the folder it is listed by, lit when some of them can be removed with ++w++.

The state of each repository is written in plain words on its right, in a color telling how urgent it is.

| Color | State |
|---|---|
| Red | Diverged from origin, or the repository can't be read |
| Orange | Behind origin |
| Yellow | Local changes |
| Teal | Commits not pushed |
| Green | Up to date |
| Grey | Nothing to do, but it can't be told to be up to date : no remote, branch not on origin, or last fetch more than a day old |

These colors come in a light and a dark set, see [Theme](#theme).

While an action is running on a repository, its state is replaced by what is being done. Then the result of the action is displayed instead, until the next one.

The line at the bottom of the screen always shows the last thing Heimdall did, so that a run on many repositories is never silent : the header keeps the count of how many are done, the bottom line says what just happened. Press ++shift+l++ for the whole history.

!!!info "No network at startup"
    To be displayed quickly, the list is built from local information only, so what it knows about origin dates from the last fetch. When this fetch is more than a day old, the details tell its age : press ++f++ to check origin.

The other commands (`git-info`, `git-clone`, `good-morning`, `env-info`) are still available for a non-interactive usage.

## Navigation

| Key | Action |
|---|---|
| ++up++ / ++down++ or ++j++ / ++k++ | Move |
| ++g++ / ++shift+g++ or ++home++ / ++end++ | First / last repository |
| ++page-up++ / ++page-down++ | Previous / next page |
| ++tab++ | Go to the details, ++tab++ again to go back |
| ++enter++ | Collapse / expand the folder |
| ++left++ or ++h++ | Collapse the folder, or go to the folder the line is in |
| ++right++ or ++l++ | Expand the folder, or go into it |
| ++z++ | Collapse / expand all the folders |
| ++slash++ | Filter repositories by path |
| ++esc++ | Clear the filter, then the selection |
| ++t++ | Switch between the light and the dark [theme](#theme) |
| ++question++ | The keys, grouped by what they are for, in two columns when the terminal is wide enough. Any key goes back, or ++esc++ when the terminal is too short for the whole page, which then scrolls like the list |
| ++q++ | Quit |

## Where to look

Heimdall starts looking where it was told to: the `-w` flag, else the [`work_dir`](config.md) of the configuration file, else the current directory, down to the number of levels of [`-d`](#search-depth-depth-or-d). Both can be changed without leaving the TUI, and the header says where it is looking and how deep.

| Key | Action |
|---|---|
| ++d++ | Look in another folder. The prompt starts from the folder under the cursor, so going into one of the listed folders is ++d++ ++enter++. A folder which does not exist is refused, and the prompt stays up so the path can be fixed |
| ++plus++ / ++minus++ | Look one level deeper / less deep, between 1 and 10 |

Looking elsewhere drops the whole list and builds it again, so it is refused while an action is still running: wait for it, or press ++q++ and start again.

!!!info "For the session only"
    Neither key writes anything: the configuration file is left alone, and the next start reads `work_dir` and `-d` again. Set `work_dir` in the [configuration file](config.md) to always start somewhere else.

## Theme

Heimdall is drawn in one of two themes, a dark one and a light one. It paints its own background and writes in its own ink, so a theme is the theme you see whatever your terminal is set to: the light one is light on a dark terminal, and the dark one is dark on a light terminal. Both tell the same things in the same colors, brightly on the dark surface and darkened on the light one.

From the list, as ++d++ and ++plus++ / ++minus++ are, ++t++ switches to the other and the line at the bottom of the screen says which one is now in use. It writes nothing : set [`theme`](config.md#theme) in the configuration file to always start in one of them.

At startup Heimdall reads the background of your terminal and starts in the theme which matches it, so that it blends in rather than sitting on your terminal as a block of the wrong color. A terminal which does not answer is taken to be dark. That choice decides only which theme you start in, not whether the colors can be read: both themes bring their own background and their own ink with them.

!!!warning "A painted background is not transparent"
    Heimdall fills the screen, so a translucent terminal shows nothing through while it is open. Use [`--no-color`](flags.md#no-color-mode-no-color-or-n) if you would rather keep it.

Without colors there is no theme to switch: ++t++ says so and changes nothing. That is the case with [`--no-color`](flags.md#no-color-mode-no-color-or-n), with `NO_COLOR` or `CLICOLOR=0` set, and on a terminal which takes no color, such as `TERM=dumb` or plain `TERM=xterm`.

## Selection

Actions are run on the selected repositories or, if none is selected, on the current one. With the cursor on a folder, they are run on all its repositories, the ones of the folders it holds included.

A collapsed folder tells what its repositories need, and the details list them all by state, the ones needing attention first. When the list is scrolled, its first line tells the whole path of the folder the next ones are in.

| Key | Action |
|---|---|
| ++space++ | Select / unselect the current repository, or all the ones of the current folder |
| ++a++ | Select / unselect all the displayed repositories |
| ++u++ | Select the repositories which can be pulled |

## Actions

A confirmation is asked before pulling or running commands on several repositories.

| Key | Action |
|---|---|
| ++r++ | Refresh local status |
| ++f++ | `git fetch` |
| ++p++ | `git pull`, skipped for repositories with local changes |
| ++w++ | Remove the [unused worktrees](#worktrees) |
| ++m++ | Run the morning routine defined in the [configuration file](config.md) |
| ++exclam++ | Run a command |
| ++c++ | Open the [credentials](#credentials) screen |
| ++shift+l++ | Show the [activity log](#activity) |

## Credentials

Press ++c++ to open the credentials screen. It shows one line per platform of the [configuration file](config.md) : where its token comes from (the keyring, an environment variable or the file itself, never the token) and the verdict of its API : valid, expiring, rejected, no token...

!!!info "Nothing is checked until you ask"
    Consistent with the no network at startup promise above, no credential is checked when Heimdall starts. The platforms are checked when you open this screen with ++c++, and again with ++r++.

| Key | Action |
|---|---|
| ++up++ / ++down++ or ++j++ / ++k++ | Move |
| ++space++ | Select / unselect a platform |
| ++a++ | Select / unselect all the platforms |
| ++enter++ | Update the credential of the selected platforms, or of the current one when none is selected |
| ++r++ | Check the platforms again |
| ++esc++ | Back to the list |

Updating asks for the name of a keyring entry, then for the secret, which is never displayed. Several selected platforms share one entry, so that a token used by several of them is rotated once. The same operations, and more, are available from the command line with [credentials](credentials.md).

When a fetch or a pull fails because of a credential, the message tells which platform and what is wrong (token, SSH key or passphrase), and offers ++c++ to fix it, with this platform already selected.

## Activity

Fetching or pulling forty repositories takes a while, and only six of them run at a time. To tell what is going on, Heimdall keeps what it did and shows it in three places : the last line is always at the bottom of the screen, a panel takes over while an action runs on several repositories, and ++shift+l++ opens the whole history, newest at the bottom.

### While a run is going on

One line cannot say much about forty repositories, so a panel docks under the list for the length of the run. Its top edge is the progress of the run, read as the band under the header : how many repositories are done, how many hold one of the six workers, and how many wait for one. Under it :

- how far along the run is, how many repositories are running and queued, how many have failed and how long it has been going on,
- one line per repository being worked on, each with the last thing git said about it, which is where the percentages of a long clone or pull are seen,
- the failures of this run, marked with a `✖`, so that the one repository which asked for a password is not lost among the thirty-nine which went fine.

The panel takes its lines from the list, never more than half of the pane, and goes away once the run is over. On a short terminal there is no room for it : the count stays in the header and the last line at the bottom of the screen.

### The whole history

| Key | Action |
|---|---|
| ++shift+l++ | Show the activity, ++esc++ or ++shift+l++ again to go back |
| ++up++ / ++down++ or ++j++ / ++k++, ++page-up++ / ++page-down++ | Scroll |
| ++shift+g++ or ++end++ | Follow the last lines again, after scrolling away |

Each line tells when it happened, which repository it is about and what happened, warnings and errors being marked with a `⚠` and a `✖` so that they are told apart with `--no-color` too. The details of a repository end with a **Recent activity** section listing the last lines about it alone.

!!!info "More detail with `-v`"
    Reading the local status of a repository happens for all of them at startup and again after every action, so those lines are only shown with the [`--verbose` flag](flags.md). The same lines are always written to the log file, whatever the flags : see [`--log-dir`](flags.md).

## Branches

When a repository has several local branches, the details list them : the one the repository is on first, marked with a star, then the most recently committed ones. Each tells where it stands compared to origin and how old its last commit is, so that work left on a branch which was never pushed is not forgotten.

Press ++tab++ to go to the details, then :

| Key | Action |
|---|---|
| ++up++ / ++down++ or ++j++ / ++k++ | Choose a branch, or scroll the details when there is only one |
| ++enter++ | Switch to the chosen branch with `git switch` |
| ++page-up++ / ++page-down++ | Scroll the details |
| ++tab++ or ++esc++ | Go back to the list |

When git refuses to switch, because of local changes for instance, the details tell why.

## Worktrees

A repository can have several working trees, one folder per branch, added with `git worktree add`. They pile up easily : a branch is finished, pushed and deleted, and its folder stays. The details of a repository say how many it has besides the folder Heimdall lists it by, and a **Worktrees** section tells, for each one, which branch it is on, where its folder is and what it holds :

| What the line says | What it means |
|---|---|
| `nothing kept here` | Clean, and every commit it holds is kept on another branch, a tag or a remote |
| `2 changed` | Uncommitted changes |
| `3 commits of its own` | Commits no other branch, tag nor remote holds : they would be lost |
| `folder gone` | Its folder was deleted by hand, only git's bookkeeping is left |
| `locked` | Someone locked it with `git worktree lock` |
| `main worktree` | The main working tree, which git cannot remove. Only listed when Heimdall lists the repository by one of its linked worktrees |

The ones nothing would be lost from are marked with a `-` and counted above, and ++w++ removes them : the clean ones with `git worktree remove`, and the ones whose folder is gone with `git worktree prune`. Everything else is left alone, whatever is selected.

!!!warning "A worktree is a folder on disk"
    ++w++ always asks for a confirmation, even for a single worktree, and the count it asks about is what the last status read knew. Press ++r++ first if something may have changed since. What was removed is named in the [activity log](#activity), and when git refuses one all the same, what it said is shown on the repository.

## Available options

### Search depth: `--depth` or `-d`

By default, it searches no more than 3 levels of subdirectories, you can override this with the `-d` flag of the `tui` command.

```bash
heimdall tui -d 5
```

Once the TUI is up, ++plus++ and ++minus++ change the depth without restarting, see [Where to look](#where-to-look).

### Global flags

The [global flags](flags.md) are available too. With `--no-color`, the states are told by their text only and the colored band is not displayed. Without colors, whether asked by `--no-color` or `NO_COLOR`, or because the terminal shows none, the cursor is a `>` at the start of its line.
