package main

import (
	"bufio"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"unicode"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"
)

const (
	defaultGomodFile    = "./go.mod"
	defaultGrypeTsvFile = "./grype.tsv"
)

func main() {
	gomodFile := flag.String("gomod", defaultGomodFile, "path to go.mod file")
	grypeTsvFile := flag.String("grype.tsv", defaultGrypeTsvFile, "path to simplified grype.tsv file")
	flag.Parse()

	libUpdateInfo, err := loadGrypeTsvFile(*grypeTsvFile)
	if err != nil {
		slog.Error("could not load grype tsv", "err", err, "file", *grypeTsvFile)
		os.Exit(1)
	}

	if err := updateGomodFile(*gomodFile, libUpdateInfo); err != nil {
		slog.Error("could not update go.mod", "err", err, "file", *gomodFile)
		os.Exit(1)
	}
}

// normVer makes sure a version has the "v" prefix that semver and go.mod need.
func normVer(v string) string {
	v = strings.TrimSpace(v)
	if v != "" && !strings.HasPrefix(v, "v") {
		return "v" + v
	}
	return v
}

// loadGrypeTsvFile reads lines of: <module>\t<current version>\t<fixed version>
// and returns a map of "<module> <current version>" -> highest fixed version.
func loadGrypeTsvFile(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	libInfo := make(map[string]string)

	sc := bufio.NewScanner(f)
	lineNum := 0
	for sc.Scan() {
		lineNum++
		line := sc.Text() // Scanner already strips \n and \r\n

		if strings.TrimSpace(line) == "" {
			continue
		}

		// Split on tab only, so empty columns stay in place.
		fields := strings.Split(line, "\t")
		if len(fields) != 3 {
			slog.Error("could not parse line", "line", line, "lineNum", lineNum, "file", path)
			continue
		}

		module := strings.TrimSpace(fields[0])
		current := normVer(fields[1])
		fixed := normVer(fields[2])

		if !semver.IsValid(current) || !semver.IsValid(fixed) {
			slog.Warn("skipping line with invalid version", "line", line, "lineNum", lineNum, "file", path)
			continue
		}

		key := module + " " + current
		prev, ok := libInfo[key]
		if !ok || semver.Compare(fixed, prev) > 0 {
			libInfo[key] = fixed
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return libInfo, nil
}

// updateGomodFile prints go.mod to stdout with vulnerable versions bumped to
// the fixed versions in libInfo. Indentation and "// indirect" comments are kept.
func updateGomodFile(gomodFile string, libInfo map[string]string) error {
	data, err := os.ReadFile(gomodFile)
	if err != nil {
		return err
	}

	f, err := modfile.ParseLax(gomodFile, data, nil)
	if err != nil {
		return err
	}

	for _, req := range f.Require {
		key := req.Mod.Path + " " + req.Mod.Version
		if fixed, ok := libInfo[key]; ok && semver.Compare(fixed, req.Mod.Version) > 0 {
			if err := f.AddRequire(req.Mod.Path, fixed); err != nil {
				return err
			}
		}
	}
	updated, err := f.Format()
	if err != nil {
		return err
	}
	// return os.Writefile(gomodFile, update, 0644) // 0644 is the file perms, rw-r-r
	fmt.Printf("%s", updated)
	return nil
}

 // updateGomodFile prints go.mod to stdout with vulnerable versions bumped to
 // the fixed versions in libInfo. Indentation and "// indirect" comments are kept.
 // V1 iteration uses home-grown parsing
func updateGomodFileV1(path string, libInfo map[string]string) error {
	f, err := os.Open(path)
 	if err != nil {
 		return err
 	}
	defer f.Close()

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		origLine := sc.Text()

		// Remember the leading whitespace so it can be restored.
		trimmed := strings.TrimLeftFunc(origLine, unicode.IsSpace)
		indent := origLine[:len(origLine)-len(trimmed)]

		fields := strings.Fields(trimmed)
 
		// Single-line form: "require github.com/foo/bar v1.2.3"
		off := 0
		if len(fields) > 0 && fields[0] == "require" {
			off = 1
		}
		if len(fields) >= off+2 {
			current := fields[off+1]
			key := fields[off] + " " + current
			if fixed, ok := libInfo[key]; ok && semver.Compare(fixed, current) > 0 {
				fields[off+1] = fixed
				fmt.Fprintln(out, indent+strings.Join(fields, " "))
				continue
 			}
 		}

		fmt.Fprintln(out, origLine)
 	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
 	return nil
 }
