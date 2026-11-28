# grype-remediator

Reads a `go.mod` and a simplified grype report, and writes a `go.mod` with
vulnerable dependencies bumped to their fixed versions.

## Status

| Feature | State |
|---|---|
| Bump `go.mod` versions from a 3-column report | [working / untested] |
| Open a PR automatically | [planned / working] |
| Explain which CVEs each bump fixes | planned |

Prototype. Tested on 1 repo only so far. Always run `go mod tidy`
and your tests on the output

## How it works

```
repo ──syft──> SBOM ──grype──> findings ──(simplify)──> report.tsv
                                                          │
                                  go.mod + report.tsv ──> remediator ──> new go.mod
```

1. syft/grype scan the repo and report vulnerable modules.
2. The report is reduced to three tab-separated columns:
   `module`, `current version`, `fixed version`.
3. The remediator rewrites `go.mod`, bumping each listed module to its fixed version.

## Usage

```bash
# 1. Scan
grype dir:. -o json > grype.json

# 2. Simplify to module <TAB> current <TAB> fixed   (adjust to your grype version)
jq -r '.matches[]
  | select(.artifact.type == "go-module" and (.vulnerability.fix.versions | length) > 0)
  | [.artifact.name, .artifact.version, .vulnerability.fix.versions[0]] | @tsv' \
  grype.json | sort -u > report.tsv

# 3. Remediate
go run . go.mod report.tsv > go.mod.new     # [real invocation]
diff go.mod go.mod.new
mv go.mod.new go.mod
go mod tidy && go test ./...
```

## Input and output

**report.tsv** (no header, tab-separated):
```
github.com/example/lib	v1.2.0	v1.2.5
```

**Behavior:**
- Accepts versions with or without the `v` prefix.
- Handles both block `require ( ... )` and single-line `require`.
- Preserves indentation and `// indirect` comments.
- Never downgrades a version.
- Modules in the report but not in `go.mod` are [skipped and logged / error].

## Limitations

- Go modules only.
- Only findings with a published fixed version are handled; the rest are ignored.
- If a module has several vulnerabilities with different fixed versions, [it uses
  the highest / first] fixed version. [State which; the highest is the safe choice.]
- A bump can break the build. Run tests before merging.
- Transitive dependencies: [bumped directly in go.mod / not handled].

## Roadmap

- Open the PR via `gh`, only if `go build` and `go test` pass.
- Add the CVE IDs and KEV/EPSS status to the PR description.
- [Other ecosystems.]

## Related tools

Dependabot already opens version-bump PRs. This tool is for the syft/grype
flow, where findings come from an SBOM scan instead of GitHub alerts.
[One sentence on what you do differently.]
````

Things to check before using it:

- **The `jq` filter is from my understanding of grype's JSON, not a tested command.** Check `.artifact.type` and `.vulnerability.fix.versions` against your actual `grype.json`, and note your grype version in the README.
- **Multiple fixed versions per module.** If your code takes the first one it sees, you may bump to a version that fixes one CVE but not another. Taking the highest fixed version per module is the safer rule. Whatever your code does, write it in Limitations.
- **Status table.** My handoff notes say the `main.go` rewrite hadn't been compiled or run. If that's still true, mark it "untested" until you run it on a real repo. Even one run with a pasted before/after `go.mod` diff in the README would strengthen it.
- **Name.** "Remediator" suggests more than a go.mod rewriter. That's fine if the roadmap is clear, but the status table keeps readers from assuming the PR step exists.

If you tell me which rows in the status table are true today, I'll finalize it, and I can add a worked example from a real run if you paste the before/after output.
