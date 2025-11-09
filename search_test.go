package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSearchCustomSeparator(t *testing.T) {
	actual := searchCustomSeparator("//.\n")
	expected := "."

	assert.Equal(t, expected, actual)
}
