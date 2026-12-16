# Config development

Run `make setup` from this directory. It installs the CUE CLI pinned by the Go
module. Edit `schema/runs_on.cue`, then run:

```bash
make gen
GOWORK=off make test
```

Commit the generated JSON schemas and `pkg/validate/schema.cue` with the
source. If the validator ignores an edit, regenerate its embedded schema
with `make gen`. CI checks the generated files for drift.

Put examples in `schema/testdata/valid/` or `schema/testdata/invalid/`.
The validator tests discover them. Update `README.md` when the supported
fields or behavior change. In the monorepo, keep matching Go types and
Terraform variables aligned. Run `make check-fleet-catalog-contract` from
the monorepo root to check the Fleet catalog against the schema.

### Versioning
- Release version comes from the repository `VERSION` file in the monorepo, or the mirrored repo `VERSION` file after export.
- Release tags must match `VERSION`.
- Do not hand-edit version strings in code; sync metadata from `VERSION` before tagging.

## Testing

Use `GOWORK=off mise exec go -- go test ./pkg/validate/...` to run only the
validator tests. In the monorepo, the workspace lets the CLI pick up local
schema edits. A standalone CLI build uses the published config version.
