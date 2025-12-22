package mcpjinja

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestJinjaInputToJson(t *testing.T) {
	tests := []struct {
		name     string
		input    JinjaInput
		wantJson string
		wantErr  bool
	}{
		{
			name: "basic input",
			input: JinjaInput{
				Name:    "test_template",
				Source:  "Hello, {{ .Name }}!",
				Context: map[string]any{"Name": "World"},
			},
			wantJson: `{"name":"test_template","source":"Hello, {{ .Name }}!","ctx":{"Name":"World"}}`,
			wantErr:  false,
		},
		{
			name: "empty context",
			input: JinjaInput{
				Name:    "empty_ctx",
				Source:  "No context.",
				Context: map[string]any{},
			},
			wantJson: `{"name":"empty_ctx","source":"No context.","ctx":{}}`,
			wantErr:  false,
		},
		{
			name: "nil context",
			input: JinjaInput{
				Name:    "nil_ctx",
				Source:  "No context.",
				Context: nil,
			},
			wantJson: `{"name":"nil_ctx","source":"No context.","ctx":null}`,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Using the package-level helper in wa0 for marshaling
			// Note: This test can only verify the structure after the fact,
			// it doesn't directly call a method on JinjaInput if it's external.
			// For this test, I will manually marshal to compare.
			gotBytes, err := json.Marshal(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("json.Marshal() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if string(gotBytes) != tt.wantJson {
				t.Errorf("json.Marshal() gotJson = %s, want %s", string(gotBytes), tt.wantJson)
			}
		})
	}
}

func TestJinjaOutputFromJson(t *testing.T) {
	tests := []struct {
		name    string
		jsonStr string
		want    Output
		wantErr bool
	}{
		{
			name:    "successful output",
			jsonStr: `{"result":"hello, world","error":null}`,
			want: Output{
				Result: "hello, world",
				Error:  nil,
			},
			wantErr: false,
		},
		{
			name:    "output with error",
			jsonStr: `{"result":"","error":"Jinja error occurred"}`,
			want: Output{
				Result: "",
				Error:  stringPtr("Jinja error occurred"),
			},
			wantErr: false,
		},
		{
			name:    "invalid json",
			jsonStr: `invalid json`,
			want:    Output{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Output
			err := json.Unmarshal([]byte(tt.jsonStr), &got)
			if (err != nil) != tt.wantErr {
				t.Errorf("json.Unmarshal() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("json.Unmarshal() got = %v, want %v", got, tt.want)
			}
		})
	}
}

// Helper to create a string pointer
func stringPtr(s string) *string {
	return &s
}

// Aliasing JinjaOutput to Output for test clarity.
// This is necessary because JinjaOutput is not directly in this package,
// but rather an alias from the external package 'mj'.
type Output = JinjaOutput
