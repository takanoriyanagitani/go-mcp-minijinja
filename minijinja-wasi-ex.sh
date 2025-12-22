#!/bin/bash
echo "--- Example: Basic template ---"
echo "Type: OK"
echo
echo "Input JSON:"
jq -n '{
	name: "tmpl",
	source: "helo, {{ user.name }}",
	ctx: {
		user: {
			name: "wrld",
		}
	}
}'
echo
echo "Output:"
jq -c -n '{
	name: "tmpl",
	source: "helo, {{ user.name }}",
	ctx: {
		user: {
			name: "wrld",
		}
	}
}' |
	wazero run ./minijinja-eval.wasm |
	jq