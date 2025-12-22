# go-mcp-minijinja

Simple MCP server to evaluate jinja template using wasi

This project provides a Model Context Protocol (MCP) server that evaluates Jinja2 templates using a WebAssembly (WASM) module. It exposes a single tool, `minijinja-eval`, which takes a template source, a template name, and a context object, then returns the rendered output.

## Getting Started

### Build

To build the server executable:

```bash
./build.sh
```

This will produce an executable at `./cmd/mcp-minijinja/mcp-minijinja`.

### Obtaining the WASM Engine

The Go application requires the `minijinja-eval.wasm` WebAssembly binary to function.

#### Recommended Method: Docker Build (Safe and Isolated)

Building Rust code with `cargo install` can execute arbitrary code (via `build.rs` or procedural macros) and carries an inherent security risk. The recommended way to obtain the WASM binary is to build it within an isolated environment (such as Docker, a virtual machine, or a sandbox).

This project provides an example `Dockerfile` for this purpose. Users should always review the `Dockerfile` and the dependencies in `rs-minijinja-eval/Cargo.toml` before proceeding.

1.  **Build the engine image:**
    ```bash
    docker build -t minijinja-engine-builder .
    ```

2.  **Extract the WASM binary:**
    ```bash
    # Create a temporary container
    docker create --name dummy minijinja-engine-builder

    # Copy the .wasm file to your current directory
    docker cp dummy:/minijinja-eval.wasm .

    # Remove the temporary container
    docker rm dummy
    ```
This will place `minijinja-eval.wasm` in your project root.

### Run

Once you have `minijinja-eval.wasm` in the project root, you can run the server:

```bash
./cmd/mcp-minijinja/mcp-minijinja
```

You can customize the server with flags:
```bash
./cmd/mcp-minijinja/mcp-minijinja --port 12208 --mem 2 --timeout 1000
```


