package model

import (
	"reflect"
	"sync"
	"testing"

	"gorm.io/gorm/schema"
)

func TestUserPersistenceModelUsesDatabaseColumnConvention(t *testing.T) {
	parsed, err := schema.Parse(&User{}, &sync.Map{}, schema.NamingStrategy{})
	if err != nil {
		t.Fatal(err)
	}

	for fieldName, databaseName := range map[string]string{
		"Username": "username",
		"Email":    "email",
		"Password": "password",
	} {
		field := parsed.LookUpField(fieldName)
		if field == nil || field.DBName != databaseName {
			t.Fatalf("%s DB column = %#v, want %q", fieldName, field, databaseName)
		}
		structField, exists := reflect.TypeOf(User{}).FieldByName(fieldName)
		if !exists {
			t.Fatalf("persistence model has no %s field", fieldName)
		}
		if tag := structField.Tag.Get("gorm"); tag != "" {
			t.Fatalf("%s has explicit GORM schema tag %q; want convention mapping", fieldName, tag)
		}
	}
	if field := parsed.LookUpField("FullName"); field != nil {
		t.Fatalf("persistence model unexpectedly includes FullName: %#v", field)
	}
	if _, exists := reflect.TypeOf(User{}).FieldByName("FullName"); exists {
		t.Fatal("persistence model must not include FullName")
	}
}

func TestUserPersistenceCredentialUsesPasswordField(t *testing.T) {
	userType := reflect.TypeOf(User{})
	field, exists := userType.FieldByName("Password")
	if !exists {
		t.Fatal("persistence model has no Password field")
	}
	if field.Type.Kind() != reflect.String {
		t.Fatalf("Password type = %s, want string", field.Type)
	}
	if _, exists := userType.FieldByName("PasswordHash"); exists {
		t.Fatal("persistence model must not expose a PasswordHash field")
	}
}
