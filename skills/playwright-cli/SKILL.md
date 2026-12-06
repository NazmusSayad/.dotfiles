---
name: playwright-cli
description: Drives a live browser through the global `playwright-cli` command to inspect, interact with and capture web pages. MUST USE before working with `playwright-cli`.
---

## Guidelines

- Check `playwright-cli --help [command]` instead of guessing commands or flags.
- Commands target a snapshot ref such as `e15`, a CSS selector, or a locator such as `"getByRole('button', { name: 'Submit' })"`.
- Prefer `snapshot` over `screenshot` unless visual appearance matters.
- Read only the part of the page you need: `find "text"` for a known element, or `snapshot --depth=4` then `snapshot <ref>` on the relevant region, going deeper when it shows only wrappers. Take a full snapshot only when these fail.
- Prefer `open --mobile` when a mobile layout is acceptable.
- Always run headless. Pass `--headed` only when the user asks.
- Read attributes, values and computed styles the snapshot omits with `eval "el => ..." <ref>`.
- Use `run-code "async page => { ... }"` for anything no command covers, including waiting for a condition instead of sleeping.
- Prefer `webmcp-call` over driving the UI when the page lists WebMCP tools.
- When the user needs to point at something on a page, such as for UI review, run `show --annotate`.

## Sessions

- `-s=<name>` selects an isolated browser. Without it, commands share the `default` session.
- `attach` connects to a running browser; `detach` leaves it running.
- Close the sessions you opened when done. Use `kill-all` only for stuck browsers.

## Captures

- Name captures by what they show, never by order such as `01-`. Save them with `--filename` as `.local/pw/<group>/<scenario>.png` at the project root, in kebab-case.
- When a change alters how something looks, capture each affected scenario as `<scenario>-before.png` and `<scenario>-after.png` in the same state. For the before state, run `git stash push -- <files being compared>`, capture, then `git stash pop` and capture the after state. If the pop fails, stop and tell the user. List both paths for the user.
- Capture at 1440x810 unless the task needs other sizes: `resize 1440 810`, and `--size 1440x810` for `video-start`.
- Save images as `.png`, videos as `.mp4` and audio as `.mp3`. Convert Playwright's WebM recordings with `ffmpeg` and keep only the converted file.
- For a quick demo recording, read [references/video.md](references/video.md). When the recording is material for an edited video, follow the `vimotion` skill instead.
