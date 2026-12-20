package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateAccountWithNil(t *testing.T) {
	err := createAccount("one@example.com")
	assert.Nil(t, err)
}

func TestCreateAccountWithNoError(t *testing.T) {
	err := createAccount("two@example.com")
	assert.NoError(t, err)
}
