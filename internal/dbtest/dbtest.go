// Package dbtest abre bases SQLite de test para los paquetes de la app, sin
// arrastrar el paquete testing al binario de producción.
package dbtest

import (
	"testing"

	"gorm.io/gorm"

	"cdc/internal/db"
)

// OpenTest abre una base en memoria y la cierra al terminar el test.
func OpenTest(t *testing.T) *gorm.DB {
	t.Helper()
	gdb, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("abrir db de test: %v", err)
	}
	t.Cleanup(func() { _ = db.Close(gdb) })
	return gdb
}
