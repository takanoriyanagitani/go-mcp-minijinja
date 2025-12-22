package main

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"
	"text/template"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	mj "github.com/takanoriyanagitani/go-mcp-minijinja"
	"github.com/takanoriyanagitani/go-mcp-minijinja/eval/wasi"
	wa0 "github.com/takanoriyanagitani/go-mcp-minijinja/eval/wasi/wa0"
)

//go:embed doc/description.txt
var staticToolDescription string

//go:embed doc/version_template.txt
var versionTemplate string

const (
	version = "v0.1.3" // New version constant
)

const (
	defaultPort         = 12040
	readTimeoutSeconds  = 10
	writeTimeoutSeconds = 10
	maxHeaderExponent   = 20
	maxBodyBytes        = 1 * 1024 * 1024 // 1 MiB

	wasmPageSizeKiB = 64
	kiBytesInMiByte = 1024
	wasmPagesInMiB  = kiBytesInMiByte / wasmPageSizeKiB
)

var (
	port       = flag.Int("port", defaultPort, "port to listen")
	enginePath = flag.String(
		"path2engine",
		"./minijinja-eval.wasm",
		"path to the WASM minijinja engine",
	)
	mem                     = flag.Uint("mem", 64, "WASM memory limit in MiB")
	timeout                 = flag.Uint("timeout", 2000, "WASM execution timeout in milliseconds")
	maxTemplateSourceLength = flag.Int("max-template-len", 4096, "maximum allowed length for template source in bytes")
	showVersion             = flag.Bool("version", false, "print current version and exit")
)

const (
	// Error Categories for client-facing errors.
	CategoryInvalidArgument  = "INVALID_ARGUMENT"
	CategoryDeadlineExceeded = "DEADLINE_EXCEEDED"
	CategoryEvaluationFailed = "EVALUATION_FAILED"
	CategoryInternalError    = "INTERNAL_SERVER_ERROR"
	CategoryEngineConfig     = "ENGINE_CONFIGURATION_ERROR"
)

func withMaxBodyBytes(h http.Handler, limit int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		h.ServeHTTP(w, r)
	})
}

// Result is a generic type that holds either a success value (Right) or an error (Left).
type Result[T any] struct {
	Right T
	Left  error
}

// ErrTemplateTooLong is a custom error for when template source exceeds the allowed length.
type ErrTemplateTooLong struct {
	MaxLength    int
	ActualLength int
}

func (e *ErrTemplateTooLong) Error() string {
	return fmt.Sprintf("template source length %d exceeds maximum of %d bytes", e.ActualLength, e.MaxLength)
}

// ErrMissingField is a custom error for when a required field is missing from the input.
type ErrMissingField struct {
	FieldName string
}

func (e *ErrMissingField) Error() string {
	return fmt.Sprintf("missing required field: %s", e.FieldName)
}

// validateJinjaInput is a pure function that checks for domain-specific input errors.
func validateJinjaInput(input mj.JinjaInput, maxLen int) Result[mj.JinjaInput] {
	if len(input.Name) == 0 {
		return Result[mj.JinjaInput]{Left: &ErrMissingField{FieldName: "name"}}
	}
	if len(input.Source) == 0 {
		return Result[mj.JinjaInput]{Left: &ErrMissingField{FieldName: "source"}}
	}
	if len(input.Source) > maxLen {
		return Result[mj.JinjaInput]{Left: &ErrTemplateTooLong{
			MaxLength:    maxLen,
			ActualLength: len(input.Source),
		}}
	}
	return Result[mj.JinjaInput]{Right: input}
}

func toClientError(err error) (message string, category string) {
	if err == nil {
		return "", ""
	}

	var errTooLong *ErrTemplateTooLong
	if errors.As(err, &errTooLong) {
		return errTooLong.Error(), CategoryInvalidArgument
	}

	var errMissingField *ErrMissingField
	if errors.As(err, &errMissingField) {
		return errMissingField.Error(), CategoryInvalidArgument
	}

	if errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "deadline exceeded") {
		return "Jinja evaluation timed out", CategoryDeadlineExceeded
	}
	if errors.Is(err, wa0.ErrUuid) {
		return "Engine configuration error", CategoryEngineConfig
	}
	if errors.Is(err, wa0.ErrInput) {
		return "Invalid code or context input format", CategoryInvalidArgument
	}
	if errors.Is(err, wa0.ErrOutputJson) {
		return err.Error(), CategoryEvaluationFailed
	}
	if errors.Is(err, wa0.ErrJinjaExecution) {
		return err.Error(), CategoryEvaluationFailed
	}
	if errors.Is(err, wa0.ErrInstantiate) {
		return "Engine instantiation failed", CategoryEngineConfig
	}

	return "Internal server error", CategoryInternalError
}

func withEvaluator(
	ctx context.Context,
	path string,
	memPages uint32,
	action func(mj.JinjaHandler) error,
) error {
	evaluator, cleanup, err := wasi.NewWasiEvaluator(ctx, path, memPages)
	if err != nil {
		return fmt.Errorf("failed to create WASI evaluator: %w", err)
	}
	defer func() {
		if err := cleanup(); err != nil {
			log.Printf("failed to cleanup WASI evaluator: %v\n", err)
		}
	}()
	return action(evaluator)
}

// err2log is an impure function for the side effect of logging.
func err2log(err error) {
	log.Printf("Error processing template: %v", err)
}

// err2res is a pure function that converts an error to the final MCP response format.
func err2res(err error) (*mcp.CallToolResult, mj.JinjaResponse, error) {
	msg, category := toClientError(err)
	return nil, mj.JinjaResponse{
		Error: mj.JinjaError{
			Code:     -1,
			Message:  msg,
			Category: category,
		},
	}, nil
}

func executePipeline(
	ctx context.Context,
	validated Result[mj.JinjaInput],
	evaluator mj.JinjaHandler,
	timeout time.Duration,
) Result[mj.JinjaOutput] {
	if validated.Left != nil {
		return Result[mj.JinjaOutput]{Left: validated.Left}
	}

	timeoutCtx, cancelTimeout := context.WithTimeout(ctx, timeout)
	defer cancelTimeout()

	output, err := evaluator(timeoutCtx, validated.Right)
	if err != nil {
		return Result[mj.JinjaOutput]{Left: err}
	}

	if output.Error != nil {
		return Result[mj.JinjaOutput]{Left: fmt.Errorf("%w: %s", wa0.ErrJinjaExecution, *output.Error)}
	}

	return Result[mj.JinjaOutput]{Right: output}
}

func newJinjaEvalTool(
	evaluator mj.JinjaHandler,
	timeout time.Duration,
	maxLen int,
) func(context.Context, *mcp.CallToolRequest, mj.JinjaInput) (*mcp.CallToolResult, mj.JinjaResponse, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, input mj.JinjaInput) (*mcp.CallToolResult, mj.JinjaResponse, error) {
		validationResult := validateJinjaInput(input, maxLen)
		finalResult := executePipeline(ctx, validationResult, evaluator, timeout)

		if finalResult.Left != nil {
			err2log(finalResult.Left)
			return err2res(finalResult.Left)
		}

		return nil, mj.JinjaResponse{
				Result: finalResult.Right.Result,
			},
			nil
	}
}

func run(ctx context.Context) error {
	memoryLimitPages := uint32(*mem) * wasmPagesInMiB

	tmpl := template.Must(template.New("version").Parse(versionTemplate))
	var versionBuf bytes.Buffer
	if err := tmpl.Execute(&versionBuf, map[string]string{"Version": version}); err != nil {
		return fmt.Errorf("failed to execute version template: %w", err)
	}

	toolDescription := versionBuf.String() + staticToolDescription

	return withEvaluator(ctx, *enginePath, memoryLimitPages, func(evaluator mj.JinjaHandler) error {
		server := mcp.NewServer(&mcp.Implementation{
			Name:    "minijinja-eval",
			Version: version,
			Title:   "MiniJinja Evaluator",
		}, nil)

		jinjaTool := newJinjaEvalTool(evaluator, time.Duration(*timeout)*time.Millisecond, *maxTemplateSourceLength)

		mcp.AddTool(server, &mcp.Tool{
			Name:         "minijinja-eval",
			Title:        "MiniJinja Evaluator",
			Description:  toolDescription,
			InputSchema:  nil, // Inferred by AddTool
			OutputSchema: nil, // Inferred by AddTool
		}, jinjaTool)

		address := fmt.Sprintf(":%d", *port)

		mcpHandler := mcp.NewStreamableHTTPHandler(
			func(req *http.Request) *mcp.Server { return server },
			&mcp.StreamableHTTPOptions{Stateless: true},
		)

		httpServer := &http.Server{
			Addr:           address,
			Handler:        withMaxBodyBytes(mcpHandler, maxBodyBytes),
			ReadTimeout:    readTimeoutSeconds * time.Second,
			WriteTimeout:   writeTimeoutSeconds * time.Second,
			MaxHeaderBytes: 1 << maxHeaderExponent,
		}

		log.Printf("Starting MCP MiniJinja Evaluator server version: %s", version)
		log.Printf("Ready to start HTTP MCP server. Listening on %s\n", address)
		if err := httpServer.ListenAndServe(); err != nil {
			return fmt.Errorf("failed to listen and serve: %w", err)
		}
		return nil
	})
}
