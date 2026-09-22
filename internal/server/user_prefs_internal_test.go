package server

import (
	"testing"

	"cdc/internal/dbtest"
	"cdc/internal/models"
)

// Guardar una sección de user_prefs no debe pisar la otra cuando las dos
// parten de la misma lectura (el caso que el read-modify-write rompía).
func TestSaveUserPrefsSectionsDoNotClobber(t *testing.T) {
	gdb := dbtest.OpenTest(t)

	base, err := userPrefs(gdb, 1)
	if err != nil {
		t.Fatal(err)
	}
	avisos := base
	avisos.NotifyFollow = false
	privacidad := base
	privacidad.WhoCanMessage = models.MsgNadie

	if err := saveUserPrefs(gdb, &avisos, prefColumnsNotifications); err != nil {
		t.Fatal(err)
	}
	if err := saveUserPrefs(gdb, &privacidad, prefColumnsPrivacy); err != nil {
		t.Fatal(err)
	}

	got, err := userPrefs(gdb, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.NotifyFollow {
		t.Error("apagar el aviso de follow debería persistir")
	}
	if got.WhoCanMessage != models.MsgNadie {
		t.Errorf("who_can_message debería ser %q, es %q", models.MsgNadie, got.WhoCanMessage)
	}
}

// La primera escritura de cada sección crea la fila con los defaults del
// resto: guardar solo privacidad no debe dejar los avisos apagados.
func TestSaveUserPrefsFirstWriteKeepsOtherDefaults(t *testing.T) {
	gdb := dbtest.OpenTest(t)

	prefs, err := userPrefs(gdb, 7)
	if err != nil {
		t.Fatal(err)
	}
	prefs.HideOnline = true
	if err := saveUserPrefs(gdb, &prefs, prefColumnsPrivacy); err != nil {
		t.Fatal(err)
	}

	got, err := userPrefs(gdb, 7)
	if err != nil {
		t.Fatal(err)
	}
	if got.HideOnline != true {
		t.Error("hide_online debería persistir")
	}
	if !got.NotifyFollow || !got.NotifyComment || got.WhoCanMessage != models.MsgTodos {
		t.Errorf("los defaults no guardados deberían seguir vigentes: %+v", got)
	}
}
