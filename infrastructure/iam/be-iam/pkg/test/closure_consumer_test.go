package test

import (
	"context"
	"database/sql/driver"
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/dessinyunyun/go-common/gormx/closure"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// These contract tests verify that be-rbac can execute the shared closure
// adapter with its existing MySQL/GORM stack. Domain modules should only create
// a closure table when they introduce a real hierarchical entity.
func TestClosureConsumerCreateNode(t *testing.T) {
	store, mock := newClosureStore(t)

	mock.ExpectBegin()
	expectLoadedPaths(mock)
	expectPathReplacement(mock, closure.Path{AncestorID: "node-1", DescendantID: "node-1", Depth: 0})
	mock.ExpectCommit()

	if err := store.CreateNode(context.Background(), "node-1", nil, nil); err != nil {
		t.Fatal(err)
	}
	assertClosureExpectations(t, mock)
}

func TestClosureConsumerReplaceParents(t *testing.T) {
	store, mock := newClosureStore(t)
	stored := []closure.Path{
		{AncestorID: "A", DescendantID: "A", Depth: 0},
		{AncestorID: "A", DescendantID: "C", Depth: 1},
		{AncestorID: "B", DescendantID: "B", Depth: 0},
		{AncestorID: "C", DescendantID: "C", Depth: 0},
	}
	expected := []closure.Path{
		{AncestorID: "A", DescendantID: "A", Depth: 0},
		{AncestorID: "B", DescendantID: "B", Depth: 0},
		{AncestorID: "B", DescendantID: "C", Depth: 1},
		{AncestorID: "C", DescendantID: "C", Depth: 0},
	}

	mock.ExpectBegin()
	expectLoadedPaths(mock, stored...)
	expectPathReplacement(mock, expected...)
	mock.ExpectCommit()

	mutationCalled := false
	err := store.ReplaceParents(context.Background(), "C", []string{"B"}, func(*gorm.DB) error {
		mutationCalled = true
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !mutationCalled {
		t.Fatal("node mutation callback was not called")
	}
	assertClosureExpectations(t, mock)
}

func TestClosureConsumerDeleteNode(t *testing.T) {
	store, mock := newClosureStore(t)
	stored := []closure.Path{
		{AncestorID: "A", DescendantID: "A", Depth: 0},
		{AncestorID: "A", DescendantID: "B", Depth: 1},
		{AncestorID: "A", DescendantID: "C", Depth: 2},
		{AncestorID: "B", DescendantID: "B", Depth: 0},
		{AncestorID: "B", DescendantID: "C", Depth: 1},
		{AncestorID: "C", DescendantID: "C", Depth: 0},
	}
	expected := []closure.Path{
		{AncestorID: "A", DescendantID: "A", Depth: 0},
		{AncestorID: "C", DescendantID: "C", Depth: 0},
	}

	mock.ExpectBegin()
	expectLoadedPaths(mock, stored...)
	expectPathReplacement(mock, expected...)
	mock.ExpectCommit()

	if err := store.DeleteNode(context.Background(), "B", nil); err != nil {
		t.Fatal(err)
	}
	assertClosureExpectations(t, mock)
}

func TestClosureConsumerReadsAncestors(t *testing.T) {
	store, mock := newClosureStore(t)
	mock.ExpectQuery("SELECT \\* FROM `test_nodes_closure` WHERE descendant IN \\(\\?\\) AND depth > \\?.*").
		WithArgs("C", 0).
		WillReturnRows(pathRows(
			closure.Path{AncestorID: "B", DescendantID: "C", Depth: 1},
			closure.Path{AncestorID: "A", DescendantID: "C", Depth: 2},
		))

	result, err := store.Ancestors(context.Background(), []string{"C"})
	if err != nil {
		t.Fatal(err)
	}
	if len(result["C"]) != 2 || result["C"][0].ID != "B" || result["C"][0].Depth != 1 || result["C"][1].ID != "A" {
		t.Fatalf("unexpected ancestors: %#v", result)
	}
	assertClosureExpectations(t, mock)
}

func newClosureStore(t *testing.T) (*closure.Store, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	db, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{NamingStrategy: schema.NamingStrategy{SingularTable: true}})
	if err != nil {
		t.Fatal(err)
	}

	store, err := closure.New(db, closure.Config{TableName: "test_nodes_closure", MaxParents: 1})
	if err != nil {
		t.Fatal(err)
	}
	return store, mock
}

func expectLoadedPaths(mock sqlmock.Sqlmock, paths ...closure.Path) {
	mock.ExpectQuery("SELECT \\* FROM `test_nodes_closure`.*FOR UPDATE").WillReturnRows(pathRows(paths...))
}

func expectPathReplacement(mock sqlmock.Sqlmock, paths ...closure.Path) {
	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `test_nodes_closure`")).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if len(paths) == 0 {
		return
	}

	groups := make([]string, len(paths))
	args := make([]driver.Value, 0, len(paths)*3)
	for index, path := range paths {
		groups[index] = `\(\?,\?,\?\)`
		args = append(args, path.AncestorID, path.DescendantID, path.Depth)
	}
	mock.ExpectExec("INSERT INTO `test_nodes_closure` .*VALUES " + strings.Join(groups, ",")).
		WithArgs(args...).
		WillReturnResult(sqlmock.NewResult(1, int64(len(paths))))
}

func pathRows(paths ...closure.Path) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"ancestor", "descendant", "depth"})
	for _, path := range paths {
		rows.AddRow(path.AncestorID, path.DescendantID, path.Depth)
	}
	return rows
}

func assertClosureExpectations(t *testing.T, mock sqlmock.Sqlmock) {
	t.Helper()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
