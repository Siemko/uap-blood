// The Go side of the benchmark and differential check. bench/blood is the same program on the
// Blood port.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/ua-parser/uap-go/uaparser"
	"go.yaml.in/yaml/v3"
)

// uap-go's embedded definitions lack the patterns that contain a #, so read uap-core's own.
var definitions uaparser.RegexDefinitions

// The user agents of uap-go's benchmark_test.go.
var uas = []string{
	"Mozilla/5.0 (Windows NT 6.0; rv:2.0b6pre) Gecko/20100907 Firefox/4.0b6pre",
	"Mozilla/5.0 (Windows NT 5.2; rv:2.0.1) Gecko/20100101 Firefox/4.0.1",
	"Mozilla/5.0 (Windows NT 6.0; rv:2.0b6pre) Gecko/20100907 Firefox/4.0b6pre",
	"Mozilla/5.0 (Windows NT 5.2; rv:2.1.1) Gecko/ Firefox/5.0.1",
	"Mozilla/5.0 (Windows; U; Windows NT 6.1; fr; rv:1.9.2.8) Gecko/20100722 Firefox 3.6.8 GTB7.1",
	"Mozilla/5.0 (Windows NT 5.2; rv:2.0.1) Gecko Firefox/5.0.1",
	"Mozilla/5.0 (Android; Linux armv7l; rv:2.0b6pre) Gecko/20100907 Firefox/4.0b6pre Fennec/2.0b1pre",
	"Mozilla/5.0 (X11; U; Linux x86_64; en-US; rv:1.9.1.8) Gecko/20100408 Thunderbird/3.0.3",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.5; rv:2.0.1) Gecko/20100101 Firefox/4.0.1 SeaMonkey/2.1.1",
	"ACS-NF\t3.0\tACS-NF/3.0 NEC-c616/001.00",
	"BlackBerry7730\t3.7.1\tBlackBerry7730/3.7.1 UP.Link/5.1.2.5",
	"Galeon\t1.3.18\tMozilla/5.0 (X11; U; Linux i686; en-US; rv:1.7.3) Gecko/20041020 Galeon/1.3.18",
	"Opera/9.80 (J2ME/MIDP; Opera Mini/7.1.32052/35.5706; U; id) Presto/2.8.119 Version/11.10",
}

func newParser(cacheSize int) *uaparser.Parser {
	p, err := uaparser.New(uaparser.WithRegexDefinitions(definitions), uaparser.WithCacheSize(cacheSize))
	if err != nil {
		panic(err)
	}
	return p
}

func parseDirect(p *uaparser.Parser, line string) int {
	return len(p.ParseUserAgent(line).Family) + len(p.ParseOs(line).Family) + len(p.ParseDevice(line).Family)
}

func nextRandom(x *uint64) uint64 {
	*x = *x*6364136223846793005 + 1442695040888963407
	return *x >> 33
}

func directAll(p *uaparser.Parser, lines []string) int {
	sum := 0
	for _, line := range lines {
		sum += parseDirect(p, line)
	}
	return sum
}

var sink int

func measure(workload string, lines []string) (int, time.Duration) {
	if workload == "new" {
		start := time.Now()
		for i := 0; i < 20; i++ {
			newParser(1024)
		}
		return 20, time.Since(start)
	}
	sizes := map[string]int{
		"cold": 1, "cold-parse": 1, "cold-16": 1, "hot": 1024, "hot-16": 1024, "parser": 1024, "parser-with-options": 1024,
		"cache-1024": 1024, "cache-2048": 2048, "cache-3072": 3072, "cache-4096": 4096,
	}
	size, ok := sizes[workload]
	if !ok {
		usage()
	}
	p := newParser(size)
	if workload == "parser-with-options" {
		var err error
		p, err = uaparser.New(uaparser.WithRegexDefinitions(definitions),
			uaparser.WithMode(uaparser.EOsLookUpMode|uaparser.EUserAgentLookUpMode),
			uaparser.WithMatchIdxNotOk(20),
			uaparser.WithSort(true, uaparser.WithMissesThreshold(100)),
			uaparser.WithDebug(true),
			uaparser.WithCacheSize(1024),
		)
		if err != nil {
			panic(err)
		}
	}
	ops, sum := len(lines), 0
	const passes = 5
	start := time.Now()
	switch workload {
	case "cold":
		ops *= passes
		for i := 0; i < passes; i++ {
			sum += directAll(p, lines)
		}
	case "cold-parse":
		ops *= passes
		for i := 0; i < passes; i++ {
			for _, line := range lines {
				if p.Parse(line).UserAgent != nil {
					sum++
				}
			}
		}
	case "cold-16":
		var wg sync.WaitGroup
		sums := make([]int, 16)
		for i := range sums {
			wg.Add(1)
			go func() {
				defer wg.Done()
				sums[i] = directAll(p, lines)
			}()
		}
		wg.Wait()
		for _, n := range sums {
			sum += n
		}
		ops *= 16
	case "hot-16":
		directAll(p, lines[:500])
		start = time.Now()
		var wg sync.WaitGroup
		sums := make([]int, 16)
		for i := range sums {
			wg.Add(1)
			go func() {
				defer wg.Done()
				x := uint64(i)
				for range 500_000 {
					sums[i] += parseDirect(p, lines[nextRandom(&x)%500])
				}
			}()
		}
		wg.Wait()
		for _, n := range sums {
			sum += n
		}
		ops = 16 * 500_000
	case "hot":
		ops = 20_000_000
		for i := 0; i < ops; i++ {
			sum += parseDirect(p, uas[i%len(uas)])
		}
	case "parser", "parser-with-options":
		ops = 2_000_000
		for i := 0; i < ops; i++ {
			if p.Parse(uas[i%len(uas)]).UserAgent != nil {
				sum++
			}
		}
	default:
		ops = 100_000
		x := uint64(1)
		for i := 0; i < ops; i++ {
			if p.Parse(lines[nextRandom(&x)%uint64(len(lines))]).UserAgent != nil {
				sum++
			}
		}
	}
	elapsed := time.Since(start)
	sink = sum
	return ops, elapsed
}

func dump(lines []string) {
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	p := newParser(1024)
	for _, line := range lines {
		ua, o, d := p.ParseUserAgent(line), p.ParseOs(line), p.ParseDevice(line)
		fmt.Fprintf(out, "%s\t%s\t%s\t%s\t", ua.Family, ua.Major, ua.Minor, ua.Patch)
		fmt.Fprintf(out, "%s\t%s\t%s\t%s\t%s\t", o.Family, o.Major, o.Minor, o.Patch, o.PatchMinor)
		fmt.Fprintf(out, "%s\t%s\t%s\t%s\t%s\n", d.Family, d.Brand, d.Model, ua.ToString(), o.ToString())
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "Usage: uap_bench dump|WORKLOAD FILE")
	os.Exit(2)
}

func main() {
	if len(os.Args) < 3 {
		usage()
	}
	regexes, err := os.ReadFile("uap-core/regexes.yaml")
	if err != nil {
		panic(err)
	}
	if err := yaml.Unmarshal(regexes, &definitions); err != nil {
		panic(err)
	}
	data, err := os.ReadFile(os.Args[2])
	if err != nil {
		panic(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if os.Args[1] == "dump" {
		dump(lines)
		return
	}
	ops, elapsed := measure(os.Args[1], lines)
	fmt.Println(elapsed.Nanoseconds() / int64(ops))
}
