package main

import "testing"

func TestIsTestFile(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"pkg/server_test.go", true},
		{"tests/integration.rs", true},
		{"src/__tests__/app.js", true},
		{"spec/models/user_spec.rb", true},
		{"internal/testdata/input.go", true},
		{"Tests/Unit/Parser.swift", true},
		{"test_parser.py", true},
		{"conftest.py", true},
		{"src/app.test.ts", true},
		{"src/app.spec.tsx", true},
		{"src/main/java/UserServiceTest.java", true},
		{"AppTests.swift", true},
		{"pkg/server.go", false},
		{"src/latest.py", false},
		{"src/Contest.java", false},
		{"testing/helpers.go", false},
		{"attestation/sign.go", false},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			if got := isTestFile(tt.path); got != tt.want {
				t.Errorf("isTestFile(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}
