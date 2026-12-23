package trouble_test

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/m0t0k1ch1-go/trouble"
)

func TestStructuredError(t *testing.T) {
	t.Run("identity", func(t *testing.T) {
		err := trouble.New("failed to do something")

		require.ErrorIs(t, trouble.Wrapf(err, "failed to do another thing"), err)
		require.NotErrorIs(t, trouble.New("failed to do something"), err)
	})
}

func TestStructuredError_StackTrace(t *testing.T) {
	t.Run("no aliasing", func(t *testing.T) {
		err := trouble.New("failed to do something")

		pcs := stackTraceOf(t, err)
		require.NotZero(t, pcs[0])

		pcs[0] = 0

		require.NotZero(t, stackTraceOf(t, err)[0])
	})
}

func TestStructuredError_Format(t *testing.T) {
	originalErr1 := errors.New("original error 1")
	originalErr2 := errors.New("original error 2")

	t.Run("message only", func(t *testing.T) {
		err := trouble.Wrapf(originalErr1, "failed to do something")

		tcs := []struct {
			name string
			in   string
			want string
		}{
			{
				"v",
				"%v",
				"failed to do something: original error 1",
			},
			{
				"q",
				"%q",
				`"failed to do something: original error 1"`,
			},
			{
				"s with width",
				"%-42s|",
				"failed to do something: original error 1  |",
			},
			{
				"s with plus flag",
				"%+s",
				"failed to do something: original error 1",
			},
		}

		for _, tc := range tcs {
			t.Run(tc.name, func(t *testing.T) {
				require.Equal(t, tc.want, fmt.Sprintf(tc.in, err))
			})
		}
	})

	t.Run("message and details", func(t *testing.T) {
		fileLineRegexp := regexp.MustCompile(`\t.+/(.+):\d+`)

		tcs := []struct {
			name string
			in   error
			want string
		}{
			{
				"error with attributes",
				trouble.With("key1", "value1").With("key2", 2).New("failed to do something"),
				`failed to do something

failed to do something
  attributes:
    key1: value1
    key2: 2
  stacktrace:
    github.com/m0t0k1ch1-go/trouble_test.TestStructuredError_Format.func2
    	structured_error_test.go
    testing.tRunner
    	testing.go`,
			},
			{
				"wrapped error",
				trouble.With("key", "outer value").Wrapf(
					fmt.Errorf(
						"failed to do another thing: %w",
						trouble.With("key", "inner value").New("failed to do something"),
					),
					"failed to do everything",
				),
				`failed to do everything: failed to do another thing: failed to do something

failed to do everything
  attributes:
    key: outer value
  stacktrace:
    github.com/m0t0k1ch1-go/trouble_test.TestStructuredError_Format.func2
    	structured_error_test.go
    testing.tRunner
    	testing.go
failed to do something
  attributes:
    key: inner value
  stacktrace:
    github.com/m0t0k1ch1-go/trouble_test.TestStructuredError_Format.func2
    	structured_error_test.go
    testing.tRunner
    	testing.go`,
			},
			{
				"error wrapped in another function",
				wrapError(trouble.New("failed to do something"), "failed to do another thing"),
				`failed to do another thing: failed to do something

failed to do another thing
  stacktrace:
    github.com/m0t0k1ch1-go/trouble_test.wrapError
    	helpers_test.go
    github.com/m0t0k1ch1-go/trouble_test.TestStructuredError_Format.func2
    	structured_error_test.go
    testing.tRunner
    	testing.go
failed to do something
  stacktrace:
    github.com/m0t0k1ch1-go/trouble_test.TestStructuredError_Format.func2
    	structured_error_test.go
    testing.tRunner
    	testing.go`,
			},
			{
				"panic error",
				trouble.Recover(func() { panic("panic value") }),
				`panic: panic value

panic: panic value
  stacktrace:
    github.com/m0t0k1ch1-go/trouble_test.TestStructuredError_Format.func2.1
    	structured_error_test.go
    github.com/m0t0k1ch1-go/trouble.Builder.recover
    	builder.go
    github.com/m0t0k1ch1-go/trouble.Recover
    	trouble.go
    github.com/m0t0k1ch1-go/trouble_test.TestStructuredError_Format.func2
    	structured_error_test.go
    testing.tRunner
    	testing.go`,
			},
			{
				"joined errors",
				trouble.Wrapf(
					trouble.Join(originalErr1, wrapError(originalErr2, "failed to do another thing")),
					"failed to do everything",
				),
				`failed to do everything: original error 1
failed to do another thing: original error 2

failed to do everything
  stacktrace:
    github.com/m0t0k1ch1-go/trouble_test.TestStructuredError_Format.func2
    	structured_error_test.go
    testing.tRunner
    	testing.go
joined errors
  stacktrace:
    github.com/m0t0k1ch1-go/trouble_test.TestStructuredError_Format.func2
    	structured_error_test.go
    testing.tRunner
    	testing.go
branches:
  [0] original error 1
  [1] failed to do another thing: original error 2
    failed to do another thing
      stacktrace:
        github.com/m0t0k1ch1-go/trouble_test.wrapError
        	helpers_test.go
        github.com/m0t0k1ch1-go/trouble_test.TestStructuredError_Format.func2
        	structured_error_test.go
        testing.tRunner
        	testing.go`,
			},
			{
				"nested joined errors",
				trouble.Join(originalErr1, errors.Join(originalErr1, originalErr2)),
				`original error 1
original error 1
original error 2

joined errors
  stacktrace:
    github.com/m0t0k1ch1-go/trouble_test.TestStructuredError_Format.func2
    	structured_error_test.go
    testing.tRunner
    	testing.go
branches:
  [0] original error 1
  [1] original error 1
      original error 2
    branches:
      [0] original error 1
      [1] original error 2`,
			},
			{
				"multiple errors with nil",
				trouble.Wrapf(multiError{nil, originalErr1}, "failed to do everything"),
				`failed to do everything: multiple errors

failed to do everything
  stacktrace:
    github.com/m0t0k1ch1-go/trouble_test.TestStructuredError_Format.func2
    	structured_error_test.go
    testing.tRunner
    	testing.go
branches:
  [0] original error 1`,
			},
		}

		for _, tc := range tcs {
			t.Run(tc.name, func(t *testing.T) {
				require.Equal(t, tc.want, fileLineRegexp.ReplaceAllString(fmt.Sprintf("%+v", tc.in), "\t$1"))
			})
		}
	})
}

func TestStructuredError_LogValue(t *testing.T) {
	type namedFloat32 float32

	originalErr1 := errors.New("original error 1")
	originalErr2 := errors.New("original error 2")

	fileLineRegexp := regexp.MustCompile(`\\t[^\\"]+/([^\\"]+):\d+`)

	tcs := []struct {
		name string
		in   error
		want string
	}{
		{
			"error with attributes",
			trouble.With("key1", "value1").With("key2", 2).With("key3", 0.5).New("failed to do something"),
			`{
  "message": "failed to do something",
  "details": [
    {
      "message": "failed to do something",
      "attributes": [
        {
          "key1": "value1"
        },
        {
          "key2": 2
        },
        {
          "key3": 0.5
        }
      ],
      "stacktrace": "github.com/m0t0k1ch1-go/trouble_test.TestStructuredError_LogValue\n\tstructured_error_test.go\ntesting.tRunner\n\ttesting.go"
    }
  ]
}`,
		},
		{
			"error with non-finite attributes",
			trouble.With("key1", math.NaN()).With("key2", math.Inf(1)).With("key3", namedFloat32(math.Inf(-1))).New("failed to do something"),
			`{
  "message": "failed to do something",
  "details": [
    {
      "message": "failed to do something",
      "attributes": [
        {
          "key1": "NaN"
        },
        {
          "key2": "+Inf"
        },
        {
          "key3": "-Inf"
        }
      ],
      "stacktrace": "github.com/m0t0k1ch1-go/trouble_test.TestStructuredError_LogValue\n\tstructured_error_test.go\ntesting.tRunner\n\ttesting.go"
    }
  ]
}`,
		},
		{
			"joined errors",
			trouble.Wrapf(
				trouble.Join(originalErr1, wrapError(originalErr2, "failed to do another thing")),
				"failed to do everything",
			),
			`{
  "message": "failed to do everything: original error 1\nfailed to do another thing: original error 2",
  "details": [
    {
      "message": "failed to do everything",
      "stacktrace": "github.com/m0t0k1ch1-go/trouble_test.TestStructuredError_LogValue\n\tstructured_error_test.go\ntesting.tRunner\n\ttesting.go"
    },
    {
      "message": "joined errors",
      "stacktrace": "github.com/m0t0k1ch1-go/trouble_test.TestStructuredError_LogValue\n\tstructured_error_test.go\ntesting.tRunner\n\ttesting.go"
    }
  ],
  "branches": [
    {
      "message": "original error 1"
    },
    {
      "message": "failed to do another thing: original error 2",
      "details": [
        {
          "message": "failed to do another thing",
          "stacktrace": "github.com/m0t0k1ch1-go/trouble_test.wrapError\n\thelpers_test.go\ngithub.com/m0t0k1ch1-go/trouble_test.TestStructuredError_LogValue\n\tstructured_error_test.go\ntesting.tRunner\n\ttesting.go"
        }
      ]
    }
  ]
}`,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			slog.New(slog.NewJSONHandler(&buf, nil)).Error("", slog.Any("error", tc.in))

			var record struct {
				Error jsontext.Value `json:"error"`
			}
			require.NoError(t, json.Unmarshal(buf.Bytes(), &record))
			require.NoError(t, record.Error.Indent(jsontext.WithIndent("  ")))

			require.Equal(t, tc.want, fileLineRegexp.ReplaceAllString(string(record.Error), `\t$1`))
		})
	}
}
