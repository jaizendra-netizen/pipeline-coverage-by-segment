# pipeline-coverage-by-segment

Go command line tool and library. Give it a CSV of open pipeline and the quota still to hit per segment and it prints pipeline coverage (pipeline divided by quota left) for each segment, worst first, the pipeline still missing to reach your target multiple, and a status: covered, thin (at least 75% of the target) or short. Rows of one segment are added together.

Part of the [OneGTMLab](https://www.onegtmlab.dev) free GTM tools. Background on the idea: [pipeline generation](https://www.onegtmlab.dev/glossary/pipeline-generation).

## Install

```
go install github.com/jaizendra-netizen/pipeline-coverage-by-segment/cmd/pipeline-coverage-by-segment@latest
```

## Use

CSV columns: segment, open_pipeline, quota_remaining. The default target is 3 times the quota; change it with --target. A container image is on quay.io/onegtmlab/pipeline-coverage-by-segment.

```
$ go run ./cmd/pipeline-coverage-by-segment sample.csv
segment              pipeline   quota left  coverage    gap to 3x  status
SMB                    175000        95000     1.84x       110000  short
Mid-market             610000       260000     2.35x       170000  thin
Enterprise            1260000       420000     3.00x            0  covered
Public sector           90000            0     0.00x            0  no quota left
ALL                   2135000       775000     2.75x       190000  thin
```

## Test

```
go test ./...
```

Offline, no network calls, no dependencies beyond the language runtime. MIT licensed.
