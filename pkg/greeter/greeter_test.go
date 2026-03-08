package greeter_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yourusername/projectname/pkg/greeter"
)

func TestGreet(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "default", input: "World", expected: "Hello, World!"},
		{name: "custom", input: "Go", expected: "Hello, Go!"},
		{name: "empty", input: "", expected: "Hello, !"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, greeter.Greet(tt.input))
		})
	}
}
