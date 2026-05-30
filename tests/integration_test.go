package tests

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type jsonRPCRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int         `json:"id,omitempty"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type toolCallParams struct {
	Name      string      `json:"name"`
	Arguments interface{} `json:"arguments"`
}

func buildBinary(t *testing.T) string {
	t.Helper()
	if path := os.Getenv("RESXLOCALIZER_BINARY"); path != "" {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	dir := t.TempDir()
	out := filepath.Join(dir, "resxlocalizer.exe")
	cmd := exec.Command("go", "build", "-o", out, "../cmd/resxlocalizer/")
	cmd.Dir = filepath.Dir("..")
	outBytes, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build failed: %v\n%s", err, string(outBytes))
	}
	return out
}

func startServer(t *testing.T, binary string) (*exec.Cmd, *bufio.Scanner, *os.File) {
	t.Helper()
	cmd := exec.Command(binary)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	scanner := bufio.NewScanner(stdout)
	scanner.Split(bufio.ScanLines)
	return cmd, scanner, stdin.(*os.File)
}

func sendRequest(t *testing.T, stdin *os.File, req jsonRPCRequest) {
	t.Helper()
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, '\n')
	if _, err := stdin.Write(data); err != nil {
		t.Fatal(err)
	}
}

func readResponse(t *testing.T, scanner *bufio.Scanner) jsonRPCResponse {
	t.Helper()
	if !scanner.Scan() {
		t.Fatal("server closed unexpectedly")
	}
	var resp jsonRPCResponse
	if err := json.Unmarshal([]byte(scanner.Text()), &resp); err != nil {
		t.Fatalf("bad JSON: %v\nraw: %s", err, scanner.Text())
	}
	return resp
}

func TestIntegration_FullFlow(t *testing.T) {
	binary := buildBinary(t)
	cmd, scanner, stdin := startServer(t, binary)
	defer func() {
		_ = stdin.Close()
		_ = cmd.Wait()
	}()

	// Copy testdata to temp workspace
	workspace := t.TempDir()
	srcResx := filepath.Join("testdata", "sample.resx")
	srcDesigner := filepath.Join("testdata", "sample.designer.cs")
	cp := func(src, dst string) {
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	resxPath := filepath.Join(workspace, "sample.resx")
	designerPath := filepath.Join(workspace, "sample.designer.cs")
	cp(srcResx, resxPath)
	cp(srcDesigner, designerPath)

	// 1. Initialize
	sendRequest(t, stdin, jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "initialize",
		Params: map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]interface{}{},
			"clientInfo": map[string]interface{}{
				"name":    "integration-test",
				"version": "1.0",
			},
		},
	})
	resp := readResponse(t, scanner)
	if resp.Error != nil {
		t.Fatalf("initialize failed: %s", resp.Error.Message)
	}
	if resp.ID != 1 {
		t.Errorf("expected id 1, got %d", resp.ID)
	}

	// 2. List tools
	sendRequest(t, stdin, jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      2,
		Method:  "tools/list",
	})
	resp = readResponse(t, scanner)
	if resp.Error != nil {
		t.Fatalf("tools/list failed: %s", resp.Error.Message)
	}
	if !strings.Contains(string(resp.Result), "resx_find_by_value") {
		t.Error("missing resx_find_by_value")
	}
	if !strings.Contains(string(resp.Result), "resx_allocate_keys") {
		t.Error("missing resx_allocate_keys")
	}
	if !strings.Contains(string(resp.Result), "resx_upsert_entries_preserve_format") {
		t.Error("missing resx_upsert_entries_preserve_format")
	}
	if !strings.Contains(string(resp.Result), "resx_regenerate_designer") {
		t.Error("missing resx_regenerate_designer")
	}

	// 3. resx_find_by_value — exact match
	sendRequest(t, stdin, jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      3,
		Method:  "tools/call",
		Params: toolCallParams{
			Name: "resx_find_by_value",
			Arguments: map[string]interface{}{
				"resxFilePaths":     []string{resxPath},
				"query":             "Goodbye",
				"ignoreCase":        false,
				"normalizeWhitespace": false,
			},
		},
	})
	resp = readResponse(t, scanner)
	if resp.Error != nil {
		t.Fatalf("find_by_value failed: %s", resp.Error.Message)
	}
	if !strings.Contains(string(resp.Result), "Farewell") {
		t.Errorf("expected Farewell in result, got: %s", string(resp.Result))
	}

	// 4. resx_find_by_value — case-insensitive
	sendRequest(t, stdin, jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      4,
		Method:  "tools/call",
		Params: toolCallParams{
			Name: "resx_find_by_value",
			Arguments: map[string]interface{}{
				"resxFilePaths":     []string{resxPath},
				"query":             "goodbye",
				"ignoreCase":        true,
				"normalizeWhitespace": false,
			},
		},
	})
	resp = readResponse(t, scanner)
	if resp.Error != nil {
		t.Fatalf("find_by_value case-insensitive failed: %s", resp.Error.Message)
	}
	if !strings.Contains(string(resp.Result), "Farewell") {
		t.Errorf("expected Farewell, got: %s", string(resp.Result))
	}

	// 5. resx_allocate_keys
	sendRequest(t, stdin, jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      5,
		Method:  "tools/call",
		Params: toolCallParams{
			Name: "resx_allocate_keys",
			Arguments: map[string]interface{}{
				"resxFilePath": resxPath,
				"startKey":     "TrL-1000",
				"values":       []string{"First", "Second", "Third"},
				"prefix":       "TrL-",
			},
		},
	})
	resp = readResponse(t, scanner)
	if resp.Error != nil {
		t.Fatalf("allocate_keys failed: %s", resp.Error.Message)
	}
	if !strings.Contains(string(resp.Result), "TrL-1000") {
		t.Errorf("expected TrL-1000, got: %s", string(resp.Result))
	}
	if !strings.Contains(string(resp.Result), "TrL-1001") {
		t.Errorf("expected TrL-1001, got: %s", string(resp.Result))
	}
	if !strings.Contains(string(resp.Result), "TrL-1002") {
		t.Errorf("expected TrL-1002, got: %s", string(resp.Result))
	}

	// 6. resx_upsert_entries_preserve_format — insert new entry
	sendRequest(t, stdin, jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      6,
		Method:  "tools/call",
		Params: toolCallParams{
			Name: "resx_upsert_entries_preserve_format",
			Arguments: map[string]interface{}{
				"resxFilePath": resxPath,
				"entries": []map[string]interface{}{
					{"name": "NewKey", "value": "New Value", "comment": "Inserted via test"},
				},
				"dryRun":      false,
				"createBackup": false,
			},
		},
	})
	resp = readResponse(t, scanner)
	if resp.Error != nil {
		t.Fatalf("upsert failed: %s", resp.Error.Message)
	}
	if !strings.Contains(string(resp.Result), `"insertedKeys"`) {
		t.Errorf("expected insertedKeys, got: %s", string(resp.Result))
	}

	// Verify file was modified
	data, err := os.ReadFile(resxPath)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	if !strings.Contains(content, "NewKey") {
		t.Error("NewKey not found in file after upsert")
	}
	if !strings.Contains(content, "Inserted via test") {
		t.Error("comment not found in file after upsert")
	}

	// 7. resx_regenerate_designer — dry run
	sendRequest(t, stdin, jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      7,
		Method:  "tools/call",
		Params: toolCallParams{
			Name: "resx_regenerate_designer",
			Arguments: map[string]interface{}{
				"resxFilePath":     resxPath,
				"designerFilePath": designerPath,
				"newlineMode":       "lf",
				"bomMode":           "withoutBom",
				"publicClass":       false,
				"dryRun":            true,
				"createBackup":      false,
			},
		},
	})
	resp = readResponse(t, scanner)
	if resp.Error != nil {
		t.Fatalf("regenerate_designer dry run failed: %s", resp.Error.Message)
	}
	if !strings.Contains(string(resp.Result), `"changed":true`) {
		t.Errorf("expected changed=true for dry run, got: %s", string(resp.Result))
	}

	// 8. resx_regenerate_designer — actual write
	sendRequest(t, stdin, jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      8,
		Method:  "tools/call",
		Params: toolCallParams{
			Name: "resx_regenerate_designer",
			Arguments: map[string]interface{}{
				"resxFilePath":     resxPath,
				"designerFilePath": designerPath,
				"newlineMode":       "lf",
				"bomMode":           "withoutBom",
				"publicClass":       false,
				"dryRun":            false,
				"createBackup":      true,
			},
		},
	})
	resp = readResponse(t, scanner)
	if resp.Error != nil {
		t.Fatalf("regenerate_designer failed: %s", resp.Error.Message)
	}
	if !strings.Contains(string(resp.Result), `"changed":true`) {
		t.Errorf("expected changed=true, got: %s", string(resp.Result))
	}

	// Verify designer file was written
	if _, err := os.Stat(designerPath); os.IsNotExist(err) {
		t.Error("designer file was not created")
	}

	// Verify backup was created
	backupPath := designerPath + ".bak"
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		t.Error("backup file was not created")
	}

	// Verify designer content contains NewKey
	designerData, err := os.ReadFile(designerPath)
	if err != nil {
		t.Fatal(err)
	}
	designerContent := string(designerData)
	if !strings.Contains(designerContent, "NewKey") {
		t.Error("NewKey property missing from regenerated designer")
	}
	if !strings.Contains(designerContent, `"NewKey"`) {
		t.Error("NewKey resource key missing from regenerated designer")
	}

	// 9. Shutdown (notification, no ID — no response expected)
	sendRequest(t, stdin, jsonRPCRequest{
		JSONRPC: "2.0",
		Method:  "shutdown",
	})
	// Allow time for process to exit
	time.Sleep(300 * time.Millisecond)
}

func TestIntegration_FindByValue_NoMatch(t *testing.T) {
	binary := buildBinary(t)
	cmd, scanner, stdin := startServer(t, binary)
	defer func() {
		_ = stdin.Close()
		_ = cmd.Wait()
	}()

	workspace := t.TempDir()
	resxPath := filepath.Join(workspace, "test.resx")
	resxContent := `<?xml version="1.0" encoding="utf-8"?>
<root>
  <data name="Key1" xml:space="preserve">
    <value>Value1</value>
  </data>
</root>`
	if err := os.WriteFile(resxPath, []byte(resxContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Initialize
	sendRequest(t, stdin, jsonRPCRequest{
		JSONRPC: "2.0", ID: 1, Method: "initialize",
		Params: map[string]interface{}{"protocolVersion": "2024-11-05", "capabilities": map[string]interface{}{}, "clientInfo": map[string]interface{}{"name": "test", "version": "1.0"}},
	})
	readResponse(t, scanner)

	// Search for nonexistent value
	sendRequest(t, stdin, jsonRPCRequest{
		JSONRPC: "2.0", ID: 2, Method: "tools/call",
		Params: toolCallParams{
			Name: "resx_find_by_value",
			Arguments: map[string]interface{}{
				"resxFilePaths": []string{resxPath},
				"query":         "NONEXISTENT",
				"ignoreCase":    false,
			},
		},
	})
	resp := readResponse(t, scanner)
	if resp.Error != nil {
		t.Fatalf("find_by_value error: %s", resp.Error.Message)
	}
	if !strings.Contains(string(resp.Result), `"matches":null`) && !strings.Contains(string(resp.Result), `"matches":[]`) {
		t.Errorf("expected empty matches, got: %s", string(resp.Result))
	}

	// Shutdown (notification)
	sendRequest(t, stdin, jsonRPCRequest{JSONRPC: "2.0", Method: "shutdown"})
	time.Sleep(200 * time.Millisecond)
}

func TestIntegration_RegenerateDesigner_FromScratch(t *testing.T) {
	binary := buildBinary(t)
	cmd, scanner, stdin := startServer(t, binary)
	defer func() {
		_ = stdin.Close()
		_ = cmd.Wait()
	}()

	workspace := t.TempDir()
	resxPath := filepath.Join(workspace, "Strings.resx")
	designerPath := filepath.Join(workspace, "Strings.designer.cs")
	resxContent := `<?xml version="1.0" encoding="utf-8"?>
<root>
  <data name="Title" xml:space="preserve">
    <value>Welcome</value>
  </data>
  <data name="Subtitle" xml:space="preserve">
    <value>Subtitle text</value>
  </data>
</root>`
	if err := os.WriteFile(resxPath, []byte(resxContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Initialize
	sendRequest(t, stdin, jsonRPCRequest{
		JSONRPC: "2.0", ID: 1, Method: "initialize",
		Params: map[string]interface{}{"protocolVersion": "2024-11-05", "capabilities": map[string]interface{}{}, "clientInfo": map[string]interface{}{"name": "test", "version": "1.0"}},
	})
	readResponse(t, scanner)

	// Regenerate (no existing designer — full generation)
	sendRequest(t, stdin, jsonRPCRequest{
		JSONRPC: "2.0", ID: 2, Method: "tools/call",
		Params: toolCallParams{
			Name: "resx_regenerate_designer",
			Arguments: map[string]interface{}{
				"resxFilePath":           resxPath,
				"designerFilePath":       designerPath,
				"generatedCodeNamespace": "MyApp.Strings",
				"newlineMode":            "lf",
				"bomMode":                "withoutBom",
				"publicClass":            true,
				"dryRun":                 false,
				"createBackup":           false,
			},
		},
	})
	resp := readResponse(t, scanner)
	if resp.Error != nil {
		t.Fatalf("regenerate_designer error: %s", resp.Error.Message)
	}

	// Verify file created
	data, err := os.ReadFile(designerPath)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	if !strings.Contains(content, "public class Strings") {
		t.Error("expected public class")
	}
	if !strings.Contains(content, "Title") {
		t.Error("missing Title property")
	}
	if !strings.Contains(content, "Subtitle") {
		t.Error("missing Subtitle property")
	}
	if !strings.Contains(content, "MyApp.Strings") {
		t.Error("missing namespace")
	}

	// Shutdown (notification)
	sendRequest(t, stdin, jsonRPCRequest{JSONRPC: "2.0", Method: "shutdown"})
	time.Sleep(200 * time.Millisecond)
}
