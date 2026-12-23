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
| `new` | compile the definitions, 20 times | 213 ms ± 2 ms | 863 ms ± 6 ms | 0.25 |
| `cold` | three lookups, no cache hits, 12,575 lines | 3.72 s ± 14 ms | 1.09 s ± 10 ms | 3.43 |
| `cold-parse` | the same through `parse` | 2.22 s ± 13 ms | 885 ms ± 8 ms | 2.51 |
| `cold-16` | `cold` in 16 tasks sharing a parser, 40,240 lines | 1.16 s ± 29 ms | 529 ms ± 8 ms | 2.19 |
| `hot` | three cached lookups, 20 million times | 2.10 s ± 54 ms | 3.13 s ± 88 ms | 0.67 |
| `hot-16` | `hot` in 16 tasks sharing a parser, 8 million times |  |  |  |
| `parser` | cached `parse`, 2 million times | 1.99 s ± 14 ms | 375 ms ± 2 ms | 5.31 |
| `parser-with-options` | the same without devices, with sorting | 1.31 s ± 19 ms | 276 ms ± 2 ms | 4.76 |
| `cache-1024` | `parse` on 100,000 random lines of `uas`, cache of 1,024 | 10.74 s ± 79 ms | 4.09 s ± 35 ms | 2.62 |
| `cache-2048` | `parse` on 100,000 random lines of `uas`, cache of 2,048 | 3.63 s ± 22 ms | 1.42 s ± 19 ms | 2.55 |
| `cache-3072` | `parse` on 100,000 random lines of `uas`, cache of 3,072 | 581 ms ± 6 ms | 250 ms ± 3 ms | 2.32 |
| `cache-4096` | `parse` on 100,000 random lines of `uas`, cache of 4,096 | 582 ms ± 10 ms | 251 ms ± 4 ms | 2.32 |

@PROSE@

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
