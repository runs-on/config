package validate_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/runs-on/config/pkg/validate"
)

func TestValidateFile_Valid(t *testing.T) {
	for _, file := range fixtureFiles(t, "valid") {
		name := filepath.Base(file)
		t.Run(name, func(t *testing.T) {
			diags, err := validate.ValidateFile(context.Background(), file)
			if err != nil {
				t.Fatalf("ValidateFile failed: %v", err)
			}
			if len(diags) != 0 {
				t.Errorf("unexpected diagnostics: %v", diags)
			}
		})
	}
}

func TestValidateFile_Invalid(t *testing.T) {
	for _, file := range fixtureFiles(t, "invalid") {
		t.Run(filepath.Base(file), func(t *testing.T) {
			diags, err := validate.ValidateFile(context.Background(), file)
			if err != nil {
				t.Fatalf("ValidateFile failed: %v", err)
			}
			if len(filterErrors(diags)) == 0 {
				t.Errorf("expected an error, got %v", diags)
			}
		})
	}
}

func fixtureFiles(t *testing.T, directory string) []string {
	t.Helper()
	root := filepath.Join("..", "..", "schema", "testdata", directory)
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, entry := range entries {
		if ext := filepath.Ext(entry.Name()); !entry.IsDir() && (ext == ".yml" || ext == ".yaml") {
			files = append(files, filepath.Join(root, entry.Name()))
		}
	}
	if len(files) == 0 {
		t.Fatalf("no YAML fixtures in %s", root)
	}
	return files
}

func TestValidateReader_RunnerAllFields(t *testing.T) {
	// Test all possible runner fields as documented in https://runs-on.com/configuration/job-labels/
	yamlContent := `runners:
  comprehensive-runner:
    # Basic resource fields
    cpu: [2, 4, 8]
    ram: [16, 32]
    family: [c7a, m7a]

    # Image and volume
    image: ubuntu22-full-x64
    volume: "80gb:gp3:125mibps:3000iops"
    sticky: "go-cache:20gb:gp3:750mibps:6000iops"

    # Deprecated disk field (should still validate but show ignored warning)
    disk: large

    # Retry configuration
    retry: ["always", "on-failure"]

    # Spot configuration
    spot: "price-capacity-optimized"

    # Network and access
    ssh: true
    private: false

    # Extras
    extras: ["s3-cache", "ecr-cache", "efs", "tmpfs"]

    # Inheritance
    inherit: 4cpu-linux-x64

    # Additional fields
    preinstall: |
      apt-get update
      apt-get install -y docker
    prerun: |
      echo prepare-runner
      systemctl restart docker
    tags: ["Team:DevOps", "Environment:Production"]
    id: custom-runner-id

pools:
  test-pool:
    runner: comprehensive-runner
    schedule:
      - name: default
        hot: 1
        stopped: 2
`

	reader := strings.NewReader(yamlContent)
	diags, err := validate.ValidateReader(context.Background(), reader, "test.yml")
	if err != nil {
		t.Fatalf("ValidateReader failed: %v", err)
	}

	errors := filterErrors(diags)
	if len(errors) > 0 {
		t.Errorf("Expected no errors for runner with all fields, got %d:", len(errors))
		for _, diag := range errors {
			t.Errorf("  %s:%d:%d: %s", diag.Path, diag.Line, diag.Column, diag.Message)
		}
	}
}

func TestValidateReader_ImageAllFields(t *testing.T) {
	yamlContent := `images:
  comprehensive-image:
    platform: linux
    arch: x64
    name: ubuntu-22.04
    owner: "123456789012"
    preinstall: |
      apt-get update
      apt-get install -y docker
    prerun: |
      echo prepare-boot
      systemctl restart docker
    ami: ami-1234567890abcdef0
    tags:
      Team: DevOps
      Environment: Production
`

	reader := strings.NewReader(yamlContent)
	diags, err := validate.ValidateReader(context.Background(), reader, "test.yml")
	if err != nil {
		t.Fatalf("ValidateReader failed: %v", err)
	}

	errors := filterErrors(diags)
	if len(errors) > 0 {
		t.Errorf("Expected no errors for image with all fields, got %d:", len(errors))
		for _, diag := range errors {
			t.Errorf("  %s:%d:%d: %s", diag.Path, diag.Line, diag.Column, diag.Message)
		}
	}
}

// runnerYAML is the base document for per-field runner cases; imageYAML is the
// same for images. withFields nests field lines under the spec.
const (
	runnerYAML = "runners:\n  test:\n"
	imageYAML  = "images:\n  test:\n    ami: ami-1234567890abcdef0\n"
)

func withFields(base, fields string) string {
	return base + "    " + strings.ReplaceAll(fields, "\n", "\n    ") + "\n"
}

func TestValidateReader_RunnerFieldsIndividually(t *testing.T) {
	// cpu/ram have no numeric bounds and string fields have no format
	// constraints, so there are no out-of-range or bad-format rows for them.
	testCases := []struct {
		name    string
		fields  string
		wantErr string // substring of an expected error; empty means valid
	}{
		{"family", "family: c7a", ""},
		{"family-int", "family: 7", "runners.test.family"},
		{"family-int-list", "family: [7]", "runners.test.family"},

		{"cpu", "cpu: 4", ""},
		{"cpu-plus-separated", `cpu: "2+4"`, "runners.test.cpu"},
		{"cpu-float", "cpu: 0.5", "runners.test.cpu"},

		{"ram-float", "ram: 1.5", "runners.test.ram"},

		{"image-list", "image: [ubuntu22-full-x64]", "runners.test.image"},
		{"volume-int", "volume: 80", "runners.test.volume"},

		{"retry-bool", "retry: false", ""},
		{"retry-array", `retry: ["always", "on-failure"]`, ""},
		{"retry-int", "retry: 3", "runners.test.retry"},

		{"spot-false", "spot: false", ""},
		{"spot-true", "spot: true", ""},
		{"spot-pco", `spot: "pco"`, ""},
		{"spot-unknown", `spot: "sometimes"`, "runners.test.spot"},
		{"spot-int", "spot: 1", "runners.test.spot"},

		{"ssh-string-false", `ssh: "false"`, ""},
		{"ssh-string-yes", `ssh: "yes"`, "runners.test.ssh"},
		{"ssh-int", "ssh: 1", "runners.test.ssh"},

		{"private-string-no", `private: "no"`, "runners.test.private"},
		{"extras-int", "extras: 1", "runners.test.extras"},

		{"backend-lambda", "backend: lambda", ""},
		{"backend-byoc-dots-underscores", "backend: byoc/a1.b_c-2", ""},
		{"backend-byoc-empty", "backend: byoc/", "runners.test.backend"},
		{"backend-byoc-upper", "backend: byoc/M4", "runners.test.backend"},
		{"backend-byoc-leading-dash", "backend: byoc/-bad", "runners.test.backend"},
		{"backend-byoc-too-long", "backend: byoc/" + strings.Repeat("a", 64), "runners.test.backend"},
		{"backend-unknown", "backend: fargate", "runners.test.backend"},

		{"size-2gb", "size: 2gb", ""},
		{"size-invalid", "size: 16gb", "runners.test.size"},

		{"platform-linux-arm64", "platform: linux/arm64", ""},
		{"platform-invalid", "platform: macos/x64", "runners.test.platform"},

		{"debug-disallowed", "debug: true", "runners.test.debug"},
		{"tags-map", "tags: {Team: DevOps}", "runners.test.tags"},
		{"unknown-field", "bogus: value", "runners.test.bogus"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assertValidation(t, withFields(runnerYAML, tc.fields), tc.wantErr)
		})
	}
}

func TestValidateReader_ImageFieldsIndividually(t *testing.T) {
	testCases := []struct {
		name    string
		fields  string
		wantErr string // substring of an expected error; empty means valid
	}{
		{"preinstall", "preinstall: |\n  apt-get update\n  apt-get install -y docker", ""},
		{"prerun", "prerun: |\n  echo prepare-boot\n  systemctl restart docker", ""},
		// Resolved image metadata must not be set by users.
		{"main_disk_size", "main_disk_size: 120", "images.test.main_disk_size"},
		{"root_device_name", "root_device_name: /dev/sda1", "images.test.root_device_name"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assertValidation(t, withFields(imageYAML, tc.fields), tc.wantErr)
		})
	}
}

// Diagnostics must point at the YAML source, not at the CUE schema.
func TestValidateReader_DiagnosticPositions(t *testing.T) {
	const runner = "runners:\n  r:\n    cpu: 2\n"
	testCases := []struct {
		name         string
		yaml         string
		wantMsg      string
		line, column int
		severity     validate.Severity
	}{
		{"unknown field", "pools:\n  a:\n    name: x\n    runner: r\n" + runner, "pools.a.name", 3, 5, validate.SeverityError},
		{"invalid value", "runners:\n  r:\n    cpu: true\n", "runners.r.cpu", 3, 5, validate.SeverityError},
		{"quoted label", "runners:\n  small-x64:\n    spot: sometimes\n", `runners."small-x64".spot`, 3, 5, validate.SeverityError},
		{"list item", "pools:\n  a:\n    runner: r\n    schedule:\n      - name: default\n        hot: -1\n" + runner, "schedule.0.hot", 6, 9, validate.SeverityError},
		{"missing field at parent", "pools:\n  a:\n    env: production\n" + runner, "pools.a.runner", 2, 3, validate.SeverityError},
		{"merge key at anchor", "x-base: &base\n  cpu: true\nrunners:\n  r:\n    <<: *base\n", "runners.r.cpu", 2, 3, validate.SeverityError},
		{"aliased key", "x-key: &key cpu\nrunners:\n  r:\n    *key : true\n", "runners.r.cpu", 4, 5, validate.SeverityError},
		{"deprecated runner field", "runners:\n  r:\n    cpu: 2\n    disk: large\n", "field 'disk' is deprecated and ignored", 4, 5, validate.SeverityWarning},
		{"deprecated pool field", "pools:\n  a:\n    runner: r\n    environment: production\n" + runner, "field 'environment' is deprecated", 4, 5, validate.SeverityWarning},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			diags, err := validate.ValidateReader(context.Background(), strings.NewReader(tc.yaml), "test.yml")
			if err != nil {
				t.Fatalf("ValidateReader failed: %v", err)
			}
			for _, diag := range diags {
				if strings.Contains(diag.Message, tc.wantMsg) {
					if diag.Severity != tc.severity {
						t.Errorf("%s: got severity %q, want %q", diag.Message, diag.Severity, tc.severity)
					}
					if diag.Line != tc.line || diag.Column != tc.column {
						t.Errorf("%s: got %d:%d, want %d:%d", diag.Message, diag.Line, diag.Column, tc.line, tc.column)
					}
					return
				}
			}
			t.Errorf("expected a diagnostic containing %q, got %v", tc.wantMsg, diags)
		})
	}
}

// filterErrors returns only error-level diagnostics, filtering out warnings
func filterErrors(diags []validate.Diagnostic) []validate.Diagnostic {
	var errors []validate.Diagnostic
	for _, diag := range diags {
		if diag.Severity == validate.SeverityError {
			errors = append(errors, diag)
		}
	}
	return errors
}

// assertValidation validates yamlContent and expects no error diagnostics when
// wantErr is empty, or at least one error containing wantErr otherwise.
func assertValidation(t *testing.T, yamlContent, wantErr string) {
	t.Helper()
	diags, err := validate.ValidateReader(context.Background(), strings.NewReader(yamlContent), "test.yml")
	if err != nil {
		t.Fatalf("ValidateReader failed: %v", err)
	}
	errs := filterErrors(diags)
	if wantErr == "" {
		for _, diag := range errs {
			t.Errorf("unexpected error: %s", diag.Message)
		}
		return
	}
	for _, diag := range errs {
		if strings.Contains(diag.Message, wantErr) {
			return
		}
	}
	t.Errorf("expected an error containing %q, got %d errors: %v", wantErr, len(errs), errs)
}

// A document whose aliases expand past MaxAliasExpansion is an error, not
// something the validator re-encodes in full. Few aliases to one large
// scalar: the YAML decoder's own excessive-aliasing check lets it through.
func TestValidateReader_AliasExpansionBounded(t *testing.T) {
	big := strings.Repeat("x", 128<<10)
	refs := strings.TrimSuffix(strings.Repeat("*big, ", validate.MaxAliasExpansion/len(big)+1), ", ")
	doc := fmt.Sprintf("x-big: &big %q\nx-refs: [%s]\n", big, refs)
	diags, err := validate.ValidateReader(context.Background(), strings.NewReader(doc), "aliases.yml")
	if err != nil {
		t.Fatalf("ValidateReader failed: %v", err)
	}
	if errs := filterErrors(diags); len(errs) != 1 {
		t.Fatalf("want one error for the alias expansion, got %+v", errs)
	}
}
