# flockrun-cli

Advisory file lock runner for short batch jobs. It takes an exclusive `flock` on a lock path, then executes the command after `--` while holding the lock.

```sh
go install github.com/hegiftedone2000/flockrun-cli@latest
flockrun /tmp/job.lock -- ./job.sh
```

Use `-timeout 30s` to fail instead of waiting forever. The lock is released when the child exits.

Tests:
```sh
go test ./...
```
