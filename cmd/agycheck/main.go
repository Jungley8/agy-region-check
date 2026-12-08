package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Jungley8/agy-region-check/internal/check"
	"github.com/Jungley8/agy-region-check/internal/regions"
)

var version = "dev"

func main() {
	proxyFlag := flag.String("proxy", "", "proxy URL (http://, https://, socks5://)")
	direct := flag.Bool("direct", false, "ignore proxy settings and connect directly")
	deep := flag.Bool("deep", false, "run the exact agy API check with local credentials")
	jsonOut := flag.Bool("json", false, "print JSON")
	short := flag.Bool("short", false, "print one line: OK, NO, or ?")
	timeout := flag.Duration("timeout", 15*time.Second, "request timeout")
	showVersion := flag.Bool("version", false, "print version")
	list := flag.Bool("list", false, "print the supported region table")
	flag.Parse()

	if *showVersion {
		fmt.Println("agycheck " + version)
		return
	}
	if *list {
		table, err := regions.Load()
		if err != nil {
			fail(err)
		}
		fmt.Printf("source: %s\nupdated: %s\nregions: %d\n", table.Source, table.Updated, len(table.Countries))
		return
	}

	result, err := check.Run(context.Background(), check.Options{
		ProxyFlag: *proxyFlag,
		Direct:    *direct,
		Deep:      *deep,
		Timeout:   *timeout,
	})
	if err != nil {
		fail(err)
	}
	if *jsonOut {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(result); err != nil {
			fail(err)
		}
	} else if *short {
		printShort(result)
	} else {
		printLong(result)
	}

	if result.Uncertain {
		os.Exit(2)
	}
	if !result.Supported {
		os.Exit(1)
	}
}

func printShort(result *check.Result) {
	prefix := "?"
	if !result.Uncertain {
		if result.Supported {
			prefix = "OK"
		} else {
			prefix = "NO"
		}
	}
	if result.CountryCode != "" {
		fmt.Printf("%s %s\n", prefix, result.CountryCode)
		return
	}
	fmt.Println(prefix)
}

func printLong(result *check.Result) {
	verdict := "unknown"
	colour := yellow
	if !result.Uncertain {
		if result.Supported {
			verdict = "supported"
			colour = green
		} else {
			verdict = "NOT supported"
			colour = red
		}
	}
	if useColour() {
		fmt.Printf("%sagy: %s%s\n", colour, verdict, reset)
	} else {
		fmt.Printf("agy: %s\n", verdict)
	}
	if result.CountryCode != "" {
		fmt.Printf("country: %s (%s)\n", result.CountryCode, result.CountryName)
	}
	fmt.Printf("source: %s\n", result.Source)
	fmt.Printf("proxy: %s (%s)\n", result.ProxyURL, result.ProxySource)
	if result.Google.Host != "" {
		fmt.Printf("google: %s (%s)\n", result.Google.CountryCode, result.Google.Host)
	} else if result.Google.Note != "" {
		fmt.Printf("google: %s\n", result.Google.Note)
	}
	for _, item := range result.IP {
		fmt.Printf("ip: %s %s (%s)\n", item.IP, item.CountryCode, item.Source)
	}
	if result.Deep != nil {
		fmt.Printf("deep: %s\n", deepText(result.Deep))
	}
	for _, note := range result.Notes {
		fmt.Printf("note: %s\n", note)
	}
}

func deepText(result *check.DeepResult) string {
	if result == nil {
		return "not checked"
	}
	if !result.Checked {
		return result.Message
	}
	if result.Supported {
		return fmt.Sprintf("supported (HTTP %d, %s)", result.Status, result.Message)
	}
	if result.DetectedLocation != "" {
		return fmt.Sprintf("NOT supported — %s (detected %s)", result.Message, result.DetectedLocation)
	}
	return "NOT supported — " + result.Message
}

func useColour() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	info, err := os.Stdout.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "agycheck:", err)
	os.Exit(2)
}

const (
	reset  = "\033[0m"
	green  = "\033[32m"
	red    = "\033[31m"
	yellow = "\033[33m"
)
