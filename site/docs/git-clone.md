# Git clone : `git-clone` or `gc`

`git-clone` command clone the given URL into a directory that has the same path. 

For example, if you want to clone `https://github.com/yodamad/heimdall`, it will be cloned into `<work_dir>/yodamad/heimdall`.

Several options are available to customize the created path and [global flags](flags.md) are also available.

![Demo](./assets/heimdall-git-clone-demo.gif)

## Available options

![Options](./assets/heimdall-git-clone-help.gif)

### Clone a group: `--clone-group` or `g`

With this option, Heimdall will clone all repositories from the given group.

For example, running `heimdall git-clone -g https://github.com/yodamad-actions` will clone into `<work_dir>/yodamad-actions/`.

![Clone group](./assets/heimdall-git-clone-group.gif)

By default the repositories are cloned one after the other, and each line is numbered so that a group of forty is not a silent wait :

```
📦 37 repositories to clone
🧬 [1/37] Cloning https://github.com/yodamad-actions/first...
✅ [1/37] https://github.com/yodamad-actions/first cloned
...
🏁 36 cloned, 1 failed
```

The summary at the end counts what really was cloned : a repository which could not be is counted as failed, and said so on its own line.

With [`--verbose`](flags.md), the progress of git itself (counting and compressing objects) is displayed too. Cloning a single repository prints what it always printed, without any numbering.

With GitHub, the URL can also be the one of a user account (`https://github.com/<user>`). Your own private repositories are included.

Running the command again only clones what is missing : a repository already there is skipped, not updated. Use [`good-morning`](good-morning.md) to pull them.

| Flag (with `-g`) | Effect |
|------|--------|
| `--jobs N` | Clone `N` repositories at once, 1 by default |
| `--exclude a,owner/b` | Leave these repositories out : neither cloned nor synced |
| `--max-size MB` | GitHub only. Don't clone repositories bigger than this |
| `--sync-forks` | GitHub only. Sync the default branch of each fork with its upstream. **This modifies your forks on GitHub** |

### Include hostname: `--include-hostname` or `i`

Enabling this option will keep in the path created the hostname of the URL to be cloned, removing the suffix from it.

For example, running `heimdall git-clone -i https://github.com/yodamad/heimdall` will clone into `<work_dir>/github/yodamad/heimdall`.

![Demo](./assets/heimdall-git-clone-demo-i.gif)

### Keep hostname suffix: `--keep-hostname-suffix` or `k`

Enabling this option will keep in the suffix of the hostname of the URL to be cloned.

For example, running `heimdall git-clone -i -k https://github.com/yodamad/heimdall` will clone into `<work_dir>/github.com/yodamad/heimdall`.

!!!warning
    The option will be ignored if the `--include-hostname` option is not set

![Demo](./assets/heimdall-git-clone-demo-k.gif)