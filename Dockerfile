FROM rust:1.92-alpine3.23 AS wasi-builder

RUN rustup target add wasm32-wasip1
RUN cargo install --locked rs-minijinja-eval --profile release-wasi --target wasm32-wasip1

FROM golang:1.25.5-alpine3.23 AS wazero-builder

WORKDIR /

RUN go install -v github.com/tetratelabs/wazero/cmd/wazero@v1.11.0

FROM scratch

WORKDIR /usr/local/bin

COPY --from=wazero-builder /go/bin/wazero ./
COPY --from=wasi-builder /usr/local/cargo/bin/minijinja-eval.wasm ./

CMD ["wazero", "run", "/usr/local/bin/minijinja-eval.wasm"]
