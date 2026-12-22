# uap-blood

Browser, operating system and device detection from user agent strings, in
[Blood](https://github.com/anomalyco/blood). A port of
[uap-go](https://github.com/ua-parser/uap-go) (at `4178930`) that uses the same
[uap-core](https://github.com/ua-parser/uap-core) definitions.

Blood is pre-alpha. This was built and tested with Blood 0.0.19 on macOS arm64.

## Use

```sh
blood pkg add github:Siemko/uap-blood@v0.1.1 --name uaparser --path uaparser --caps .Scheduler
```

```blood
namespace app

pub fn main() needs { std.sys.Stdio } fails { std.sys.IoError, uaparser.Error } {
    provide { std.tasks.PoolTasks, std.Log.Null } {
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
`.Scheduler` lets `parse` run the three side by side; the package can't reach files or the network.
Tasks can share one parser by borrowing it.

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
| `new` | compile the definitions, 20 times | 216 ms ± 1 ms | 829 ms ± 12 ms | 0.26 |
| `cold` | three lookups, no cache hits, 12,575 lines | 3.84 s ± 163 ms | 2.90 s ± 104 ms | 1.32 |
| `cold-parse` | the same through `parse` | 2.51 s ± 93 ms | 1.90 s ± 79 ms | 1.32 |
| `cold-16` | `cold` in 16 tasks sharing a parser, 40,240 lines | 1.38 s ± 140 ms | 1.28 s ± 54 ms | 1.07 |
| `hot` | three cached lookups, 20 million times | 2.18 s ± 41 ms | 3.53 s ± 130 ms | 0.62 |
| `parser` | cached `parse`, 2 million times | 1.82 s ± 44 ms | 4.01 s ± 416 ms | 0.45 |
| `parser-with-options` | the same without devices, with sorting | 1.33 s ± 30 ms | 3.77 s ± 356 ms | 0.35 |
| `cache-1024` | `parse` on 100,000 random lines of `uas`, cache of 1,024 | 11.55 s ± 545 ms | 8.91 s ± 191 ms | 1.30 |
| `cache-2048` | `parse` on 100,000 random lines of `uas`, cache of 2,048 | 4.13 s ± 103 ms | 3.12 s ± 170 ms | 1.33 |
| `cache-3072` | `parse` on 100,000 random lines of `uas`, cache of 3,072 | 632 ms ± 32 ms | 656 ms ± 41 ms | 0.96 |
| `cache-4096` | `parse` on 100,000 random lines of `uas`, cache of 4,096 | 655 ms ± 50 ms | 709 ms ± 44 ms | 0.92 |

The port is about 1.3 times as fast when it has to try the patterns. It is slower at compiling them (about 41 ms
against 11 ms per parser), at answering from the cache, and at starting the three tasks of a cached `parse`; there,
calling `parse_user_agent`, `parse_os` and `parse_device` directly is much cheaper. The two are close with 16 tasks
and with a cache that holds all 2,515 distinct lines.

uap-go's own three benchmarks are the `parser`, `parser-with-options` and `cache-*` workloads. They
aren't `blood bench` functions because those can't use services, and `parse` needs `std.tasks.Tasks`.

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
