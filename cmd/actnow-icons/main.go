// Command actnow-icons generates Go source (solar_gen.go) containing the
// Solar icons an ActNow app uses, from the @iconify-json/solar npm package
// at a pinned version verified against its SHA-256 digest. Only the icons
// listed in the names file are emitted, each in its Linear and Bold
// variants (or single duotone variant when a full duotone name is listed).
//
// Usage:
//
//	actnow-icons [--app NAME] [--names names.txt] [--out solar_gen.go] [--pkg icons] [--tarball FILE | --json FILE]
//
// In an app's internal/icons package:
//
//	//go:generate go run github.com/hehehai/actnowkit/cmd/actnow-icons --app Refto --names names.txt --out solar_gen.go --pkg icons
//
// Solar is by 480 Design, under CC BY 4.0
// (https://creativecommons.org/licenses/by/4.0/).
package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

// The pinned @iconify-json/solar package.
const (
	solarVersion = "1.2.13"
	solarURL     = "https://registry.npmjs.org/@iconify-json/solar/-/solar-" + solarVersion + ".tgz"
	solarSHA256  = "9efec9045e9188c5dd5cf9de52f8ad968ffabee565026480a6c74bfe63b3bbc2"
)

// iconSet is the subset of an IconifyJSON file read by the generator.
type iconSet struct {
	Width   int                              `json:"width"`
	Height  int                              `json:"height"`
	Icons   map[string]struct{ Body string } `json:"icons"`
	Aliases map[string]struct {
		Parent string `json:"parent"`
	} `json:"aliases"`
}

type options struct {
	app        string
	namesPath  string
	outPath    string
	pkgName    string
	tarball    string
	jsonPath   string
	skipVerify bool
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "actnow-icons:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	var opts options
	var shortOut string
	fs := flag.NewFlagSet("actnow-icons", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&opts.app, "app", "", "application name recorded in the generated header comment")
	fs.StringVar(&opts.namesPath, "names", "names.txt", "file listing icon base names, one per line")
	fs.StringVar(&opts.outPath, "out", "", "output Go source file (default solar_gen.go)")
	fs.StringVar(&shortOut, "o", "", "alias for -out")
	fs.StringVar(&opts.pkgName, "pkg", "icons", "Go package name for the generated file")
	fs.StringVar(&opts.tarball, "tarball", "", "read @iconify-json/solar .tgz from this path instead of downloading")
	fs.StringVar(&opts.jsonPath, "json", "", "read extracted IconifyJSON icons.json directly (offline)")
	fs.BoolVar(&opts.skipVerify, "skip-verify", false, "skip pinned SHA-256 verification when using -tarball")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if opts.outPath != "" && shortOut != "" && opts.outPath != shortOut {
		return errors.New("conflicting -out and -o values")
	}
	if opts.outPath == "" {
		if shortOut != "" {
			opts.outPath = shortOut
		} else {
			opts.outPath = "solar_gen.go"
		}
	}
	opts.pkgName = strings.TrimSpace(opts.pkgName)
	if opts.pkgName == "" {
		return errors.New("-pkg must not be empty")
	}
	if opts.tarball != "" && opts.jsonPath != "" {
		return errors.New("-tarball and -json cannot both be set")
	}

	raw, err := loadIconsJSON(opts)
	if err != nil {
		return err
	}
	var set iconSet
	if err := json.Unmarshal(raw, &set); err != nil {
		return fmt.Errorf("parse icons.json: %w", err)
	}
	list, err := readNames(opts.namesPath)
	if err != nil {
		return err
	}
	src, err := generate(&set, list, opts.pkgName, opts.app)
	if err != nil {
		return err
	}
	if err := os.WriteFile(opts.outPath, src, 0o644); err != nil {
		return err
	}
	if stdout != nil {
		if opts.app != "" {
			fmt.Fprintf(stdout, "actnow-icons (%s): %d icons (Linear and Bold) from @iconify-json/solar %s → %s\n",
				opts.app, len(list), solarVersion, opts.outPath)
		} else {
			fmt.Fprintf(stdout, "actnow-icons: %d icons (Linear and Bold) from @iconify-json/solar %s → %s\n",
				len(list), solarVersion, opts.outPath)
		}
	}
	return nil
}

func loadIconsJSON(opts options) ([]byte, error) {
	if opts.jsonPath != "" {
		return os.ReadFile(opts.jsonPath)
	}
	data, err := fetch(opts.tarball)
	if err != nil {
		return nil, err
	}
	if opts.tarball == "" || !opts.skipVerify {
		if got := sha256.Sum256(data); hex.EncodeToString(got[:]) != solarSHA256 {
			return nil, fmt.Errorf("the package's SHA-256 is %x, want %s", got, solarSHA256)
		}
	}
	return extract(data, "package/icons.json")
}

func fetch(path string) ([]byte, error) {
	if path != "" {
		return os.ReadFile(path)
	}
	cl := &http.Client{Timeout: 2 * time.Minute}
	resp, err := cl.Get(solarURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", solarURL, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 64<<20))
}

// extract reads one named entry from a .tgz archive.
func extract(tgz []byte, name string) ([]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(tgz))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil, fmt.Errorf("no %s in the package", name)
		}
		if err != nil {
			return nil, err
		}
		if h.Name == name {
			return io.ReadAll(io.LimitReader(tr, 64<<20))
		}
	}
}

// readNames reads icon base names (without -linear or -bold, or a full
// duotone variant name); # starts a comment. Results are deduplicated and
// sorted alphabetically.
func readNames(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	seen := map[string]bool{}
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line, _, _ := strings.Cut(sc.Text(), "#")
		if line = strings.TrimSpace(line); line != "" && !seen[line] {
			seen[line] = true
			out = append(out, line)
		}
	}
	sort.Strings(out)
	return out, sc.Err()
}

// body finds an icon's SVG body, resolving a non-transforming alias if needed.
func body(set *iconSet, name string) (string, error) {
	if ic, ok := set.Icons[name]; ok {
		return ic.Body, nil
	}
	if al, ok := set.Aliases[name]; ok {
		if ic, ok := set.Icons[al.Parent]; ok {
			return ic.Body, nil
		}
	}
	return "", fmt.Errorf("no icon %q in Solar %s", name, solarVersion)
}

// variants returns an icon's Linear and Bold SVG bodies, or a single
// duotone body for both when n ends in "-line-duotone" or "-bold-duotone".
func variants(set *iconSet, n string) (lin, bold string, err error) {
	if strings.HasSuffix(n, "-line-duotone") || strings.HasSuffix(n, "-bold-duotone") {
		lin, err = body(set, n)
		return lin, lin, err
	}
	if lin, err = body(set, n+"-linear"); err != nil {
		return "", "", err
	}
	bold, err = body(set, n+"-bold")
	return lin, bold, err
}

// goName converts "user-speak-rounded" to "UserSpeakRounded".
func goName(base string) string {
	var b strings.Builder
	for _, part := range strings.Split(base, "-") {
		if part == "" {
			continue
		}
		b.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return b.String()
}

func generate(set *iconSet, names []string, pkgName, appName string) ([]byte, error) {
	var b bytes.Buffer
	if app := strings.TrimSpace(appName); app != "" {
		fmt.Fprintf(&b, "// Code generated by actnow-icons (%s); DO NOT EDIT.\n\n", app)
	} else {
		fmt.Fprintf(&b, "// Code generated by actnow-icons; DO NOT EDIT.\n\n")
	}
	fmt.Fprintf(&b, "// Solar icons by 480 Design (https://www.figma.com/community/file/1166831539721848736),\n")
	fmt.Fprintf(&b, "// CC BY 4.0 (https://creativecommons.org/licenses/by/4.0/), from @iconify-json/solar %s.\n\n", solarVersion)
	fmt.Fprintf(&b, "package %s\n\n", pkgName)
	fmt.Fprintf(&b, "// SolarVersion is the version of @iconify-json/solar the icons come from.\nconst SolarVersion = %q\n\n", solarVersion)
	fmt.Fprintf(&b, "var (\n")
	for _, n := range names {
		lin, bold, err := variants(set, n)
		if err != nil {
			return nil, err
		}
		id := goName(n)
		fmt.Fprintf(&b, "\t// %s is Solar's %q.\n", id, n)
		fmt.Fprintf(&b, "\t%s = solar(%q,\n\t\t%q,\n\t\t%q)\n", id, n, lin, bold)
	}
	fmt.Fprintf(&b, ")\n")
	return format.Source(b.Bytes())
}
