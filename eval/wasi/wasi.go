package wasi

import (
	"context"
	_ "embed"
	"fmt"
	"log"
	"os"

	mj "github.com/takanoriyanagitani/go-mcp-minijinja"
	wa0 "github.com/takanoriyanagitani/go-mcp-minijinja/eval/wasi/wa0"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// NewWasiEvaluator creates a new Evaluator that uses the WASI WebAssembly module.
// It loads the WASM binary from the given wasmFilePath.
func NewWasiEvaluator(
	ctx context.Context,
	wasmFilePath string,
	memoryLimitPages uint32,
) (mj.JinjaHandler, func() error, error) {
	wasmBinary, err := os.ReadFile(wasmFilePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read WASM file from %s: %w", wasmFilePath, err)
	}

	rcfg := wa0.RuntimeConfigNewDefault().
		WithPageLimit(memoryLimitPages)
	r := rcfg.ToRuntime(ctx)
	cleanup := func() error { return r.Close(context.Background()) }

	_, err = wasi_snapshot_preview1.Instantiate(ctx, r.Runtime)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to instantiate wasi_snapshot_preview1: %w", err)
	}

	compiled, err := r.Compile(ctx, wasmBinary)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to compile WASM module from %s: %w", wasmFilePath, err)
	}

	log.Printf("WASM module from %s compiled successfully.", wasmFilePath)

	moduleConfig := wazero.NewModuleConfig().
		WithSysWalltime().
		WithSysNanotime().
		WithSysNanosleep().
		WithStderr(log.Writer())

	config := wa0.WasmConfig{
		ModuleConfig: moduleConfig,
	}

	return r.ToEvaluator(ctx, compiled, config), cleanup, nil
}
