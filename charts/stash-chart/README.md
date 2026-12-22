# Stash Helm chart

This chart mounts the existing Synology NFS export `/volume1/stash` at the
same path inside the container. This preserves the absolute paths in the
existing `config2.yml`.

## Important migration notes

1. Stop the NAS Stash process before the cutover. Do not run two Stash
   instances against the same SQLite database.
2. The current Synology export is configured with `async` and
   `insecure_locks`. SQLite over NFS is not recommended. This chart reflects
   the requested all-NFS design, but it should be treated as a reliability
   risk. Prefer moving the database to a block-backed PVC in a later change.
3. The active `config2.yml` references Synology's Python executable at
   `/var/packages/Python3.9/target/usr/bin/python3.9`. Change `python_path`
   to `/usr/bin/python3` in the container, or Python-dependent plugins and
   scrapers may fail.
4. The requested container identity is UID:GID `666:16180`. Ensure the
   config, database, WAL/SHM files and writable application directories are
   accessible to that identity. Do not recursively chown the entire media
   tree without checking other applications' requirements.
5. The chart uses `stashapp/stash:v0.32.0`; change `image.tag` deliberately
   when upgrading.

## Helmfile

Add to `helmfile-arr.yaml`:

```yaml
  - name: stash
    chart: ./charts/stash
    values:
      - ./charts/stash/values.yaml
```

## Cutover

Back up the complete `/volume1/stash` directory and the active database.
Stop the Synology Stash process, apply the required ownership/permission
changes only to Stash writable state, then run `helmfile -f helmfile-arr.yaml
apply`. Verify the pod logs, database integrity, library paths, plugins and
scrapers before removing the NAS installation.
