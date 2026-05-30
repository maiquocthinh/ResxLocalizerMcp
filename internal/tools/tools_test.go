package tools

import (
	"testing"

	"github.com/mark3labs/mcp-go/server"

	"resxlocalizer/internal/service"
)

func TestRegisterAll_RegistersFourTools(t *testing.T) {
	srv := server.NewMCPServer("test", "1.0")
	svc := service.NewService()
	RegisterAll(srv, svc)

	tools := srv.ListTools()
	if len(tools) != 4 {
		t.Fatalf("expected 4 tools, got %d", len(tools))
	}
}

func TestToolNames(t *testing.T) {
	srv := server.NewMCPServer("test", "1.0")
	svc := service.NewService()
	RegisterAll(srv, svc)

	tools := srv.ListTools()

	expected := map[string]bool{
		"resx_find_by_value":                  false,
		"resx_allocate_keys":                  false,
		"resx_upsert_entries_preserve_format": false,
		"resx_regenerate_designer":            false,
	}
	for name := range tools {
		if _, ok := expected[name]; !ok {
			t.Errorf("unexpected tool name: %s", name)
		}
		expected[name] = true
	}
	for name, found := range expected {
		if !found {
			t.Errorf("missing tool: %s", name)
		}
	}
}

func TestToolSchemas_HaveRequiredFields(t *testing.T) {
	srv := server.NewMCPServer("test", "1.0")
	svc := service.NewService()
	RegisterAll(srv, svc)

	for name, st := range srv.ListTools() {
		if st.Tool.Name == "" {
			t.Error("tool has empty name")
		}
		if st.Tool.Description == "" {
			t.Errorf("tool %s has empty description", name)
		}
		if len(st.Tool.InputSchema.Properties) == 0 {
			t.Errorf("tool %s has no input schema", name)
		}
	}
}
