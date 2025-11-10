package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSearchCustomSeparator(t *testing.T) {
	actual, _, _ := searchCustomSeparator("//.\n")

	expected := "."

	assert.Equal(t, expected, actual)
}
