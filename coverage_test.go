package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseCoverageLine(t *testing.T) {
	tests := []struct {
		name     string
		line     string
		wantFile string
		wantBlock CoverageBlock
		wantErr  bool
	}{
		{
			name:     "basic line",
			line:     "example/main.go 1.1,2.5 2 1",
			wantFile: "example/main.go",
			wantBlock: CoverageBlock{
				StartLine: 1, StartCol: 1,
				EndLine: 2, EndCol: 5,
				NumStmt: 2, Count: 1,
			},
			wantErr: false,
		},
		{
			name:     "another line",
			line:     "pkg/util.go 10.2,15.8 5 0",
			wantFile: "pkg/util.go",
			wantBlock: CoverageBlock{
				StartLine: 10, StartCol: 2,
				EndLine: 15, EndCol: 8,
				NumStmt: 5, Count: 0,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			block, filename, err := parseCoverageLine(tt.line)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseCoverageLine() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if filename != tt.wantFile {
				t.Errorf("parseCoverageLine() filename = %v, want %v", filename, tt.wantFile)
			}
			if block != tt.wantBlock {
				t.Errorf("parseCoverageLine() block = %+v, want %+v", block, tt.wantBlock)
			}
		})
	}
}

func TestParseCoverageProfile(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "coverage.out")
	content := `mode: set
pkg/main.go 1.1,5.10 4 1
pkg/main.go 8.1,10.5 2 0
pkg/util.go 1.1,3.2 2 1
`
	err := os.WriteFile(testFile, []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}

	profile, err := ParseCoverageProfile(testFile)
	if err != nil {
		t.Fatalf("ParseCoverageProfile() error = %v", err)
	}

	if profile.Mode != "set" {
		t.Errorf("Mode = %v, want %v", profile.Mode, "set")
	}

	if len(profile.Files) != 2 {
		t.Fatalf("Expected 2 files, got %d", len(profile.Files))
	}

	mainFile := profile.Files["pkg/main.go"]
	if mainFile == nil {
		t.Error("Expected pkg/main.go in files")
	} else {
		if mainFile.TotalStmt != 6 {
			t.Errorf("main.go TotalStmt = %d, want 6", mainFile.TotalStmt)
		}
		if len(mainFile.Blocks) != 2 {
			t.Errorf("main.go expected 2 blocks, got %d", len(mainFile.Blocks))
		}
	}

	utilFile := profile.Files["pkg/util.go"]
	if utilFile == nil {
		t.Error("Expected pkg/util.go in files")
	} else {
		if utilFile.TotalStmt != 2 {
			t.Errorf("util.go TotalStmt = %d, want 2", utilFile.TotalStmt)
		}
	}
}

func TestMergeProfiles(t *testing.T) {
	profile1 := &CoverageProfile{
		Mode: "set",
		Files: map[string]*FileCoverage{
			"main.go": {
				Filename: "main.go",
				Blocks: []CoverageBlock{
					{StartLine: 1, StartCol: 1, EndLine: 5, EndCol: 1, NumStmt: 4, Count: 2},
					{StartLine: 10, StartCol: 1, EndLine: 15, EndCol: 1, NumStmt: 5, Count: 0},
				},
				TotalStmt: 9,
			},
		},
	}

	profile2 := &CoverageProfile{
		Mode: "set",
		Files: map[string]*FileCoverage{
			"main.go": {
				Filename: "main.go",
				Blocks: []CoverageBlock{
					{StartLine: 1, StartCol: 1, EndLine: 5, EndCol: 1, NumStmt: 4, Count: 3},
					{StartLine: 10, StartCol: 1, EndLine: 15, EndCol: 1, NumStmt: 5, Count: 1},
				},
				TotalStmt: 9,
			},
			"util.go": {
				Filename: "util.go",
				Blocks: []CoverageBlock{
					{StartLine: 1, StartCol: 1, EndLine: 3, EndCol: 1, NumStmt: 2, Count: 1},
				},
				TotalStmt: 2,
			},
		},
	}

	merged := MergeProfiles(profile1, profile2)

	if len(merged.Files) != 2 {
		t.Fatalf("Expected 2 files in merged, got %d", len(merged.Files))
	}

	mainFile := merged.Files["main.go"]
	if mainFile == nil {
		t.Error("Expected main.go in merged files")
	} else {
		covered := 0
		var block1Count, block2Count int
		for _, block := range mainFile.Blocks {
			if block.StartLine == 1 {
				block1Count = block.Count
			} else if block.StartLine == 10 {
				block2Count = block.Count
			}
			if block.Count > 0 {
				covered += block.NumStmt
			}
		}
		if block1Count != 5 {
			t.Errorf("Expected block 1 count = 5 (2+3), got %d", block1Count)
		}
		if block2Count != 1 {
			t.Errorf("Expected block 2 count = 1 (0+1), got %d", block2Count)
		}
		if covered != 9 {
			t.Errorf("Expected all 9 statements covered, got %d", covered)
		}
	}

	utilFile := merged.Files["util.go"]
	if utilFile == nil {
		t.Error("Expected util.go in merged files")
	}
}

func TestCalculateFileCoverage(t *testing.T) {
	tests := []struct {
		name     string
		fileCov  *FileCoverage
		expected float64
	}{
		{
			name: "100% coverage",
			fileCov: &FileCoverage{
				Blocks: []CoverageBlock{
					{NumStmt: 5, Count: 1},
					{NumStmt: 3, Count: 1},
				},
				TotalStmt: 8,
			},
			expected: 100.0,
		},
		{
			name: "50% coverage",
			fileCov: &FileCoverage{
				Blocks: []CoverageBlock{
					{NumStmt: 5, Count: 1},
					{NumStmt: 5, Count: 0},
				},
				TotalStmt: 10,
			},
			expected: 50.0,
		},
		{
			name: "0% coverage",
			fileCov: &FileCoverage{
				Blocks: []CoverageBlock{
					{NumStmt: 5, Count: 0},
				},
				TotalStmt: 5,
			},
			expected: 0.0,
		},
		{
			name: "no statements",
			fileCov: &FileCoverage{
				Blocks:    []CoverageBlock{},
				TotalStmt: 0,
			},
			expected: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateFileCoverage(tt.fileCov)
			if got != tt.expected {
				t.Errorf("CalculateFileCoverage() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestCalculateTotalCoverage(t *testing.T) {
	profile := &CoverageProfile{
		Files: map[string]*FileCoverage{
			"main.go": {
				Blocks: []CoverageBlock{
					{NumStmt: 5, Count: 1},
					{NumStmt: 3, Count: 0},
				},
				TotalStmt: 8,
			},
			"util.go": {
				Blocks: []CoverageBlock{
					{NumStmt: 4, Count: 1},
				},
				TotalStmt: 4,
			},
		},
	}

	expected := 75.0
	got := CalculateTotalCoverage(profile)
	if got != expected {
		t.Errorf("CalculateTotalCoverage() = %v, want %v", got, expected)
	}
}

func TestParseJacocoXML(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "jacoco.xml")
	content := `<?xml version="1.0" encoding="UTF-8"?>
<report name="JaCoCo Report">
	<package name="com/example">
		<sourcefile name="Main.java">
			<line nr="1" mi="0" ci="1"/>
			<line nr="2" mi="1" ci="0"/>
			<line nr="3" mi="0" ci="1"/>
		</sourcefile>
		<sourcefile name="Util.java">
			<line nr="1" mi="0" ci="1"/>
			<line nr="2" mi="0" ci="1"/>
		</sourcefile>
	</package>
</report>`
	err := os.WriteFile(testFile, []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}

	profile, err := ParseJacocoXML(testFile)
	if err != nil {
		t.Fatalf("ParseJacocoXML() error = %v", err)
	}

	if len(profile.Files) != 2 {
		t.Fatalf("Expected 2 files, got %d", len(profile.Files))
	}

	mainFile := profile.Files["com/example/Main.java"]
	if mainFile == nil {
		t.Error("Expected com/example/Main.java in files")
	} else {
		coverage := CalculateFileCoverage(mainFile)
		expected := float64(2) / float64(3) * 100
		if coverage != expected {
			t.Errorf("Main.java coverage = %.2f%%, want %.2f%%", coverage, expected)
		}
	}

	utilFile := profile.Files["com/example/Util.java"]
	if utilFile == nil {
		t.Error("Expected com/example/Util.java in files")
	} else {
		coverage := CalculateFileCoverage(utilFile)
		if coverage != 100.0 {
			t.Errorf("Util.java coverage = %.2f%%, want 100.0%%", coverage)
		}
	}
}

func TestDiffProfiles(t *testing.T) {
	before := &CoverageProfile{
		Files: map[string]*FileCoverage{
			"main.go": {
				Blocks: []CoverageBlock{
					{NumStmt: 5, Count: 1},
					{NumStmt: 5, Count: 0},
				},
				TotalStmt: 10,
			},
			"old.go": {
				Blocks: []CoverageBlock{
					{NumStmt: 2, Count: 1},
				},
				TotalStmt: 2,
			},
		},
	}

	after := &CoverageProfile{
		Files: map[string]*FileCoverage{
			"main.go": {
				Blocks: []CoverageBlock{
					{NumStmt: 5, Count: 1},
					{NumStmt: 5, Count: 1},
				},
				TotalStmt: 10,
			},
			"new.go": {
				Blocks: []CoverageBlock{
					{NumStmt: 3, Count: 1},
				},
				TotalStmt: 3,
			},
		},
	}

	result := DiffProfiles(before, after)

	if len(result.Increased) != 1 {
		t.Errorf("Expected 1 increased file, got %d", len(result.Increased))
	}
	if len(result.Added) != 1 || result.Added[0] != "new.go" {
		t.Errorf("Expected new.go added, got %v", result.Added)
	}
	if len(result.Removed) != 1 || result.Removed[0] != "old.go" {
		t.Errorf("Expected old.go removed, got %v", result.Removed)
	}
}

func TestWriteCoverageProfile(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "coverage.out")

	profile := &CoverageProfile{
		Mode: "set",
		Files: map[string]*FileCoverage{
			"main.go": {
				Filename: "main.go",
				Blocks: []CoverageBlock{
					{StartLine: 1, StartCol: 1, EndLine: 5, EndCol: 10, NumStmt: 4, Count: 1},
				},
				TotalStmt: 4,
			},
		},
	}

	err := WriteCoverageProfile(profile, testFile)
	if err != nil {
		t.Fatalf("WriteCoverageProfile() error = %v", err)
	}

	parsed, err := ParseCoverageProfile(testFile)
	if err != nil {
		t.Fatalf("ParseCoverageProfile() error = %v", err)
	}

	if parsed.Mode != "set" {
		t.Errorf("Parsed mode = %v, want set", parsed.Mode)
	}
	if _, exists := parsed.Files["main.go"]; !exists {
		t.Error("main.go not found in parsed profile")
	}
}

func TestGenerateHTMLReport(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "coverage.html")

	profile := &CoverageProfile{
		Files: map[string]*FileCoverage{
			"pkg/main.go": {
				Filename: "pkg/main.go",
				Blocks: []CoverageBlock{
					{NumStmt: 5, Count: 1},
					{NumStmt: 5, Count: 0},
				},
				TotalStmt: 10,
			},
		},
	}

	err := GenerateHTMLReport(profile, testFile)
	if err != nil {
		t.Fatalf("GenerateHTMLReport() error = %v", err)
	}

	info, err := os.Stat(testFile)
	if err != nil {
		t.Fatalf("HTML file not created: %v", err)
	}
	if info.Size() == 0 {
		t.Error("HTML file is empty")
	}
}
