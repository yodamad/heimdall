# Heimdall

A CLI to help with your git directories (for now 😉).

Based on the myth of the Nordic God, [Heimdall](https://en.wikipedia.org/wiki/Heimdall), the CLI is here to ease with your multiple Git repositories.

For now, Heimdall has 5 main commands :

- [Git-info](https://yodamad.github.io/heimdall/git-info) to help you manage all your git repositories and now their current branch, if they have some local changes or if they are behind the remote repository
- [Git-clone](https://yodamad.github.io/heimdall/git-clone) to clone a git repository or all repositories of a group (in GitHub or GitLab) and keep the same path
- [Good-morning](https://yodamad.github.io/heimdall/good-morning) to run your morning routine on all your git repositories (like `git pull` or `git status` for example)
- [Credentials](https://yodamad.github.io/heimdall/credentials) to check the tokens of your platforms against their API and update the ones which are missing or expired, stored in the keyring of your system
- [Env-info](https://yodamad.github.io/heimdall/env-info) to display useful information about your environment (like kubectl contexts, helm repositories, docker contexts...)

Run without any command, `heimdall` opens a [TUI](https://yodamad.github.io/heimdall/tui) to navigate through your git repositories, see their state and run actions (fetch, pull, morning routine, any command) on one or several of them.

The complete documentation can be found on the dedicated [docsite](https://yodamad.github.io/heimdall/) and here is a quick demo of the interactive mode ⤵️

![Simple demo](site/docs/assets/heimdall-git-info-demo.gif)

## How to install

__*On MacOS:*__

Heimdall is available through `brew`

```bash
brew tap yodamad/tools
brew install heimdall
```

__*On Linux:*__ ⚠️ Use it at your own risk *for now* ⚠️

There are available on [Release page](https://github.com/yodamad/heimdall/releases) but not well tested to be honest

__*On Windows:*__ ❌ Not available for now, some compatibilities problems.

## Working on Heimdall with Claude Code

Starting a Claude Code session here runs `.claude/hooks/session-start.sh`. It
uses [mise](https://mise.jdx.dev) to install a pinned, checksummed
[pollen](https://github.com/groupbees/pollen), which deploys the shared review
agents that `pollen.yaml` pins from
[jedicouncil/TheJedis](https://gitlab.com/jedicouncil/TheJedis) into `.claude/`.
Nothing it deploys is committed.

So on your machine, each new session (not a resumed one) needs the network: the
first downloads the pollen binary into mise's data directory, and every one
fetches TheJedis from GitLab at the pinned commit, which takes a couple of
seconds.

Without mise, or offline, the session starts as usual and says in one line that
the agents were not deployed, or not refreshed if an earlier session left a
copy. The agents expect the `forge` wrapper from that same project in
`~/.claude/bin`; its README says how to install it.
