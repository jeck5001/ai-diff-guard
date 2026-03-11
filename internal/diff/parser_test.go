package diff

import (
	"strings"
	"testing"
)

const testDiff = `diff --git a/src/auth/login.go b/src/auth/login.go
index 1234567..abcdefg 100644
--- a/src/auth/login.go
+++ b/src/auth/login.go
@@ -10,6 +10,8 @@ func Login() {
     existing code
+    password = "hardcoded123456"
+    InsecureSkipVerify: true
     more code
 }
diff --git a/README.md b/README.md
index 2222222..3333333 100644
--- a/README.md
+++ b/README.md
@@ -1,3 +1,4 @@
 # Project
+New line added
 End
`

func TestParseBasic(t *testing.T) {
	result, err := Parse(strings.NewReader(testDiff))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Files) != 2 {
		t.Fatalf("expected 2 files, got %d", len(result.Files))
	}

	// first file
	f := result.Files[0]
	if f.NewName != "src/auth/login.go" {
		t.Errorf("expected file name src/auth/login.go, got %s", f.NewName)
	}
	if f.Additions != 2 {
		t.Errorf("expected 2 additions, got %d", f.Additions)
	}

	// second file
	f2 := result.Files[1]
	if f2.NewName != "README.md" {
		t.Errorf("expected file name README.md, got %s", f2.NewName)
	}
	if f2.Additions != 1 {
		t.Errorf("expected 1 addition, got %d", f2.Additions)
	}

	// totals
	if result.TotalAdd != 3 {
		t.Errorf("expected total additions 3, got %d", result.TotalAdd)
	}
}

func TestParseEmptyDiff(t *testing.T) {
	result, err := Parse(strings.NewReader(""))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Files) != 0 {
		t.Errorf("expected 0 files, got %d", len(result.Files))
	}
}

func TestParseRename(t *testing.T) {
	renameDiff := `diff --git a/old.go b/new.go
similarity index 90%
rename from old.go
rename to new.go
index 1234567..abcdefg 100644
--- a/old.go
+++ b/new.go
@@ -1,3 +1,3 @@
 package main
-var old = 1
+var renamed = 1
`
	result, err := Parse(strings.NewReader(renameDiff))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(result.Files))
	}
	if !result.Files[0].IsRename {
		t.Error("expected rename flag to be true")
	}
	if result.Files[0].OldName != "old.go" {
		t.Errorf("expected old name old.go, got %s", result.Files[0].OldName)
	}
	if result.Files[0].NewName != "new.go" {
		t.Errorf("expected new name new.go, got %s", result.Files[0].NewName)
	}
}

func TestParseBinary(t *testing.T) {
	binaryDiff := `diff --git a/image.png b/image.png
index 1234567..abcdefg 100644
Binary files a/image.png and b/image.png differ
`
	result, err := Parse(strings.NewReader(binaryDiff))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(result.Files))
	}
	if !result.Files[0].IsBinary {
		t.Error("expected binary flag to be true")
	}
}

func TestParseAddedLines(t *testing.T) {
	result, err := Parse(strings.NewReader(testDiff))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// check that added lines are properly captured
	f := result.Files[0]
	if len(f.Hunks) != 1 {
		t.Fatalf("expected 1 hunk, got %d", len(f.Hunks))
	}

	addCount := 0
	for _, line := range f.Hunks[0].Lines {
		if line.Type == LineAdd {
			addCount++
		}
	}
	if addCount != 2 {
		t.Errorf("expected 2 added lines in hunk, got %d", addCount)
	}
}
