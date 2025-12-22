package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	mj "github.com/takanoriyanagitani/go-mcp-minijinja"
)

func TestToClientError(t *testing.T) {
	cases := []struct {
		name        string
		err         error
		expectedMsg string
		expectedCat string
	}{
		{
			name:        "nil error",
			err:         nil,
			expectedMsg: "",
			expectedCat: "",
		},
		{
			name:        "deadline exceeded",
			err:         context.DeadlineExceeded,
			expectedMsg: "Jinja evaluation timed out",
			expectedCat: CategoryDeadlineExceeded,
		},
		{
			name:        "template too long",
			err:         &ErrTemplateTooLong{MaxLength: 100, ActualLength: 200},
			expectedMsg: "template source length 200 exceeds maximum of 100 bytes",
			expectedCat: CategoryInvalidArgument,
		},
		{
			name:        "missing field",
			err:         &ErrMissingField{FieldName: "source"},
			expectedMsg: "missing required field: source",
			expectedCat: CategoryInvalidArgument,
		},
		{
			name:        "generic error",
			err:         errors.New("a generic error"),
			expectedMsg: "Internal server error",
			expectedCat: CategoryInternalError,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotMsg, gotCat := toClientError(tc.err)
			if gotMsg != tc.expectedMsg {
				t.Errorf("toClientError(%v) gotMsg = %q; wantMsg %q", tc.err, gotMsg, tc.expectedMsg)
			}
			if gotCat != tc.expectedCat {
				t.Errorf("toClientError(%v) gotCat = %q; wantCat %q", tc.err, gotCat, tc.expectedCat)
			}
		})
	}
}

func TestValidateJinjaInput(t *testing.T) {
	const maxLen = 100

	cases := []struct {
		name      string
		input     mj.JinjaInput
		expectErr bool
		errType   interface{}
	}{
		{
			name: "valid input",
			input: mj.JinjaInput{
				Name:   "valid",
				Source: "valid source",
			},
			expectErr: false,
		},
		{
			name: "missing name",
			input: mj.JinjaInput{
				Source: "some source",
			},
			expectErr: true,
			errType:   &ErrMissingField{},
		},
		{
			name: "missing source",
			input: mj.JinjaInput{
				Name: "no source",
			},
			expectErr: true,
			errType:   &ErrMissingField{},
		},
		{
			name: "source too long",
			input: mj.JinjaInput{
				Name:   "long",
				Source: strings.Repeat("a", 101),
			},
			expectErr: true,
			errType:   &ErrTemplateTooLong{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := validateJinjaInput(tc.input, maxLen)
			err := result.Left

			if (err != nil) != tc.expectErr {
				t.Fatalf("validateJinjaInput() error = %v, expectErr %v", err, tc.expectErr)
			}

			if tc.expectErr {
				switch tc.errType.(type) {
				case *ErrMissingField:
					var target *ErrMissingField
					if !errors.As(err, &target) {
						t.Errorf("Expected error of type ErrMissingField, but got %T", err)
					}
				case *ErrTemplateTooLong:
					var target *ErrTemplateTooLong
					if !errors.As(err, &target) {
						t.Errorf("Expected error of type ErrTemplateTooLong, but got %T", err)
					}
				default:
					t.Errorf("Unexpected error type in test case: %T", tc.errType)
				}
			}
		})
	}
}
