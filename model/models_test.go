package model

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"main/upnp"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// Test context to store the TestSuite setup data
type testContext struct {
	ctx context.Context
	db  *sql.DB
	cfg *upnp.Main
	lgr *slog.Logger
}

// Setup the UPnP Device before each test
func (c *testContext) beforeEach() {

	c.ctx = context.Background()

	// Setup the logger
	opts := &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: true,
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))

	slog.SetDefault(logger)
	c.lgr = logger

	// Setup the DB
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		c.lgr.Error("Unable to open DB",
			slog.Any("error", err))
		return
	}
	ddlFile := filepath.Join("testdata", "dylan_ddl.sqlite.sql")
	ddl, err := os.ReadFile(ddlFile)
	if err != nil {
		c.lgr.Error("Unable to open DB DDL file",
			slog.String("query_file", string(ddlFile)))
		return
	}
	if _, err := db.ExecContext(c.ctx, string(ddl)); err != nil {
		c.lgr.Error("Unable to initialze DB")
		return
	}
	c.db = db

	// Load the test config file
	cfg, err := upnp.LoadConfig(filepath.Join("testdata", "dylan.ini"))
	if err == nil {
		c.cfg = cfg
	}
}

// Teardown the UPnP Device before each test
func (c *testContext) afterEach() {
	// Teardown code for context goes here
}

// Wrapper function to call the setup/teardown before/after the test function
// using the a test context c to store the created device
func testCase(test func(t *testing.T, c *testContext)) func(*testing.T) {
	return func(t *testing.T) {
		context := &testContext{}
		context.beforeEach()
		defer context.afterEach()
		test(t, context)
	}
}

func TestDataModel(t *testing.T) {

	t.Run("Test Insert/Retrieve Dylan File object",
		testCase(func(t *testing.T, c *testContext) {

			queries := New(c.db)

			// Insert test row with uninitialized data
			create := CreateFileParams{
				Name:          "Test",
				Path:          "/test",
				Type:          "video/mp4",
				Size:          100,
				Duration:      1234,
				Bitrate:       new(int64),
				ColorDepth:    new(int64),
				Resolution:    new(string),
				SampleFreq:    new(int64),
				BitsPerSample: new(int64),
				AudioChannels: new(int64),
				Hash:          "abcdef",
				HashAlgo:      "md5",
				Added:         time.Now(),
				Parsed:        false,
			}
			fileId, err := queries.CreateFile(c.ctx, create)
			if err != nil {
				t.Error("Unable to insert a file", err)
			}

			// Retrieve test row
			mFile, err := queries.GetFile(c.ctx, fileId)
			if err != nil {
				t.Error("Unable to retrieve a file", err)
			}

			want := "Test"
			got := mFile.File.Name
			if want != got {
				t.Errorf("Did not retrieve correct file. wanted: %s, got %s",
					want, got)
			}

			want = "/test"
			got = mFile.File.Path
			if want != got {
				t.Errorf("Did not retrieve correct path. wanted: %s, got %s",
					want, got)
			}

			wantNum := int64(100)
			gotNum := mFile.File.Size
			if wantNum != gotNum {
				t.Errorf("Did not retrieve correct size. wanted: %s, got %s",
					want, got)
			}

			wantNum = int64(0)
			gotNum = *mFile.File.BitsPerSample
			if wantNum != gotNum {
				t.Errorf("Did not retrieve correct bits per sample. wanted: %s, got %s",
					want, got)
			}
		}),
	)

	t.Run("Test Insert/Retrieve Dylan Full object",
		testCase(func(t *testing.T, c *testContext) {

			queries := New(c.db)

			tx, err := c.db.BeginTx(c.ctx, nil)
			if err != nil {
				t.Errorf("Unable to start file transaction")
			}
			defer tx.Rollback()

			// Insert test row with uninitialized file data
			newFile := CreateFileParams{
				Name:          "Test",
				Path:          "/test",
				Type:          "video/mp4",
				Size:          100,
				Duration:      1234,
				Bitrate:       new(int64),
				ColorDepth:    new(int64),
				Resolution:    new(string),
				SampleFreq:    new(int64),
				BitsPerSample: new(int64),
				AudioChannels: new(int64),
				Hash:          "abcdef",
				HashAlgo:      "md5",
				Added:         time.Now(),
				Parsed:        false,
			}
			txQueries := queries.WithTx(tx)
			fileId, err := txQueries.CreateFile(c.ctx, newFile)
			if err != nil {
				t.Error("Unable to create a file")
			}
			tx.Commit()
			if err != nil {
				t.Error("Unable to commit a file")
			}

			tx, err = c.db.BeginTx(c.ctx, nil)
			if err != nil {
				t.Errorf("Unable to start performer transaction")
			}
			defer tx.Rollback()

			// Insert test row with uninitialized performer data
			lname := "Slug"
			newPerformer := CreatePerformerParams{
				Slug:      "test_slug",
				FirstName: "Test",
				LastName:  &lname,
			}
			txQueries = queries.WithTx(tx)
			perfomerId, err := txQueries.CreatePerformer(c.ctx, newPerformer)
			if err != nil {
				t.Error("Unable to create a performer")
			}

			// Insert test row with uninitialized performer data
			newMedia := CreateMediaParams{
				FileID: fileId,
				Title:  "Test Media",
				Part:   1,
				Rating: 0,
			}
			txQueries = queries.WithTx(tx)
			mediaId, err := txQueries.CreateMedia(c.ctx, newMedia)
			if err != nil {
				t.Error("Unable to create a media")
			}

			// Insert test row with uninitialized performer data
			newPerforms := CreatePerformerMediaAssocParams{
				PerformerID: perfomerId,
				MediaID:     mediaId,
			}
			txQueries = queries.WithTx(tx)
			_, err = txQueries.CreatePerformerMediaAssoc(c.ctx, newPerforms)
			if err != nil {
				t.Error("Unable to create a performer media assoc")
			}

			err = tx.Commit()
			if err != nil {
				t.Error("Unable to commit a performer/media/file")
			}

			// Retrieve test row
			mData, err := queries.GetPerformerMediaFiles(c.ctx, "test_slug")
			if err != nil {
				t.Error("Unable to retrieve full performer data")
			}

			want := "Test"
			got := mData[0].Performer.FirstName
			if want != got {
				t.Errorf("Did not retrieve correct performer first name. wanted: %s, got %s",
					want, got)
			}

			wantNull := "Slug"
			gotNull := mData[0].Performer.LastName
			if *gotNull != wantNull {
				t.Errorf("Did not retrieve correct performer last name. wanted: %s, got %s",
					want, got)
			}

			want = "Test Media"
			got = mData[0].Medium.Title
			if want != got {
				t.Errorf("Did not retrieve correct performer media title. wanted: %s, got %s",
					want, got)
			}
			want = "Test"
			got = mData[0].File.Name
			if want != got {
				t.Errorf("Did not retrieve correct performer media file name. wanted: %s, got %s",
					want, got)
			}
		}),
	)
}
