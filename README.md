# uap-blood

Browser, operating system and device detection from user agent strings, in
[Blood](https://github.com/anomalyco/blood). A port of
[uap-go](https://github.com/ua-parser/uap-go) (at `4178930`) that uses the same
[uap-core](https://github.com/ua-parser/uap-core) definitions.

Blood is pre-alpha. This was built and tested with Blood 0.0.19 on macOS arm64.

## Use

```sh
blood pkg add github:Siemko/uap-blood@v0.1.3 --name uaparser --path uaparser
```

```blood
namespace app

pub fn main() needs { std.sys.Stdio } fails { std.sys.IoError, uaparser.Error } {
    provide { std.Log.Null } {
        let parser = uaparser.Parser.new(uaparser.Options {})?
        defer uaparser.Parser.close(move parser)
        let client = parser.parse("Mozilla/5.0 (Macintosh; U; Intel Mac OS X 10_6_3; en-us; Silk/1.1.0-80) AppleWebKit/533.16 (KHTML, like Gecko) Version/5.0 Safari/533.16 Silk-Accelerated=true")
        if client.user_agent is .Some(ua) { std.sys.Stdio.write_out("${ua.to_string()}\n")? } // Amazon Silk 1.1.0-80
        if client.os is .Some(os) { std.sys.Stdio.write_out("${os.to_string()}\n")? }         // Android
        if client.device is .Some(d) { std.sys.Stdio.write_out("${d.family}\n")? }            // Kindle
    }
}
```

`parse_user_agent`, `parse_os` and `parse_device` answer one question each and need no services.
The package asks for no capabilities, so it can't reach files or the network. Tasks can share one parser by
borrowing it.

## From uap-go

| uap-go | uap-blood |
|---|---|
| `New(WithCacheSize(n), WithSort(true, WithMissesThreshold(m)), ...)` | `Parser.new(Options { cache_size: n, use_sort: true, misses_threshold: m, .. })` |
| `WithRegexDefinitions(def)` | `Options { definitions: .Some(def) }` |
| `yaml.Unmarshal(data, &def)` | `RegexDefinitions.parse(text)?` |
| `EOsLookUpMode \| EUserAgentLookUpMode` | `LOOKUP_OS \| LOOKUP_USER_AGENT` |
| `Parse`, `ParseUserAgent`, `ParseOs`, `ParseDevice` | `parse`, `parse_user_agent`, `parse_os`, `parse_device` |
| `NewWithOptions`, `NewFromSaved`, `NewFromBytes` | `new_with_options`, `new_from_saved`, `new_from_bytes` |

What differs:

- **Embedded definitions.** uap-go's `build.sh` drops every line that contains a `#`, which loses the
  `os/macos#…` pattern and gives its replacements to the Roku entry. uap-go's `New()` therefore reports
  Roku players as Mac OS X. This port keeps the pattern. With definitions read from uap-core's
  `regexes.yaml`, the two agree.
- **Errors.** A bad pattern fails `Error.Regex` instead of panicking.
- **`new_with_options`** takes the text of the regex file instead of its path.
- **Closing.** A parser owns mutexes, so Blood makes you `close` it.
- **Unusual patterns.** uap-core's patterns all run on the port's own engine, which reads them as Go does. What
  it doesn't read, which only your own definitions could contain, goes to Blood's `pkg/regex`. There,
  a loop that can match nothing may fill groups differently, and nested repeats that multiply past 1,000 are
  accepted, while Go refuses them. Lines over 2,000 bytes go there too.
- **Concurrency.** `parse` runs its lookups one after another: starting tasks for
  them would take longer than it saves.
- **Cache.** A cache of 512 entries or more is split into 32 parts, so that tasks seldom wait for each other.
- **Debug output.** `debug` logs sorts through `std.Log` instead of printing to stdout.
- **Sorting.** Patterns that matched equally often keep their uap-core order. In uap-go their order is unspecified.

## Tests

```sh
git submodule update --init
blood pkg fetch
blood check && blood test --release
```

Each of uap-go's ten tests has a test of the same name here, in `parsing_tests.blood` and
`race_tests.blood`. They run over the same fixtures: 503 operating systems (480 of them again through
`parse`), 14,209 browsers and 16,125 devices. The number of cases is checked too.
`blood test --tsan` takes the place of `go test -race`. `unit_tests.blood` covers what uap-go gets from Go's libraries.

`bench/run.sh` also feeds uap-go and this port the same input and compares every field, over the
100,000 lines of `uas` and 93,002 more: the fixtures and 60,000 mutations of them.

## Benchmarks

`bench/run.sh` needs Go, Python 3 and [hyperfine](https://github.com/sharkdp/hyperfine).

On an Apple M5 Pro with Go 1.27.5 and Blood 0.0.19, mean ± standard deviation of 10 runs. Above 1.00 in the last
column, the port is faster. Times are for the whole process, including one compile of the definitions.

| Workload | | uap-go | uap-blood | Go time / Blood time |
|---|---|---|---|---|
| `new` | compile the definitions, 20 times | 217 ms ± 5 ms | 68 ms ± 1 ms | 3.20 |
| `cold` | three lookups, no cache hits, 12,575 lines | 3.72 s ± 22 ms | 42 ms ± 1 ms | 88.99 |
| `cold-parse` | the same through `parse` | 2.22 s ± 7 ms | 42 ms ± 0 ms | 53.07 |
| `cold-16` | `cold` in 16 tasks sharing a parser, 40,240 lines | 1.11 s ± 40 ms | 61 ms ± 1 ms | 18.15 |
| `hot` | three cached lookups, 20 million times | 2.07 s ± 45 ms | 1.61 s ± 11 ms | 1.28 |
| `hot-16` | `hot` in 16 tasks sharing a parser, 8 million times | 4.36 s ± 178 ms | 559 ms ± 4 ms | 7.81 |
| `parser` | cached `parse`, 2 million times | 2.01 s ± 31 ms | 180 ms ± 3 ms | 11.17 |
| `parser-with-options` | the same without devices, with sorting | 1.32 s ± 19 ms | 126 ms ± 2 ms | 10.50 |
| `cache-1024` | `parse` on 100,000 random lines of `uas`, cache of 1,024 | 10.62 s ± 25 ms | 203 ms ± 1 ms | 52.25 |
| `cache-2048` | `parse` on 100,000 random lines of `uas`, cache of 2,048 | 3.68 s ± 23 ms | 100 ms ± 1 ms | 36.73 |
| `cache-3072` | `parse` on 100,000 random lines of `uas`, cache of 3,072 | 581 ms ± 5 ms | 35 ms ± 1 ms | 16.46 |
| `cache-4096` | `parse` on 100,000 random lines of `uas`, cache of 4,096 | 577 ms ± 4 ms | 34 ms ± 0 ms | 17.12 |

Most of the gain comes from trying fewer patterns, and trying them faster. The port scans the line once for the
words the patterns need and tries only those that could match, on a small backtracking engine that remembers where
it has been, so that no line takes it exponential time. Without a cached answer, the three lookups take about 3 µs
together. The closest race is `hot`, where both sides do little more than hash the line and find it in a table.

The Rust crate [ua-parser](https://crates.io/crates/ua-parser) 0.2.2 also filters its patterns first. On the lines of
`cold`, with the same definitions and timed inside each process, five runs of each gave:

| | ua-parser (Rust) | uap-blood |
|---|---|---|
| compile the definitions | 46 to 49 ms | 3.1 to 3.3 ms |
| three lookups, nothing cached | 3.4 to 3.8 µs | 2.7 to 2.9 µs |

The Rust figure leaves out its first pass over the lines, which takes about 8.6 µs a line; the one for the port
includes it. That comparison isn't part of `bench/run.sh`.

uap-go's own three benchmarks are the `parser`, `parser-with-options` and `cache-*` workloads. They
aren't `blood bench` functions because those can't use services, and `parse` needs `std.Log`.

`compare` is uap-go's `test.go`: `blood run uap_compare.main -- both 2`.

## Update the definitions

```sh
./build.sh --update
```

This moves the `uap-core` submodule to its latest commit and regenerates `uaparser/yaml.blood`. The
case counts in `parsing_tests.blood` may then need an update.

## License

Apache 2.0, as uap-go; see [LICENSE](LICENSE). uap-go's `uaparser` directory carries an MIT license,
kept in [uaparser/LICENSE.md](uaparser/LICENSE.md).
