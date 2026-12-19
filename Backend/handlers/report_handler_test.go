package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestReportesVentasRechazaFechasInvalidas(t *testing.T) {
	for _, rango := range []string{
		"start_date=2026-12-19&end_date=2026-12-18",
		"start_date=2026-02-29&end_date=2026-03-01",
		"start_date=2026-12-18&end_date=",
		"start_date=20265-12-18&end_date=2026-12-18",
	} {
		t.Run(rango, func(t *testing.T) {
			// La validación debe responder antes de consultar la base de datos.
			res := httptest.NewRecorder()
			ReportesVentasHandler(nil)(res, httptest.NewRequest(http.MethodGet, "/api/reportes/ventas?"+rango, nil))
			if res.Code != http.StatusBadRequest {
				t.Fatalf("Código recibido %d, esperado %d", res.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestFechaServidorEcuador(t *testing.T) {
	for _, caso := range []struct {
		instante string
		fecha    string
	}{
		{"2026-12-19T00:00:00Z", "2026-12-18"},
		{"2026-12-19T04:59:59Z", "2026-12-18"},
		{"2026-12-19T05:00:00Z", "2026-12-19"},
	} {
		instante, err := time.Parse(time.RFC3339, caso.instante)
		if err != nil {
			t.Fatal(err)
		}
		if fecha := instante.In(zonaEcuador).Format(time.DateOnly); fecha != caso.fecha {
			t.Errorf("%s: fecha %s, esperada %s", caso.instante, fecha, caso.fecha)
		}
	}
}
