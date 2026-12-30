# Blood User Agent parser

This is the [Blood](https://github.com/anomalyco/blood) implementation of the
[ua-parser](https://github.com/ua-parser), ported from [uap-go](https://github.com/ua-parser/uap-go).

# Usage

## Install

```sh
blood pkg add github:Siemko/uap-blood@v0.1.4 --name uaparser --path uaparser
```

It is built and tested with Blood 0.0.28.

## Updating

`uap-core` definitions are, by default, compiled into this package. To regenerate them from the latest
`uap-core`, run `./build.sh --update`. All changes to regexes for detection must be made to the `uap-core`
repository, and then pulled in to this repository with that script, which updates the submodule.

The built-in definitions differ from uap-go's in one way. uap-go's `build.sh` drops every line that contains a
`#`, which loses the `os/macos#…` pattern and gives its replacements to the Roku entry, so uap-go's `New()`
reports Roku players as Mac OS X. This port keeps the pattern. With definitions read from uap-core's
`regexes.yaml`, the two agree.

## Testing

```sh
git submodule update --init
blood pkg fetch
blood test --release
```

When adding a new feature you can check for data races with `blood test --tsan --timeout 900`.

## Benching

```sh
blood build uap_bench.main -o build/uap_bench
./build/uap_bench
```

# Example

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

# Authors

* [Dominik Guzy](https://github.com/Siemko)

(Based on uap-go by Yihuan Zhou, which is based on the Java implementation by Steve Jiang and uses agent data
from BrowserScope)
