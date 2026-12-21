# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project
adheres to [Semantic Versioning](https://semver.org/).

Commit types map to sections as described in
[CONTRIBUTING.md](CONTRIBUTING.md#commits).

Entries are curated, not a dump of the git log: one line each, leading with what
the user sees or does differently, under 25 words. Internals and refactors don't
get an entry.

## [Unreleased]

### Fixed

- A failed update's reason says "ic-healthd did not report the instance
  stopped", instead of the unclear "the health check did not report the stop".
- A notification for an update that rolled back or failed no longer repeats the
  instance as "update available" beside the outcome.
- Instances created on Incus 7.7 or later no longer show `update-available`
  forever, so `--update` stops rebuilding them every cycle.

## [0.6.0-beta.6] - 2026-11-28

### Fixed

- `configure` and `upgrade` retry when `serve` writes beacon's instance at the
  same moment, instead of failing with a 412.
- `upgrade --image` with a pinned `@sha256:` digest compares its tag, so an
  older release needs `--force`, as it does without a digest.
- Ctrl-C during `install`'s wait to join reports the interruption, instead of
  saying the instance did not join and pointing at its log.
- A notification for an image pinned by tag and digest, `app:1.2@sha256:…`, says
  "rebuilt" when the tag moves, as it does without the digest.
- Ctrl-C during `uninstall` or an `install` rollback waits for Incus to finish
  deleting the instance before it removes the volumes.
- Ctrl-C during a `configure`, `upgrade` or serve write to the instance no
  longer reports a failure for a change Incus still applied.

## [0.6.0-beta.5] - 2026-11-24

### Fixed

- A notification for an update that kept its tag and took the tag's newer digest
  now says so, instead of "updated to" the same tag.
- A notification's "update available" line names the full image, `nginx:1.31`,
  as the "updated" line does, not the bare tag.

## [0.6.0-beta.4] - 2026-11-24

### Fixed

- Slack and Discord webhook URLs pasted as `https://` now send their messages,
  instead of a payload the service rejects with 400.

## [0.6.0-beta.3] - 2026-11-24

### Added

- `incus-beacon configure` changes the settings `install` gave beacon's
  instance, then restarts it, rolling back if `/ready` never answers.
- `--audit-log` makes `serve`, `update`, `install`, `configure`, `upgrade` and
  `uninstall` append a JSON line per change and update outcome to a size-rotated
  file; a file created by root goes to its directory's owner.
- `install` gives beacon's instance a `<name>-log` volume at
  `/var/log/incus-beacon` holding its audit log; `upgrade` adds it to older
  installs.
- `uninstall` keeps the log volume; `--delete-log` removes it too.

### Fixed

- `update` no longer refuses incus-compose instances for lacking
  `user.incus-compose.features`, which incus-compose doesn't write; an older
  incus-compose may undo the update.
- `upgrade` and `configure` start the instance again when rolling back from a
  failed rebuild or start, instead of leaving it stopped.
- `install` and `upgrade` refuse a malformed `--image`, such as one with a stray
  `image=`, before stopping or creating anything.
- `update` and `serve` retry a key write that Incus held up for another write to
  the same instance, instead of failing the update or the status write.
- `serve` and `check` no longer write the status keys of an instance another
  process is updating, which could make its rebuild fail.
- `update` finishes a rollback whose rebuild Incus held up for another write to
  the instance, instead of leaving it stopped.
- `serve` no longer fails every other cycle with "context canceled": its Incus
  connection ended with the cycle that opened it, which could also fail checks
  on events between cycles.
- `update` waits out a start or stop that Incus refused while another write held
  the instance, instead of rolling back and marking the new image failed.
- `update` rolls back an instance whose new image exits at once, instead of
  failing with "already stopped" and leaving it stopped.

## [0.6.0-beta.2] - 2026-11-22

### Added

- `install --update`, `--update-window`, `--cooldown` and `--interval` set those
  `serve` settings on the instance it creates.

### Changed

- `incus-beacon -h` groups the commands that watch instances apart from those
  that run beacon itself, so `update` and `upgrade` no longer read alike.

## [0.6.0-beta.1] - 2026-11-22

### Added

- The binary also answers to `incus-beacond`, which runs `serve`; the image now
  starts it by that name.
- `update --instance <name>` rebuilds an instance on its newer image, with
  volume snapshots and a health gate, and rolls back if it fails.
- Updates reach incus-compose instances too, when their incus-compose has an
  image override (`image-override` in `user.incus-compose.features`), and are
  not reported back while the compose file is unchanged.
- `serve --update` applies updates to instances set to
  `user.incus-beacon.update=auto`, within an optional `--update-window`, and
  notifies each outcome.
- A cooldown, `--cooldown` or `user.incus-beacon.cooldown`, reports an image
  only once it is that old, so a release pulled within hours is never reported.

### Changed

- **Breaking:** `install` names its instance, state volume and certificate
  `incus-beacond` (`incus-beacond-state` for the volume); `upgrade` and
  `uninstall` still find one installed before as `incus-beacon`.

### Fixed

- An instance whose image Incus recorded by digest no longer reads "no registry
  ref" once Incus prunes the image: beacon keeps the ref it last tracked for
  that image, in `user.incus-beacon.current-image`.
- An instance with a policy error, or not yet checkable, now shows and records
  its image ref in full: `docker.io/library/nginx:1.28`, not
  `docker.io/nginx:1.28`.
- An instance launched from `repo@digest`, with no tag, is no longer checked
  against `latest`.

## [0.5.1] - 2026-11-11

### Fixed

- With `--events`, `serve` restores status keys at once on an instance recreated
  from the same config, such as by `incus-compose up --recreate`.

## [0.5.0] - 2026-11-11

### Added

- `install` now makes the instance track `semver` when its image has a version
  tag, so it reports newer releases of itself; `--track digest` keeps the old
  behaviour.
- `upgrade` rebuilds the instance `install` created on a newer release, keeping
  its settings, and rolls back if it doesn't come up ready.
- Notification payloads say whether an update is a newer tag or a rebuilt one,
  and name an incus-compose instance's project and service.

### Changed

- **Breaking:** instance keys are now `user.incus-beacon.*` and
  `user.label.incus-beacon.*`; status keys move to the new names on an
  instance's next write.

### Deprecated

- The old `user.beacon.*` and `user.label.beacon.*` names, still read with a
  warning until 0.7.

### Fixed

- An incus-compose instance rebuilt by hand onto another tag now reads "compose
  drift", not an update back to the compose file's tag.

## [0.4.0] - 2026-11-07

### Added

- `serve` answers `/metrics` for Prometheus: instances by status, cycle results
  and timing, status writes, and registry requests and latency by host.
- `serve --notify-url` sends a message to a webhook, Discord or Slack when an
  instance gets an update; `--notify-command` runs any program instead.
- `install --notify-url` sets up notifications, keeping the URLs in the state
  volume rather than the instance config.

### Fixed

- A mistyped or private image with no registry credentials now reads "not found,
  or private: no registry credentials", not "registry auth failed".

## [0.3.0] - 2026-11-07

### Added

- `serve --events` checks an instance within seconds of it being created,
  changed or rebuilt, instead of waiting for the next interval;
  `install --events` sets it up.
- `install --remote <remote>:<project>` puts the instance in that project
  instead of the remote's current one; `uninstall` finds the instance in any
  project.

## [0.2.0] - 2026-11-07

### Added

- `incus-beacon install` sets up `serve` on Incus in one command, joining with a
  trust token it creates; `uninstall` removes it again.
- `--token-file` reads the trust token from a file, keeping it out of the
  instance config.
- `serve` logs its version, commit and build date when it starts.

### Fixed

- `incus-beacon version` in the container image shows the commit date, as the
  release binaries do, instead of an empty one.

## [0.1.2] - 2026-11-07

### Added

- `--token` joins Incus with a one-time trust token and keeps the certificate in
  `--state-dir`; the container needs no hand-made certificate or fingerprint.

## [0.1.1] - 2026-11-05

### Added

- `--log-color` (`auto`, `never`, `always`) controls coloured console logs; the
  container image sets `never`, so `incus console --show-log` reads cleanly.

### Fixed

- The container image carries CA certificates, so registry lookups no longer
  fail with `certificate signed by unknown authority`.

## [0.1.0] - 2026-11-05

### Added

- `incus-beacon` takes `check`, `status`, `serve` and `version` commands; every
  flag can also be set through a `BEACON_*` environment variable.
- `incus-beacon status` lists the watched Incus OCI instances, their image and
  the update status recorded on them, as a table or JSON.
- `incus-beacon check` finds newer images for Incus OCI instances: a rebuilt
  tag, or with `track=semver` a newer version; `--write` records the result.
- Instance keys `user.beacon.enable`, `image`, `track`, `constraint`, `include`
  and `exclude` set what is watched and how, per instance or profile.
- Images built or imported locally show as `unknown` rather than being compared
  with a registry they never came from; `user.beacon.image` overrides this.
- `incus-beacon serve` checks on an interval (`--interval`, default 6h) and
  records results; `/health` and `/ready` on `--listen` report on it.
- After a failed cycle, `serve` retries after about a minute, backing off to
  `--interval`, so `/ready` recovers without waiting hours.
- A container image, `ghcr.io/tallica/incus-beacon` for amd64 and arm64, is
  published with each release; it runs `serve` as an unprivileged user.
- Release archives carry THIRD_PARTY_NOTICES.md with the licence and NOTICE text
  of every module the binary links, not only direct dependencies.

[Unreleased]:
  https://github.com/tallica/incus-beacon/compare/v0.6.0-beta.6...master
[0.6.0-beta.6]:
  https://github.com/tallica/incus-beacon/compare/v0.6.0-beta.5...v0.6.0-beta.6
[0.6.0-beta.5]:
  https://github.com/tallica/incus-beacon/compare/v0.6.0-beta.4...v0.6.0-beta.5
[0.6.0-beta.4]:
  https://github.com/tallica/incus-beacon/compare/v0.6.0-beta.3...v0.6.0-beta.4
[0.6.0-beta.3]:
  https://github.com/tallica/incus-beacon/compare/v0.6.0-beta.2...v0.6.0-beta.3
[0.6.0-beta.2]:
  https://github.com/tallica/incus-beacon/compare/v0.6.0-beta.1...v0.6.0-beta.2
[0.6.0-beta.1]:
  https://github.com/tallica/incus-beacon/compare/v0.5.1...v0.6.0-beta.1
[0.5.1]: https://github.com/tallica/incus-beacon/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/tallica/incus-beacon/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/tallica/incus-beacon/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/tallica/incus-beacon/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/tallica/incus-beacon/compare/v0.1.2...v0.2.0
[0.1.2]: https://github.com/tallica/incus-beacon/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/tallica/incus-beacon/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/tallica/incus-beacon/releases/tag/v0.1.0
