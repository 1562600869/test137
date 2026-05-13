package main

import (
	"bufio"
	"encoding/xml"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type CoverageBlock struct {
	StartLine int
	StartCol  int
	EndLine   int
	EndCol    int
	NumStmt   int
	Count     int
}

type FileCoverage struct {
	Filename  string
	Blocks    []CoverageBlock
	TotalStmt int
}

type CoverageProfile struct {
	Mode  string
	Files map[string]*FileCoverage
}

func ParseCoverageProfile(filename string) (*CoverageProfile, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	profile := &CoverageProfile{
		Files: make(map[string]*FileCoverage),
	}

	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if lineNum == 1 {
			if strings.HasPrefix(line, "mode: ") {
				profile.Mode = strings.TrimPrefix(line, "mode: ")
				continue
			}
		}

		if line == "" {
			continue
		}

		block, filename, err := parseCoverageLine(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNum, err)
		}

		if _, exists := profile.Files[filename]; !exists {
			profile.Files[filename] = &FileCoverage{
				Filename: filename,
			}
		}
		profile.Files[filename].Blocks = append(profile.Files[filename].Blocks, block)
		profile.Files[filename].TotalStmt += block.NumStmt
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner error: %w", err)
	}

	return profile, nil
}

func parseCoverageLine(line string) (CoverageBlock, string, error) {
	lastSpace := strings.LastIndex(line, " ")
	if lastSpace == -1 {
		return CoverageBlock{}, "", fmt.Errorf("invalid line format")
	}

	countStr := line[lastSpace+1:]
	count, err := strconv.Atoi(countStr)
	if err != nil {
		return CoverageBlock{}, "", fmt.Errorf("invalid count: %w", err)
	}

	rest := line[:lastSpace]
	secondLastSpace := strings.LastIndex(rest, " ")
	if secondLastSpace == -1 {
		return CoverageBlock{}, "", fmt.Errorf("invalid line format")
	}

	numStmtStr := rest[secondLastSpace+1:]
	numStmt, err := strconv.Atoi(numStmtStr)
	if err != nil {
		return CoverageBlock{}, "", fmt.Errorf("invalid numstmt: %w", err)
	}

	filenameAndRange := rest[:secondLastSpace]
	rangeStart := strings.LastIndex(filenameAndRange, " ")
	if rangeStart == -1 {
		return CoverageBlock{}, "", fmt.Errorf("invalid line format")
	}

	filename := filenameAndRange[:rangeStart]
	rangeStmt := filenameAndRange[rangeStart+1:]

	rangeParts := strings.Split(rangeStmt, ",")
	if len(rangeParts) != 2 {
		return CoverageBlock{}, "", fmt.Errorf("invalid range format")
	}

	startParts := strings.Split(rangeParts[0], ".")
	if len(startParts) != 2 {
		return CoverageBlock{}, "", fmt.Errorf("invalid start position")
	}

	endParts := strings.Split(rangeParts[1], ".")
	if len(endParts) != 2 {
		return CoverageBlock{}, "", fmt.Errorf("invalid end position")
	}

	startLine, err := strconv.Atoi(startParts[0])
	if err != nil {
		return CoverageBlock{}, "", fmt.Errorf("invalid start line: %w", err)
	}

	startCol, err := strconv.Atoi(startParts[1])
	if err != nil {
		return CoverageBlock{}, "", fmt.Errorf("invalid start column: %w", err)
	}

	endLine, err := strconv.Atoi(endParts[0])
	if err != nil {
		return CoverageBlock{}, "", fmt.Errorf("invalid end line: %w", err)
	}

	endCol, err := strconv.Atoi(endParts[1])
	if err != nil {
		return CoverageBlock{}, "", fmt.Errorf("invalid end column: %w", err)
	}

	return CoverageBlock{
		StartLine: startLine,
		StartCol:  startCol,
		EndLine:   endLine,
		EndCol:    endCol,
		NumStmt:   numStmt,
		Count:     count,
	}, filename, nil
}

func WriteCoverageProfile(profile *CoverageProfile, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)

	if profile.Mode != "" {
		fmt.Fprintf(writer, "mode: %s\n", profile.Mode)
	}

	var filenames []string
	for name := range profile.Files {
		filenames = append(filenames, name)
	}
	sort.Strings(filenames)

	for _, name := range filenames {
		fileCov := profile.Files[name]
		for _, block := range fileCov.Blocks {
			fmt.Fprintf(writer, "%s %d.%d,%d.%d %d %d\n",
				name,
				block.StartLine, block.StartCol,
				block.EndLine, block.EndCol,
				block.NumStmt, block.Count)
		}
	}

	return writer.Flush()
}

func MergeProfiles(profiles ...*CoverageProfile) *CoverageProfile {
	merged := &CoverageProfile{
		Mode:  "set",
		Files: make(map[string]*FileCoverage),
	}

	for _, profile := range profiles {
		if profile.Mode != "" {
			merged.Mode = profile.Mode
		}

		for filename, fileCov := range profile.Files {
			if _, exists := merged.Files[filename]; !exists {
				merged.Files[filename] = &FileCoverage{
					Filename: filename,
				}
			}

			for _, block := range fileCov.Blocks {
				existing := findBlock(merged.Files[filename].Blocks, block)
				if existing == nil {
					newBlock := block
					merged.Files[filename].Blocks = append(merged.Files[filename].Blocks, newBlock)
					merged.Files[filename].TotalStmt += block.NumStmt
				} else {
					existing.Count += block.Count
				}
			}
		}
	}

	return merged
}

func findBlock(blocks []CoverageBlock, target CoverageBlock) *CoverageBlock {
	for i := range blocks {
		if blocks[i].StartLine == target.StartLine &&
			blocks[i].StartCol == target.StartCol &&
			blocks[i].EndLine == target.EndLine &&
			blocks[i].EndCol == target.EndCol {
			return &blocks[i]
		}
	}
	return nil
}

func CalculateFileCoverage(fileCov *FileCoverage) float64 {
	if fileCov.TotalStmt == 0 {
		return 0
	}

	covered := 0
	for _, block := range fileCov.Blocks {
		if block.Count > 0 {
			covered += block.NumStmt
		}
	}

	return float64(covered) / float64(fileCov.TotalStmt) * 100
}

func CalculateTotalCoverage(profile *CoverageProfile) float64 {
	totalStmt := 0
	totalCovered := 0

	for _, fileCov := range profile.Files {
		totalStmt += fileCov.TotalStmt
		for _, block := range fileCov.Blocks {
			if block.Count > 0 {
				totalCovered += block.NumStmt
			}
		}
	}

	if totalStmt == 0 {
		return 0
	}

	return float64(totalCovered) / float64(totalStmt) * 100
}

type JacocoReport struct {
	XMLName  xml.Name        `xml:"report"`
	Packages []JacocoPackage `xml:"package"`
}

type JacocoPackage struct {
	Name  string        `xml:"name,attr"`
	Files []JacocoFile  `xml:"sourcefile"`
}

type JacocoFile struct {
	Name   string         `xml:"name,attr"`
	Lines  []JacocoLine   `xml:"line"`
}

type JacocoLine struct {
	Number int `xml:"nr,attr"`
	Missed int `xml:"mi,attr"`
	Covered int `xml:"ci,attr"`
}

func ParseJacocoXML(filename string) (*CoverageProfile, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var report JacocoReport
	if err := xml.Unmarshal(data, &report); err != nil {
		return nil, fmt.Errorf("failed to parse XML: %w", err)
	}

	profile := &CoverageProfile{
		Mode:  "set",
		Files: make(map[string]*FileCoverage),
	}

	for _, pkg := range report.Packages {
		for _, file := range pkg.Files {
			filePath := pkg.Name + "/" + file.Name
			fileCov := &FileCoverage{
				Filename: filePath,
			}

			for _, line := range file.Lines {
				count := 0
				if line.Covered > 0 {
					count = 1
				}
				block := CoverageBlock{
					StartLine: line.Number,
					StartCol:  1,
					EndLine:   line.Number,
					EndCol:    1,
					NumStmt:   1,
					Count:     count,
				}
				fileCov.Blocks = append(fileCov.Blocks, block)
				fileCov.TotalStmt++
			}

			if len(fileCov.Blocks) > 0 {
				profile.Files[filePath] = fileCov
			}
		}
	}

	return profile, nil
}

type HTMLTemplateData struct {
	TotalCoverage float64
	Packages      []PackageCoverage
}

type PackageCoverage struct {
	Name        string
	Coverage    float64
	Files       []FileCoverageDisplay
}

type FileCoverageDisplay struct {
	Filename  string
	Coverage  float64
	Covered   int
	Total     int
}

const htmlTemplate = `<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Code Coverage Report</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        h1 { color: #333; }
        .summary { font-size: 1.2em; margin: 20px 0; padding: 15px; background: #f5f5f5; border-radius: 5px; }
        .package { margin: 20px 0; border: 1px solid #ddd; border-radius: 5px; }
        .package-header { padding: 10px; background: #f0f0f0; cursor: pointer; }
        .file-list { padding: 10px; }
        .file { padding: 8px; margin: 5px 0; border-radius: 3px; }
        .high { background-color: #d4edda; color: #155724; }
        .medium { background-color: #fff3cd; color: #856404; }
        .low { background-color: #f8d7da; color: #721c24; }
        .coverage-bar { height: 20px; border-radius: 3px; overflow: hidden; }
        .coverage-fill { height: 100%; }
    </style>
</head>
<body>
    <h1>Code Coverage Report</h1>
    <div class="summary">
        <strong>Total Coverage:</strong> {{printf "%.2f" .TotalCoverage}}%
        <div class="coverage-bar">
            <div class="coverage-fill {{if ge .TotalCoverage 70.0}}high{{else if ge .TotalCoverage 40.0}}medium{{else}}low{{end}}" style="width: {{.TotalCoverage}}%"></div>
        </div>
    </div>
    {{range .Packages}}
    <div class="package">
        <div class="package-header">
            <strong>{{.Name}}</strong> - {{printf "%.2f" .Coverage}}%
        </div>
        <div class="file-list">
            {{range .Files}}
            <div class="file {{if ge .Coverage 70.0}}high{{else if ge .Coverage 40.0}}medium{{else}}low{{end}}">
                {{.Filename}}: {{printf "%.2f" .Coverage}}% ({{.Covered}}/{{.Total}} statements)
            </div>
            {{end}}
        </div>
    </div>
    {{end}}
</body>
</html>`

func GenerateHTMLReport(profile *CoverageProfile, outputFile string) error {
	packageMap := make(map[string][]*FileCoverage)
	for filename, fileCov := range profile.Files {
		pkg := filepath.Dir(filename)
		packageMap[pkg] = append(packageMap[pkg], fileCov)
	}

	var packages []PackageCoverage
	for pkgName, files := range packageMap {
		var fileDisplays []FileCoverageDisplay
		var totalPkgStmt, totalPkgCovered int
		for _, fileCov := range files {
			covered := 0
			for _, block := range fileCov.Blocks {
				if block.Count > 0 {
					covered += block.NumStmt
				}
			}
			totalPkgStmt += fileCov.TotalStmt
			totalPkgCovered += covered
			fileDisplays = append(fileDisplays, FileCoverageDisplay{
				Filename: filepath.Base(fileCov.Filename),
				Coverage: CalculateFileCoverage(fileCov),
				Covered:  covered,
				Total:    fileCov.TotalStmt,
			})
		}

		pkgCoverage := 0.0
		if totalPkgStmt > 0 {
			pkgCoverage = float64(totalPkgCovered) / float64(totalPkgStmt) * 100
		}

		sort.Slice(fileDisplays, func(i, j int) bool {
			return fileDisplays[i].Filename < fileDisplays[j].Filename
		})

		packages = append(packages, PackageCoverage{
			Name:     pkgName,
			Coverage: pkgCoverage,
			Files:    fileDisplays,
		})
	}

	sort.Slice(packages, func(i, j int) bool {
		return packages[i].Name < packages[j].Name
	})

	data := HTMLTemplateData{
		TotalCoverage: CalculateTotalCoverage(profile),
		Packages:      packages,
	}

	tmpl, err := template.New("coverage").Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	file, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	if err := tmpl.Execute(file, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

type FileDiff struct {
	Filename    string
	Before      float64
	After       float64
	Change      float64
}

type DiffResult struct {
	TotalBefore  float64
	TotalAfter   float64
	TotalChange  float64
	Added        []string
	Removed      []string
	Increased    []FileDiff
	Decreased    []FileDiff
	Unchanged    []FileDiff
}

func DiffProfiles(before, after *CoverageProfile) *DiffResult {
	result := &DiffResult{
		TotalBefore: CalculateTotalCoverage(before),
		TotalAfter:  CalculateTotalCoverage(after),
	}
	result.TotalChange = result.TotalAfter - result.TotalBefore

	seen := make(map[string]bool)

	for filename := range after.Files {
		seen[filename] = true
		beforeCov, exists := before.Files[filename]
		afterCov := after.Files[filename]

		if !exists {
			result.Added = append(result.Added, filename)
			continue
		}

		beforePercent := CalculateFileCoverage(beforeCov)
		afterPercent := CalculateFileCoverage(afterCov)
		change := afterPercent - beforePercent

		diff := FileDiff{
			Filename: filename,
			Before:   beforePercent,
			After:    afterPercent,
			Change:   change,
		}

		if change > 0.01 {
			result.Increased = append(result.Increased, diff)
		} else if change < -0.01 {
			result.Decreased = append(result.Decreased, diff)
		} else {
			result.Unchanged = append(result.Unchanged, diff)
		}
	}

	for filename := range before.Files {
		if !seen[filename] {
			result.Removed = append(result.Removed, filename)
		}
	}

	return result
}

func PrintDiffResult(result *DiffResult) {
	fmt.Printf("Coverage Diff Report\n")
	fmt.Printf("====================\n\n")
	fmt.Printf("Before: %.2f%%\n", result.TotalBefore)
	fmt.Printf("After:  %.2f%%\n", result.TotalAfter)
	fmt.Printf("Change: %+.2f%%\n\n", result.TotalChange)

	if len(result.Added) > 0 {
		fmt.Printf("New Files:\n")
		for _, f := range result.Added {
			fmt.Printf("  + %s\n", f)
		}
		fmt.Println()
	}

	if len(result.Removed) > 0 {
		fmt.Printf("Removed Files:\n")
		for _, f := range result.Removed {
			fmt.Printf("  - %s\n", f)
		}
		fmt.Println()
	}

	if len(result.Increased) > 0 {
		fmt.Printf("Coverage Increased:\n")
		for _, diff := range result.Increased {
			fmt.Printf("  + %s: %.2f%% -> %.2f%% (%+.2f%%)\n",
				diff.Filename, diff.Before, diff.After, diff.Change)
		}
		fmt.Println()
	}

	if len(result.Decreased) > 0 {
		fmt.Printf("Coverage Decreased:\n")
		for _, diff := range result.Decreased {
			fmt.Printf("  - %s: %.2f%% -> %.2f%% (%+.2f%%)\n",
				diff.Filename, diff.Before, diff.After, diff.Change)
		}
		fmt.Println()
	}

	if len(result.Unchanged) > 0 {
		fmt.Printf("Coverage Unchanged (%d files)\n", len(result.Unchanged))
	}
}
