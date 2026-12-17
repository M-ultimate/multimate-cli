# multimate-cli

`multimate`, the command line of **M-Ultimate Eye of God**. Go, standard library only, talks to
`multimate-core` through the public REST API defined in `multimate-contracts/openapi`.

```bash
multimate login --server http://127.0.0.1:8080 --user admin
multimate asset list [--kind server] [--q web]
multimate asset inspect <id>
multimate agent list
multimate agent revoke <id> --reason "poste volé"
multimate enroll-token create --component agent
multimate topology
multimate audit search [--action enrollment.]
multimate audit verify
```

Commands for modules not installed (`ha`, `pam`, `grc`, `soar`, `simulation`) fail with
`MU-CAP-001` instead of "unknown command". Licence: Apache-2.0.
