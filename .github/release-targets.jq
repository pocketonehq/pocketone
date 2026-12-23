# The release targets in .goreleaser.yaml's builds (as JSON): every goos × goarch (× goarm for arm) that isn't ignored.
# release-check.yml builds each in its own job. An ignore rule it can't read is an error, never a skipped target.
[ .[] as $b
  | ($b.ignore // []) as $ignore
  | if ($ignore | all(keys - ["goos", "goarch"] == [])) then . else error("ignore rule with more than goos and goarch") end
  | $b.goos[] as $os
  | $b.goarch[] as $arch
  | select($ignore | any((.goos // $os) == $os and (.goarch // $arch) == $arch) | not)
  | (if $arch == "arm" then ($b.goarm[] | tostring) else "" end) as $arm
  | { name: "\($os)/\($arch)\(if $arm == "" then "" else "/v" + $arm end)", goos: $os, goarch: $arch, goarm: $arm }
]
| if length > 0 then . else error("no release targets") end
