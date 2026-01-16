package uuid

import (
	"regexp"
	"testing"

	lua "github.com/yuin/gopher-lua"
)

var uuidRegex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestLoader(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	L.PreloadModule("uuid", Loader)

	err := L.DoString(`
		local uuid = require("uuid")
		if uuid == nil then
			error("uuid module is nil")
		end
	`)
	if err != nil {
		t.Fatalf("Failed to load uuid module: %v", err)
	}
}

func TestNew(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	L.PreloadModule("uuid", Loader)

	script := `
		local uuid = require("uuid")
		return uuid.new()
	`

	err := L.DoString(script)
	if err != nil {
		t.Fatalf("New test failed: %v", err)
	}

	uuidStr := L.Get(-1).String()
	if !uuidRegex.MatchString(uuidStr) {
		t.Errorf("Expected valid UUID format, got %s", uuidStr)
	}
}

func TestV4(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	L.PreloadModule("uuid", Loader)

	script := `
		local uuid = require("uuid")
		return uuid.v4()
	`

	err := L.DoString(script)
	if err != nil {
		t.Fatalf("V4 test failed: %v", err)
	}

	uuidStr := L.Get(-1).String()
	if !uuidRegex.MatchString(uuidStr) {
		t.Errorf("Expected valid UUID format, got %s", uuidStr)
	}
}

func TestParse(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	L.PreloadModule("uuid", Loader)

	validUUID := "550e8400-e29b-41d4-a716-446655440000"

	script := `
		local uuid = require("uuid")
		local parsed, err = uuid.parse("` + validUUID + `")
		if err then
			error("Parse failed: " .. err)
		end
		return parsed
	`

	err := L.DoString(script)
	if err != nil {
		t.Fatalf("Parse test failed: %v", err)
	}

	parsed := L.Get(-1).String()
	if parsed != validUUID {
		t.Errorf("Expected %s, got %s", validUUID, parsed)
	}
}

func TestParseInvalid(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	L.PreloadModule("uuid", Loader)

	script := `
		local uuid = require("uuid")
		local parsed, err = uuid.parse("invalid-uuid")
		if err == nil then
			error("Expected error for invalid UUID")
		end
		return parsed, err
	`

	err := L.DoString(script)
	if err != nil {
		t.Fatalf("Parse invalid test failed: %v", err)
	}

	parsed := L.Get(-2)
	if parsed != lua.LNil {
		t.Errorf("Expected nil for invalid UUID, got %v", parsed)
	}
}

func TestIsValid(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	L.PreloadModule("uuid", Loader)

	tests := []struct {
		name     string
		uuid     string
		expected bool
	}{
		{
			name:     "valid UUID",
			uuid:     "550e8400-e29b-41d4-a716-446655440000",
			expected: true,
		},
		{
			name:     "invalid UUID",
			uuid:     "invalid-uuid",
			expected: false,
		},
		{
			name:     "empty string",
			uuid:     "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			script := `
				local uuid = require("uuid")
				return uuid.is_valid("` + tt.uuid + `")
			`

			err := L.DoString(script)
			if err != nil {
				t.Fatalf("IsValid test failed: %v", err)
			}

			result := L.Get(-1).(lua.LBool)
			if bool(result) != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestUniqueness(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	L.PreloadModule("uuid", Loader)

	script := `
		local uuid = require("uuid")
		local u1 = uuid.new()
		local u2 = uuid.new()
		local u3 = uuid.new()
		return u1, u2, u3
	`

	err := L.DoString(script)
	if err != nil {
		t.Fatalf("Uniqueness test failed: %v", err)
	}

	u1 := L.Get(-3).String()
	u2 := L.Get(-2).String()
	u3 := L.Get(-1).String()

	if u1 == u2 || u1 == u3 || u2 == u3 {
		t.Error("Generated UUIDs should be unique")
	}
}
