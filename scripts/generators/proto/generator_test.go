package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeProto(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestFlattenImports(t *testing.T) {
	input := `syntax = "proto3";
import "services/state/clpr/clpr_channel.proto";
import public "platform/event/state_signature.proto";
  import weak "basic_types.proto";
import "google/protobuf/wrappers.proto";
// import "not/an/import.proto";
`
	want := `syntax = "proto3";
import "clpr_channel.proto";
import public "state_signature.proto";
  import weak "basic_types.proto";
import "google/protobuf/wrappers.proto";
// import "not/an/import.proto";
`
	if got := string(flattenImports([]byte(input))); got != want {
		t.Fatalf("flattenImports:\n%s\nwant:\n%s", got, want)
	}
}

func TestStageProtoFilesFlattensWithoutTouchingSources(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "services", "state", "clpr", "clpr_channel.proto")
	top := filepath.Join(root, "services", "clpr_service.proto")
	extra := filepath.Join(root, "extra", "mirror.proto")
	topContent := "syntax = \"proto3\";\nimport \"state/clpr/clpr_channel.proto\";\n"
	writeProto(t, nested, "syntax = \"proto3\";\n")
	writeProto(t, top, topContent)
	writeProto(t, extra, "syntax = \"proto3\";\n")

	before := map[string]os.FileInfo{}
	for _, path := range []string{nested, top, extra} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		before[path] = info
	}

	staging := t.TempDir()
	if err := stageProtoFiles([]string{filepath.Join(root, "services"), filepath.Join(root, "extra")}, staging); err != nil {
		t.Fatal(err)
	}

	staged, err := os.ReadFile(filepath.Join(staging, "clpr_service.proto"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(staged), `import "clpr_channel.proto";`) {
		t.Fatalf("staged import not flattened:\n%s", staged)
	}
	for _, name := range []string{"clpr_channel.proto", "mirror.proto"} {
		if _, err := os.Stat(filepath.Join(staging, name)); err != nil {
			t.Fatalf("%s not staged: %v", name, err)
		}
	}

	source, err := os.ReadFile(top)
	if err != nil {
		t.Fatal(err)
	}
	if string(source) != topContent {
		t.Fatalf("source file was modified:\n%s", source)
	}
	for path, info := range before {
		after, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if !after.ModTime().Equal(info.ModTime()) || after.Size() != info.Size() {
			t.Fatalf("%s changed during staging", path)
		}
	}
}

func TestStageProtoFilesRejectsBasenameCollision(t *testing.T) {
	root := t.TempDir()
	writeProto(t, filepath.Join(root, "a", "dup.proto"), "syntax = \"proto3\";\n")
	writeProto(t, filepath.Join(root, "b", "dup.proto"), "syntax = \"proto3\";\n")

	err := stageProtoFiles([]string{root}, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "both flatten to dup.proto") {
		t.Fatalf("expected a collision error, got %v", err)
	}
}

func TestStageProtoFilesAllowsOverlappingSourceDirs(t *testing.T) {
	root := t.TempDir()
	writeProto(t, filepath.Join(root, "sub", "one.proto"), "syntax = \"proto3\";\n")

	if err := stageProtoFiles([]string{root, filepath.Join(root, "sub")}, t.TempDir()); err != nil {
		t.Fatal(err)
	}
}

func TestStageProtoFilesRejectsMissingSourceDir(t *testing.T) {
	err := stageProtoFiles([]string{filepath.Join(t.TempDir(), "missing")}, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "source directory") {
		t.Fatalf("expected a missing directory error, got %v", err)
	}
}

func TestSelectProtoFilesDeduplicatesAndSorts(t *testing.T) {
	staging := t.TempDir()
	const first, second = "first.proto", "second.proto"
	for _, name := range []string{second, first} {
		writeProto(t, filepath.Join(staging, name), "")
	}

	files, err := selectProtoFiles([]string{second, first, second}, staging)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(files, ",") != "first.proto,second.proto" {
		t.Fatalf("got %v", files)
	}
}

func TestSelectProtoFilesReportsEveryMissingEntry(t *testing.T) {
	staging := t.TempDir()
	writeProto(t, filepath.Join(staging, "a.proto"), "")

	_, err := selectProtoFiles([]string{"a.proto", "gone.proto", "also_gone.proto", "gone.proto"}, staging)
	if err == nil || !strings.Contains(err.Error(), "gone.proto, also_gone.proto") {
		t.Fatalf("expected both missing entries, got %v", err)
	}
}

func TestProtoConfigListsNoDuplicates(t *testing.T) {
	config, err := loadProtoConfig(filepath.Join(getProjectRootPath(), "proto", "proto.json"))
	if err != nil {
		t.Fatal(err)
	}

	seen := map[string]bool{}
	for _, name := range config.ProtoFiles {
		if seen[name] {
			t.Errorf("proto/proto.json lists %s more than once", name)
		}
		seen[name] = true
	}
}

func TestFailedProtocKeepsBindings(t *testing.T) {
	dest := t.TempDir()
	writeProto(t, filepath.Join(dest, "old.pb.go"), "original")
	t.Setenv("PATH", t.TempDir())
	err := generateBindings([]string{"example.proto"}, t.TempDir(), dest)
	if err == nil || !strings.Contains(err.Error(), "running protoc") {
		t.Fatalf("expected protoc failure, got %v", err)
	}
	checkBinding(t, dest, "old.pb.go", "original")
	entries, err := os.ReadDir(dest)
	if err != nil || len(entries) != 1 {
		t.Fatalf("unexpected output after failure: %v, %v", entries, err)
	}
}

func TestInstallBindings(t *testing.T) {
	dest := t.TempDir()
	output := filepath.Join(dest, "generated")
	writeProto(t, filepath.Join(dest, "current.pb.go"), "old")
	writeProto(t, filepath.Join(dest, "obsolete.pb.go"), "obsolete")
	writeProto(t, filepath.Join(dest, "keep.go"), "manual")
	if err := os.Mkdir(output, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := installBindings(output, dest); err == nil {
		t.Fatal("empty output should fail")
	}
	checkBinding(t, dest, "current.pb.go", "old")
	checkBinding(t, dest, "obsolete.pb.go", "obsolete")
	writeProto(t, filepath.Join(output, "current.pb.go"), "updated")
	writeProto(t, filepath.Join(output, "added_grpc.pb.go"), "added")
	if err := installBindings(output, dest); err != nil {
		t.Fatal(err)
	}
	checkBinding(t, dest, "current.pb.go", "updated")
	checkBinding(t, dest, "added_grpc.pb.go", "added")
	checkBinding(t, dest, "keep.go", "manual")
	if _, err := os.Stat(filepath.Join(dest, "obsolete.pb.go")); !os.IsNotExist(err) {
		t.Fatalf("expected obsolete binding to be removed, got %v", err)
	}
}

func checkBinding(t *testing.T, dir, name, want string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil || string(got) != want {
		t.Fatalf("%s: got %q, %v, want %q", name, got, err, want)
	}
}
