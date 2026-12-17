package gohelper_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"go-helper/internal/sorter"
)

func TestFixtures(t *testing.T) {
	forEachFixture(t, func(t *testing.T, name string, in []byte, want []byte) {
		got, err := sorter.Sort(in)
		if err != nil {
			t.Fatalf("sort: %v", err)
		}

		if !bytes.Equal(got, want) {
			t.Fatalf("mismatch\n--- got ---\n%s\n--- want ---\n%s", got, want)
		}
	})
}

func TestIdempotency(t *testing.T) {
	forEachFixture(t, func(t *testing.T, _ string, in []byte, _ []byte) {
		got, err := sorter.Sort(in)
		if err != nil {
			t.Fatalf("sort: %v", err)
		}

		got2, err := sorter.Sort(got)
		if err != nil {
			t.Fatalf("sort idempotency: %v", err)
		}

		if !bytes.Equal(got2, got) {
			t.Fatalf("not idempotent\n--- got ---\n%s\n--- got2 ---\n%s", got, got2)
		}
	})
}

func forEachFixture(t *testing.T, run func(t *testing.T, name string, in []byte, want []byte)) {
	t.Helper()

	fixturesRoot := filepath.Join("testdata", "fixtures")
	entries, err := os.ReadDir(fixturesRoot)
	if err != nil {
		t.Fatalf("read fixtures dir: %v", err)
	}

	ran := 0
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		ran++

		name := ent.Name()
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(fixturesRoot, name)

			in, err := os.ReadFile(filepath.Join(dir, "input.go"))
			if err != nil {
				t.Fatalf("read input.go: %v", err)
			}

			want, err := os.ReadFile(filepath.Join(dir, "expected.go"))
			if err != nil {
				t.Fatalf("read expected.go: %v", err)
			}

			run(t, name, in, want)
		})
	}

	if ran == 0 {
		t.Fatalf("no fixtures found under %s", fixturesRoot)
	}
}
