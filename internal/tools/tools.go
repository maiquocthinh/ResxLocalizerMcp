package tools

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"resxlocalizer/internal/models"
	"resxlocalizer/internal/service"
)

func RegisterAll(srv *server.MCPServer, svc *service.Service) {
	srv.AddTool(mcp.NewTool("resx_find_by_value",
		mcp.WithDescription("Search one or more .resx files for an existing value match"),
		mcp.WithArray("resxFilePaths",
			mcp.Required(),
			mcp.Description("Absolute paths to .resx files"),
			mcp.Items(map[string]any{"type": "string"}),
		),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("The text to search for"),
		),
		mcp.WithBoolean("ignoreCase",
			mcp.Description("Treat letter casing as insignificant"),
			mcp.DefaultBool(true),
		),
		mcp.WithBoolean("normalizeWhitespace",
			mcp.Description("Normalize internal whitespace before comparing values"),
			mcp.DefaultBool(true),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		paths := req.GetStringSlice("resxFilePaths", nil)
		query := req.GetString("query", "")
		ignoreCase := req.GetBool("ignoreCase", true)
		normalizeWS := req.GetBool("normalizeWhitespace", true)

		if query == "" {
			return mcp.NewToolResultError("query must not be empty"), nil
		}
		result, err := svc.FindByValue(paths, query, ignoreCase, normalizeWS)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultJSON(result)
	})

	srv.AddTool(mcp.NewTool("resx_allocate_keys",
		mcp.WithDescription("Allocate sequential keys like TrL-7974 from a user-provided start key"),
		mcp.WithString("resxFilePath",
			mcp.Required(),
			mcp.Description("Absolute path to the .resx file"),
		),
		mcp.WithString("startKey",
			mcp.Required(),
			mcp.Description("The key to start from"),
		),
		mcp.WithArray("values",
			mcp.Required(),
			mcp.Description("Values to allocate keys for"),
			mcp.Items(map[string]any{"type": "string"}),
		),
		mcp.WithString("prefix",
			mcp.Description("Key prefix"),
			mcp.DefaultString("TrL-"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		resxPath := req.GetString("resxFilePath", "")
		startKey := req.GetString("startKey", "")
		values := req.GetStringSlice("values", nil)
		prefix := req.GetString("prefix", "TrL-")

		result, err := svc.AllocateKeys(resxPath, startKey, values, prefix)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultJSON(result)
	})

	srv.AddTool(mcp.NewTool("resx_upsert_entries_preserve_format",
		mcp.WithDescription("Add or update resource entries while preserving the surrounding .resx file format"),
		mcp.WithString("resxFilePath",
			mcp.Required(),
			mcp.Description("Absolute path to the target .resx file"),
		),
		mcp.WithArray("entries",
			mcp.Required(),
			mcp.Description("Entries to add or update"),
			mcp.Items(map[string]any{"type": "object"}),
		),
		mcp.WithBoolean("dryRun",
			mcp.Description("When true, compute the result without writing the file"),
			mcp.DefaultBool(false),
		),
		mcp.WithBoolean("createBackup",
			mcp.Description("When true, write a .bak backup before modifying the file"),
			mcp.DefaultBool(false),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		resxPath := req.GetString("resxFilePath", "")
		entries := extractEntryInputArray(req, "entries")
		dryRun := req.GetBool("dryRun", false)
		createBackup := req.GetBool("createBackup", false)

		result, err := svc.UpsertEntriesPreserveFormat(resxPath, entries, dryRun, createBackup)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultJSON(result)
	})

	srv.AddTool(mcp.NewTool("resx_regenerate_designer",
		mcp.WithDescription("Regenerate a strongly typed Designer.cs file from a .resx file"),
		mcp.WithString("resxFilePath",
			mcp.Required(),
			mcp.Description("Absolute path to the .resx file"),
		),
		mcp.WithString("designerFilePath",
			mcp.Required(),
			mcp.Description("Absolute path to the target Designer.cs file"),
		),
		mcp.WithString("baseName",
			mcp.Description("Optional resource base name"),
		),
		mcp.WithString("generatedCodeNamespace",
			mcp.Description("Optional generated code namespace"),
		),
		mcp.WithString("resourcesNamespace",
			mcp.Description("Optional resource namespace override"),
		),
		mcp.WithString("newlineMode",
			mcp.Description("newline mode: preserve, crlf, lf, or environment"),
		),
		mcp.WithString("bomMode",
			mcp.Description("BOM mode: preserve, withBom, or withoutBom"),
		),
		mcp.WithBoolean("publicClass",
			mcp.Description("Generate a public class"),
			mcp.DefaultBool(true),
		),
		mcp.WithBoolean("dryRun",
			mcp.Description("Preview without writing"),
			mcp.DefaultBool(false),
		),
		mcp.WithBoolean("createBackup",
			mcp.Description("Write a .bak backup"),
			mcp.DefaultBool(false),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		resxPath := req.GetString("resxFilePath", "")
		designerPath := req.GetString("designerFilePath", "")
		baseName := req.GetString("baseName", "")
		ns := req.GetString("generatedCodeNamespace", "")
		resNs := req.GetString("resourcesNamespace", "")
		newlineMode := req.GetString("newlineMode", "")
		bomMode := req.GetString("bomMode", "")
		publicClass := req.GetBool("publicClass", true)
		dryRun := req.GetBool("dryRun", false)
		createBackup := req.GetBool("createBackup", false)

		var resourcesNamespace *string
		if resNs != "" {
			resourcesNamespace = &resNs
		}

		result, err := svc.RegenerateDesigner(
			resxPath, designerPath, baseName, ns, resourcesNamespace,
			newlineMode, bomMode, publicClass, dryRun, createBackup,
		)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultJSON(result)
	})
}

func extractEntryInputArray(req mcp.CallToolRequest, key string) []models.ResxEntryInput {
	raw := req.GetRawArguments()
	args, ok := raw.(map[string]any)
	if !ok {
		return nil
	}
	rawEntries, ok := args[key]
	if !ok {
		return nil
	}
	entries, ok := rawEntries.([]any)
	if !ok {
		return nil
	}

	result := make([]models.ResxEntryInput, 0, len(entries))
	for _, item := range entries {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		entry := models.ResxEntryInput{}
		if name, ok := m["name"].(string); ok {
			entry.Name = name
		}
		if val, ok := m["value"].(string); ok {
			entry.Value = val
		}
		if comment, ok := m["comment"].(string); ok {
			entry.Comment = &comment
		}
		result = append(result, entry)
	}
	return result
}
