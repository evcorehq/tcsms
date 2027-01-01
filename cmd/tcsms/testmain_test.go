package main

import (
	"os"
	"testing"

	"github.com/evcorehq/tcsms/postgres"
	"github.com/evcorehq/testkit/testdb"
)

// TestMain starts PostgreSQL 16 for the integration tests and migrates
// their template database with postgres.Migrate.
func TestMain(m *testing.M) { os.Exit(testdb.Run(m, postgres.Migrate)) }
