package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"
)

type periodoVentasProducto struct {
	Fecha    string `json:"fecha"`
	Unidades int64  `json:"unidades"`
	Ventas   int64  `json:"ventas"`
	Total    int64  `json:"total"` // En centavos.
}

func HistorialVentasProductoHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		responderError := func(codigo int, mensaje string) {
			w.WriteHeader(codigo)
			json.NewEncoder(w).Encode(map[string]string{"error": mensaje})
		}

		idProducto, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
		if err != nil || idProducto < 1 {
			responderError(http.StatusBadRequest, "El identificador del producto no es válido.")
			return
		}

		params := r.URL.Query()
		fecha := params.Get("fecha")
		var agrupacion, formato string
		var meses int
		switch params.Get("agrupacion") {
		case "dia":
			agrupacion, formato, meses = "day", "2006-01", 1
		case "mes":
			agrupacion, formato, meses = "month", "2006", 12
		case "anio":
			agrupacion = "year"
		default:
			responderError(http.StatusBadRequest, "Selecciona una agrupación por día, mes o año.")
			return
		}

		var desde, hasta any
		if formato != "" {
			inicio, err := time.Parse(formato, fecha)
			if err != nil || inicio.Year() < 1 {
				responderError(http.StatusBadRequest, "La fecha del historial no es válida.")
				return
			}
			desde = inicio.Format(time.DateOnly)
			hasta = inicio.AddDate(0, meses, 0).Format(time.DateOnly)
		}

		idTienda := GetTiendaIDFromCtxOrDb(db, r)
		// fecha_venta se almacena como TIMESTAMP sin zona en UTC.
		const consulta = `
			SELECT TO_CHAR(periodo, 'YYYY-MM-DD'), unidades, ventas, total
			FROM (
				SELECT DATE_TRUNC($3, v.fecha_venta AT TIME ZONE 'UTC' AT TIME ZONE 'America/Guayaquil') AS periodo,
				       SUM(d.cantidad) AS unidades,
				       COUNT(DISTINCT v.id_venta) AS ventas,
				       SUM(d.subtotal) AS total
				FROM operaciones.detalle_ventas d
				JOIN operaciones.ventas v ON v.id_venta = d.id_venta
				WHERE d.id_producto = $1 AND v.id_tienda = $2 AND v.estado = 'completada'
				  AND v.fecha_venta >= COALESCE($4::date::timestamp AT TIME ZONE 'America/Guayaquil' AT TIME ZONE 'UTC', '-infinity'::timestamp)
				  AND v.fecha_venta < COALESCE($5::date::timestamp AT TIME ZONE 'America/Guayaquil' AT TIME ZONE 'UTC', 'infinity'::timestamp)
				GROUP BY periodo
			) AS historial
			ORDER BY periodo
		`
		errorConsulta := func(err error) {
			log.Printf("Error al consultar historial de ventas del producto %d en tienda %d: %v", idProducto, idTienda, err)
			responderError(http.StatusInternalServerError, "No se pudo cargar el historial de ventas.")
		}

		rows, err := db.QueryContext(r.Context(), consulta, idProducto, idTienda, agrupacion, desde, hasta)
		if err != nil {
			errorConsulta(err)
			return
		}
		defer rows.Close()

		historial := []periodoVentasProducto{}
		for rows.Next() {
			var periodo periodoVentasProducto
			if err := rows.Scan(&periodo.Fecha, &periodo.Unidades, &periodo.Ventas, &periodo.Total); err != nil {
				errorConsulta(err)
				return
			}
			historial = append(historial, periodo)
		}
		if err := rows.Err(); err != nil {
			errorConsulta(err)
			return
		}

		json.NewEncoder(w).Encode(historial)
	}
}
