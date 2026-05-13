package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	switch cmd {
	case "parse":
		parseCmd(os.Args[2:])
	case "parse-jacoco":
		parseJacocoCmd(os.Args[2:])
	case "merge":
		mergeCmd(os.Args[2:])
	case "report":
		reportCmd(os.Args[2:])
	case "diff":
		diffCmd(os.Args[2:])
	default:
		fmt.Printf("Unknown command: %s\n\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: cover-tool <command> [options]")
	fmt.Println("\nCommands:")
	fmt.Println("  parse          Parse Go coverage profile")
	fmt.Println("  parse-jacoco   Parse JaCoCo XML report")
	fmt.Println("  merge          Merge multiple coverage profiles")
	fmt.Println("  report         Generate HTML coverage report")
	fmt.Println("  diff           Compare two coverage reports")
	fmt.Println("\nExamples:")
	fmt.Println("  go run main.go parse coverage.out")
	fmt.Println("  go run main.go report --profiles coverage1.out,coverage2.out --output report.html")
}

func parseCmd(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: cover-tool parse <coverage-file>")
		os.Exit(1)
	}

	filename := args[0]
	profile, err := ParseCoverageProfile(filename)
	if err != nil {
		fmt.Printf("Error parsing profile: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Parsed coverage profile:\n")
	fmt.Printf("  Total files: %d\n", len(profile.Files))
	for file, data := range profile.Files {
		covered := 0
		for _, block := range data.Blocks {
			if block.Count > 0 {
				covered += block.NumStmt
			}
		}
		percent := 0.0
		if data.TotalStmt > 0 {
			percent = float64(covered) / float64(data.TotalStmt) * 100
		}
		fmt.Printf("  %s: %.1f%% (%d/%d statements)\n", file, percent, covered, data.TotalStmt)
	}
}

func parseJacocoCmd(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: cover-tool parse-jacoco <jacoco-xml-file>")
		os.Exit(1)
	}

	filename := args[0]
	profile, err := ParseJacocoXML(filename)
	if err != nil {
		fmt.Printf("Error parsing JaCoCo XML: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Parsed JaCoCo XML:\n")
	fmt.Printf("  Total packages: %d\n", len(profile.Files))
	for file, data := range profile.Files {
		covered := 0
		for _, block := range data.Blocks {
			if block.Count > 0 {
				covered += block.NumStmt
			}
		}
		percent := 0.0
		if data.TotalStmt > 0 {
			percent = float64(covered) / float64(data.TotalStmt) * 100
		}
		fmt.Printf("  %s: %.1f%% (%d/%d statements)\n", file, percent, covered, data.TotalStmt)
	}
}

func mergeCmd(args []string) {
	fs := flag.NewFlagSet("merge", flag.ExitOnError)
	output := fs.String("output", "merged.out", "Output file for merged profile")
	minCoverage := fs.Float64("min-coverage", 0, "Minimum coverage percentage (0-100)")
	fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Println("Usage: cover-tool merge [--output merged.out] [--min-coverage N] <profile1> [profile2...]")
		os.Exit(1)
	}

	profiles := make([]*CoverageProfile, fs.NArg())
	var err error
	for i, filename := range fs.Args() {
		profiles[i], err = ParseCoverageProfile(filename)
		if err != nil {
			fmt.Printf("Error parsing %s: %v\n", filename, err)
			os.Exit(1)
		}
	}

	merged := MergeProfiles(profiles...)
	err = WriteCoverageProfile(merged, *output)
	if err != nil {
		fmt.Printf("Error writing merged profile: %v\n", err)
		os.Exit(1)
	}

	totalCoverage := CalculateTotalCoverage(merged)
	fmt.Printf("Merged coverage: %.2f%%\n", totalCoverage)
	fmt.Printf("Wrote merged profile to %s\n", *output)

	if *minCoverage > 0 && totalCoverage < *minCoverage {
		fmt.Printf("ERROR: Coverage %.2f%% is below threshold %.2f%%\n", totalCoverage, *minCoverage)
		os.Exit(1)
	}
}

func reportCmd(args []string) {
	fs := flag.NewFlagSet("report", flag.ExitOnError)
	profilesFlag := fs.String("profiles", "", "Comma-separated list of coverage profiles")
	output := fs.String("output", "coverage.html", "Output HTML file")
	minCoverage := fs.Float64("min-coverage", 0, "Minimum coverage percentage (0-100)")
	fs.Parse(args)

	if *profilesFlag == "" {
		fmt.Println("Usage: cover-tool report --profiles <profile1,profile2...> [--output report.html] [--min-coverage N]")
		os.Exit(1)
	}

	profileFilenames := strings.Split(*profilesFlag, ",")
	profiles := make([]*CoverageProfile, len(profileFilenames))
	var err error
	for i, filename := range profileFilenames {
		profiles[i], err = ParseCoverageProfile(filename)
		if err != nil {
			fmt.Printf("Error parsing %s: %v\n", filename, err)
			os.Exit(1)
		}
	}

	merged := MergeProfiles(profiles...)
	err = GenerateHTMLReport(merged, *output)
	if err != nil {
		fmt.Printf("Error generating report: %v\n", err)
		os.Exit(1)
	}

	totalCoverage := CalculateTotalCoverage(merged)
	fmt.Printf("Total coverage: %.2f%%\n", totalCoverage)
	fmt.Printf("Wrote HTML report to %s\n", *output)

	if *minCoverage > 0 && totalCoverage < *minCoverage {
		fmt.Printf("ERROR: Coverage %.2f%% is below threshold %.2f%%\n", totalCoverage, *minCoverage)
		os.Exit(1)
	}
}

func diffCmd(args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: cover-tool diff <profile1> <profile2>")
		os.Exit(1)
	}

	before, err := ParseCoverageProfile(args[0])
	if err != nil {
		fmt.Printf("Error parsing %s: %v\n", args[0], err)
		os.Exit(1)
	}

	after, err := ParseCoverageProfile(args[1])
	if err != nil {
		fmt.Printf("Error parsing %s: %v\n", args[1], err)
		os.Exit(1)
	}

	result := DiffProfiles(before, after)
	PrintDiffResult(result)
}
