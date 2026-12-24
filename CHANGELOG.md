# Changelog

All notable changes to gitswitch are documented here.
Format: `[version] — date — summary`

---

## [Unreleased]

### Bug Fixes
- **Deleting your last profile no longer makes it reappear on the next launch** — both the UI and CLI now clear your global git identity (including duplicate entries in `.gitconfig`), clear stale repo pins, and stop re-importing your git config on startup.
- **Deleting your last profile now warns you before pausing commits** — a plain-English warning with a toggleable technical view (`a` in the UI, `?` in the CLI, or `-y` / `--yes` to skip) explains that git won't guess a fallback name from your OS (`user.useConfigOnly = true`, which `gitswitch uninstall` cleans up if gitswitch set it).
- **Profile mistakes are caught cleanly before leaving the form** — invalid GitHub usernames (such as names with spaces) are now rejected up front, edit errors show inline instead of discarding your changes, and `gh auth status` parsing ignores failed-login lines and Windows line endings.

## [v0.7.0] — 2026-12-23

### What's New
- **A simpler Utilities and Settings screen** — you now see just the essentials (auto-switching, the wrong-author commit guard, and the colour theme), and press `a` to reveal every control; press `a` again to tuck them away, and gitswitch remembers which view you prefer.
- **Choose your editor when you click Edit** — gitswitch now asks which editor to open your config file in, listing the ones installed on your computer (such as `edit`, `nano`, `micro`, `vim` or VS Code) plus your `$VISUAL` / `$EDITOR` if set; if only one is available it just opens.

### Bug Fixes
- **Hovering over an editor in the Edit picker now highlights it** — the pointer used to be ignored there, and clicking a row in a long, scrolled list could open the wrong editor.
- **The arcade-mode command is a proper secret now** — `gitswitch pacman` no longer shows up in `--help`, tab completion or the docs.
- **Editors that need extra options now open properly** — setting `$EDITOR` to something like `code --wait` used to fail because the whole text was treated as one program name.

### Under the Hood
- **Smoother animations** — motion now runs at 60 frames a second (up from 30), the launch shine glides across the title letter by letter instead of jumping, and the glow on a freshly switched profile fades out instead of blinking (set `GITSWITCH_REDUCE_MOTION=1` to turn decorative motion off).
- **Moved to the next generation of the terminal UI toolkit** — gitswitch now runs on Bubble Tea v2, which draws only what changed on screen, so animations and mouse hover feel smoother and flicker less (nothing looks or behaves differently).

## [v0.6.1] — 2026-12-16

### Bug Fixes
- **SSH keys in a folder with a space in its name now work** — if your key lived somewhere like `~/my keys/id_work`, every push over SSH failed even though switching profiles said it succeeded; the path is now written the way git expects, so the key is found.
- **Pinning a repo no longer changes your GitHub CLI account everywhere** — `gitswitch pin` used to flip the one account `gh` uses on your whole machine, so another repo or terminal could suddenly run `gh` commands as the wrong person; now only the pinned repo uses its account (pins rely on Session Isolation, which `pin` turns on for you).
- **The commit guard now tells you when it isn't protecting a repo** — a repo that brings its own hooks folder (Husky does this) quietly switches the guard off there, yet `guard status` still said "active"; `guard status` and `doctor` now warn you about that repo (the docs explain it too).
- **Profiles with bad details are refused when you add them** — an email that isn't an email, a blank name, or an SSH key file that doesn't exist used to be accepted and cause confusing errors later; you now get a clear message right away, in both `gitswitch add` and the add/edit form.
- **You can no longer name a profile after a gitswitch command** — a profile called `shell` or `list` could never be switched to, because `gitswitch shell` runs setup instead; those names are now refused with a suggestion to pick another.
- **Removing the profile you're currently using no longer leaves it behind** — its name, email and SSH key used to stay in your global git settings, so new commits kept using an account you'd just deleted; they're now cleared and gitswitch tells you to switch to another profile.
- **`gitswitch add` can replace an existing profile** — it still refuses a nickname that's already taken, but now tells you to add `--force` to overwrite it instead of making you remove and re-add.
- **`gitswitch reauthor` is no longer thrown by untracked files** — a stray new file in your folder used to make it refuse with "not clean"; only uncommitted changes to files git already tracks now block it.
- **`gitswitch reauthor` handles empty commits and failures safely** — an empty commit in the range used to make it fail partway, and a failure left your repo stuck mid-rebase; empty commits are now rewritten like any other, and if anything goes wrong your history is put back exactly as it was.

## [v0.6.0] — 2026-11-13

### What's New
- **The app now fits any terminal window** — every screen tightens to fit a small window instead of running off the edge or wrapping (works down to 44 columns × 12 rows; anything smaller shows a short notice).
- **A clearer first-run setup** — setup shows which step you're on, checks for git and the GitHub CLI up front, ticks off what it scans as it goes, and finishes with a "try next" screen.
- **Updates go through Homebrew when Homebrew installed gitswitch** — `gitswitch upgrade` and the in-app update prompt now run `brew upgrade` for you rather than downloading a second copy beside it (installs made with the install script still update themselves).
- **Beta builds on Homebrew** — `gitswitch beta` and `gitswitch stable` now swap between two formulae in the same tap, so Homebrew keeps handling updates on either channel (`aksisonline/tap/gitswitch` and `aksisonline/tap/gitswitch-beta`).
- **`gitswitch --version`** — prints the installed version instantly and offline (`-v` and `--v` work too).
- **`gitswitch version` tells you more** — it now shows your channel and how gitswitch is updated, and `--json` prints the same for scripts.
- **Help that's easier to read** — `gitswitch --help` lists commands in the order you need them with examples, and every command's `--help` shows its own flags and examples.
- **Flags mean the same thing everywhere** — `--json`, `--yes`, `--dry-run` and `--quiet` behave identically on every command that has them (`upgrade`, `beta` and `stable` gained `--dry-run` to preview exactly what they would run).
- **Friendlier mistakes** — a wrong argument now says what was expected and points to that command's help, and a mistyped command or nickname gets a "did you mean…?" (usage errors exit with status 2).
- **Short command names** — `ls`, `rm`, `use`, `whoami` and `update` work as shortcuts for `list`, `remove`, `switch`, `current` and `upgrade`.
- **Tab completion knows your accounts** — pressing Tab completes your nicknames and the allowed values of flags like `--shell`.
- **You can see it working** — a spinner shows while a switch, pin or toggle is applied, the tab marker slides between tabs, and the account you switched to glows for a moment (set `GITSWITCH_REDUCE_MOTION=1` to turn the decoration off).
- **`gitswitch doctor` spots duplicate installs** — it warns when two copies of gitswitch are on your PATH, the usual reason an upgrade seems to do nothing.

### Bug Fixes
- **The pre-commit guard now tells you when it isn't running** — repos that set their own hooks folder (Husky does this) skip the guard, and `gitswitch guard status` and `gitswitch doctor` now warn instead of saying "active".
- **Pinning a repo no longer changes your `gh` account everywhere** — `pin` used to flip the GitHub CLI's machine-wide account, so unrelated repos could pick up the wrong token; the pinned repo now gets its account per command instead.
- **The screen no longer jumps around** — status messages, toggles, the update notice and changing tabs used to resize or move the whole panel; everything now stays put.
- **The update prompt no longer appears under your keystroke** — it only opens by itself before you've pressed anything, and "not now" is remembered for that release (press `u` when you're ready).
- **Utilities and Settings now show what happened** — result messages such as "pre-commit guard enabled" were being set but never displayed on those tabs.
- **`gitswitch shell` setup fits on a standard terminal** — every step was taller than 24 rows and lost its title off the top; steps you've already set up are now skipped and the step counter is correct.
- **Setup can be skipped from the keyboard** — "Skip for now" used to be reachable only with the mouse, and the wizard's button borders were misaligned.
- **New users no longer see an empty "What's New" screen** — it could appear on the second launch with nothing in it.
- **First launch opens setup straight away** — it used to wait on a blank screen while fetching release notes nobody needed yet.
- **The add/edit form stays inside the window** — on short terminals it now scrolls with the field you're on instead of pushing the buttons off-screen.
- **Clicks land on what you see** — mouse targets are now taken from what is actually drawn, so they stay right at every window size.
- **`gitswitch beta` no longer moves you backwards** — right after a stable release, when no newer beta exists yet, it says so and leaves you on stable.
- **The install script won't create a second copy** — if Homebrew already manages gitswitch, it stops and tells you to use `brew upgrade` instead.
- **Upgrading on Windows no longer fails when gitswitch is open elsewhere** — the installer now moves the old `gitswitch.exe`/`gs.exe` aside before writing the new one (Windows blocks overwriting a running program, but allows renaming it), and tells you to close other windows if it still can't.

### Under the Hood
- **Beta releases now publish a Homebrew formula** — each canary build writes `gitswitch-beta` to the tap, which is what makes the Homebrew channel switch possible.
- **Shell-hook plumbing is out of the way** — `record` and `recommend` still work but no longer clutter `--help` and tab completion.
- **Every screen is tested at every size** — the test suite renders each screen from 200×60 down to 44×12 and fails on overflow or layout shift (`GS_PREVIEW=<file> go test ./internal/tui -run TestPreviewScreens` writes a contact sheet to look at).

## [v0.5.0] — 2026-10-21

### What's New
- **Xcode now follows your active profile (early)** — `gitswitch xcode` shows which GitHub accounts Xcode knows about, makes your active profile's account Xcode's default (`xcode sync`), pins a repo's remotes to its profile's account (`xcode bind`), and does both automatically on `switch`/`pin` once you run `xcode enable`. Adding a new account to Xcode is one paste: `xcode add` copies the token for you. Xcode's token storage is closed to other tools, so each account is still added once in Xcode's Settings.
- **A pre-commit guard that refuses wrong-author commits** — `gitswitch guard enable` installs a global hook that blocks a commit before it enters history when the author doesn't match the right profile for that repo. Existing hooks (Husky, lefthook, per-repo) keep running. Also available from `gitswitch shell`, `doctor`, and the Utilities tab.
- **VS Code and JetBrains extensions (early)** — a status-bar widget to see and switch your identity from the editor, with pin and guard indicators.
- **Installed AI-agent skills now stay current** — `gitswitch skills --check` tells you whether your installed skill files match the binary, `--update` rewrites them, and `gitswitch upgrade` now refreshes them automatically.
- **A hidden `gitswitch snake` game** — take a quick terminal break without needing Git or a configured profile.

### Bug Fixes
- **`gitswitch switch` now wins over a repo pin when you run it inside that repo** — previously the pin silently overrode your explicit choice; the output now says when it's overriding a pin.
- **The "What's New" screen after an update only shows the latest release's notes and scrolls properly** — it used to dump older notes too and could get stuck partway down.

## [v0.4.4] — 2026-08-20

### What's New
- **`gitswitch login` now hands off straight to `gh`'s own login flow instead of a separate branded one** — you get whatever login method `gh` offers (browser, device code, or a token) instead of gitswitch's own device-code screen. The `--client-id` flag is gone since there's no longer a custom OAuth app; `--host` and `--profile` still work the same way. gitswitch no longer stores a token anywhere itself — `gh` already does.
- **The setup wizard now recognizes when a `gh` account and your git config are the same person** — it checks your verified GitHub email and merges them into one profile instead of showing you two things to sort out.

### Under the Hood
- **The Windows install command is shorter too** — `irm https://get.gitswitch.dev/install.ps1 | iex` replaces the long `raw.githubusercontent.com/.../install.ps1` URL, matching the shortened curl command from the previous release. Behaves identically; get.gitswitch.dev proxies the same script.
- **Housekeeping pass** — removed dead code, a one-call-site dependency, and a release-workflow step that built and uploaded binaries nothing ever downloaded. No behavior change.

## [v0.4.1] — 2026-08-03

### Under the Hood
- **The install command is shorter** — `curl -fsSL https://get.gitswitch.dev | bash` replaces the long `raw.githubusercontent.com/.../install.sh` URL everywhere it's documented. Behaves identically; `get.gitswitch.dev` proxies the same script with the right `Content-Type`, it's not a redirect.
- **Agent setup is now a single URL** — the install script itself carries the full setup playbook as comments, so handing an agent `https://get.gitswitch.dev` is enough; it reads its own instructions from the file it just downloaded instead of needing a separate copy-paste block.

## [v0.4.0] — 2026-08-03

### What's New
- **One command sets up everything now** — run `gitswitch` on a fresh machine and it checks whether git and the GitHub CLI (`gh`) are installed, offers to install whichever's missing, then walks you through connecting your GitHub account. No separate setup command to remember first.
- **`gitswitch install` is now `gitswitch shell`** — same shell-integration wizard (prompt, HTTPS push routing, Session Isolation), just a name that matches what it actually does.
- **`gitswitch claude` is now `gitswitch skills`, and it's no longer just for Claude Code** — it tries [skills.sh](https://www.skills.sh) first, which installs the gitswitch skill correctly for whichever AI agent you're using (Claude Code, Cursor, Codex, and more), and falls back to installing it directly if you're offline.
- **A copy-paste setup prompt for AI agents** — a new Agent Aided Setup guide gives you one block to hand your coding agent, and it installs gitswitch, checks git/gh, and connects your account for you.

### Bug Fixes
- **Windows install command was broken** — `irm .../install.ps1 | iex` downloaded a binary that was never actually published, so every Windows install failed. Windows builds are now included in every release.
- **Signing in through gitswitch's own GitHub login didn't always let Session Isolation or HTTPS push routing use the new account** — those two features get their tokens from the `gh` CLI, but a fresh sign-in never told `gh` about the account, so it silently didn't work until you separately ran `gh auth login`. Logging in now registers the account with `gh` too, so it works right away.

### Under the Hood
- **The product name is now spelled consistently as "Gitswitch" everywhere** — the TUI header, arcade mode, and onboarding screens previously showed "Git-Switcher" (with a hyphen); they now match the CLI and docs.
- **`gitswitch setup` is gone** — checking and installing git/gh now happens automatically the first time you run `gitswitch` on a machine with no accounts yet. Its machine-readable manifest for AI agents is now part of `gitswitch doctor --json`.
- **Docs got reorganized** — Get Started, Accounts, Automatic Routing, AI, Guides, and CLI Reference now match how the site actually groups them, instead of one flat folder for everything.

## [v0.3.0] — 2026-07-30

### Fixed
- **Arcade mode's PAC-MAN intro only ever played once** — turning it on with `gitswitch pacman` showed the intro that one time, but every launch after that jumped straight to the profile list, even though the exit animation kept working. It now replays on every launch while arcade mode is on, not just the moment you toggle it.
- **The "What's New" screen never showed up after switching to a canary release** — canary versions only ever change by their last number (like `v0.2.2-beta.1` → `v0.2.2-beta.2`), and the screen used to only appear for bigger version jumps. `gitswitch beta`/`gitswitch stable` now schedule it for every canary switch, and canary installs show it for any version change, not just big ones.
- **The "run: gitswitch install" reminder kept nagging you forever, even after you'd already run it** — it used to compare version numbers, so any update at all (even ones that changed nothing about your shell setup) brought the reminder back. It now tracks whether your shell setup itself is actually out of date, so the reminder only shows up when there's really something to update.
- **The "Pre-commit Safety Net" placeholder is gone from the Utilities tab** — it had been sitting there disabled and unimplemented; the Utilities tab is now Shell Integration, Session Isolation, HTTPS Credential Helper — three real toggles, no "coming soon." — finishing an update from the "new version available" screen now returns you to the list with a clear success or error message, instead of leaving the screen sitting there with no feedback (thanks @shitcodebykaushik).
- **Editing a profile could silently disconnect it from GitHub** — saving changes from the edit screen now keeps your existing OAuth login (`token_ref`) in place, so you don't have to log in again after a small edit like fixing a typo in your name (thanks @shitcodebykaushik).
- **Logging in again could wipe your SSH signing key or GPG key** — running `gitswitch login` a second time on an account that already had a signing key or SSH key configured now keeps those keys instead of clearing them (thanks @shitcodebykaushik).
- **Manually editing your config file didn't show up in the app** — after using Settings → edit config to open `config.yaml` in your editor, gitswitch now reloads your profiles right away, so you see your changes without restarting (thanks @shitcodebykaushik).
- **The setup wizard now actually looks for accounts you already have** — it scans your logged-in `gh` accounts and the private keys in `~/.ssh/` and offers them for import, instead of only reading your global git name and email (thanks @shitcodebykaushik).
- **HTTPS Credential Helper in the Utilities tab was still "coming soon" long after it shipped** — it's been a working `gitswitch install`/`uninstall` feature for a while; the TUI just never caught up. It's now a real on/off toggle like Shell Integration, reflecting whether gitswitch is actually routing your pushes (not just registered — see the ordering fix below).
- **HTTPS pushes could still use the wrong account** — if you had ever run `gh auth setup-git` (or answered yes to "Authenticate Git with your GitHub credentials?" during `gh auth login`), gh's per-host helper was asked before gitswitch and gitswitch never got a say, so pushes went out as whichever account gh had active. gitswitch now registers itself as the first helper git asks for every host, leaving gh and your keychain in place behind it as fallbacks. Run `gitswitch install` once to repair an existing setup.
- **`gitswitch doctor` now checks HTTPS routing** — it reports whether pushes actually go through gitswitch and names the helper answering ahead of it if not, instead of leaving you to read `git config` yourself.
- **`gitswitch install` now actually updates an existing setup** — it used to stop at "already installed" and leave your old shell hook in place, so the "shell integration updated" notice sent you to a command that did nothing. It now replaces the gitswitch block in your rc file (and only that block).
- **Repos that set the same email as your global config no longer suppress the nudge** — a repo with a local `user.email` identical to your global one overrides nothing, but gitswitch was treating it as pinned and silently skipping both the nudge and its usage learning.
- **Prompt footer no longer splits a key from its label** — the TUI footer measured itself against the panel's outer width instead of the usable width inside the border, so a long list could wrap between `1/2/3` and `tabs`.
- **Mouse works on every screen** — clicks are now hit-tested against the actual rendered output instead of hardcoded row offsets, so the Utilities and Settings boxes, wizard buttons, update prompt, tips, shell-confirm dialog, and arcade mode (whose score line shifted everything by one row) all respond correctly. Item-box clicks previously used a 5-row grid for 4-row boxes and often focused the wrong item or did nothing.
- **Channel-locked update checks** — canary (beta) builds no longer get update notifications for stable releases, and vice versa. Moving between channels is explicit via `gitswitch stable` / `gitswitch beta`. Canary builds also keep receiving betas of newer targets (previously only same-base betas were offered).
- **Arcade select flash no longer wraps** — the flash row was rendered 2 columns wider than the panel and broke the layout mid-animation; it now matches the list rows (including the email/username toggle).
- **Edit form survives delete-cancel** — pressing `n` on the delete confirmation rebuilds the edit form with the profile's values instead of a stale/blank seed.
- **Onboarding welcome** — removed the decorative "Import config file" button (feature doesn't exist); "Skip for now" is now clickable and actually skips.
- **Mouse now works on Add/Edit Profile and Delete confirm** — huh (the form library) has no mouse support of its own; clicking a field's title, description, or input now focuses it, matching the rest of the app. Delete confirm's "confirm delete" / "cancel" labels are now clickable too.

### Added
- **Two terminals, two GitHub accounts, no more fighting** — `gh` (the GitHub CLI) only remembers one "active" account for your whole machine, so switching identities in one terminal used to silently flip which account `gh pr create`/`gh issue create`/etc. used in every other terminal too. Turn on "Session Isolation" in the Utilities tab (on by default for new installs) and every `gh` command figures out the right account for the repo you're in, on its own, without ever touching that shared global setting.
- **Pinning a repo and Session Isolation are now one feature, not two** — a pin only takes effect while Session Isolation is on, since that's the only thing that actually keeps a repo's identity separate from the rest of your machine. `gitswitch pin` turns Session Isolation on automatically the first time you use it, so this is invisible unless you'd deliberately turned it off — in that case, `gitswitch current`, the TUI, and the shell prompt now clearly show your global identity is active and that the pin is sitting there inactive, instead of quietly trusting a local git config override that no longer means what it used to.
- **`gitswitch install` now offers Session Isolation as a setup step**, on by default, so new installs don't need a separate trip to the Utilities tab to get per-repo `gh` account isolation and working pins.
- **`gitswitch pacman` is now a light switch, not a one-time party trick** — running it once turns arcade mode on for every future launch of gitswitch (not just that session); run it again to turn it back off.
- **Colorful `pin`/`unpin`/`current`/`doctor`/`list` and friends** — plain CLI commands now use the same green/yellow/red palette as the TUI and setup wizard, `gitswitch --help` groups commands by what they're for instead of one long alphabetical list, and `gitswitch current --json` / `gitswitch list --json` let scripts read your identity state without parsing prose (colors stay off automatically when output isn't going to a real terminal).
- **You can now see which identity is actually in charge** — the prompt and the TUI mark whether the current profile comes from your global config, from this repo, or from this terminal, so a pinned repo no longer looks identical to a global switch. Nothing changes for anyone without pins: no marker, no extra characters.
- **`p` pins a profile to the current repo from the TUI** — highlight a profile, press `p`, done; press `p` again on it to release the repo back to your global identity. `enter` still means "change my global identity", so the two never blur together.
- **Prompt shows the source at a glance** — `[work]` on your global identity, `[work●]` in a pinned repo, `[work◆]` in a terminal with its own identity. Run `gitswitch install` once to pick it up.
- **`gitswitch current` says where the identity came from** — e.g. `work — Alice W <alice@work.com>  (pinned to this repo)`, so you never have to read `git config` to find out why a commit was attributed the way it was.
- **Sign commits with an SSH key, no GPG needed** — pass your SSH key to `--sign-key` (`--sign-key ~/.ssh/id_ed25519.pub`) and gitswitch switches git to SSH signing for that profile. Previously it only ever set the key and assumed GPG, so an SSH key silently failed to sign (it now sets `gpg.format=ssh` alongside `user.signingkey`, clears it again for GPG key IDs, and adds git's required `key::` prefix for inline keys).
- **Pin a repo and it just stays right** — `gitswitch pin work` now writes the identity into that repo's own git config instead of only noting a preference, so commits there use it forever without switching your global identity or answering a prompt on every `cd`. Your gh account, HTTPS pushes, prompt, and `gitswitch current` all follow the repo while you're inside it; `gitswitch unpin` removes it again.
- **`gitswitch pin` with no name adopts what the repo already has** — for repos you configured by hand years ago (`git config --local user.email`), it matches the email to a stored profile and fills in the rest (signing key, SSH key, gh account). Repos like this are now recognised even without a pin, so gitswitch stops nudging you to switch in a repo that was already correct.
- **`gitswitch reauthor`** — rewrites author/committer identity on already-made commits to a stored profile in one command (`gitswitch reauthor <base> --to <nickname> [--from <old-email>] [--push]`), instead of hand-scripting `git rebase`/`git commit --amend`. `--from` scopes the rewrite to commits currently authored by a given email; `--push` force-pushes (`--force-with-lease`) after. Built so Claude/agents can fix pre-switch attribution in one call instead of a multi-step git dance.
- **Tabs in arcade mode** — `1/2/3`, `tab`, and mouse clicks now switch tabs in arcade mode too, unlocking the arcade skins of the Utilities and Settings tabs (SHELL HOOK, SAVE FILE LOCATION, …) that were previously unreachable.
- **Hover focus** — moving the mouse over profile rows and Utilities/Settings boxes moves the cursor/focus, like a real menu. Scroll wheel also moves focus on the Settings tab and in wizard lists.
- **Persistent arcade high score** — HIGH SCORE survives restarts (`arcade_hi_score` in config.json); switching identities scores 200, adding/editing a profile 500. Factory high score is a beatable 5000.
- **Wizard mouse support** — import list rows toggle on click, Import/Skip buttons work, detect screen advances on click. Detect and what's-new hints now say "or click" so the affordance isn't hidden.

### Changed
- Active tab is now rendered as a highlighted chip; arcade tab strip uses pellet separators.

---

## [v0.2.0-beta.12] — 2026-06-25

### Fixed
- **Shell alias actually applied** — toggling or renaming the alias now auto-reinstalls the shell integration block in-place (uninstall + install) so the change takes effect on next shell reload. No manual reinstall required.
- `shell.Install` no longer overrides an empty alias with `"gs"` — empty now correctly skips the alias line.

### Added
- **Release notes in update screen** — when a newer version is available, the update prompt shows the GitHub release body (what's changed) fetched alongside the version check and cached to disk.

---

## [v0.2.0-beta.11] — 2026-06-25

### Added
- **Shell alias toggle** — Settings tab now shows a "Shell Alias" item with an on/off toggle (`enter` to toggle, `e` to rename). Default alias is `gs`.
- **Editable alias name** — Rename the short alias from within the TUI; value persisted to `config.json`.
- **Alias in shell snippets** — All shell integrations (zsh, bash, fish, p10k) now include `alias gs=gitswitch` (or the configured alias) in the installed block. Alias is omitted from the snippet when disabled.

### Fixed
- **Mouse clicks broken after editor** — Returning from an external editor (nano/vi) no longer kills mouse tracking; `tea.EnableMouseCellMotion` is re-sent on `editorDoneMsg`.

---

## [v0.2.0-beta.9] — 2026-06-25

### Added
- **Shell alias (initial)** — Editable alias field in Settings tab (`ShellAlias` in prefs, default `"gs"`).
- Shell snippets updated to include `alias gs=gitswitch`.

### Fixed
- **Mouse after editor** — Re-enable mouse cell motion on return from external config editor.

---

## [v0.2.0-beta.8] — 2026-06-24

### Fixed
- Derive panel top-Y from actual render height instead of hardcoded estimates.
- Stable status line height; disable utility nav with single item.
